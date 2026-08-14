package server

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/httpx"
	"github.com/hkjang/ssak/internal/workflow"
	"github.com/jackc/pgx/v5"
)

func triggerKey(workflowID, nodeID string) string {
	sum := sha256.Sum256([]byte(workflowID + ":" + nodeID))
	return hex.EncodeToString(sum[:8])
}
func (s *Server) syncTriggers(ctx context.Context, tenantID, workflowID string, version int) error {
	var raw []byte
	if err := s.db.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id=$1 AND version=$2`, workflowID, version).Scan(&raw); err != nil {
		return err
	}
	var def workflow.Definition
	if err := json.Unmarshal(raw, &def); err != nil {
		return err
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE webhook_endpoints SET enabled=false WHERE workflow_id=$1`, workflowID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE schedules SET enabled=false WHERE workflow_id=$1`, workflowID); err != nil {
		return err
	}
	for _, node := range def.Nodes {
		var cfg map[string]any
		_ = json.Unmarshal(node.Config, &cfg)
		switch node.Type {
		case "trigger.webhook":
			key, _ := cfg["endpointKey"].(string)
			if key == "" {
				key = triggerKey(workflowID, node.ID)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO webhook_endpoints(tenant_id,workflow_id,endpoint_key,enabled) VALUES($1,$2,$3,true) ON CONFLICT(endpoint_key) DO UPDATE SET enabled=true`, tenantID, workflowID, key); err != nil {
				return err
			}
		case "trigger.schedule":
			seconds := 60
			if value, ok := cfg["intervalSeconds"].(float64); ok && value >= 10 {
				seconds = int(value)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO schedules(tenant_id,workflow_id,interval_seconds,next_run_at,enabled) VALUES($1,$2,$3,now()+($3||' seconds')::interval,true)`, tenantID, workflowID, strconv.Itoa(seconds)); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}
func (s *Server) listTriggers(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id := chi.URLParam(r, "id")
	rows, err := s.db.Query(r.Context(), `SELECT 'webhook',h.id,h.endpoint_key,h.enabled,NULL::int,NULL::timestamptz FROM webhook_endpoints h WHERE h.workflow_id=$1 AND h.tenant_id=$2 UNION ALL SELECT 'schedule',s.id,NULL,s.enabled,s.interval_seconds,s.next_run_at FROM schedules s WHERE s.workflow_id=$1 AND s.tenant_id=$2 ORDER BY 1`, id, u.TenantID)
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	bundle, _ := s.settings.Get(r.Context())
	for rows.Next() {
		var kind, id string
		var endpoint *string
		var enabled bool
		var interval *int
		var next *time.Time
		if err := rows.Scan(&kind, &id, &endpoint, &enabled, &interval, &next); err != nil {
			serverError(w, r, err)
			return
		}
		item := map[string]any{"id": id, "type": kind, "enabled": enabled, "intervalSeconds": interval, "nextRunAt": next}
		if endpoint != nil {
			item["endpointKey"] = *endpoint
			item["url"] = strings.TrimRight(bundle.General.BaseURL, "/") + "/hooks/default/" + *endpoint
		}
		items = append(items, item)
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) webhook(w http.ResponseWriter, r *http.Request) {
	tenantKey := chi.URLParam(r, "tenantKey")
	endpointKey := chi.URLParam(r, "endpointKey")
	var tenantID, workflowID, endpointID string
	var encrypted *string
	err := s.db.QueryRow(r.Context(), `SELECT t.id,h.workflow_id,h.id,h.encrypted_secret FROM webhook_endpoints h JOIN tenants t ON t.id=h.tenant_id JOIN workflows w ON w.id=h.workflow_id WHERE t.slug=$1 AND h.endpoint_key=$2 AND h.enabled AND w.enabled`, tenantKey, endpointKey).Scan(&tenantID, &workflowID, &endpointID, &encrypted)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, 404, "WEBHOOK_NOT_FOUND", "웹훅을 찾을 수 없습니다.", nil)
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 10<<20))
	if err != nil {
		httpx.Error(w, r, 413, "PAYLOAD_TOO_LARGE", "웹훅 요청은 10MB 이하여야 합니다.", nil)
		return
	}
	if encrypted != nil {
		secret, err := s.vault.Decrypt(*encrypted, "webhook:"+endpointID)
		if err != nil {
			serverError(w, r, err)
			return
		}
		timestamp := r.Header.Get("X-SSAK-Timestamp")
		seconds, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil || time.Since(time.Unix(seconds, 0)) > 5*time.Minute || time.Since(time.Unix(seconds, 0)) < -5*time.Minute {
			httpx.Error(w, r, 401, "WEBHOOK_TIMESTAMP_INVALID", "웹훅 타임스탬프가 유효하지 않습니다.", nil)
			return
		}
		mac := hmac.New(sha256.New, secret)
		_, _ = mac.Write([]byte(timestamp + "."))
		_, _ = mac.Write(body)
		expected := hex.EncodeToString(mac.Sum(nil))
		provided := strings.TrimPrefix(r.Header.Get("X-SSAK-Signature"), "sha256=")
		if !hmac.Equal([]byte(expected), []byte(provided)) {
			httpx.Error(w, r, 401, "WEBHOOK_SIGNATURE_INVALID", "웹훅 서명이 올바르지 않습니다.", nil)
			return
		}
	}
	input := json.RawMessage(body)
	if !json.Valid(input) {
		input, _ = json.Marshal(map[string]any{"body": string(body), "contentType": r.Header.Get("Content-Type")})
	}
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		sum := sha256.Sum256(append([]byte(endpointID+":"), body...))
		key = fmt.Sprintf("webhook:%s:%x", endpointID, sum[:])
	}
	item, err := s.executions.Create(r.Context(), tenantID, "", workflowID, "webhook", key, input)
	if err != nil {
		httpx.Error(w, r, 422, "WEBHOOK_REJECTED", err.Error(), nil)
		return
	}
	httpx.JSON(w, 202, map[string]string{"executionId": item.ID, "status": item.Status})
}
func (s *Server) callback(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 10<<20))
	if err != nil {
		httpx.Error(w, r, 413, "PAYLOAD_TOO_LARGE", "콜백 요청은 10MB 이하여야 합니다.", nil)
		return
	}
	payload := json.RawMessage(body)
	if !json.Valid(payload) {
		payload, _ = json.Marshal(map[string]string{"body": string(body)})
	}
	if err := s.engine.ResumeCallback(r.Context(), chi.URLParam(r, "token"), payload); err != nil {
		httpx.Error(w, r, 404, "CALLBACK_NOT_FOUND", "콜백 토큰이 만료되었거나 이미 사용되었습니다.", nil)
		return
	}
	w.WriteHeader(204)
}
