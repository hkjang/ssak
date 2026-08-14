# ssak API & MCP 연동 가이드

`ssak`은 REST API, Server-Sent Events(SSE) 실시간 이벤트 스트림, 그리고 LLM/AI 에이전트를 위한 Model Context Protocol(MCP) 표준을 공식 지원합니다.

---

## 1. 인증 및 요청 헤더

모든 REST API 및 MCP 요청은 세션 쿠키 또는 Bearer API 키를 사용합니다.

```http
Authorization: Bearer ssak_xxxxxxxxxxxxxxxxxxxxxxxxxxxx
Content-Type: application/json
X-SSAK-Request: 1
```

---

## 2. 핵심 REST API 엔드포인트

### 2.1 워크플로 관리
- `GET /api/v1/workflows/`: 워크플로 목록 조회
- `POST /api/v1/workflows/`: 새 워크플로 생성
- `GET /api/v1/workflows/{id}`: 워크플로 상세 및 초안 조회
- `PUT /api/v1/workflows/{id}/draft`: 초안 업데이트 (`If-Match: "{etag}"` 필수)
- `POST /api/v1/workflows/{id}/draft/validate`: 초안 유효성 검증
- `POST /api/v1/workflows/{id}/versions`: 새 불변 버전 게시
- `POST /api/v1/workflows/{id}/versions/{v}:activate`: 특정 버전 활성화

### 2.2 실행 및 모니터링
- `POST /api/v1/executions/`: 워크플로 실행 시작
  ```json
  {
    "workflowId": "7cd4edce-a686-4c8b-b077-43d23d6a3a77",
    "input": {
      "orderId": "ORD-2026-901",
      "amount": 350000
    }
  }
  ```
- `GET /api/v1/executions/`: 실행 이력 목록 조회
- `GET /api/v1/executions/{id}`: 실행 상세 및 전체 요약
- `GET /api/v1/executions/{id}/node-runs`: 노드별 실행 상태 및 I/O 목록
- `POST /api/v1/executions/{id}:cancel`: 실행 취소
- `POST /api/v1/executions/{id}:retry`: 실패 지점 재시도

### 2.3 실시간 SSE 스트림
- `GET /api/v1/executions/{id}/events`: 실행 상태 변경 실시간 스트리밍
  - 이벤트 유형: `node.running`, `node.succeeded`, `node.failed`, `node.waiting`, `execution.finished`
  - 연결 재시도 시 `Last-Event-ID` 헤더 지원

---

## 3. Model Context Protocol (MCP) 연동

`ssak`은 AI Agent와 자동화 파이프라인의 직접 연동을 위해 Streamable HTTP JSON-RPC MCP를 제공합니다.

- **엔드포인트**: `POST /mcp`
- **프로토콜 버전**: `2025-06-18`

### 3.1 MCP 도구 목록

| 도구명 | 필요한 권한 | 설명 |
| :--- | :--- | :--- |
| `list_workflows` | `workflow:read` | 실행 가능한 활성 워크플로 목록 반환 |
| `run_workflow` | `execution:run` | 워크플로 ID와 파라미터를 전달하여 실행 시작 |
| `get_execution` | `execution:read` | 실행 ID의 상태와 각 노드 결과 조회 |

### 3.2 호출 예시 (JSON-RPC)

```bash
curl -X POST http://127.0.0.1:8080/mcp \
  -H "Authorization: Bearer ssak_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "run_workflow",
      "arguments": {
        "workflowId": "7cd4edce-a686-4c8b-b077-43d23d6a3a77",
        "input": { "orderId": "ORD-100" }
      }
    }
  }'
```

---

## 4. 운영 및 진단 엔드포인트

| 경로 | 메서드 | 설명 |
| :--- | :--- | :--- |
| `/healthz` | GET | 애플리케이션 프로세스 활성 상태 (Liveness) |
| `/readyz` | GET | PostgreSQL 및 의존성 준비 상태 (Readiness) |
| `/metrics` | GET | Prometheus 지표 (실행 수, 아웃박스 지연, 타이머 지표) |
| `/openapi.yaml` | GET | OpenAPI 3.0 공식 스펙 정의 파일 |
