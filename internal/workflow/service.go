package workflow

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hkjang/ssak/internal/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db       *pgxpool.Pool
	compiler Compiler
}

type Compiler interface {
	Compile(Definition) ValidationResult
}

func NewService(db *pgxpool.Pool, c Compiler) *Service {
	return &Service{db: db, compiler: c}
}

type Summary struct {
	ID                  string          `json:"id"`
	ProjectID           string          `json:"projectId"`
	Name                string          `json:"name"`
	Description         string          `json:"description"`
	Tags                json.RawMessage `json:"tags"`
	ActiveVersion       *int            `json:"activeVersion"`
	Enabled             bool            `json:"enabled"`
	UpdatedAt           time.Time       `json:"updatedAt"`
	LastExecutionStatus *string         `json:"lastExecutionStatus,omitempty"`
}
type Detail struct {
	Summary
	Draft     Definition `json:"draft"`
	ETag      string     `json:"etag"`
	CreatedAt time.Time  `json:"createdAt"`
}
type Version struct {
	Version        int       `json:"version"`
	DefinitionHash string    `json:"definitionHash"`
	PlanHash       string    `json:"planHash"`
	PublishedBy    string    `json:"publishedBy"`
	PublishedAt    time.Time `json:"publishedAt"`
}

func (s *Service) List(ctx context.Context, tenantID string) ([]Summary, error) {
	rows, err := s.db.Query(ctx, `SELECT w.id,w.project_id,w.name,w.description,w.tags,w.active_version,w.enabled,w.updated_at,(SELECT e.status FROM executions e WHERE e.workflow_id=w.id ORDER BY e.created_at DESC LIMIT 1) FROM workflows w WHERE w.tenant_id=$1 ORDER BY w.updated_at DESC LIMIT 200`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Summary{}
	for rows.Next() {
		var x Summary
		if err := rows.Scan(&x.ID, &x.ProjectID, &x.Name, &x.Description, &x.Tags, &x.ActiveVersion, &x.Enabled, &x.UpdatedAt, &x.LastExecutionStatus); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}

func (s *Service) Get(ctx context.Context, tenantID, id string) (Detail, error) {
	var d Detail
	var raw []byte
	err := s.db.QueryRow(ctx, `SELECT id,project_id,name,description,tags,active_version,enabled,updated_at,draft_definition,draft_etag,created_at FROM workflows WHERE id=$1 AND tenant_id=$2`, id, tenantID).Scan(&d.ID, &d.ProjectID, &d.Name, &d.Description, &d.Tags, &d.ActiveVersion, &d.Enabled, &d.UpdatedAt, &raw, &d.ETag, &d.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, httpx.ErrNotFound
	}
	if err != nil {
		return Detail{}, err
	}
	if err := json.Unmarshal(raw, &d.Draft); err != nil {
		return Detail{}, err
	}
	return d, nil
}

func (s *Service) Create(ctx context.Context, tenantID, userID, name, description string) (Detail, error) {
	var projectID string
	if err := s.db.QueryRow(ctx, `SELECT id FROM projects WHERE tenant_id=$1 ORDER BY created_at LIMIT 1`, tenantID).Scan(&projectID); err != nil {
		return Detail{}, err
	}
	def := Definition{SchemaVersion: "1.0", Name: name, Settings: Settings{TimeoutSeconds: 3600, Concurrency: 10, ErrorPolicy: "fail"}, Nodes: []Node{}, Edges: []Edge{}}
	data, _ := json.Marshal(def)
	var id string
	err := s.db.QueryRow(ctx, `INSERT INTO workflows(tenant_id,project_id,name,description,draft_definition,created_by,updated_by) VALUES($1,$2,$3,$4,$5,$6,$6) RETURNING id`, tenantID, projectID, name, description, data, userID).Scan(&id)
	if err != nil {
		return Detail{}, err
	}
	return s.Get(ctx, tenantID, id)
}

func (s *Service) UpdateDraft(ctx context.Context, tenantID, userID, id, etag string, def Definition) (Detail, error) {
	data, err := json.Marshal(def)
	if err != nil {
		return Detail{}, err
	}
	var newETag string
	err = s.db.QueryRow(ctx, `UPDATE workflows SET draft_definition=$1,draft_etag=encode(gen_random_bytes(16),'hex'),updated_by=$2,updated_at=now() WHERE id=$3 AND tenant_id=$4 AND draft_etag=$5 RETURNING draft_etag`, data, userID, id, tenantID, etag).Scan(&newETag)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		_ = s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM workflows WHERE id=$1 AND tenant_id=$2)`, id, tenantID).Scan(&exists)
		if exists {
			return Detail{}, ErrConflict
		}
		return Detail{}, httpx.ErrNotFound
	}
	if err != nil {
		return Detail{}, err
	}
	return s.Get(ctx, tenantID, id)
}

var ErrConflict = errors.New("draft conflict")

func (s *Service) Validate(ctx context.Context, tenantID, id string) (ValidationResult, error) {
	d, err := s.Get(ctx, tenantID, id)
	if err != nil {
		return ValidationResult{}, err
	}
	return s.compiler.Compile(d.Draft), nil
}

func (s *Service) Publish(ctx context.Context, tenantID, userID, id, expectedETag string) (Version, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Version{}, err
	}
	defer tx.Rollback(ctx)
	var raw []byte
	var etag string
	if err := tx.QueryRow(ctx, `SELECT draft_definition,draft_etag FROM workflows WHERE id=$1 AND tenant_id=$2 FOR UPDATE`, id, tenantID).Scan(&raw, &etag); errors.Is(err, pgx.ErrNoRows) {
		return Version{}, httpx.ErrNotFound
	} else if err != nil {
		return Version{}, err
	}
	if expectedETag != "" && etag != expectedETag {
		return Version{}, ErrConflict
	}
	var def Definition
	if err := json.Unmarshal(raw, &def); err != nil {
		return Version{}, err
	}
	result := s.compiler.Compile(def)
	if !result.Valid {
		return Version{}, &ValidationFailure{Result: result}
	}
	definitionHash, err := hash(def)
	if err != nil {
		return Version{}, err
	}
	planHash, err := hash(result.Plan)
	if err != nil {
		return Version{}, err
	}
	planData, _ := json.Marshal(result.Plan)
	var version Version
	err = tx.QueryRow(ctx, `INSERT INTO workflow_versions(workflow_id,version,definition,execution_plan,definition_hash,plan_hash,published_by) SELECT $1,COALESCE(MAX(version),0)+1,$2,$3,$4,$5,$6 FROM workflow_versions WHERE workflow_id=$1 RETURNING version,definition_hash,plan_hash,published_by,published_at`, id, raw, planData, definitionHash, planHash, userID).Scan(&version.Version, &version.DefinitionHash, &version.PlanHash, &version.PublishedBy, &version.PublishedAt)
	if err != nil {
		return Version{}, fmt.Errorf("publish workflow: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Version{}, err
	}
	return version, nil
}

func hash(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

type ValidationFailure struct{ Result ValidationResult }

func (e *ValidationFailure) Error() string { return "workflow validation failed" }

func (s *Service) Versions(ctx context.Context, tenantID, id string) ([]Version, error) {
	rows, err := s.db.Query(ctx, `SELECT v.version,v.definition_hash,v.plan_hash,v.published_by,v.published_at FROM workflow_versions v JOIN workflows w ON w.id=v.workflow_id WHERE v.workflow_id=$1 AND w.tenant_id=$2 ORDER BY v.version DESC`, id, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Version{}
	for rows.Next() {
		var v Version
		if err := rows.Scan(&v.Version, &v.DefinitionHash, &v.PlanHash, &v.PublishedBy, &v.PublishedAt); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

func (s *Service) Activate(ctx context.Context, tenantID, id string, version int) error {
	tag, err := s.db.Exec(ctx, `UPDATE workflows SET active_version=$1,enabled=true,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND EXISTS(SELECT 1 FROM workflow_versions WHERE workflow_id=$2 AND version=$1)`, version, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return nil
}
func (s *Service) Disable(ctx context.Context, tenantID, id string) error {
	tag, err := s.db.Exec(ctx, `UPDATE workflows SET enabled=false,updated_at=now() WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return nil
}
func (s *Service) Delete(ctx context.Context, tenantID, id string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM workflows WHERE id=$1 AND tenant_id=$2 AND NOT EXISTS(SELECT 1 FROM executions WHERE workflow_id=$1)`, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return nil
}
