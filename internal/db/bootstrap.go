package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func Bootstrap(ctx context.Context, pool *pgxpool.Pool, username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var tenantID, userID string
	if err := tx.QueryRow(ctx, `INSERT INTO tenants(name,slug) VALUES('SSAK','default') ON CONFLICT(slug) DO UPDATE SET updated_at=now() RETURNING id`).Scan(&tenantID); err != nil {
		return fmt.Errorf("bootstrap tenant: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO projects(tenant_id,name,slug) VALUES($1,'Default','default') ON CONFLICT(tenant_id,slug) DO NOTHING`, tenantID); err != nil {
		return fmt.Errorf("bootstrap project: %w", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO users(tenant_id,username,display_name,password_hash,role)
		VALUES($1,$2,$2,$3,'platform_admin')
		ON CONFLICT(tenant_id,username) DO UPDATE SET
		  password_hash=CASE WHEN users.password_hash IS NULL THEN EXCLUDED.password_hash ELSE users.password_hash END,
		  role='platform_admin', active=true, updated_at=now()
		RETURNING id`, tenantID, username, string(hash)).Scan(&userID); err != nil {
		return fmt.Errorf("bootstrap admin: %w", err)
	}
	defaultPermissions := `["workflow:read","workflow:write","workflow:publish","execution:read","execution:run","execution:cancel","credential:use","credential:manage","settings:manage","users:manage","audit:read","keys:manage"]`
	if _, err := tx.Exec(ctx, `
		INSERT INTO roles(tenant_id,name,permissions,system)
		SELECT NULL,'platform_admin',$1::jsonb,true
		WHERE NOT EXISTS (
			SELECT 1 FROM roles WHERE tenant_id IS NULL AND name='platform_admin'
		)`, defaultPermissions); err != nil {
		return fmt.Errorf("bootstrap role: %w", err)
	}
	return tx.Commit(ctx)
}
