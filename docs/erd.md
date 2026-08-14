# PostgreSQL ERD

```mermaid
erDiagram
  TENANTS ||--o{ PROJECTS : owns
  TENANTS ||--o{ USERS : contains
  USERS ||--o{ SESSIONS : authenticates
  USERS ||--o{ API_KEYS : rotates
  PROJECTS ||--o{ WORKFLOWS : contains
  WORKFLOWS ||--o{ WORKFLOW_VERSIONS : publishes
  WORKFLOWS ||--o{ EXECUTIONS : runs
  EXECUTIONS ||--o{ NODE_RUNS : contains
  NODE_RUNS ||--o{ NODE_ATTEMPTS : retries
  EXECUTIONS ||--o{ EDGE_RUNS : selects
  EXECUTIONS ||--o{ EXECUTION_EVENTS : emits
  EXECUTIONS ||--o{ DURABLE_TIMERS : waits
  NODE_RUNS ||--o{ RESUME_TOKENS : resumes
  NODE_RUNS ||--o{ PAYLOAD_OBJECTS : stores
  USERS ||--o{ CREDENTIALS : owns
  CREDENTIALS ||--o{ CREDENTIAL_VERSIONS : rotates
  TENANTS ||--o{ REVIEW_REQUESTS : governs
  TENANTS ||--o{ AUDIT_LOGS : audits
  WORKFLOWS ||--o{ WEBHOOK_ENDPOINTS : triggers
  WORKFLOWS ||--o{ SCHEDULES : triggers
```

실제 필드, 체크 제약과 인덱스는 [`internal/db/migrations/001_initial.sql`](../internal/db/migrations/001_initial.sql)이 최종 기준입니다. 모든 실행 관련 테이블은 실행에 고정된 워크플로 버전을 따라가며, `execution_events`와 `audit_logs`는 추가 전용으로 사용합니다.
