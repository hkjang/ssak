package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/httpx"
	"github.com/hkjang/ssak/internal/settings"
	"github.com/hkjang/ssak/internal/workflow"
	"github.com/jackc/pgx/v5"
)

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	bundle, err := s.settings.Get(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, bundle)
}
func (s *Server) saveSettings(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var bundle settings.Bundle
	if !httpx.Decode(w, r, &bundle, 2<<20) {
		return
	}
	if err := s.settings.Save(r.Context(), u.ID, bundle); err != nil {
		httpx.Error(w, r, 422, "SETTINGS_INVALID", err.Error(), nil)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "settings.update", "settings", "service", map[string]any{"oidcEnabled": bundle.OIDC.Enabled, "aiEnabled": bundle.AI.Enabled, "reviewEnabled": bundle.Review.Enabled})
	saved, _ := s.settings.Get(r.Context())
	httpx.JSON(w, 200, saved)
}
func (s *Server) adminHealth(w http.ResponseWriter, r *http.Request) {
	var ready, waiting, outbox, timers int64
	_ = s.db.QueryRow(r.Context(), `SELECT count(*) FILTER(WHERE status='READY'),count(*) FILTER(WHERE status='WAITING') FROM node_runs`).Scan(&ready, &waiting)
	_ = s.db.QueryRow(r.Context(), `SELECT count(*) FROM outbox_events WHERE status='pending'`).Scan(&outbox)
	_ = s.db.QueryRow(r.Context(), `SELECT count(*) FROM durable_timers WHERE status='pending' AND fire_at<now()`).Scan(&timers)
	httpx.JSON(w, 200, map[string]any{"database": "connected", "readyNodeRuns": ready, "waitingNodeRuns": waiting, "pendingOutbox": outbox, "overdueTimers": timers})
}
func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	rows, err := s.db.Query(r.Context(), `SELECT a.id,a.action,a.target_type,a.target_id,a.details,a.trace_id,a.created_at,COALESCE(x.display_name,'system') FROM audit_logs a LEFT JOIN users x ON x.id=a.actor_id WHERE a.tenant_id=$1 ORDER BY a.created_at DESC LIMIT 500`, u.TenantID)
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id int64
		var action, targetType, traceID, actor string
		var targetID *string
		var details json.RawMessage
		var created time.Time
		if err := rows.Scan(&id, &action, &targetType, &targetID, &details, &traceID, &created, &actor); err != nil {
			serverError(w, r, err)
			return
		}
		items = append(items, map[string]any{"id": id, "action": action, "targetType": targetType, "targetId": targetID, "details": details, "traceId": traceID, "createdAt": created, "actor": actor})
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}

func (s *Server) listReviews(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	rows, err := s.db.Query(r.Context(), `SELECT r.id,r.resource_type,r.resource_id,r.status,r.comment,r.payload,r.created_at,r.decided_at,COALESCE(x.display_name,'system') FROM review_requests r LEFT JOIN users x ON x.id=r.requested_by WHERE r.tenant_id=$1 ORDER BY r.created_at DESC LIMIT 200`, u.TenantID)
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, resourceType, resourceID, status, requester string
		var comment *string
		var payload json.RawMessage
		var created time.Time
		var decided *time.Time
		if err := rows.Scan(&id, &resourceType, &resourceID, &status, &comment, &payload, &created, &decided, &requester); err != nil {
			serverError(w, r, err)
			return
		}
		items = append(items, map[string]any{"id": id, "resourceType": resourceType, "resourceId": resourceID, "status": status, "comment": comment, "payload": payload, "createdAt": created, "decidedAt": decided, "requestedBy": requester})
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) decideReview(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	if !u.IsAdmin() {
		httpx.Error(w, r, 403, "FORBIDDEN", "승인 권한이 필요합니다.", nil)
		return
	}
	var req struct {
		Decision string `json:"decision"`
		Comment  string `json:"comment"`
	}
	if !httpx.Decode(w, r, &req, 1<<20) {
		return
	}
	id := chi.URLParam(r, "id")
	var resourceType string
	if err := s.db.QueryRow(r.Context(), `SELECT resource_type FROM review_requests WHERE id=$1 AND tenant_id=$2 AND status='pending'`, id, u.TenantID).Scan(&resourceType); errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, 409, "REVIEW_NOT_PENDING", "이미 처리되었거나 존재하지 않는 검토 요청입니다.", nil)
		return
	} else if err != nil {
		serverError(w, r, err)
		return
	}
	if resourceType == "execution_node" {
		if err := s.engine.ResumeApproval(r.Context(), u.TenantID, id, u.ID, req.Decision, req.Comment); err != nil {
			httpx.Error(w, r, 409, "REVIEW_DECISION_FAILED", err.Error(), nil)
			return
		}
		_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "execution.review."+req.Decision, "review", id, nil)
		w.WriteHeader(204)
		return
	}
	if resourceType == "credential_share" {
		if req.Decision != "approved" && req.Decision != "rejected" {
			httpx.Error(w, r, 422, "INVALID_DECISION", "approved 또는 rejected를 사용하세요.", nil)
			return
		}
		var payload []byte
		var requester *string
		if err := s.db.QueryRow(r.Context(), `SELECT payload,requested_by FROM review_requests WHERE id=$1 AND tenant_id=$2 AND status='pending'`, id, u.TenantID).Scan(&payload, &requester); err != nil {
			serverError(w, r, err)
			return
		}
		bundle, _ := s.settings.Get(r.Context())
		if requester != nil && *requester == u.ID && !bundle.Review.AllowSelfApproval {
			httpx.Error(w, r, 403, "SELF_APPROVAL_BLOCKED", "본인이 요청한 항목은 승인할 수 없습니다.", nil)
			return
		}
		var meta struct {
			CredentialID string `json:"credentialId"`
			TargetScope  string `json:"targetScope"`
		}
		if err := json.Unmarshal(payload, &meta); err != nil {
			serverError(w, r, err)
			return
		}
		if req.Decision == "approved" {
			if err := s.identity.UpdateCredentialScope(r.Context(), u.TenantID, meta.CredentialID, meta.TargetScope); err != nil {
				serverError(w, r, err)
				return
			}
		}
		tag, err := s.db.Exec(r.Context(), `UPDATE review_requests SET status=$2,comment=$3,assigned_to=$4,decided_at=now() WHERE id=$1 AND status='pending'`, id, req.Decision, req.Comment, u.ID)
		if err != nil {
			serverError(w, r, err)
			return
		}
		if tag.RowsAffected() == 0 {
			httpx.Error(w, r, 409, "REVIEW_NOT_PENDING", "검토 요청이 이미 처리되었습니다.", nil)
			return
		}
		_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "credential.share."+req.Decision, "credential", meta.CredentialID, map[string]string{"scope": meta.TargetScope})
		w.WriteHeader(204)
		return
	}
	if resourceType != "workflow_publish" {
		httpx.Error(w, r, 422, "UNSUPPORTED_REVIEW", "지원하지 않는 검토 유형입니다.", nil)
		return
	}
	if req.Decision != "approved" && req.Decision != "rejected" {
		httpx.Error(w, r, 422, "INVALID_DECISION", "approved 또는 rejected를 사용하세요.", nil)
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer tx.Rollback(r.Context())
	var workflowID string
	var payload []byte
	var requester *string
	err = tx.QueryRow(r.Context(), `SELECT resource_id,payload,requested_by FROM review_requests WHERE id=$1 AND tenant_id=$2 AND status='pending' FOR UPDATE`, id, u.TenantID).Scan(&workflowID, &payload, &requester)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, 409, "REVIEW_NOT_PENDING", "검토 요청이 이미 처리되었습니다.", nil)
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	if requester != nil && *requester == u.ID {
		bundle, _ := s.settings.Get(r.Context())
		if !bundle.Review.AllowSelfApproval {
			httpx.Error(w, r, 403, "SELF_APPROVAL_BLOCKED", "본인이 요청한 항목은 승인할 수 없습니다.", nil)
			return
		}
	}
	if req.Decision == "approved" {
		var meta struct {
			ETag string `json:"etag"`
		}
		_ = json.Unmarshal(payload, &meta)
		_, err = s.workflow.Publish(r.Context(), u.TenantID, u.ID, workflowID, meta.ETag)
		var vf *workflow.ValidationFailure
		if errors.As(err, &vf) {
			httpx.Error(w, r, 422, "WORKFLOW_INVALID", "검토 후 워크플로 검증에 실패했습니다.", vf.Result)
			return
		}
		if err != nil {
			httpx.Error(w, r, 409, "PUBLISH_FAILED", err.Error(), nil)
			return
		}
	}
	if _, err := tx.Exec(r.Context(), `UPDATE review_requests SET status=$2,comment=$3,assigned_to=$4,decided_at=now() WHERE id=$1`, id, req.Decision, req.Comment, u.ID); err != nil {
		serverError(w, r, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "workflow.review."+req.Decision, "workflow", workflowID, map[string]string{"reviewId": id})
	w.WriteHeader(204)
}

var _ = strconv.Itoa
