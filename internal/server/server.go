package server

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	apispec "github.com/hkjang/ssak/api"
	"github.com/hkjang/ssak/internal/audit"
	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/compiler"
	"github.com/hkjang/ssak/internal/config"
	appcrypto "github.com/hkjang/ssak/internal/crypto"
	"github.com/hkjang/ssak/internal/execution"
	"github.com/hkjang/ssak/internal/httpx"
	"github.com/hkjang/ssak/internal/identity"
	"github.com/hkjang/ssak/internal/nodes"
	"github.com/hkjang/ssak/internal/settings"
	"github.com/hkjang/ssak/internal/webui"
	"github.com/hkjang/ssak/internal/workflow"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	cfg        config.Config
	db         *pgxpool.Pool
	vault      *appcrypto.Vault
	auth       *auth.Service
	settings   *settings.Store
	identity   *identity.Service
	workflow   *workflow.Service
	executions *execution.Service
	engine     *execution.Engine
	nodes      *nodes.Catalog
	audit      *audit.Logger
	http       *http.Server
}

func New(cfg config.Config, db *pgxpool.Pool, vault *appcrypto.Vault) *Server {
	catalog := nodes.NewCatalog()
	comp := compiler.New(catalog)
	settingStore := settings.New(db, vault)
	s := &Server{cfg: cfg, db: db, vault: vault, auth: auth.New(db), settings: settingStore, identity: identity.New(db, vault), workflow: workflow.NewService(db, comp), executions: execution.NewService(db), engine: execution.NewEngine(db, settingStore), nodes: catalog, audit: audit.New(db)}
	s.http = &http.Server{Addr: cfg.ListenAddress, Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 0, IdleTimeout: 120 * time.Second}
	return s
}

func (s *Server) Start(ctx context.Context) error {
	s.engine.Start(ctx)
	slog.Info("ssak server starting", "address", s.cfg.ListenAddress)
	err := s.http.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
func (s *Server) Shutdown(ctx context.Context) error { s.engine.Stop(); return s.http.Shutdown(ctx) }

func (s *Server) routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(httpx.RequestContext)
	r.Use(httpx.Recover)
	r.Use(middleware.Compress(5))
	r.Use(middleware.Timeout(30 * time.Minute))
	r.Get("/healthz", s.health)
	r.Get("/readyz", s.ready)
	r.Get("/metrics", s.metrics)
	r.Get("/api/v1/version", s.version)
	r.Get("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		data, err := apispec.Files.ReadFile("openapi.yaml")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(data)
	})
	r.Route("/auth", func(r chi.Router) {
		r.Get("/config", s.authConfig)
		r.Post("/login", s.login)
		r.Post("/logout", s.logout)
		r.Get("/oidc/start", s.oidcStart)
		r.Get("/oidc/callback", s.oidcCallback)
	})
	r.Post("/hooks/{tenantKey}/{endpointKey}", s.webhook)
	r.Post("/callbacks/{token}", s.callback)
	r.Group(func(r chi.Router) {
		r.Use(s.auth.Middleware)
		r.Use(requireRequestMarker)
		s.apiRoutes(r)
		r.Post("/mcp", s.mcp)
	})
	r.Handle("/*", spaHandler())
	return r
}

func (s *Server) apiRoutes(r chi.Router) {
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/me", s.me)
		r.Patch("/me/preferences", s.updatePreferences)
		r.With(auth.RequirePermission("workflow:read")).Get("/node-types", s.nodeTypes)
		r.Route("/workflows", func(r chi.Router) {
			r.With(auth.RequirePermission("workflow:read")).Get("/", s.listWorkflows)
			r.With(auth.RequirePermission("workflow:write")).Post("/", s.createWorkflow)
			r.With(auth.RequirePermission("workflow:read")).Get("/{id}", s.getWorkflow)
			r.With(auth.RequirePermission("workflow:write")).Delete("/{id}", s.deleteWorkflow)
			r.With(auth.RequirePermission("workflow:write")).Put("/{id}/draft", s.updateDraft)
			r.With(auth.RequirePermission("workflow:write")).Post("/{id}/draft/validate", s.validateDraft)
			r.With(auth.RequirePermission("workflow:read")).Get("/{id}/versions", s.listVersions)
			r.With(auth.RequirePermission("workflow:publish")).Post("/{id}/versions", s.publishVersion)
			r.With(auth.RequirePermission("workflow:publish")).Post("/{id}/versions/{version}:activate", s.activateVersion)
			r.With(auth.RequirePermission("workflow:publish")).Post("/{id}:disable", s.disableWorkflow)
			r.With(auth.RequirePermission("workflow:read")).Get("/{id}/triggers", s.listTriggers)
		})
		r.Route("/executions", func(r chi.Router) {
			r.With(auth.RequirePermission("execution:read")).Get("/", s.listExecutions)
			r.With(auth.RequirePermission("execution:run")).Post("/", s.createExecution)
			r.With(auth.RequirePermission("execution:read")).Get("/{id}", s.getExecution)
			r.With(auth.RequirePermission("execution:read")).Get("/{id}/node-runs", s.nodeRuns)
			r.With(auth.RequirePermission("execution:read")).Get("/{id}/events", s.executionEvents)
			r.With(auth.RequirePermission("execution:cancel")).Post("/{id}:cancel", s.cancelExecution)
			r.With(auth.RequirePermission("execution:run")).Post("/{id}:retry", s.retryExecution)
			r.With(auth.RequirePermission("execution:run")).Post("/{id}:replay", s.retryExecution)
			r.With(auth.RequirePermission("execution:read")).Get("/node-runs/{nodeRunId}/attempts", s.nodeAttempts)
			r.With(auth.RequirePermission("execution:run")).Post("/node-runs/{nodeRunId}:callback-token", s.createCallbackToken)
		})
		r.Route("/credentials", func(r chi.Router) {
			r.With(auth.RequirePermission("credential:use")).Get("/", s.listCredentials)
			r.With(auth.RequirePermission("credential:manage")).Post("/", s.createCredential)
			r.With(auth.RequirePermission("credential:manage")).Post("/{id}:rotate", s.rotateCredential)
			r.With(auth.RequirePermission("credential:manage")).Patch("/{id}/scope", s.updateCredentialScope)
		})
		r.Route("/keys", func(r chi.Router) {
			r.With(auth.RequirePermission("keys:manage")).Get("/", s.listKeys)
			r.With(auth.RequirePermission("keys:manage")).Post("/", s.createKey)
			r.With(auth.RequirePermission("keys:manage")).Post("/{id}:rotate", s.rotateKey)
			r.With(auth.RequirePermission("keys:manage")).Delete("/{id}", s.revokeKey)
		})
		r.With(auth.RequirePermission("execution:run")).Post("/ai/chat", s.aiChat)
		r.With(auth.RequirePermission("execution:read")).Get("/payloads/{id}", s.downloadPayload)
		r.With(auth.RequirePermission("workflow:read")).Get("/reviews", s.listReviews)
		r.With(auth.RequirePermission("workflow:publish")).Post("/reviews/{id}:decide", s.decideReview)
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireAdmin)
			r.With(auth.RequirePermission("settings:manage")).Get("/admin/settings", s.getSettings)
			r.With(auth.RequirePermission("settings:manage")).Put("/admin/settings", s.saveSettings)
			r.With(auth.RequirePermission("users:manage")).Get("/admin/users", s.listUsers)
			r.With(auth.RequirePermission("users:manage")).Post("/admin/users", s.createUser)
			r.With(auth.RequirePermission("users:manage")).Patch("/admin/users/{id}", s.updateUser)
			r.With(auth.RequirePermission("audit:read")).Get("/admin/audit", s.listAudit)
			r.With(auth.RequirePermission("settings:manage")).Get("/admin/health", s.adminHealth)
		})
	})
}

func requireRequestMarker(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") && r.Header.Get("X-SSAK-Request") != "1" {
			httpx.Error(w, r, http.StatusForbidden, "CSRF_CHECK_FAILED", "요청 검증 헤더가 필요합니다.", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func spaHandler() http.Handler {
	sub, err := fs.Sub(webui.Dist, "dist")
	if err != nil {
		panic(err)
	}
	index,err:=fs.ReadFile(sub,"index.html");if err!=nil{panic(err)}
	files := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(sub, path); err != nil {
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Type","text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_,_=w.Write(index)
			return
		}
		if strings.HasPrefix(path, "assets/") {
			w.Header().Set("Cache-Control", "public,max-age=31536000,immutable")
		}
		files.ServeHTTP(w, r)
	})
}
