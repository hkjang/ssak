CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE tenants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    slug text NOT NULL UNIQUE,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    name text NOT NULL,
    slug text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(tenant_id, slug)
);

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    username text NOT NULL,
    display_name text NOT NULL,
    email text,
    password_hash text,
    oidc_subject text,
    role text NOT NULL DEFAULT 'member' CHECK (role IN ('platform_admin','tenant_admin','designer','operator','viewer','credential_manager','member')),
    active boolean NOT NULL DEFAULT true,
    preferences jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(tenant_id, username),
    UNIQUE(oidc_subject)
);

CREATE TABLE sessions (
    id_hash text PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_expiry_idx ON sessions(expires_at);

CREATE TABLE service_settings (
    key text PRIMARY KEY,
    value jsonb NOT NULL,
    encrypted_value text,
    updated_by uuid REFERENCES users(id),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE roles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid REFERENCES tenants(id),
    name text NOT NULL,
    permissions jsonb NOT NULL DEFAULT '[]'::jsonb,
    system boolean NOT NULL DEFAULT false,
    UNIQUE(tenant_id, name)
);

CREATE TABLE role_bindings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    project_id uuid REFERENCES projects(id),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    UNIQUE(project_id, user_id, role_id)
);

CREATE TABLE api_keys (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    user_id uuid NOT NULL REFERENCES users(id),
    name text NOT NULL,
    prefix text NOT NULL,
    key_hash text NOT NULL UNIQUE,
    permissions jsonb NOT NULL DEFAULT '[]'::jsonb,
    version integer NOT NULL DEFAULT 1,
    expires_at timestamptz,
    last_used_at timestamptz,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE credentials (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    project_id uuid REFERENCES projects(id),
    owner_id uuid NOT NULL REFERENCES users(id),
    name text NOT NULL,
    type text NOT NULL,
    scope text NOT NULL DEFAULT 'personal' CHECK (scope IN ('personal','project','tenant')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','retired','revoked')),
    current_version integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE credential_versions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    credential_id uuid NOT NULL REFERENCES credentials(id) ON DELETE CASCADE,
    version integer NOT NULL,
    encrypted_value text NOT NULL,
    created_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    retired_at timestamptz,
    UNIQUE(credential_id, version)
);

CREATE TABLE workflows (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    project_id uuid NOT NULL REFERENCES projects(id),
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    tags jsonb NOT NULL DEFAULT '[]'::jsonb,
    draft_definition jsonb NOT NULL DEFAULT '{"schemaVersion":"1.0","nodes":[],"edges":[],"settings":{}}'::jsonb,
    draft_etag text NOT NULL DEFAULT encode(gen_random_bytes(16), 'hex'),
    active_version integer,
    enabled boolean NOT NULL DEFAULT false,
    created_by uuid NOT NULL REFERENCES users(id),
    updated_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX workflows_project_idx ON workflows(project_id, updated_at DESC);

CREATE TABLE workflow_versions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id uuid NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    version integer NOT NULL,
    definition jsonb NOT NULL,
    execution_plan jsonb NOT NULL,
    definition_hash text NOT NULL,
    plan_hash text NOT NULL,
    published_by uuid NOT NULL REFERENCES users(id),
    published_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(workflow_id, version)
);

CREATE TABLE executions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    project_id uuid NOT NULL REFERENCES projects(id),
    workflow_id uuid NOT NULL REFERENCES workflows(id),
    workflow_version integer NOT NULL,
    parent_execution_id uuid REFERENCES executions(id),
    status text NOT NULL CHECK (status IN ('QUEUED','RUNNING','WAITING','SUCCEEDED','FAILED','CANCELED','TIMED_OUT')),
    trigger_type text NOT NULL,
    idempotency_key text,
    input jsonb NOT NULL DEFAULT '{}'::jsonb,
    output jsonb,
    error jsonb,
    started_by uuid REFERENCES users(id),
    started_at timestamptz,
    finished_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(tenant_id, idempotency_key)
);
CREATE INDEX executions_search_idx ON executions(project_id, created_at DESC);

CREATE TABLE node_runs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id uuid NOT NULL REFERENCES executions(id) ON DELETE CASCADE,
    node_id text NOT NULL,
    iteration_key text NOT NULL DEFAULT '',
    status text NOT NULL CHECK (status IN ('PENDING','READY','LEASED','RUNNING','WAITING','SUCCEEDED','FAILED','SKIPPED','CANCELED','TIMED_OUT')),
    attempt integer NOT NULL DEFAULT 0,
    input jsonb,
    output jsonb,
    error jsonb,
    lease_owner text,
    lease_expires_at timestamptz,
    available_at timestamptz NOT NULL DEFAULT now(),
    started_at timestamptz,
    finished_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(execution_id, node_id, iteration_key)
);
CREATE INDEX node_runs_ready_idx ON node_runs(status, available_at);

CREATE TABLE node_attempts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    node_run_id uuid NOT NULL REFERENCES node_runs(id) ON DELETE CASCADE,
    attempt integer NOT NULL,
    worker_id text NOT NULL,
    status text NOT NULL,
    input jsonb,
    output jsonb,
    error_code text,
    error_message text,
    started_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    UNIQUE(node_run_id, attempt)
);

CREATE TABLE payload_objects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    execution_id uuid NOT NULL REFERENCES executions(id) ON DELETE CASCADE,
    node_run_id uuid NOT NULL REFERENCES node_runs(id) ON DELETE CASCADE,
    content_type text NOT NULL DEFAULT 'application/json',
    size_bytes bigint NOT NULL,
    checksum text NOT NULL,
    data bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE edge_runs (
    execution_id uuid NOT NULL REFERENCES executions(id) ON DELETE CASCADE,
    edge_id text NOT NULL,
    source_node_id text NOT NULL,
    target_node_id text NOT NULL,
    selected boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(execution_id, edge_id)
);

CREATE TABLE execution_events (
    id bigserial PRIMARY KEY,
    execution_id uuid NOT NULL REFERENCES executions(id) ON DELETE CASCADE,
    event_type text NOT NULL,
    target_type text NOT NULL,
    target_id text NOT NULL,
    previous_status text,
    next_status text,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX execution_events_stream_idx ON execution_events(execution_id, id);

CREATE TABLE outbox_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type text NOT NULL,
    aggregate_id text NOT NULL,
    event_type text NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','processing','published','failed')),
    attempts integer NOT NULL DEFAULT 0,
    available_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outbox_pending_idx ON outbox_events(status, available_at);

CREATE TABLE durable_timers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id uuid NOT NULL REFERENCES executions(id) ON DELETE CASCADE,
    node_run_id uuid REFERENCES node_runs(id) ON DELETE CASCADE,
    timer_type text NOT NULL,
    fire_at timestamptz NOT NULL,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','processing','fired','canceled')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX durable_timers_due_idx ON durable_timers(status, fire_at);

CREATE TABLE resume_tokens (
    token_hash text PRIMARY KEY,
    execution_id uuid NOT NULL REFERENCES executions(id) ON DELETE CASCADE,
    node_run_id uuid NOT NULL REFERENCES node_runs(id) ON DELETE CASCADE,
    action text NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    used_by uuid REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE review_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    resource_type text NOT NULL,
    resource_id uuid NOT NULL,
    requested_by uuid REFERENCES users(id),
    assigned_to uuid REFERENCES users(id),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','canceled')),
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    comment text,
    decided_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
    id bigserial PRIMARY KEY,
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    actor_id uuid REFERENCES users(id),
    action text NOT NULL,
    target_type text NOT NULL,
    target_id text,
    details jsonb NOT NULL DEFAULT '{}'::jsonb,
    trace_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_tenant_idx ON audit_logs(tenant_id, created_at DESC);

CREATE TABLE idempotency_records (
    scope text NOT NULL,
    key text NOT NULL,
    request_hash text NOT NULL,
    response_status integer,
    response_body jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    PRIMARY KEY(scope, key)
);

CREATE TABLE webhook_endpoints (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    workflow_id uuid NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    endpoint_key text NOT NULL UNIQUE,
    encrypted_secret text,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE schedules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    workflow_id uuid NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    interval_seconds integer NOT NULL CHECK (interval_seconds >= 10),
    next_run_at timestamptz NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX schedules_due_idx ON schedules(enabled, next_run_at);
