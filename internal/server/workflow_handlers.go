package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/httpx"
	"github.com/hkjang/ssak/internal/workflow"
	"github.com/jackc/pgx/v5"
)

func (s *Server) nodeTypes(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, 200, map[string]any{"items": s.nodes.List()})
}
func (s *Server) listWorkflows(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	items, err := s.workflow.List(r.Context(), u.TenantID)
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) createWorkflow(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if !httpx.Decode(w, r, &req, 1<<20) {
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httpx.Error(w, r, 400, "NAME_REQUIRED", "워크플로 이름이 필요합니다.", nil)
		return
	}
	item, err := s.workflow.Create(r.Context(), u.TenantID, u.ID, req.Name, req.Description)
	if err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "workflow.create", "workflow", item.ID, nil)
	httpx.JSON(w, 201, item)
}
func (s *Server) getWorkflow(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	item, err := s.workflow.Get(r.Context(), u.TenantID, chi.URLParam(r, "id"))
	if err != nil {
		serverError(w, r, err)
		return
	}
	w.Header().Set("ETag", `"`+item.ETag+`"`)
	httpx.JSON(w, 200, item)
}
func (s *Server) updateDraft(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	etag := strings.Trim(r.Header.Get("If-Match"), `"`)
	if etag == "" {
		httpx.Error(w, r, http.StatusPreconditionRequired, "ETAG_REQUIRED", "If-Match 헤더가 필요합니다.", nil)
		return
	}
	var def workflow.Definition
	if !httpx.Decode(w, r, &def, 10<<20) {
		return
	}
	item, err := s.workflow.UpdateDraft(r.Context(), u.TenantID, u.ID, chi.URLParam(r, "id"), etag, def)
	if errors.Is(err, workflow.ErrConflict) {
		httpx.Error(w, r, http.StatusPreconditionFailed, "DRAFT_CONFLICT", "다른 사용자가 초안을 변경했습니다. 새 버전을 불러와 주세요.", nil)
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	w.Header().Set("ETag", `"`+item.ETag+`"`)
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "workflow.draft.update", "workflow", item.ID, nil)
	httpx.JSON(w, 200, item)
}
func (s *Server) validateDraft(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	result, err := s.workflow.Validate(r.Context(), u.TenantID, chi.URLParam(r, "id"))
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, result)
}
func (s *Server) publishVersion(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id := chi.URLParam(r, "id")
	etag := strings.Trim(r.Header.Get("If-Match"), `"`)
	bundle, err := s.settings.Get(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	if bundle.Review.Enabled && bundle.Review.RequirePublishReview {
		var reviewID string
		payload, _ := json.Marshal(map[string]string{"etag": etag})
		err = s.db.QueryRow(r.Context(), `INSERT INTO review_requests(tenant_id,resource_type,resource_id,requested_by,payload) VALUES($1,'workflow_publish',$2,$3,$4) RETURNING id`, u.TenantID, id, u.ID, payload).Scan(&reviewID)
		if err != nil {
			serverError(w, r, err)
			return
		}
		_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "workflow.publish.request", "workflow", id, map[string]string{"reviewId": reviewID})
		httpx.JSON(w, http.StatusAccepted, map[string]any{"reviewRequired": true, "reviewId": reviewID})
		return
	}
	v, err := s.workflow.Publish(r.Context(), u.TenantID, u.ID, id, etag)
	var failure *workflow.ValidationFailure
	if errors.As(err, &failure) {
		httpx.Error(w, r, 422, "WORKFLOW_INVALID", "워크플로 검증에 실패했습니다.", failure.Result)
		return
	}
	if errors.Is(err, workflow.ErrConflict) {
		httpx.Error(w, r, 412, "DRAFT_CONFLICT", "검토 중 초안이 변경되었습니다.", nil)
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "workflow.publish", "workflow", id, map[string]int{"version": v.Version})
	httpx.JSON(w, 201, v)
}
func (s *Server) listVersions(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	items, err := s.workflow.Versions(r.Context(), u.TenantID, chi.URLParam(r, "id"))
	if err != nil {
		serverError(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": items})
}
func (s *Server) activateVersion(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	version, err := strconv.Atoi(chi.URLParam(r, "version"))
	if err != nil {
		httpx.Error(w, r, 400, "INVALID_VERSION", "버전 번호가 올바르지 않습니다.", nil)
		return
	}
	id := chi.URLParam(r, "id")
	if err := s.workflow.Activate(r.Context(), u.TenantID, id, version); err != nil {
		serverError(w, r, err)
		return
	}
	if err := s.syncTriggers(r.Context(), u.TenantID, id, version); err != nil {
		httpx.Error(w, r, 500, "TRIGGER_SYNC_FAILED", "워크플로는 활성화되었지만 트리거 동기화에 실패했습니다.", err.Error())
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "workflow.activate", "workflow", id, map[string]int{"version": version})
	w.WriteHeader(204)
}
func (s *Server) disableWorkflow(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id := chi.URLParam(r, "id")
	if err := s.workflow.Disable(r.Context(), u.TenantID, id); err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "workflow.disable", "workflow", id, nil)
	w.WriteHeader(204)
}
func (s *Server) deleteWorkflow(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id := chi.URLParam(r, "id")
	if err := s.workflow.Delete(r.Context(), u.TenantID, id); err != nil {
		serverError(w, r, err)
		return
	}
	_ = s.audit.Log(r.Context(), u.TenantID, u.ID, "workflow.delete", "workflow", id, nil)
	w.WriteHeader(204)
}

func serverError(w http.ResponseWriter, r *http.Request, err error) {
	if httpx.IsNotFound(err) || errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, 404, "NOT_FOUND", "요청한 리소스를 찾을 수 없습니다.", nil)
		return
	}
	httpx.Error(w, r, 500, "INTERNAL_ERROR", "요청을 처리하지 못했습니다.", err.Error())
}
