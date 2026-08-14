package server

import (
	"fmt"
	"net/http"
	"time"

	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/httpx"
	"github.com/hkjang/ssak/internal/version"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "ssak", "version": version.Value})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r, 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		httpx.Error(w, r, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "PostgreSQL 연결을 확인해 주세요.", nil)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
func (s *Server) version(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]string{"name": "ssak", "version": version.Value})
}
func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	httpx.JSON(w, http.StatusOK, user)
}

func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	var queued, running, waiting, failed, outbox, overdue int64
	_ = s.db.QueryRow(r.Context(), `SELECT count(*) FILTER(WHERE status='QUEUED'),count(*) FILTER(WHERE status='RUNNING'),count(*) FILTER(WHERE status='WAITING'),count(*) FILTER(WHERE status='FAILED') FROM executions`).Scan(&queued, &running, &waiting, &failed)
	_ = s.db.QueryRow(r.Context(), `SELECT count(*) FROM outbox_events WHERE status='pending'`).Scan(&outbox)
	_ = s.db.QueryRow(r.Context(), `SELECT count(*) FROM durable_timers WHERE status='pending' AND fire_at<now()`).Scan(&overdue)
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP ssak_executions Current workflow executions by state.\n# TYPE ssak_executions gauge\nssak_executions{status=\"queued\"} %d\nssak_executions{status=\"running\"} %d\nssak_executions{status=\"waiting\"} %d\nssak_executions{status=\"failed\"} %d\n# HELP ssak_outbox_pending Pending transactional outbox events.\n# TYPE ssak_outbox_pending gauge\nssak_outbox_pending %d\n# HELP ssak_timers_overdue Overdue durable timers.\n# TYPE ssak_timers_overdue gauge\nssak_timers_overdue %d\n", queued, running, waiting, failed, outbox, overdue)
}
