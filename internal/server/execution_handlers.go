package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/httpx"
)

func (s *Server) listExecutions(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	items, err := s.executions.List(r.Context(), u.TenantID, 100)
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) createExecution(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		WorkflowID string          `json:"workflowId"`
		Input      json.RawMessage `json:"input"`
	}
	if !httpx.Decode(w, r, &req, 10<<20) {
		return
	}
	item, err := s.executions.Create(r.Context(), u.TenantID, u.ID, req.WorkflowID, "manual", r.Header.Get("Idempotency-Key"), req.Input)
	if err != nil {
		httpx.Error(w, r, 422, "EXECUTION_REJECTED", err.Error(), nil)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "execution.create", "execution", item.ID, nil)
	httpx.JSON(w, 202, item)
}
func (s *Server) getExecution(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	item, err := s.executions.Get(r.Context(), u.TenantID, chi.URLParam(r, "id"))
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, item)
}
func (s *Server) nodeRuns(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	items, err := s.executions.NodeRuns(r.Context(), u.TenantID, chi.URLParam(r, "id"))
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) nodeAttempts(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	items, err := s.executions.Attempts(r.Context(), u.TenantID, chi.URLParam(r, "nodeRunId"))
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) cancelExecution(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id := chi.URLParam(r, "id")
	if err := s.executions.Cancel(r.Context(), u.TenantID, id); err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "execution.cancel", "execution", id, nil)
	w.WriteHeader(204)
}
func (s *Server) retryExecution(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	item, err := s.executions.Retry(r.Context(), u.TenantID, u.ID, chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, r, 422, "RETRY_REJECTED", err.Error(), nil)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "execution.retry", "execution", item.ID, map[string]any{"parentExecutionId": item.ParentExecutionID})
	httpx.JSON(w, 202, item)
}
func (s *Server) executionEvents(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id := chi.URLParam(r, "id")
	after, _ := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64)
	if queryAfter, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64); queryAfter > after {
		after = queryAfter
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		httpx.Error(w, r, 500, "STREAM_UNAVAILABLE", "이 서버는 SSE를 지원하지 않습니다.", nil)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		events, err := s.executions.Events(r.Context(), u.TenantID, id, after, 500)
		if err != nil {
			return
		}
		for _, event := range events {
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", event.ID, event.EventType, data)
			after = event.ID
		}
		if len(events) > 0 {
			flusher.Flush()
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		case <-keepalive.C:
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) createCallbackToken(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	token, expires, err := s.engine.CreateCallbackToken(r.Context(), u.TenantID, chi.URLParam(r, "nodeRunId"))
	if err != nil {
		httpx.Error(w, r, 422, "CALLBACK_TOKEN_REJECTED", err.Error(), nil)
		return
	}
	bundle, _ := s.settings.Get(r.Context())
	base := strings.TrimRight(bundle.General.BaseURL, "/")
	if base == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + r.Host
	}
	httpx.JSON(w, 201, map[string]any{"token": token, "callbackUrl": base + "/callbacks/" + token, "expiresAt": expires})
}

func (s *Server) downloadPayload(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var data []byte
	var contentType, checksum string
	err := s.db.QueryRow(r.Context(), `SELECT data,content_type,checksum FROM payload_objects WHERE id=$1 AND tenant_id=$2`, chi.URLParam(r, "id"), u.TenantID).Scan(&data, &contentType, &checksum)
	if err != nil {
		serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="ssak-payload-`+chi.URLParam(r, "id")+`.json"`)
	w.Header().Set("X-Content-SHA256", checksum)
	_, _ = io.Copy(w, strings.NewReader(string(data)))
}
