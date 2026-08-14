package execution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hkjang/ssak/internal/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct{ db *pgxpool.Pool }

func NewService(db *pgxpool.Pool) *Service { return &Service{db: db} }

func (s *Service) Create(ctx context.Context, tenantID, userID, workflowID, trigger, idempotencyKey string, input json.RawMessage) (Execution, error) {
	if len(input) == 0 {
		input = json.RawMessage(`{}`)
	}
	if !json.Valid(input) {
		return Execution{}, errors.New("invalid execution input")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Execution{}, err
	}
	defer tx.Rollback(ctx)
	var projectID string
	var version int
	var enabled bool
	err = tx.QueryRow(ctx, `SELECT project_id,active_version,enabled FROM workflows WHERE id=$1 AND tenant_id=$2`, workflowID, tenantID).Scan(&projectID, &version, &enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return Execution{}, httpx.ErrNotFound
	}
	if err != nil {
		return Execution{}, fmt.Errorf("load active workflow: %w", err)
	}
	if version == 0 {
		return Execution{}, errors.New("workflow has no active version")
	}
	if trigger != "manual" && !enabled {
		return Execution{}, errors.New("workflow is disabled")
	}
	var exec Execution
	err = tx.QueryRow(ctx, `INSERT INTO executions(tenant_id,project_id,workflow_id,workflow_version,status,trigger_type,idempotency_key,input,started_by) VALUES($1,$2,$3,$4,'QUEUED',$5,NULLIF($6,''),$7,NULLIF($8,'')::uuid) ON CONFLICT(tenant_id,idempotency_key) DO UPDATE SET idempotency_key=EXCLUDED.idempotency_key RETURNING id,project_id,workflow_id,workflow_version,status,trigger_type,input,created_at`, tenantID, projectID, workflowID, version, trigger, idempotencyKey, input, userID).Scan(&exec.ID, &exec.ProjectID, &exec.WorkflowID, &exec.WorkflowVersion, &exec.Status, &exec.TriggerType, &exec.Input, &exec.CreatedAt)
	if err != nil {
		return Execution{}, fmt.Errorf("insert execution: %w", err)
	}
	var planRaw []byte
	if err := tx.QueryRow(ctx, `SELECT execution_plan FROM workflow_versions WHERE workflow_id=$1 AND version=$2`, workflowID, version).Scan(&planRaw); err != nil {
		return Execution{}, fmt.Errorf("load execution plan: %w", err)
	}
	var plan struct {
		StartNodes []string `json:"startNodes"`
	}
	if err := json.Unmarshal(planRaw, &plan); err != nil {
		return Execution{}, err
	}
	for _, nodeID := range plan.StartNodes {
		var runID string
		err := tx.QueryRow(ctx, `INSERT INTO node_runs(execution_id,node_id,status,input) VALUES($1,$2,'PENDING',$3) ON CONFLICT(execution_id,node_id,iteration_key) DO UPDATE SET node_id=EXCLUDED.node_id RETURNING id`, exec.ID, nodeID, input).Scan(&runID)
		if err != nil {
			return Execution{}, fmt.Errorf("insert start node run: %w", err)
		}
		payload, _ := json.Marshal(map[string]string{"nodeRunId": runID})
		if _, err := tx.Exec(ctx, `INSERT INTO outbox_events(aggregate_type,aggregate_id,event_type,payload) VALUES('node_run',$1,'node.ready',$2) ON CONFLICT DO NOTHING`, runID, payload); err != nil {
			return Execution{}, fmt.Errorf("insert start outbox event: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,next_status,payload) VALUES($1::uuid,'execution.created','execution',($1::uuid)::text,'QUEUED','{}')`, exec.ID); err != nil {
		return Execution{}, fmt.Errorf("insert execution event: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Execution{}, err
	}
	return exec, nil
}

func (s *Service) List(ctx context.Context, tenantID string, limit int) ([]Execution, error) {
	if limit < 1 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.Query(ctx, `SELECT e.id,e.project_id,e.workflow_id,w.name,e.workflow_version,e.parent_execution_id,e.status,e.trigger_type,e.input,COALESCE(e.output,'null'),COALESCE(e.error,'null'),e.started_at,e.finished_at,e.created_at FROM executions e JOIN workflows w ON w.id=e.workflow_id WHERE e.tenant_id=$1 ORDER BY e.created_at DESC LIMIT $2`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Execution{}
	for rows.Next() {
		var x Execution
		if err := rows.Scan(&x.ID, &x.ProjectID, &x.WorkflowID, &x.WorkflowName, &x.WorkflowVersion, &x.ParentExecutionID, &x.Status, &x.TriggerType, &x.Input, &x.Output, &x.Error, &x.StartedAt, &x.FinishedAt, &x.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func (s *Service) Get(ctx context.Context, tenantID, id string) (Execution, error) {
	var x Execution
	err := s.db.QueryRow(ctx, `SELECT e.id,e.project_id,e.workflow_id,w.name,e.workflow_version,e.parent_execution_id,e.status,e.trigger_type,e.input,COALESCE(e.output,'null'),COALESCE(e.error,'null'),e.started_at,e.finished_at,e.created_at FROM executions e JOIN workflows w ON w.id=e.workflow_id WHERE e.id=$1 AND e.tenant_id=$2`, id, tenantID).Scan(&x.ID, &x.ProjectID, &x.WorkflowID, &x.WorkflowName, &x.WorkflowVersion, &x.ParentExecutionID, &x.Status, &x.TriggerType, &x.Input, &x.Output, &x.Error, &x.StartedAt, &x.FinishedAt, &x.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Execution{}, httpx.ErrNotFound
	}
	return x, err
}
func (s *Service) NodeRuns(ctx context.Context, tenantID, id string) ([]NodeRun, error) {
	rows, err := s.db.Query(ctx, `SELECT n.id,n.execution_id,n.node_id,COALESCE((SELECT node->>'type' FROM workflow_versions v CROSS JOIN LATERAL jsonb_array_elements(v.definition->'nodes') node WHERE v.workflow_id=e.workflow_id AND v.version=e.workflow_version AND node->>'id'=n.node_id LIMIT 1),''),n.status,n.attempt,COALESCE(n.input,'null'),COALESCE(n.output,'null'),COALESCE(n.error,'null'),n.lease_owner,n.started_at,n.finished_at,n.created_at FROM node_runs n JOIN executions e ON e.id=n.execution_id WHERE n.execution_id=$1 AND e.tenant_id=$2 ORDER BY n.created_at,n.node_id`, id, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []NodeRun{}
	for rows.Next() {
		var x NodeRun
		if err := rows.Scan(&x.ID, &x.ExecutionID, &x.NodeID, &x.NodeType, &x.Status, &x.Attempt, &x.Input, &x.Output, &x.Error, &x.LeaseOwner, &x.StartedAt, &x.FinishedAt, &x.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func (s *Service) Attempts(ctx context.Context, tenantID, nodeRunID string) ([]Attempt, error) {
	rows, err := s.db.Query(ctx, `SELECT a.id,a.node_run_id,a.attempt,a.worker_id,a.status,a.error_code,a.error_message,a.started_at,a.finished_at FROM node_attempts a JOIN node_runs n ON n.id=a.node_run_id JOIN executions e ON e.id=n.execution_id WHERE a.node_run_id=$1 AND e.tenant_id=$2 ORDER BY a.attempt`, nodeRunID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Attempt{}
	for rows.Next() {
		var x Attempt
		if err := rows.Scan(&x.ID, &x.NodeRunID, &x.Attempt, &x.WorkerID, &x.Status, &x.ErrorCode, &x.ErrorMessage, &x.StartedAt, &x.FinishedAt); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func (s *Service) Events(ctx context.Context, tenantID, id string, after int64, limit int) ([]Event, error) {
	if limit < 1 || limit > 1000 {
		limit = 500
	}
	rows, err := s.db.Query(ctx, `SELECT v.id,v.execution_id,v.event_type,v.target_type,v.target_id,v.previous_status,v.next_status,v.payload,v.created_at FROM execution_events v JOIN executions e ON e.id=v.execution_id WHERE v.execution_id=$1 AND e.tenant_id=$2 AND v.id>$3 ORDER BY v.id LIMIT $4`, id, tenantID, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Event{}
	for rows.Next() {
		var x Event
		if err := rows.Scan(&x.ID, &x.ExecutionID, &x.EventType, &x.TargetType, &x.TargetID, &x.PreviousStatus, &x.NextStatus, &x.Payload, &x.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func (s *Service) Cancel(ctx context.Context, tenantID, id string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE executions SET status='CANCELED',finished_at=now() WHERE id=$1 AND tenant_id=$2 AND status IN ('QUEUED','RUNNING','WAITING')`, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	if _, err := tx.Exec(ctx, `UPDATE node_runs SET status='CANCELED',finished_at=now(),lease_expires_at=NULL WHERE execution_id=$1 AND status IN ('PENDING','READY','LEASED','RUNNING','WAITING')`, id); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,next_status,payload) VALUES($1::uuid,'execution.canceled','execution',($1::uuid)::text,'CANCELED','{}')`, id)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Service) Retry(ctx context.Context, tenantID, userID, id string) (Execution, error) {
	original, err := s.Get(ctx, tenantID, id)
	if err != nil {
		return Execution{}, err
	}
	if original.Status != "FAILED" && original.Status != "TIMED_OUT" {
		return Execution{}, errors.New("only failed or timed out executions can be retried")
	}
	key := fmt.Sprintf("retry:%s:%d", id, time.Now().UnixNano())
	next, err := s.Create(ctx, tenantID, userID, original.WorkflowID, "manual", key, original.Input)
	if err != nil {
		return Execution{}, err
	}
	_, _ = s.db.Exec(ctx, `UPDATE executions SET parent_execution_id=$1 WHERE id=$2`, id, next.ID)
	next.ParentExecutionID = &id
	return next, nil
}
