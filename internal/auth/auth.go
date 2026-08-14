package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/hkjang/ssak/internal/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const CookieName = "ssak_session"

type User struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenantId"`
	Username    string         `json:"username"`
	DisplayName string         `json:"displayName"`
	Email       string         `json:"email,omitempty"`
	Role        string         `json:"role"`
	Preferences map[string]any `json:"preferences"`
}

func (u User) IsAdmin() bool { return u.Role == "platform_admin" || u.Role == "tenant_admin" }

type Service struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Service { return &Service{db: db} }

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func randomToken(bytes int) (string, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Service) Login(ctx context.Context, username, password string) (User, string, error) {
	var user User
	var hash *string
	var prefs []byte
	err := s.db.QueryRow(ctx, `SELECT id,tenant_id,username,display_name,COALESCE(email,''),role,password_hash,preferences FROM users WHERE lower(username)=lower($1) AND active`, strings.TrimSpace(username)).Scan(&user.ID, &user.TenantID, &user.Username, &user.DisplayName, &user.Email, &user.Role, &hash, &prefs)
	if err != nil || hash == nil || bcrypt.CompareHashAndPassword([]byte(*hash), []byte(password)) != nil {
		return User{}, "", errors.New("invalid credentials")
	}
	_ = decodePreferences(prefs, &user)
	token, err := s.CreateSession(ctx, user.ID)
	return user, token, err
}

func (s *Service) CreateSession(ctx context.Context, userID string) (string, error) {
	token, err := randomToken(32)
	if err != nil {
		return "", err
	}
	_, err = s.db.Exec(ctx, `INSERT INTO sessions(id_hash,user_id,expires_at) VALUES($1,$2,now()+interval '12 hours')`, hashToken(token), userID)
	return token, err
}

func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	var user User
	var prefs []byte
	err := s.db.QueryRow(ctx, `SELECT u.id,u.tenant_id,u.username,u.display_name,COALESCE(u.email,''),u.role,u.preferences FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.id_hash=$1 AND s.expires_at>now() AND u.active`, hashToken(token)).Scan(&user.ID, &user.TenantID, &user.Username, &user.DisplayName, &user.Email, &user.Role, &prefs)
	if err != nil {
		return User{}, err
	}
	_ = decodePreferences(prefs, &user)
	_, _ = s.db.Exec(ctx, `UPDATE sessions SET last_seen_at=now() WHERE id_hash=$1 AND last_seen_at<now()-interval '5 minutes'`, hashToken(token))
	return user, nil
}

func (s *Service) AuthenticateAPIKey(ctx context.Context, token string) (User, []string, error) {
	var user User
	var prefs, permissions []byte
	err := s.db.QueryRow(ctx, `SELECT u.id,u.tenant_id,u.username,u.display_name,COALESCE(u.email,''),u.role,u.preferences,k.permissions FROM api_keys k JOIN users u ON u.id=k.user_id WHERE k.key_hash=$1 AND k.revoked_at IS NULL AND (k.expires_at IS NULL OR k.expires_at>now()) AND u.active`, hashToken(token)).Scan(&user.ID, &user.TenantID, &user.Username, &user.DisplayName, &user.Email, &user.Role, &prefs, &permissions)
	if err != nil {
		return User{}, nil, err
	}
	_ = decodePreferences(prefs, &user)
	var perms []string
	_ = jsonUnmarshal(permissions, &perms)
	_, _ = s.db.Exec(ctx, `UPDATE api_keys SET last_used_at=now() WHERE key_hash=$1`, hashToken(token))
	return user, perms, nil
}

func decodePreferences(data []byte, user *User) error { return jsonUnmarshal(data, &user.Preferences) }

func (s *Service) Logout(ctx context.Context, token string) {
	_, _ = s.db.Exec(ctx, `DELETE FROM sessions WHERE id_hash=$1`, hashToken(token))
}

type contextKey string

const userKey contextKey = "user"
const permissionKey contextKey = "api-permissions"
const apiKeyAuthKey contextKey = "api-key-auth"

func UserFrom(ctx context.Context) (User, bool) { u, ok := ctx.Value(userKey).(User); return u, ok }

func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var user User
		var err error
		var permissions []string
		authz := r.Header.Get("Authorization")
		if strings.HasPrefix(authz, "Bearer ssak_") {
			user, permissions, err = s.AuthenticateAPIKey(r.Context(), strings.TrimPrefix(authz, "Bearer "))
		} else if cookie, cookieErr := r.Cookie(CookieName); cookieErr == nil {
			user, err = s.Authenticate(r.Context(), cookie.Value)
		} else {
			err = cookieErr
		}
		if err != nil {
			httpx.Error(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "로그인이 필요합니다.", nil)
			return
		}
		ctx := context.WithValue(r.Context(), userKey, user)
		ctx = context.WithValue(ctx, permissionKey, permissions)
		ctx = context.WithValue(ctx, apiKeyAuthKey, strings.HasPrefix(authz, "Bearer ssak_"))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := UserFrom(r.Context())
		if !ok || !u.IsAdmin() {
			httpx.Error(w, r, http.StatusForbidden, "FORBIDDEN", "관리자 권한이 필요합니다.", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

var rolePermissions = map[string]map[string]bool{
	"designer":           {"workflow:read": true, "workflow:write": true, "workflow:publish": true, "execution:read": true, "execution:run": true, "credential:use": true, "keys:manage": true},
	"operator":           {"workflow:read": true, "execution:read": true, "execution:run": true, "execution:cancel": true, "credential:use": true, "keys:manage": true},
	"viewer":             {"workflow:read": true, "execution:read": true},
	"credential_manager": {"workflow:read": true, "execution:read": true, "credential:use": true, "credential:manage": true, "keys:manage": true},
	"member":             {"workflow:read": true, "workflow:write": true, "execution:read": true, "execution:run": true, "credential:use": true, "credential:manage": true, "keys:manage": true},
}

func HasPermission(ctx context.Context, permission string) bool {
	user, ok := UserFrom(ctx)
	if !ok {
		return false
	}
	if isAPIKey, _ := ctx.Value(apiKeyAuthKey).(bool); isAPIKey {
		permissions, _ := ctx.Value(permissionKey).([]string)
		for _, candidate := range permissions {
			if candidate == permission || candidate == "*" {
				return true
			}
		}
		return false
	}
	if user.IsAdmin() {
		return true
	}
	return rolePermissions[user.Role][permission]
}

func RequirePermission(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !HasPermission(r.Context(), permission) {
				httpx.Error(w, r, http.StatusForbidden, "FORBIDDEN", "요청한 작업을 수행할 권한이 없습니다.", map[string]string{"requiredPermission": permission})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func SetCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: token, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: 12 * 60 * 60})
}
func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
}

func (s *Service) UpsertOIDCUser(ctx context.Context, subject, username, displayName, email, adminGroup string, groups []string) (User, error) {
	if username == "" {
		username = subject
	}
	role := "member"
	for _, group := range groups {
		if adminGroup != "" && group == adminGroup {
			role = "tenant_admin"
		}
	}
	var tenantID string
	if err := s.db.QueryRow(ctx, `SELECT id FROM tenants WHERE slug='default'`).Scan(&tenantID); err != nil {
		return User{}, err
	}
	var user User
	var prefs []byte
	err := s.db.QueryRow(ctx, `INSERT INTO users(tenant_id,username,display_name,email,oidc_subject,role) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(oidc_subject) DO UPDATE SET username=EXCLUDED.username,display_name=EXCLUDED.display_name,email=EXCLUDED.email,updated_at=now() RETURNING id,tenant_id,username,display_name,COALESCE(email,''),role,preferences`, tenantID, username, displayName, email, subject, role).Scan(&user.ID, &user.TenantID, &user.Username, &user.DisplayName, &user.Email, &user.Role, &prefs)
	if err != nil {
		return User{}, err
	}
	_ = decodePreferences(prefs, &user)
	return user, nil
}

var _ = pgx.ErrNoRows
var _ = time.Now
