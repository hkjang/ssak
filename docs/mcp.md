# MCP 연결

엔드포인트는 `POST /mcp`이며 MCP Streamable HTTP의 세션 없는 JSON-RPC 요청을 받습니다. 인증은 REST API와 동일합니다.

```http
Authorization: Bearer ssak_xxxxxxxxx
Content-Type: application/json
```

```json
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"internal-agent","version":"1.0"}}}
```

제공 도구:

| 도구 | 필요한 권한 | 설명 |
| --- | --- | --- |
| `list_workflows` | `workflow:read` | 접근 가능한 워크플로 목록 |
| `run_workflow` | `execution:run` | 활성 버전 실행 |
| `get_execution` | `execution:read` | 실행과 노드 상태 조회 |

API 키 소유 사용자가 플랫폼 관리자여도 MCP는 그 키에 명시된 권한을 넘을 수 없습니다.
