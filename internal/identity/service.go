package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	appcrypto "github.com/hkjang/ssak/internal/crypto"
	"github.com/hkjang/ssak/internal/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	db    *pgxpool.Pool
	vault *appcrypto.Vault
}

func New(db *pgxpool.Pool, vault *appcrypto.Vault) *Service { return &Service{db: db, vault: vault} }

type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"createdAt"`
}
type APIKey struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Prefix      string     `json:"prefix"`
	Permissions []string   `json:"permissions"`
	Version     int        `json:"version"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	LastUsedAt  *time.Time `json:"lastUsedAt,omitempty"`
	RevokedAt   *time.Time `json:"revokedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	Key         string     `json:"key,omitempty"`
}
type Credential struct {
	ID             string    `json:"id"`
	ProjectID      *string   `json:"projectId,omitempty"`
	OwnerID        string    `json:"ownerId"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Scope          string    `json:"scope"`
	Status         string    `json:"status"`
	CurrentVersion int       `json:"currentVersion"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

var roles = map[string]bool{"platform_admin": true, "tenant_admin": true, "designer": true, "operator": true, "viewer": true, "credential_manager": true, "member": true}

func validRole(role string) bool { return roles[role] }

func (s *Service) ListUsers(ctx context.Context, tenantID string) ([]User, error) {
	rows, err := s.db.Query(ctx, `SELECT id,username,display_name,COALESCE(email,''),role,active,created_at FROM users WHERE tenant_id=$1 ORDER BY username`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []User{}
	for rows.Next() {
		var x User
		if err := rows.Scan(&x.ID, &x.Username, &x.DisplayName, &x.Email, &x.Role, &x.Active, &x.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func (s *Service) CreateUser(ctx context.Context, tenantID, username, displayName, email, password, role string) (User, error) {
	if !validRole(role) {
		return User{}, errors.New("invalid role")
	}
	if len(password) < 12 {
		return User{}, errors.New("password must be at least 12 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return User{}, err
	}
	var u User
	err = s.db.QueryRow(ctx, `INSERT INTO users(tenant_id,username,display_name,email,password_hash,role) VALUES($1,$2,$3,NULLIF($4,''),$5,$6) RETURNING id,username,display_name,COALESCE(email,''),role,active,created_at`, tenantID, strings.TrimSpace(username), displayName, email, string(hash), role).Scan(&u.ID, &u.Username, &u.DisplayName, &u.Email, &u.Role, &u.Active, &u.CreatedAt)
	return u, err
}
func (s *Service) UpdateUser(ctx context.Context, tenantID, id, displayName, email, role string, active bool) error {
	if !validRole(role) {
		return errors.New("invalid role")
	}
	tag, err := s.db.Exec(ctx, `UPDATE users SET display_name=$1,email=NULLIF($2,''),role=$3,active=$4,updated_at=now() WHERE id=$5 AND tenant_id=$6`, displayName, email, role, active, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return nil
}
func (s *Service) UpdatePreferences(ctx context.Context, tenantID, userID string, prefs map[string]any) error {
	data, err := json.Marshal(prefs)
	if err != nil {
		return err
	}
	tag, err := s.db.Exec(ctx, `UPDATE users SET preferences=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3`, data, userID, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return nil
}

func (s *Service) ListKeys(ctx context.Context, tenantID, userID string, admin bool) ([]APIKey, error) {
	query := `SELECT id,name,prefix,permissions,version,expires_at,last_used_at,revoked_at,created_at FROM api_keys WHERE tenant_id=$1 AND user_id=$2 ORDER BY created_at DESC`
	args := []any{tenantID, userID}
	if admin {
		query = `SELECT id,name,prefix,permissions,version,expires_at,last_used_at,revoked_at,created_at FROM api_keys WHERE tenant_id=$1 ORDER BY created_at DESC`
		args = []any{tenantID}
	}
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []APIKey{}
	for rows.Next() {
		var x APIKey
		var raw []byte
		if err := rows.Scan(&x.ID, &x.Name, &x.Prefix, &raw, &x.Version, &x.ExpiresAt, &x.LastUsedAt, &x.RevokedAt, &x.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &x.Permissions)
		items = append(items, x)
	}
	return items, rows.Err()
}
func newAPIKey() (string, string, string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", "", err
	}
	token := "ssak_" + base64.RawURLEncoding.EncodeToString(b)
	prefix := token[:13]
	sum := sha256.Sum256([]byte(token))
	return token, prefix, hex.EncodeToString(sum[:]), nil
}
func (s *Service) CreateKey(ctx context.Context, tenantID, userID, name string, permissions []string, expiresAt *time.Time) (APIKey, error) {
	token, prefix, hash, err := newAPIKey()
	if err != nil {
		return APIKey{}, err
	}
	raw, _ := json.Marshal(permissions)
	var key APIKey
	err = s.db.QueryRow(ctx, `INSERT INTO api_keys(tenant_id,user_id,name,prefix,key_hash,permissions,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id,name,prefix,permissions,version,expires_at,last_used_at,revoked_at,created_at`, tenantID, userID, name, prefix, hash, raw, expiresAt).Scan(&key.ID, &key.Name, &key.Prefix, &raw, &key.Version, &key.ExpiresAt, &key.LastUsedAt, &key.RevokedAt, &key.CreatedAt)
	key.Permissions = permissions
	key.Key = token
	return key, err
}
func (s *Service) RotateKey(ctx context.Context, tenantID, userID, id string, admin bool) (APIKey, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return APIKey{}, err
	}
	defer tx.Rollback(ctx)
	var name, ownerID string
	var raw []byte
	var expires *time.Time
	query := `SELECT name,user_id,permissions,expires_at FROM api_keys WHERE id=$1 AND tenant_id=$2 AND user_id=$3 AND revoked_at IS NULL FOR UPDATE`
	args := []any{id, tenantID, userID}
	if admin {
		query = `SELECT name,user_id,permissions,expires_at FROM api_keys WHERE id=$1 AND tenant_id=$2 AND revoked_at IS NULL FOR UPDATE`
		args = []any{id, tenantID}
	}
	if err := tx.QueryRow(ctx, query, args...).Scan(&name, &ownerID, &raw, &expires); errors.Is(err, pgx.ErrNoRows) {
		return APIKey{}, httpx.ErrNotFound
	} else if err != nil {
		return APIKey{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE api_keys SET revoked_at=now() WHERE id=$1`, id); err != nil {
		return APIKey{}, err
	}
	token, prefix, hash, err := newAPIKey()
	if err != nil {
		return APIKey{}, err
	}
	var key APIKey
	err = tx.QueryRow(ctx, `INSERT INTO api_keys(tenant_id,user_id,name,prefix,key_hash,permissions,version,expires_at) SELECT tenant_id,user_id,name,$1,$2,permissions,version+1,expires_at FROM api_keys WHERE id=$3 RETURNING id,name,prefix,permissions,version,expires_at,last_used_at,revoked_at,created_at`, prefix, hash, id).Scan(&key.ID, &key.Name, &key.Prefix, &raw, &key.Version, &key.ExpiresAt, &key.LastUsedAt, &key.RevokedAt, &key.CreatedAt)
	if err != nil {
		return APIKey{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return APIKey{}, err
	}
	_ = json.Unmarshal(raw, &key.Permissions)
	key.Key = token
	return key, nil
}
func (s *Service) RevokeKey(ctx context.Context, tenantID, userID, id string, admin bool) error {
	query := `UPDATE api_keys SET revoked_at=now() WHERE id=$1 AND tenant_id=$2 AND user_id=$3 AND revoked_at IS NULL`
	args := []any{id, tenantID, userID}
	if admin {
		query = `UPDATE api_keys SET revoked_at=now() WHERE id=$1 AND tenant_id=$2 AND revoked_at IS NULL`
		args = []any{id, tenantID}
	}
	tag, err := s.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return nil
}

func (s *Service) ListCredentials(ctx context.Context, tenantID, userID string, admin bool) ([]Credential, error) {
	query := `SELECT id,project_id,owner_id,name,type,scope,status,current_version,created_at,updated_at FROM credentials WHERE tenant_id=$1 AND (owner_id=$2 OR scope<>'personal') ORDER BY updated_at DESC`
	args := []any{tenantID, userID}
	if admin {
		query = `SELECT id,project_id,owner_id,name,type,scope,status,current_version,created_at,updated_at FROM credentials WHERE tenant_id=$1 ORDER BY updated_at DESC`
		args = []any{tenantID}
	}
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Credential{}
	for rows.Next() {
		var x Credential
		if err := rows.Scan(&x.ID, &x.ProjectID, &x.OwnerID, &x.Name, &x.Type, &x.Scope, &x.Status, &x.CurrentVersion, &x.CreatedAt, &x.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func (s *Service) CreateCredential(ctx context.Context, tenantID, userID, name, kind, scope string, value json.RawMessage) (Credential, error) {
	if scope != "personal" && scope != "project" && scope != "tenant" {
		return Credential{}, errors.New("invalid credential scope")
	}
	if !json.Valid(value) {
		return Credential{}, errors.New("credential must be valid JSON")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Credential{}, err
	}
	defer tx.Rollback(ctx)
	var x Credential
	err = tx.QueryRow(ctx, `INSERT INTO credentials(tenant_id,owner_id,name,type,scope) VALUES($1,$2,$3,$4,$5) RETURNING id,project_id,owner_id,name,type,scope,status,current_version,created_at,updated_at`, tenantID, userID, name, kind, scope).Scan(&x.ID, &x.ProjectID, &x.OwnerID, &x.Name, &x.Type, &x.Scope, &x.Status, &x.CurrentVersion, &x.CreatedAt, &x.UpdatedAt)
	if err != nil {
		return Credential{}, err
	}
	encrypted, err := s.vault.Encrypt(value, "credential:"+x.ID+":1")
	if err != nil {
		return Credential{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO credential_versions(credential_id,version,encrypted_value,created_by) VALUES($1,1,$2,$3)`, x.ID, encrypted, userID); err != nil {
		return Credential{}, err
	}
	return x, tx.Commit(ctx)
}
func (s *Service) RotateCredential(ctx context.Context, tenantID, userID, id string, value json.RawMessage, admin bool) (Credential, error) {
	if !json.Valid(value) {
		return Credential{}, errors.New("credential must be valid JSON")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Credential{}, err
	}
	defer tx.Rollback(ctx)
	query := `SELECT id,project_id,owner_id,name,type,scope,status,current_version,created_at,updated_at FROM credentials WHERE id=$1 AND tenant_id=$2 AND owner_id=$3 AND status='active' FOR UPDATE`
	args := []any{id, tenantID, userID}
	if admin {
		query = `SELECT id,project_id,owner_id,name,type,scope,status,current_version,created_at,updated_at FROM credentials WHERE id=$1 AND tenant_id=$2 AND status='active' FOR UPDATE`
		args = []any{id, tenantID}
	}
	var x Credential
	if err := tx.QueryRow(ctx, query, args...).Scan(&x.ID, &x.ProjectID, &x.OwnerID, &x.Name, &x.Type, &x.Scope, &x.Status, &x.CurrentVersion, &x.CreatedAt, &x.UpdatedAt); errors.Is(err, pgx.ErrNoRows) {
		return Credential{}, httpx.ErrNotFound
	} else if err != nil {
		return Credential{}, err
	}
	next := x.CurrentVersion + 1
	encrypted, err := s.vault.Encrypt(value, fmt.Sprintf("credential:%s:%d", id, next))
	if err != nil {
		return Credential{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE credential_versions SET retired_at=now() WHERE credential_id=$1 AND retired_at IS NULL`, id); err != nil {
		return Credential{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO credential_versions(credential_id,version,encrypted_value,created_by) VALUES($1,$2,$3,$4)`, id, next, encrypted, userID); err != nil {
		return Credential{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE credentials SET current_version=$1,updated_at=now() WHERE id=$2`, next, id); err != nil {
		return Credential{}, err
	}
	x.CurrentVersion = next
	x.UpdatedAt = time.Now()
	return x, tx.Commit(ctx)
}
func (s *Service) GetCredentialValue(ctx context.Context, tenantID, userID, id string) ([]byte, error) {
	var version int
	var encrypted string
	err := s.db.QueryRow(ctx, `SELECT c.current_version,v.encrypted_value FROM credentials c JOIN credential_versions v ON v.credential_id=c.id AND v.version=c.current_version WHERE c.id=$1 AND c.tenant_id=$2 AND c.status='active' AND (c.owner_id=$3 OR c.scope<>'personal')`, id, tenantID, userID).Scan(&version, &encrypted)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.vault.Decrypt(encrypted, fmt.Sprintf("credential:%s:%d", id, version))
}

func (s *Service) UpdateCredentialScope(ctx context.Context, tenantID, id, scope string) error {
	if scope != "personal" && scope != "project" && scope != "tenant" {
		return errors.New("invalid credential scope")
	}
	tag, err := s.db.Exec(ctx, `UPDATE credentials SET scope=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND status='active'`, scope, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return nil
}
