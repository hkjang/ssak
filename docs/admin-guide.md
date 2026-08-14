# ssak 관리자 운영 가이드 (Admin Guide)

본 문서는 `ssak` 플랫폼의 시스템 관리자(`platform_admin`, `tenant_admin`)를 위한 운영, 보안, 인증 연동 및 튜닝 가이드입니다.

---

## 1. 초기 부트스트랩 및 환경변수

`ssak`은 오프라인 및 사내망 환경에 최적화되어 오직 **4개의 필수 환경변수**만으로 전체 서비스를 기동합니다.

```bash
POSTGRES_DSN='postgres://ssak:password@postgres:5432/ssak?sslmode=disable'
BOOTSTRAP_ADMIN='admin'
BOOTSTRAP_ADMIN_PASSWORD='StrongPassword123!'  # 12자 이상
ENCRYPTION_KEY='01234567890123456789012345678901'  # 32자 이상
```

> [!CAUTION]
> `ENCRYPTION_KEY`는 자격증명 및 OIDC/AI 비밀값을 AES-256-GCM으로 암호화하는 마스터 키입니다. 이 값을 유실하거나 변경하면 기저장된 암호화 데이터를 복호화할 수 없습니다.

---

## 2. Keycloak OIDC SSO 연동 가이드

1. **서비스 기본 URL 설정**: `서비스 관리자 → 서비스 설정 → 일반`에서 서비스 Base URL(예: `https://ssak.internal.company.net`)을 등록합니다.
2. **Keycloak Client 생성**:
   - Client ID: `ssak-app`
   - Access Type: `confidential`
   - Valid Redirect URIs: `https://ssak.internal.company.net/auth/oidc/callback`
3. **ssak OIDC 설정 등록**:
   - `서비스 설정 → Keycloak OIDC` 탭으로 이동합니다.
   - Issuer URL: `https://keycloak.company.net/realms/corp`
   - Client ID & Client Secret 입력 후 저장합니다.
   - OIDC 활성화 토글을 켭니다.
4. **관리자 그룹 매핑**: Keycloak의 관리자 그룹명(예: `devops-leads`)을 지정하면 해당 그룹 클레임을 가진 로그인 사용자가 자동으로 `tenant_admin` 권한을 부여받습니다.

---

## 3. 역할 기반 권한 모델 (RBAC)

| 역할 (Role) | 설명 | 주요 허용 권한 |
| :--- | :--- | :--- |
| `platform_admin` | 시스템 최고 관리자 | 모든 설정, 사용자 관리, 시스템 상태 점검, 전체 워크플로 제어 |
| `tenant_admin` | 조직 관리자 | 조직 내 사용자 관리, 공유 자격증명 승인, 워크플로 관리 |
| `designer` | 워크플로 설계자 | 워크플로 생성, 편집, 초안 저장, 게시 요청 |
| `operator` | 운영자 | 워크플로 수동 실행, 모니터링, 재시도, 실행 취소 |
| `credential_manager` | 보안 담당자 | 자격증명 등록, 키 회전, 권한 범위 관리 |
| `viewer` | 읽기 전용 사용자 | 대시보드, 워크플로, 실행 상태 조회만 허용 |
| `member` | 기본 사내 사용자 | 개인 워크플로 및 개인 API 키 사용 |

---

## 4. 보안 및 불변 감사 정책

- **불변 감사 로그**: `서비스 관리자 → 감사 로그`에서 모든 관리 작업, 설정 변경, 키 회전 이력을 추적할 수 있습니다.
- **Trace ID 추적**: 각 감사 이벤트는 고유한 Trace ID와 바인딩되어 애플리케이션 로그와 상호 교차 검증이 가능합니다.
- **SSR-Safe HTTP 노드**: HTTP 요청 노드는 사내망 보안을 위해 Loopback(`127.0.0.1`), Link-Local(`169.254.x.x`), 클라우드 메타데이터 IP 접근을 기본 차단합니다.

---

## 5. 시스템 상태 진단 및 성능 지표

`서비스 관리자 → 시스템 상태`에서 다음 4대 핵심 지표를 모니터링합니다.

1. **PostgreSQL 상태**: 커넥션 풀 건강성 및 응답 속도
2. **READY 노드 실행 큐**: 워커에 의해 즉시 처리 대기 중인 노드 수
3. **대기(WAITING) 노드**: 내구 타이머, 승인 또는 콜백을 기다리는 노드 수
4. **미발행 아웃박스(Pending Outbox)**: 트랜잭셔널 아웃박스 큐 적체 여부 점검
5. **기한 초과 타이머(Overdue Timers)**: 예정 시각이 지났으나 처리되지 않은 타이머 여부

운영 프로메테우스 지표는 `GET /metrics` 엔드포인트를 통해 Scrape할 수 있습니다.
