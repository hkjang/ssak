package audit

import (
	"context"
	"encoding/json"

	"github.com/hkjang/ssak/internal/httpx"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Logger struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Logger { return &Logger{db: db} }

func (l *Logger) Log(ctx context.Context, tenantID, actorID, action, targetType, targetID string, details any) error {
	data, err := json.Marshal(details)
	if err != nil {
		return err
	}
	var actor any = actorID
	if actorID == "" {
		actor = nil
	}
	_, err = l.db.Exec(ctx, `INSERT INTO audit_logs(tenant_id,actor_id,action,target_type,target_id,details,trace_id) VALUES($1,$2,$3,$4,$5,$6,$7)`, tenantID, actor, action, targetType, targetID, data, httpx.TraceID(ctx))
	return err
}
