package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/httpx"
)

func (s *Server) updatePreferences(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Preferences map[string]any `json:"preferences"`
	}
	if !httpx.Decode(w, r, &req, 1<<20) {
		return
	}
	if err := s.identity.UpdatePreferences(r.Context(), u.TenantID, u.ID, req.Preferences); err != nil {
		serverError(w, r, err)
		return
	}
	w.WriteHeader(204)
}
func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	items, err := s.identity.ListUsers(r.Context(), u.TenantID)
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
		Email       string `json:"email"`
		Password    string `json:"password"`
		Role        string `json:"role"`
	}
	if !httpx.Decode(w, r, &req, 1<<20) {
		return
	}
	item, err := s.identity.CreateUser(r.Context(), u.TenantID, req.Username, req.DisplayName, req.Email, req.Password, req.Role)
	if err != nil {
		httpx.Error(w, r, 422, "USER_INVALID", err.Error(), nil)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "user.create", "user", item.ID, map[string]string{"role": item.Role})
	httpx.JSON(w, 201, item)
}
func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		DisplayName string `json:"displayName"`
		Email       string `json:"email"`
		Role        string `json:"role"`
		Active      bool   `json:"active"`
	}
	if !httpx.Decode(w, r, &req, 1<<20) {
		return
	}
	id := chi.URLParam(r, "id")
	if id == u.ID && (!req.Active || req.Role != "platform_admin") {
		httpx.Error(w, r, 422, "SELF_DEMOTION_BLOCKED", "현재 관리자 계정은 직접 비활성화하거나 권한을 낮출 수 없습니다.", nil)
		return
	}
	if err := s.identity.UpdateUser(r.Context(), u.TenantID, id, req.DisplayName, req.Email, req.Role, req.Active); err != nil {
		httpx.Error(w, r, 422, "USER_INVALID", err.Error(), nil)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "user.update", "user", id, map[string]any{"role": req.Role, "active": req.Active})
	w.WriteHeader(204)
}
func (s *Server) listKeys(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	items, err := s.identity.ListKeys(r.Context(), u.TenantID, u.ID, u.IsAdmin())
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) createKey(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Name        string     `json:"name"`
		Permissions []string   `json:"permissions"`
		ExpiresAt   *time.Time `json:"expiresAt"`
	}
	if !httpx.Decode(w, r, &req, 1<<20) {
		return
	}
	item, err := s.identity.CreateKey(r.Context(), u.TenantID, u.ID, req.Name, req.Permissions, req.ExpiresAt)
	if err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "key.create", "api_key", item.ID, map[string]any{"permissions": item.Permissions})
	httpx.JSON(w, 201, item)
}
func (s *Server) rotateKey(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	item, err := s.identity.RotateKey(r.Context(), u.TenantID, u.ID, chi.URLParam(r, "id"), u.IsAdmin())
	if err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "key.rotate", "api_key", item.ID, map[string]int{"version": item.Version})
	httpx.JSON(w, 201, item)
}
func (s *Server) revokeKey(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id := chi.URLParam(r, "id")
	if err := s.identity.RevokeKey(r.Context(), u.TenantID, u.ID, id, u.IsAdmin()); err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "key.revoke", "api_key", id, nil)
	w.WriteHeader(204)
}
func (s *Server) listCredentials(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	items, err := s.identity.ListCredentials(r.Context(), u.TenantID, u.ID, u.IsAdmin())
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) createCredential(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Name  string          `json:"name"`
		Type  string          `json:"type"`
		Scope string          `json:"scope"`
		Value json.RawMessage `json:"value"`
	}
	if !httpx.Decode(w, r, &req, 2<<20) {
		return
	}
	targetScope := req.Scope
	bundle, _ := s.settings.Get(r.Context())
	if targetScope != "personal" && bundle.Review.Enabled && bundle.Review.RequireKeyShareReview {
		req.Scope = "personal"
	}
	item, err := s.identity.CreateCredential(r.Context(), u.TenantID, u.ID, req.Name, req.Type, req.Scope, req.Value)
	if err != nil {
		httpx.Error(w, r, 422, "CREDENTIAL_INVALID", err.Error(), nil)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "credential.create", "credential", item.ID, map[string]string{"scope": item.Scope})
	if targetScope != item.Scope {
		payload, _ := json.Marshal(map[string]string{"credentialId": item.ID, "targetScope": targetScope})
		var reviewID string
		if err := s.db.QueryRow(r.Context(), `INSERT INTO review_requests(tenant_id,resource_type,resource_id,requested_by,payload) VALUES($1,'credential_share',$2,$3,$4) RETURNING id`, u.TenantID, item.ID, u.ID, payload).Scan(&reviewID); err != nil {
			serverError(w, r, err)
			return
		}
		httpx.JSON(w, http.StatusAccepted, map[string]any{"credential": item, "reviewRequired": true, "reviewId": reviewID})
		return
	}
	httpx.JSON(w, 201, item)
}

func (s *Server) updateCredentialScope(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id := chi.URLParam(r, "id")
	var req struct {
		Scope string `json:"scope"`
	}
	if !httpx.Decode(w, r, &req, 1<<20) {
		return
	}
	bundle, _ := s.settings.Get(r.Context())
	if req.Scope != "personal" && bundle.Review.Enabled && bundle.Review.RequireKeyShareReview {
		payload, _ := json.Marshal(map[string]string{"credentialId": id, "targetScope": req.Scope})
		var reviewID string
		if err := s.db.QueryRow(r.Context(), `INSERT INTO review_requests(tenant_id,resource_type,resource_id,requested_by,payload) VALUES($1,'credential_share',$2,$3,$4) RETURNING id`, u.TenantID, id, u.ID, payload).Scan(&reviewID); err != nil {
			serverError(w, r, err)
			return
		}
		httpx.JSON(w, http.StatusAccepted, map[string]any{"reviewRequired": true, "reviewId": reviewID})
		return
	}
	if err := s.identity.UpdateCredentialScope(r.Context(), u.TenantID, id, req.Scope); err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "credential.scope.update", "credential", id, map[string]string{"scope": req.Scope})
	w.WriteHeader(204)
}
func (s *Server) rotateCredential(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Value json.RawMessage `json:"value"`
	}
	if !httpx.Decode(w, r, &req, 2<<20) {
		return
	}
	item, err := s.identity.RotateCredential(r.Context(), u.TenantID, u.ID, chi.URLParam(r, "id"), req.Value, u.IsAdmin())
	if err != nil {
		httpx.Error(w, r, 422, "CREDENTIAL_INVALID", err.Error(), nil)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "credential.rotate", "credential", item.ID, map[string]int{"version": item.CurrentVersion})
	httpx.JSON(w, 201, item)
}
