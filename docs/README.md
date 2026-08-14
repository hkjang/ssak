# ssak 공식 문서 허브 (Documentation Hub)

`ssak`은 Go와 React로 구축된 **엔터프라이즈 사내망용 내구성 자동화 플로우 시스템(Durable Workflow Automation Platform)**입니다.  
프로세스가 비정상 종료되거나 재시작되어도 PostgreSQL 트랜잭셔널 아웃박스, 작업 리스, 내구 타이머를 통해 무중단으로 실행 상태를 이어갑니다.

---

## 📚 공식 기술 문서 (PDF 다운로드 & 바로보기)

> [!TIP]
> 모든 문서는 인쇄 및 가독성에 최적화된 **PDF 문서**로 제공됩니다. 필요에 따라 개별 PDF 또는 종합 완본 매뉴얼을 다운로드하실 수 있습니다.

### 🌟 종합 완본
- 📕 **[ssak 종합 기술 매뉴얼 완본 (Complete Manual PDF)](ssak_complete_manual.pdf)**: 모든 아키텍처, 기능, 운영, API 가이드가 통합된 종합 기술 문서 (A4 인쇄용)
- 🎬 **[3분 서비스 소개 및 전체 기능 시연 영상 (MP4)](ssak_overview.mp4)**: 전 메뉴 기능과 CRU 실무 동작 1080p FHD 시연 영상

### 1. 사용자 및 기능 가이드
- 📄 **[기능 및 화면 가이드 (PDF)](ssak_features_guide.pdf)** (`docs/ssak_features_guide.pdf`) · [MD](features.md)
  - 14개 전체 메뉴별 실제 구동 화면 캡처 및 세부 CRU 기능 명세
- 📄 **[사용자 실무 가이드 (PDF)](ssak_user_guide.pdf)** (`docs/ssak_user_guide.pdf`) · [MD](user-guide.md)
  - 비주얼 워크플로 작성, 노드 카탈로그, 실행 모니터링 및 재시도 방법

### 2. 아키텍처 및 시스템 설계
- 📄 **[실행 아키텍처 및 불변 조건 (PDF)](ssak_architecture.pdf)** (`docs/ssak_architecture.pdf`) · [MD](architecture.md)
  - 트랜잭셔널 아웃박스, 노드 생명주기, 분산 리스 및 내구 타이머 불변 조건
- 📄 **[데이터베이스 ERD (Markdown)](erd.md)**
  - PostgreSQL 스키마 및 테이블 관계도

### 3. 관리자 및 운영 가이드
- 📄 **[관리자 운영 가이드 (PDF)](ssak_admin_guide.pdf)** (`docs/ssak_admin_guide.pdf`) · [MD](admin-guide.md)
  - 4대 환경변수 부트스트랩, Keycloak OIDC SSO 연동, RBAC 권한, 불변 감사 로그
- 📄 **[시스템 상태 및 지표 진단](admin-guide.md#5-시스템-상태-진단-및-성능-지표)**
  - PostgreSQL 큐 적체량 및 프로메테우스 지표 모니터링

### 4. API & AI / MCP 연동
- 📄 **[API & MCP 연동 가이드 (PDF)](ssak_api_guide.pdf)** (`docs/ssak_api_guide.pdf`) · [MD](api-guide.md)
  - REST API 계약, SSE 실시간 스트림, Model Context Protocol(MCP) 도구 연동
- 📄 **[MCP 상세 규격 (Markdown)](mcp.md)**
  - JSON-RPC 기반 AI 에이전트 도구 호출 규격

---

## 🚀 빠른 시작 (Quick Start)

```bash
# 1. 패키지 이미지 로드
docker load < ssak-v0.1.0.tar.gz

# 2. 필수 환경변수 4개로 컨테이너 실행
docker run -d --name ssak --restart unless-stopped \
  -p 8080:8080 \
  -e POSTGRES_DSN='postgres://ssak:password@postgres.internal:5432/ssak?sslmode=require' \
  -e BOOTSTRAP_ADMIN='admin' \
  -e BOOTSTRAP_ADMIN_PASSWORD='your-strong-password-12char' \
  -e ENCRYPTION_KEY='your-32-char-random-encryption-key' \
  ssak:v0.1.0
```

접속 주소: `http://localhost:8080` (기본 관리자 계정: `admin`)
