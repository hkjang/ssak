package server

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/httpx"
	"github.com/hkjang/ssak/internal/version"
	"golang.org/x/oauth2"
)

func (s *Server) authConfig(w http.ResponseWriter, r *http.Request) {
	bundle, err := s.settings.Get(r.Context())
	if err != nil {
		httpx.Error(w, r, 500, "SETTINGS_ERROR", "인증 설정을 불러오지 못했습니다.", nil)
		return
	}
	httpx.JSON(w, 200, map[string]any{"localLogin": bundle.General.AllowLocalLogin, "oidcEnabled": bundle.OIDC.Enabled, "serviceName": bundle.General.ServiceName, "version": version.Value})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	bundle, err := s.settings.Get(r.Context())
	if err != nil || !bundle.General.AllowLocalLogin {
		httpx.Error(w, r, http.StatusForbidden, "LOCAL_LOGIN_DISABLED", "로컬 로그인이 비활성화되어 있습니다.", nil)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !httpx.Decode(w, r, &req, 1<<20) {
		return
	}
	user, token, err := s.auth.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		httpx.Error(w, r, http.StatusUnauthorized, "INVALID_CREDENTIALS", "아이디 또는 비밀번호가 올바르지 않습니다.", nil)
		return
	}
	auth.SetCookie(w, token, r.TLS != nil)
	_ = s.audit.Log(r.Context(), user.TenantID, user.ID, "auth.login", "user", user.ID, map[string]string{"method": "local"})
	httpx.JSON(w, http.StatusOK, user)
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		s.auth.Logout(r.Context(), cookie.Value)
	}
	auth.ClearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

type oidcState struct {
	State     string    `json:"state"`
	Nonce     string    `json:"nonce"`
	Verifier  string    `json:"verifier"`
	CreatedAt time.Time `json:"createdAt"`
}

func randomString(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func (s *Server) oauthConfig(r *http.Request) (*oauth2.Config, *oidc.Provider, oidcState, error) {
	bundle, err := s.settings.Get(r.Context())
	if err != nil {
		return nil, nil, oidcState{}, err
	}
	secret, err := s.settings.OIDCSecret(r.Context())
	if err != nil {
		return nil, nil, oidcState{}, err
	}
	provider, err := oidc.NewProvider(r.Context(), bundle.OIDC.IssuerURL)
	if err != nil {
		return nil, nil, oidcState{}, err
	}
	base := strings.TrimRight(bundle.General.BaseURL, "/")
	if base == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + r.Host
	}
	scopes := strings.Fields(bundle.OIDC.Scopes)
	if len(scopes) == 0 {
		scopes = []string{oidc.ScopeOpenID, "profile", "email"}
	}
	cfg := &oauth2.Config{ClientID: bundle.OIDC.ClientID, ClientSecret: secret, Endpoint: provider.Endpoint(), RedirectURL: base + "/auth/oidc/callback", Scopes: scopes}
	state := oidcState{State: randomString(24), Nonce: randomString(24), Verifier: oauth2.GenerateVerifier(), CreatedAt: time.Now()}
	return cfg, provider, state, nil
}

func (s *Server) oidcStart(w http.ResponseWriter, r *http.Request) {
	bundle, err := s.settings.Get(r.Context())
	if err != nil || !bundle.OIDC.Enabled {
		httpx.Error(w, r, http.StatusNotFound, "OIDC_DISABLED", "OIDC 로그인이 설정되지 않았습니다.", nil)
		return
	}
	cfg, _, state, err := s.oauthConfig(r)
	if err != nil {
		httpx.Error(w, r, http.StatusBadGateway, "OIDC_DISCOVERY_FAILED", "Keycloak OIDC 검색에 실패했습니다.", err.Error())
		return
	}
	raw, _ := json.Marshal(state)
	encrypted, err := s.vault.Encrypt(raw, "oidc-state")
	if err != nil {
		httpx.Error(w, r, 500, "OIDC_STATE_ERROR", "OIDC 상태를 만들지 못했습니다.", nil)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "ssak_oidc_state", Value: encrypted, Path: "/auth/oidc/callback", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	url := cfg.AuthCodeURL(state.State, oidc.Nonce(state.Nonce), oauth2.S256ChallengeOption(state.Verifier))
	http.Redirect(w, r, url, http.StatusFound)
}

func (s *Server) oidcCallback(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("ssak_oidc_state")
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "OIDC_STATE_MISSING", "OIDC 로그인 상태가 없습니다.", nil)
		return
	}
	plain, err := s.vault.Decrypt(cookie.Value, "oidc-state")
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "OIDC_STATE_INVALID", "OIDC 로그인 상태가 올바르지 않습니다.", nil)
		return
	}
	var saved oidcState
	if json.Unmarshal(plain, &saved) != nil || saved.State != r.URL.Query().Get("state") || time.Since(saved.CreatedAt) > 10*time.Minute {
		httpx.Error(w, r, http.StatusBadRequest, "OIDC_STATE_INVALID", "OIDC 로그인 상태가 만료되었거나 일치하지 않습니다.", nil)
		return
	}
	cfg, provider, _, err := s.oauthConfig(r)
	if err != nil {
		httpx.Error(w, r, http.StatusBadGateway, "OIDC_DISCOVERY_FAILED", "Keycloak OIDC 검색에 실패했습니다.", nil)
		return
	}
	token, err := cfg.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(saved.Verifier))
	if err != nil {
		httpx.Error(w, r, http.StatusUnauthorized, "OIDC_EXCHANGE_FAILED", "OIDC 인증 코드를 교환하지 못했습니다.", nil)
		return
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		httpx.Error(w, r, http.StatusUnauthorized, "OIDC_TOKEN_MISSING", "OIDC ID 토큰이 없습니다.", nil)
		return
	}
	idToken, err := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}).Verify(r.Context(), rawIDToken)
	if err != nil || idToken.Nonce != saved.Nonce {
		httpx.Error(w, r, http.StatusUnauthorized, "OIDC_TOKEN_INVALID", "OIDC ID 토큰 검증에 실패했습니다.", nil)
		return
	}
	var claims struct {
		Subject  string   `json:"sub"`
		Username string   `json:"preferred_username"`
		Name     string   `json:"name"`
		Email    string   `json:"email"`
		Groups   []string `json:"groups"`
	}
	if err := idToken.Claims(&claims); err != nil {
		httpx.Error(w, r, 500, "OIDC_CLAIMS_ERROR", "OIDC 사용자 정보를 읽지 못했습니다.", nil)
		return
	}
	bundle, _ := s.settings.Get(r.Context())
	user, err := s.auth.UpsertOIDCUser(r.Context(), claims.Subject, claims.Username, claims.Name, claims.Email, bundle.OIDC.AdminGroup, claims.Groups)
	if err != nil {
		httpx.Error(w, r, 500, "OIDC_USER_ERROR", "OIDC 사용자를 등록하지 못했습니다.", nil)
		return
	}
	session, err := s.auth.CreateSession(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, r, 500, "SESSION_ERROR", "로그인 세션을 만들지 못했습니다.", nil)
		return
	}
	auth.SetCookie(w, session, r.TLS != nil)
	http.SetCookie(w, &http.Cookie{Name: "ssak_oidc_state", Value: "", Path: "/auth/oidc/callback", MaxAge: -1, HttpOnly: true})
	_ = s.audit.Log(r.Context(), user.TenantID, user.ID, "auth.login", "user", user.ID, map[string]string{"method": "oidc"})
	http.Redirect(w, r, "/", http.StatusFound)
}
