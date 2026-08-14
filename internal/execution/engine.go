package execution

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hkjang/ssak/internal/settings"
	"github.com/hkjang/ssak/internal/workflow"
	"github.com/hkjang/ssak/pkg/nodesdk"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Engine struct {
	db          *pgxpool.Pool
	settings    *settings.Store
	workerCount int
	workerID    string
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	http        *http.Client
}

func NewEngine(db *pgxpool.Pool, settingsStore *settings.Store) *Engine {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return &Engine{db: db, settings: settingsStore, workerCount: 4, workerID: "worker-" + hex.EncodeToString(b), http: &http.Client{Timeout: 5 * time.Minute}}
}
func (e *Engine) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	e.cancel = cancel
	e.goLoop(ctx, "outbox", 250*time.Millisecond, e.dispatchOutbox)
	e.goLoop(ctx, "timers", time.Second, e.fireTimers)
	e.goLoop(ctx, "schedules", time.Second, e.fireSchedules)
	for i := 0; i < e.workerCount; i++ {
		id := fmt.Sprintf("%s-%d", e.workerID, i+1)
		e.wg.Add(1)
		go func() { defer e.wg.Done(); e.workerLoop(ctx, id) }()
	}
}
func (e *Engine) Stop() {
	if e.cancel != nil {
		e.cancel()
	}
	e.wg.Wait()
}
func (e *Engine) goLoop(ctx context.Context, name string, interval time.Duration, fn func(context.Context) error) {
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			if err := fn(ctx); err != nil && !errors.Is(err, context.Canceled) {
				slog.Error("engine loop error", "loop", name, "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (e *Engine) dispatchOutbox(ctx context.Context) error {
	// A worker may disappear after leasing a job. Returning expired leases to READY
	// is safe because completion updates are state-guarded and node IDs are unique.
	_, _ = e.db.Exec(ctx, `UPDATE node_runs SET status='READY',lease_owner=NULL,lease_expires_at=NULL,available_at=now() WHERE status IN ('LEASED','RUNNING') AND lease_expires_at<now()`)
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id, eventType string
	var raw []byte
	err = tx.QueryRow(ctx, `SELECT id,event_type,payload FROM outbox_events WHERE status='pending' AND available_at<=now() ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1`).Scan(&id, &eventType, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var payload struct {
		NodeRunID string `json:"nodeRunId"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	if eventType == "node.ready" {
		tag, err := tx.Exec(ctx, `UPDATE node_runs SET status='READY',available_at=now() WHERE id=$1 AND status='PENDING'`, payload.NodeRunID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,previous_status,next_status,payload) SELECT execution_id,'node.ready','node',id,'PENDING','READY','{}' FROM node_runs WHERE id=$1`, payload.NodeRunID); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE outbox_events SET status='published',published_at=now(),attempts=attempts+1 WHERE id=$1`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (e *Engine) workerLoop(ctx context.Context, workerID string) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		run, ok, err := e.lease(ctx, workerID)
		if err != nil {
			slog.Error("lease node run", "error", err)
			time.Sleep(time.Second)
			continue
		}
		if !ok {
			time.Sleep(150 * time.Millisecond)
			continue
		}
		e.execute(ctx, workerID, run)
	}
}

type leasedRun struct {
	ID, ExecutionID, NodeID, TenantID, WorkflowID string
	WorkflowVersion, Attempt                      int
	Input                                         json.RawMessage
}

func (e *Engine) lease(ctx context.Context, workerID string) (leasedRun, bool, error) {
	var r leasedRun
	err := e.db.QueryRow(ctx, `WITH candidate AS (SELECT n.id FROM node_runs n JOIN executions e ON e.id=n.execution_id WHERE n.status='READY' AND n.available_at<=now() AND e.status IN ('QUEUED','RUNNING') ORDER BY n.available_at,n.created_at FOR UPDATE OF n SKIP LOCKED LIMIT 1) UPDATE node_runs n SET status='LEASED',lease_owner=$1,lease_expires_at=now()+interval '2 minutes' FROM executions e WHERE n.id=(SELECT id FROM candidate) AND e.id=n.execution_id RETURNING n.id,n.execution_id,n.node_id,e.tenant_id,e.workflow_id,e.workflow_version,n.attempt+1,COALESCE(n.input,'{}')`, workerID).Scan(&r.ID, &r.ExecutionID, &r.NodeID, &r.TenantID, &r.WorkflowID, &r.WorkflowVersion, &r.Attempt, &r.Input)
	if errors.Is(err, pgx.ErrNoRows) {
		return leasedRun{}, false, nil
	}
	return r, err == nil, err
}

func (e *Engine) execute(parent context.Context, workerID string, r leasedRun) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Minute)
	defer cancel()
	done := make(chan struct{})
	defer close(done)
	go e.renewLease(ctx, done, cancel, workerID, r)
	node, def, err := e.loadNode(ctx, r)
	if err != nil {
		e.fail(ctx, workerID, r, &nodesdk.NodeError{Code: nodesdk.ValidationError, Message: err.Error()})
		return
	}
	input, err := e.buildInput(ctx, r, def)
	if err != nil {
		e.fail(ctx, workerID, r, &nodesdk.NodeError{Code: nodesdk.ValidationError, Message: err.Error()})
		return
	}
	if err := e.markRunning(ctx, workerID, r, input); err != nil {
		slog.Error("mark node running", "error", err)
		return
	}
	result, nodeErr := e.executeNode(ctx, r, node, input)
	if nodeErr != nil {
		e.fail(ctx, workerID, r, nodeErr)
		return
	}
	if result.Wait != nil {
		if err := e.wait(ctx, r, result); err != nil {
			slog.Error("mark node waiting", "error", err)
		}
		return
	}
	if err := e.complete(ctx, r, result.Port, result.Data); err != nil {
		slog.Error("complete node", "error", err)
	}
}

func (e *Engine) renewLease(ctx context.Context, done <-chan struct{}, cancel context.CancelFunc, workerID string, r leasedRun) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			var executionStatus string
			err := e.db.QueryRow(ctx, `SELECT status FROM executions WHERE id=$1`, r.ExecutionID).Scan(&executionStatus)
			if err != nil || executionStatus == "CANCELED" || executionStatus == "TIMED_OUT" {
				cancel()
				return
			}
			tag, err := e.db.Exec(ctx, `UPDATE node_runs SET lease_expires_at=now()+interval '2 minutes' WHERE id=$1 AND lease_owner=$2 AND status IN ('LEASED','RUNNING')`, r.ID, workerID)
			if err != nil || tag.RowsAffected() == 0 {
				cancel()
				return
			}
		}
	}
}

func (e *Engine) loadNode(ctx context.Context, r leasedRun) (workflow.Node, workflow.Definition, error) {
	var raw []byte
	if err := e.db.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id=$1 AND version=$2`, r.WorkflowID, r.WorkflowVersion).Scan(&raw); err != nil {
		return workflow.Node{}, workflow.Definition{}, err
	}
	var def workflow.Definition
	if err := json.Unmarshal(raw, &def); err != nil {
		return workflow.Node{}, def, err
	}
	for _, n := range def.Nodes {
		if n.ID == r.NodeID {
			return n, def, nil
		}
	}
	return workflow.Node{}, def, errors.New("node not found in fixed workflow version")
}
func (e *Engine) buildInput(ctx context.Context, r leasedRun, def workflow.Definition) (json.RawMessage, error) {
	values := map[string]any{}
	var original any
	_ = json.Unmarshal(r.Input, &original)
	values["trigger"] = original
	rows, err := e.db.Query(ctx, `SELECT er.source_node_id,n.output FROM edge_runs er JOIN node_runs n ON n.execution_id=er.execution_id AND n.node_id=er.source_node_id WHERE er.execution_id=$1 AND er.target_node_id=$2 AND er.selected`, r.ExecutionID, r.NodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var value any
		var envelope struct {
			ObjectRef string `json:"objectRef"`
		}
		if json.Unmarshal(raw, &envelope) == nil && strings.HasPrefix(envelope.ObjectRef, "pg://payloads/") {
			objectID := strings.TrimPrefix(envelope.ObjectRef, "pg://payloads/")
			if err := e.db.QueryRow(ctx, `SELECT data FROM payload_objects WHERE id=$1 AND tenant_id=$2`, objectID, r.TenantID).Scan(&raw); err != nil {
				return nil, err
			}
		}
		_ = json.Unmarshal(raw, &value)
		values[id] = value
	}
	data, err := json.Marshal(values)
	return data, err
}
func (e *Engine) markRunning(ctx context.Context, workerID string, r leasedRun, input json.RawMessage) error {
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE node_runs SET status='RUNNING',attempt=$2,input=$3,started_at=COALESCE(started_at,now()) WHERE id=$1 AND status='LEASED' AND lease_owner=$4`, r.ID, r.Attempt, input, workerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("node lease lost")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO node_attempts(node_run_id,attempt,worker_id,status,input) VALUES($1,$2,$3,'RUNNING',$4)`, r.ID, r.Attempt, workerID, input); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE executions SET status='RUNNING',started_at=COALESCE(started_at,now()) WHERE id=$1 AND status='QUEUED'`, r.ExecutionID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,previous_status,next_status,payload) VALUES($1,'node.running','node',$2,'LEASED','RUNNING',jsonb_build_object('attempt',$3::int,'workerId',$4::text))`, r.ExecutionID, r.ID, r.Attempt, workerID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type nodeResult struct {
	Port string
	Data json.RawMessage
	Wait *waitResult
}
type waitResult struct {
	Kind      string
	ResumeAt  *time.Time
	Title     string
	ExpiresAt *time.Time
}

func (e *Engine) executeNode(ctx context.Context, r leasedRun, node workflow.Node, input json.RawMessage) (nodeResult, *nodesdk.NodeError) {
	var cfg map[string]any
	if err := json.Unmarshal(node.Config, &cfg); err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.ValidationError, Message: "invalid node config"}
	}
	switch node.Type {
	case "trigger.manual", "trigger.webhook", "trigger.schedule", "control.join":
		return nodeResult{Port: "out", Data: input}, nil
	case "transform.map":
		if value, ok := cfg["value"]; ok {
			raw, _ := json.Marshal(value)
			return nodeResult{Port: "out", Data: raw}, nil
		}
		return nodeResult{Port: "out", Data: input}, nil
	case "control.condition":
		matched := evaluateCondition(input, cfg)
		port := "false"
		if matched {
			port = "true"
		}
		return nodeResult{Port: port, Data: input}, nil
	case "control.delay":
		seconds := intValue(cfg["seconds"], 1)
		at := time.Now().Add(time.Duration(seconds) * time.Second)
		return nodeResult{Wait: &waitResult{Kind: "delay", ResumeAt: &at}, Data: input}, nil
	case "control.approval":
		hours := intValue(cfg["expiresInHours"], 72)
		expires := time.Now().Add(time.Duration(hours) * time.Hour)
		title, _ := cfg["title"].(string)
		return nodeResult{Wait: &waitResult{Kind: "approval", Title: title, ExpiresAt: &expires}, Data: input}, nil
	case "control.callback":
		hours := intValue(cfg["expiresInHours"], 24)
		expires := time.Now().Add(time.Duration(hours) * time.Hour)
		return nodeResult{Wait: &waitResult{Kind: "callback", ExpiresAt: &expires}, Data: input}, nil
	case "action.http":
		return e.executeHTTP(ctx, cfg, input)
	case "ai.chat":
		return e.executeAI(ctx, cfg, input)
	default:
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.ValidationError, Message: "unsupported built-in node: " + node.Type}
	}
}

func evaluateCondition(input []byte, cfg map[string]any) bool {
	var root any
	_ = json.Unmarshal(input, &root)
	path, _ := cfg["path"].(string)
	current := root
	for _, part := range strings.Split(strings.TrimPrefix(path, "$."), ".") {
		if m, ok := current.(map[string]any); ok {
			current = m[part]
		} else {
			current = nil
			break
		}
	}
	op, _ := cfg["operator"].(string)
	expected := cfg["value"]
	switch op {
	case "exists":
		return current != nil
	case "not_exists":
		return current == nil
	case "not_equals":
		return fmt.Sprint(current) != fmt.Sprint(expected)
	case "contains":
		return strings.Contains(fmt.Sprint(current), fmt.Sprint(expected))
	default:
		return fmt.Sprint(current) == fmt.Sprint(expected)
	}
}
func intValue(v any, fallback int) int {
	if n, ok := v.(float64); ok && n > 0 {
		return int(n)
	}
	return fallback
}

func (e *Engine) executeHTTP(ctx context.Context, cfg map[string]any, input json.RawMessage) (nodeResult, *nodesdk.NodeError) {
	rawURL, _ := cfg["url"].(string)
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.ValidationError, Message: "invalid HTTP URL"}
	}
	if err := validateDestination(ctx, u.Hostname()); err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.AuthorizationError, Message: err.Error()}
	}
	method, _ := cfg["method"].(string)
	if method == "" {
		method = "GET"
	}
	var body io.Reader
	if text, ok := cfg["body"].(string); ok {
		body = strings.NewReader(text)
	} else if method != "GET" {
		body = bytes.NewReader(input)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.ValidationError, Message: err.Error()}
	}
	if headers, ok := cfg["headers"].(map[string]any); ok {
		for k, v := range headers {
			req.Header.Set(k, fmt.Sprint(v))
		}
	}
	req.Header.Set("Idempotency-Key", rKey(req.Context()))
	resp, err := e.http.Do(req)
	if err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.NetworkError, Message: err.Error(), Retryable: true}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024+1))
	if err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.NetworkError, Message: err.Error(), Retryable: true}
	}
	if len(data) > 10*1024*1024 {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.ResourceError, Message: "HTTP response exceeds 10MB"}
	}
	out, _ := json.Marshal(map[string]any{"status": resp.StatusCode, "headers": resp.Header, "body": string(data)})
	if resp.StatusCode >= 500 {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.RemoteServerError, Message: fmt.Sprintf("remote server returned %d", resp.StatusCode), Retryable: true}
	}
	if resp.StatusCode >= 400 {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.BusinessError, Message: fmt.Sprintf("remote server returned %d", resp.StatusCode)}
	}
	return nodeResult{Port: "out", Data: out}, nil
}
func validateDestination(ctx context.Context, host string) error {
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return errors.New("loopback, link-local, and metadata destinations are blocked")
		}
		if ip.String() == "169.254.169.254" {
			return errors.New("metadata destination is blocked")
		}
	}
	return nil
}
func rKey(ctx context.Context) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%p-%d", ctx, time.Now().UnixNano())))
	return hex.EncodeToString(sum[:16])
}

func (e *Engine) executeAI(ctx context.Context, cfg map[string]any, input json.RawMessage) (nodeResult, *nodesdk.NodeError) {
	bundle, err := e.settings.Get(ctx)
	if err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.BusinessError, Message: err.Error()}
	}
	if !bundle.AI.Enabled {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.BusinessError, Message: "AI integration is disabled"}
	}
	secret, err := e.settings.AISecret(ctx)
	if err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.AuthenticationError, Message: err.Error()}
	}
	prompt, _ := cfg["prompt"].(string)
	maxTokens := intValue(cfg["maxTokens"], bundle.AI.MaxTokens)
	if maxTokens > bundle.AI.MaxTokens {
		maxTokens = bundle.AI.MaxTokens
	}
	payload := map[string]any{"model": bundle.AI.Model, "messages": []map[string]string{{"role": "system", "content": bundle.AI.SystemPrompt}, {"role": "user", "content": prompt + "\n\nInput:\n" + string(input)}}, "stream": true, "max_tokens": maxTokens}
	body, _ := json.Marshal(payload)
	endpoint := strings.TrimRight(bundle.AI.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.ValidationError, Message: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	resp, err := e.http.Do(req)
	if err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.NetworkError, Message: err.Error(), Retryable: true}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 65536))
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.RemoteServerError, Message: fmt.Sprintf("AI provider returned %d: %s", resp.StatusCode, string(data)), Retryable: resp.StatusCode >= 500}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024+1))
	if err != nil {
		return nodeResult{}, &nodesdk.NodeError{Code: nodesdk.NetworkError, Message: err.Error(), Retryable: true}
	}
	out, _ := json.Marshal(map[string]any{"stream": string(data), "contentType": resp.Header.Get("Content-Type")})
	return nodeResult{Port: "out", Data: out}, nil
}

func (e *Engine) wait(ctx context.Context, r leasedRun, result nodeResult) error {
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE node_runs SET status='WAITING',output=$2,lease_owner=NULL,lease_expires_at=NULL WHERE id=$1 AND status='RUNNING'`, r.ID, result.Data); err != nil {
		return err
	}
	if result.Wait.Kind == "delay" {
		if _, err := tx.Exec(ctx, `INSERT INTO durable_timers(execution_id,node_run_id,timer_type,fire_at,payload) VALUES($1,$2,'delay',$3,'{}')`, r.ExecutionID, r.ID, result.Wait.ResumeAt); err != nil {
			return err
		}
	} else if result.Wait.Kind == "approval" {
		var tenantID string
		if err := tx.QueryRow(ctx, `SELECT tenant_id FROM executions WHERE id=$1`, r.ExecutionID).Scan(&tenantID); err != nil {
			return err
		}
		payload, _ := json.Marshal(map[string]any{"nodeRunId": r.ID})
		if _, err := tx.Exec(ctx, `INSERT INTO review_requests(tenant_id,resource_type,resource_id,requested_by,status,payload) SELECT $1,'execution_node',$2,started_by,'pending',$3 FROM executions WHERE id=$4`, tenantID, r.ID, payload, r.ExecutionID); err != nil {
			return err
		}
		if result.Wait.ExpiresAt != nil {
			if _, err := tx.Exec(ctx, `INSERT INTO durable_timers(execution_id,node_run_id,timer_type,fire_at,payload) VALUES($1,$2,'approval_timeout',$3,'{}')`, r.ExecutionID, r.ID, result.Wait.ExpiresAt); err != nil {
				return err
			}
		}
	} else if result.Wait.Kind == "callback" && result.Wait.ExpiresAt != nil {
		if _, err := tx.Exec(ctx, `INSERT INTO durable_timers(execution_id,node_run_id,timer_type,fire_at,payload) VALUES($1,$2,'callback_timeout',$3,'{}')`, r.ExecutionID, r.ID, result.Wait.ExpiresAt); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE executions SET status='WAITING' WHERE id=$1 AND status='RUNNING'`, r.ExecutionID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE node_attempts SET status='WAITING',finished_at=now() WHERE node_run_id=$1 AND attempt=$2`, r.ID, r.Attempt); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,previous_status,next_status,payload) VALUES($1,'node.waiting','node',$2,'RUNNING','WAITING',jsonb_build_object('waitType',$3::text))`, r.ExecutionID, r.ID, result.Wait.Kind); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (e *Engine) complete(ctx context.Context, r leasedRun, port string, data json.RawMessage) error {
	return e.completeRun(ctx, r.ID, r.ExecutionID, r.NodeID, r.Attempt, port, data)
}
func (e *Engine) completeRun(ctx context.Context, runID, executionID, nodeID string, attempt int, port string, data json.RawMessage) error {
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	bundle, settingsErr := e.settings.Get(ctx)
	if settingsErr != nil {
		return settingsErr
	}
	if len(data) > bundle.General.MaxInlineBytes {
		sum := sha256.Sum256(data)
		var tenantID, objectID string
		if err := tx.QueryRow(ctx, `SELECT tenant_id FROM executions WHERE id=$1`, executionID).Scan(&tenantID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO payload_objects(tenant_id,execution_id,node_run_id,size_bytes,checksum,data) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, tenantID, executionID, runID, len(data), hex.EncodeToString(sum[:]), []byte(data)).Scan(&objectID); err != nil {
			return err
		}
		data, _ = json.Marshal(map[string]any{"objectRef": "pg://payloads/" + objectID, "size": len(data), "checksum": hex.EncodeToString(sum[:]), "contentType": "application/json"})
	}
	tag, err := tx.Exec(ctx, `UPDATE node_runs SET status='SUCCEEDED',output=$2,lease_owner=NULL,lease_expires_at=NULL,finished_at=now() WHERE id=$1 AND status IN ('RUNNING','WAITING')`, runID, data)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	if attempt > 0 {
		_, _ = tx.Exec(ctx, `UPDATE node_attempts SET status='SUCCEEDED',output=$3,finished_at=now() WHERE node_run_id=$1 AND attempt=$2`, runID, attempt, data)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,next_status,payload) VALUES($1,'node.succeeded','node',$2,'SUCCEEDED',jsonb_build_object('port',$3::text))`, executionID, runID, port); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE executions SET status='RUNNING' WHERE id=$1 AND status='WAITING'`, executionID); err != nil {
		return err
	}
	if err := e.propagate(ctx, tx, executionID, nodeID, port, true); err != nil {
		return err
	}
	if err := e.finalizeExecution(ctx, tx, executionID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (e *Engine) propagate(ctx context.Context, tx pgx.Tx, executionID, nodeID, selectedPort string, sourceSucceeded bool) error {
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT v.definition FROM executions e JOIN workflow_versions v ON v.workflow_id=e.workflow_id AND v.version=e.workflow_version WHERE e.id=$1`, executionID).Scan(&raw); err != nil {
		return err
	}
	var def workflow.Definition
	if err := json.Unmarshal(raw, &def); err != nil {
		return err
	}
	for _, edge := range def.Edges {
		if edge.SourceNode != nodeID {
			continue
		}
		selected := sourceSucceeded && (edge.SourcePort == selectedPort || selectedPort == "out" && edge.SourcePort == "out")
		if _, err := tx.Exec(ctx, `INSERT INTO edge_runs(execution_id,edge_id,source_node_id,target_node_id,selected) VALUES($1,$2,$3,$4,$5) ON CONFLICT(execution_id,edge_id) DO NOTHING`, executionID, edge.ID, edge.SourceNode, edge.TargetNode, selected); err != nil {
			return err
		}
		if err := e.evaluateTarget(ctx, tx, executionID, edge.TargetNode, def); err != nil {
			return err
		}
	}
	return nil
}
func (e *Engine) evaluateTarget(ctx context.Context, tx pgx.Tx, executionID, target string, def workflow.Definition) error {
	incoming := []workflow.Edge{}
	for _, edge := range def.Edges {
		if edge.TargetNode == target {
			incoming = append(incoming, edge)
		}
	}
	var count, selected int
	if err := tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE selected) FROM edge_runs WHERE execution_id=$1 AND target_node_id=$2`, executionID, target).Scan(&count, &selected); err != nil {
		return err
	}
	if count < len(incoming) {
		return nil
	}
	var runID, status string
	err := tx.QueryRow(ctx, `SELECT id,status FROM node_runs WHERE execution_id=$1 AND node_id=$2 AND iteration_key=''`, executionID, target).Scan(&runID, &status)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil {
		return nil
	}
	if selected == 0 {
		if err := tx.QueryRow(ctx, `INSERT INTO node_runs(execution_id,node_id,status,finished_at) VALUES($1,$2,'SKIPPED',now()) RETURNING id`, executionID, target).Scan(&runID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,next_status,payload) VALUES($1,'node.skipped','node',$2,'SKIPPED','{}')`, executionID, runID); err != nil {
			return err
		}
		return e.propagate(ctx, tx, executionID, target, "", false)
	}
	input := json.RawMessage(`{}`)
	if err := tx.QueryRow(ctx, `INSERT INTO node_runs(execution_id,node_id,status,input) VALUES($1,$2,'PENDING',$3) RETURNING id`, executionID, target, input).Scan(&runID); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]string{"nodeRunId": runID})
	_, err = tx.Exec(ctx, `INSERT INTO outbox_events(aggregate_type,aggregate_id,event_type,payload) VALUES('node_run',$1,'node.ready',$2)`, runID, payload)
	return err
}

func (e *Engine) finalizeExecution(ctx context.Context, tx pgx.Tx, executionID string) error {
	var remaining, failed int
	if err := tx.QueryRow(ctx, `SELECT count(*) FILTER(WHERE status IN ('PENDING','READY','LEASED','RUNNING','WAITING')),count(*) FILTER(WHERE status IN ('FAILED','TIMED_OUT')) FROM node_runs WHERE execution_id=$1`, executionID).Scan(&remaining, &failed); err != nil {
		return err
	}
	if remaining > 0 {
		return nil
	}
	status := "SUCCEEDED"
	if failed > 0 {
		status = "FAILED"
	}
	_, err := tx.Exec(ctx, `UPDATE executions SET status=$2,finished_at=now(),output=(SELECT output FROM node_runs WHERE execution_id=$1 AND status='SUCCEEDED' ORDER BY finished_at DESC LIMIT 1) WHERE id=$1 AND status NOT IN ('CANCELED','FAILED','SUCCEEDED','TIMED_OUT')`, executionID, status)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,next_status,payload) VALUES($1::uuid,'execution.finished','execution',($1::uuid)::text,$2,'{}')`, executionID, status)
	return err
}

func (e *Engine) fail(ctx context.Context, workerID string, r leasedRun, nodeErr *nodesdk.NodeError) {
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)
	maxAttempts := 3
	if nodeErr.Retryable && r.Attempt < maxAttempts {
		backoff := math.Min(60, math.Pow(2, float64(r.Attempt)))
		jitter := mathrand.Float64() * backoff * .25
		available := time.Now().Add(time.Duration((backoff + jitter) * float64(time.Second)))
		payload, _ := json.Marshal(map[string]string{"nodeRunId": r.ID})
		_, err = tx.Exec(ctx, `UPDATE node_runs SET status='PENDING',error=jsonb_build_object('code',$2::text,'message',$3::text,'retryable',true),lease_owner=NULL,lease_expires_at=NULL,available_at=$4 WHERE id=$1`, r.ID, nodeErr.Code, nodeErr.Message, available)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE node_attempts SET status='FAILED',error_code=$3,error_message=$4,finished_at=now() WHERE node_run_id=$1 AND attempt=$2`, r.ID, r.Attempt, nodeErr.Code, nodeErr.Message)
		}
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO outbox_events(aggregate_type,aggregate_id,event_type,payload,available_at) VALUES('node_run',$1,'node.ready',$2,$3)`, r.ID, payload, available)
		}
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,previous_status,next_status,payload) VALUES($1,'node.retry_scheduled','node',$2,'RUNNING','PENDING',jsonb_build_object('attempt',$3::int,'availableAt',$4::timestamptz))`, r.ExecutionID, r.ID, r.Attempt, available)
		}
	} else {
		_, err = tx.Exec(ctx, `UPDATE node_runs SET status='FAILED',error=jsonb_build_object('code',$2::text,'message',$3::text,'retryable',$4::boolean),lease_owner=NULL,lease_expires_at=NULL,finished_at=now() WHERE id=$1`, r.ID, nodeErr.Code, nodeErr.Message, nodeErr.Retryable)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE node_attempts SET status='FAILED',error_code=$3,error_message=$4,finished_at=now() WHERE node_run_id=$1 AND attempt=$2`, r.ID, r.Attempt, nodeErr.Code, nodeErr.Message)
		}
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE executions SET status='FAILED',error=jsonb_build_object('nodeId',$2::text,'code',$3::text,'message',$4::text),finished_at=now() WHERE id=$1`, r.ExecutionID, r.NodeID, nodeErr.Code, nodeErr.Message)
		}
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO execution_events(execution_id,event_type,target_type,target_id,next_status,payload) VALUES($1,'node.failed','node',$2,'FAILED',jsonb_build_object('code',$3::text,'message',$4::text))`, r.ExecutionID, r.ID, nodeErr.Code, nodeErr.Message)
		}
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		slog.Error("persist node failure", "error", err, "node_run_id", r.ID)
	}
}

func (e *Engine) fireTimers(ctx context.Context) error {
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var timerID, executionID, runID, timerType, nodeID string
	var attempt int
	var output []byte
	err = tx.QueryRow(ctx, `SELECT t.id,t.execution_id,t.node_run_id,t.timer_type,n.node_id,n.attempt,COALESCE(n.output,'{}') FROM durable_timers t JOIN node_runs n ON n.id=t.node_run_id WHERE t.status='pending' AND t.fire_at<=now() ORDER BY t.fire_at FOR UPDATE OF t SKIP LOCKED LIMIT 1`).Scan(&timerID, &executionID, &runID, &timerType, &nodeID, &attempt, &output)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE durable_timers SET status='fired' WHERE id=$1`, timerID); err != nil {
		return err
	}
	if timerType == "approval_timeout" {
		if _, err := tx.Exec(ctx, `UPDATE review_requests SET status='rejected',comment='approval timed out',decided_at=now() WHERE resource_type='execution_node' AND resource_id=$1 AND status='pending'`, runID); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	port := "out"
	if timerType == "approval_timeout" {
		port = "rejected"
	} else if timerType == "callback_timeout" {
		port = "timeout"
	}
	return e.completeRun(ctx, runID, executionID, nodeID, attempt, port, output)
}

func (e *Engine) fireSchedules(ctx context.Context) error {
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id, tenantID, workflowID string
	var interval int
	err = tx.QueryRow(ctx, `SELECT id,tenant_id,workflow_id,interval_seconds FROM schedules WHERE enabled AND next_run_at<=now() ORDER BY next_run_at FOR UPDATE SKIP LOCKED LIMIT 1`).Scan(&id, &tenantID, &workflowID, &interval)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE schedules SET next_run_at=next_run_at+($2||' seconds')::interval WHERE id=$1`, id, strconv.Itoa(interval)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	service := NewService(e.db)
	_, err = service.Create(ctx, tenantID, "", workflowID, "schedule", fmt.Sprintf("schedule:%s:%d", id, time.Now().Unix()/int64(interval)), json.RawMessage(`{}`))
	return err
}

func (e *Engine) ResumeApproval(ctx context.Context, tenantID, reviewID, userID, decision, comment string) error {
	if decision != "approved" && decision != "rejected" {
		return errors.New("invalid decision")
	}
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var runID, executionID, nodeID string
	var attempt int
	var output []byte
	err = tx.QueryRow(ctx, `UPDATE review_requests SET status=$3,comment=$4,assigned_to=$5,decided_at=now() WHERE id=$1 AND tenant_id=$2 AND resource_type='execution_node' AND status='pending' RETURNING resource_id`, reviewID, tenantID, decision, comment, userID).Scan(&runID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("review request is not pending")
	}
	if err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT execution_id,node_id,attempt,COALESCE(output,'{}') FROM node_runs WHERE id=$1 AND status='WAITING'`, runID).Scan(&executionID, &nodeID, &attempt, &output); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE durable_timers SET status='canceled' WHERE node_run_id=$1 AND status='pending'`, runID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	port := "approved"
	if decision == "rejected" {
		port = "rejected"
	}
	return e.completeRun(ctx, runID, executionID, nodeID, attempt, port, output)
}

func (e *Engine) ResumeCallback(ctx context.Context, token string, payload json.RawMessage) error {
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])
	tx, err := e.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var runID, executionID, nodeID string
	var attempt int
	var output []byte
	err = tx.QueryRow(ctx, `UPDATE resume_tokens SET used_at=now() WHERE token_hash=$1 AND used_at IS NULL AND expires_at>now() RETURNING node_run_id,execution_id`, tokenHash).Scan(&runID, &executionID)
	if err != nil {
		return err
	}
	if len(payload) == 0 || !json.Valid(payload) {
		payload = json.RawMessage(`{}`)
	}
	if err := tx.QueryRow(ctx, `UPDATE node_runs SET output=$2 WHERE id=$1 AND status='WAITING' RETURNING node_id,attempt,output`, runID, payload).Scan(&nodeID, &attempt, &output); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE durable_timers SET status='canceled' WHERE node_run_id=$1 AND status='pending'`, runID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return e.completeRun(ctx, runID, executionID, nodeID, attempt, "out", output)
}

func (e *Engine) CreateCallbackToken(ctx context.Context, tenantID, runID string) (string, time.Time, error) {
	var nodeType string
	var expires time.Time
	err := e.db.QueryRow(ctx, `SELECT node->>'type',COALESCE((SELECT fire_at FROM durable_timers WHERE node_run_id=n.id AND status='pending' ORDER BY fire_at LIMIT 1),now()+interval '24 hours') FROM node_runs n JOIN executions e ON e.id=n.execution_id JOIN workflow_versions v ON v.workflow_id=e.workflow_id AND v.version=e.workflow_version CROSS JOIN LATERAL jsonb_array_elements(v.definition->'nodes') node WHERE n.id=$1 AND e.tenant_id=$2 AND n.status='WAITING' AND node->>'id'=n.node_id`, runID, tenantID).Scan(&nodeType, &expires)
	if err != nil {
		return "", time.Time{}, err
	}
	if nodeType != "control.callback" {
		return "", time.Time{}, errors.New("node is not waiting for an external callback")
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}
	token := hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])
	var executionID string
	if err := e.db.QueryRow(ctx, `SELECT execution_id FROM node_runs WHERE id=$1`, runID).Scan(&executionID); err != nil {
		return "", time.Time{}, err
	}
	_, err = e.db.Exec(ctx, `INSERT INTO resume_tokens(token_hash,execution_id,node_run_id,action,expires_at) VALUES($1,$2,$3,'callback',$4) ON CONFLICT(token_hash) DO NOTHING`, hash, executionID, runID, expires)
	return token, expires, err
}
