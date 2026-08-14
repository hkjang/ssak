CREATE TABLE IF NOT EXISTS payload_objects (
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
CREATE INDEX IF NOT EXISTS payload_objects_execution_idx ON payload_objects(execution_id, created_at);
