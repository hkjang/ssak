# ssak

`ssak`은 Go와 React로 만든 사내망용 내구성 자동화 플로우 서비스입니다. 게시된 워크플로 버전과 실행 상태를 PostgreSQL에 고정하고, 트랜잭셔널 아웃박스·작업 리스·내구 타이머로 프로세스 재시작 뒤에도 실행을 이어갑니다.

## 실행

필수 환경변수는 정확히 네 개입니다. 나머지 운영 설정은 로그인 후 **서비스 관리자 → 서비스 설정**에서 변경합니다.

```text
POSTGRES_DSN
BOOTSTRAP_ADMIN
BOOTSTRAP_ADMIN_PASSWORD
ENCRYPTION_KEY
```

`BOOTSTRAP_ADMIN_PASSWORD`는 12자 이상, `ENCRYPTION_KEY`는 32자 이상이어야 합니다. `ENCRYPTION_KEY`를 잃거나 임의로 바꾸면 저장된 OIDC/AI 비밀값과 자격증명을 복호화할 수 없습니다.

```bash
docker load < ssak-v0.1.0.tar.gz
docker run -d --name ssak --restart unless-stopped \
  -p 8080:8080 \
  -e POSTGRES_DSN='postgres://ssak:password@postgres.internal:5432/ssak?sslmode=require' \
  -e BOOTSTRAP_ADMIN='admin' \
  -e BOOTSTRAP_ADMIN_PASSWORD='replace-with-a-strong-password' \
  -e ENCRYPTION_KEY='replace-with-at-least-32-random-characters' \
  ssak:v0.1.0
```

첫 기동 시 스키마 마이그레이션과 부트스트랩 관리자 생성이 자동 실행됩니다. 컨테이너는 비루트 UID `10001`, 읽기 전용으로 운영할 수 있으며 애플리케이션 데이터는 모두 외부 PostgreSQL에 저장됩니다.

## Keycloak OIDC

1. 관리자 설정에서 서비스 기본 URL을 입력합니다.
2. Keycloak 클라이언트의 Valid redirect URI에 `{기본 URL}/auth/oidc/callback`을 추가합니다.
3. Issuer URL(예: `https://keycloak.internal/realms/company`), Client ID, Client Secret을 입력하고 OIDC를 활성화합니다.
4. 선택적으로 관리자 그룹명을 지정하면 해당 그룹 클레임 사용자가 조직 관리자로 매핑됩니다.

Issuer의 Discovery 문서를 이용하므로 인증/토큰/JWKS URL을 각각 입력할 필요가 없습니다. Client Secret은 AES-256-GCM으로 암호화되며 API에 다시 노출되지 않습니다.

## UI 구성

- MUI: 접근성, 관리형 테이블/폼, 일관된 테마를 위한 기본 UI 프레임워크
- React Flow: 노드·포트·엣지 편집과 미니맵
- TanStack Query: API 캐시와 실행 상태 재조회
- React Router: URL 기반 메뉴 상태 보존. 화면을 새로고침해도 같은 메뉴가 복원됩니다.

본문 기본 크기는 16px이며 관리자 메뉴 스크롤바는 어두운 내비게이션 테마에 맞춰 별도 스타일을 적용했습니다. 로그인 화면과 프로필 컨텍스트 메뉴에서 빌드 버전을 확인할 수 있습니다.

## 보안과 키 체계

- 세션 쿠키 또는 `Authorization: Bearer ssak_...` API 키 인증
- API 키별 변경 가능한 최소 권한 목록과 즉시 회전/폐기
- 개인·프로젝트·조직 자격증명 범위, 버전 회전, 원문 재조회 금지
- `ENCRYPTION_KEY`에서 파생한 AES-256-GCM 봉투 저장과 컨텍스트 바인딩
- 관리자 정책이 켜진 경우 워크플로 게시 및 공유 키 범위 변경 승인
- 감사 로그, CSRF 요청 마커, OIDC nonce/state/PKCE, 웹훅 HMAC 검증
- HTTP 노드의 loopback/link-local/metadata 목적지 차단

## AI

관리자 설정에서 OpenAI 호환 Base URL, 모델, API 키, 시스템 프롬프트와 최대 토큰을 지정합니다. 최대 토큰 설정은 `262144`(256K)까지 허용합니다. 사용자 AI 호출과 워크플로 AI 노드는 `stream: true`를 기본으로 사용합니다.

## API와 MCP

- OpenAPI: [`api/openapi.yaml`](api/openapi.yaml), 실행 중 `/openapi.yaml`
- MCP Streamable HTTP(JSON-RPC): `POST /mcp`
- MCP 도구: `list_workflows`, `run_workflow`, `get_execution`
- SSE: `GET /api/v1/executions/{id}/events`, `Last-Event-ID` 재연결 지원
- Prometheus 지표: `GET /metrics`

MCP도 동일한 세션 또는 API 키를 사용하며, API 키 권한 범위를 서버에서 다시 확인합니다.

## 개발과 검증

```bash
make web
make test
make build VERSION=0.1.0
make docker VERSION=0.1.0
make image-archive VERSION=0.1.0
```

이미지는 `ssak:v버전`, 오프라인 파일은 `ssak-v버전.tar.gz`로 생성됩니다. Git 태그 `v버전`을 푸시하면 GitHub Actions가 동일한 이름으로 이미지를 만들고 Docker save 형식의 gzip 파일만 GitHub Release 자산으로 첨부합니다.

## 운영 엔드포인트

| 경로 | 용도 |
| --- | --- |
| `/healthz` | 프로세스 상태 |
| `/readyz` | PostgreSQL 준비 상태 |
| `/metrics` | 실행/아웃박스/타이머 지표 |
| `/openapi.yaml` | API 계약 |

상세 상태 모델과 장애 복구 기준은 [`docs/architecture.md`](docs/architecture.md)를 참고하세요.
