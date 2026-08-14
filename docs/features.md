# ssak 기능 및 화면 가이드

`ssak`은 사내망 및 엔터프라이즈 환경을 위한 **내구성 자동화 플로우(Durable Workflow Automation) 서비스**입니다.  
본 문서는 `ssak`의 모든 메뉴와 핵심 기능, CRU(Create · Read · Update) 동작 흐름을 실제 구동 화면 캡처와 함께 상세히 안내합니다.

---

## 목차
1. [로그인 화면 (인증 & 보안)](#1-로그인-화면-인증--보안)
2. [통합 대시보드](#2-통합-대시보드)
3. [워크플로 관리 (Workflows CRU)](#3-워크플로-관리-workflows-cru)
4. [비주얼 워크플로 편집기 (Workflow Editor)](#4-비주얼-워크플로-편집기-workflow-editor)
5. [실행 모니터링 & 노드 상세 (Executions)](#5-실행-모니터링--노드-상세-executions)
6. [암호화 자격증명 관리 (Credentials CRU & Rotation)](#6-암호화-자격증명-관리-credentials-cru--rotation)
7. [검토 및 승인 대기열 (Reviews & Approvals)](#7-검토-및-승인-대기열-reviews--approvals)
8. [AI 플레이그라운드 (AI Playground)](#8-ai-플레이그라운드-ai-playground)
9. [개인화 설정 (Personal Preferences)](#9-개인화-설정-personal-preferences)
10. [개인 API 키 관리 (API Keys CRU & Scope)](#10-개인-api-키-관리-api-keys-cru--scope)
11. [서비스 설정 (Admin Settings)](#11-서비스-설정-admin-settings)
12. [사용자 및 역할 관리 (Admin Users CRU)](#12-사용자-및-역할-관리-admin-users-cru)
13. [불변 감사 로그 (Admin Audit Trail)](#13-불변-감사-로그-admin-audit-trail)
14. [시스템 상태 진단 (Admin System Status)](#14-시스템-상태-진단-admin-system-status)

---

## 1. 로그인 화면 (인증 & 보안)

`ssak`은 사내 로컬 계정 로그인과 Keycloak OIDC SSO를 모두 지원합니다.  
로그인 화면 하단에서 현재 서비스 빌드 버전을 즉시 확인할 수 있습니다.

![로그인 화면](./screenshots/01_login.png)

- **로컬 부트스트랩 로그인**: 환경변수로 지정된 관리자 계정 로그인 지원
- **Keycloak OIDC 연동**: Single Sign-On 및 조직 권한 자동 매핑
- **보안 세션 관리**: HttpOnly 쿠키 기반 인증 및 세션 만료 보호

---

## 2. 통합 대시보드

서비스 진입 시 전체 워크플로 현황, 실행 상태(실행 중, 최근 성공, 실패/확인 필요), 최근 실행 내역 및 활성 워크플로 목록을 실시간 카드로 제공합니다.

![통합 대시보드](./screenshots/02_dashboard.png)

- **핵심 KPI 지표 카드**: 전체 워크플로 수, 실행 중인 인스턴스, 성공/실패율 한눈에 파악
- **최근 실행 피드**: 실시간 실행 상태와 타임스탬프 표시 및 원클릭 상세 이동
- **활성 워크플로 위젯**: 현재 프로덕션에 배포되어 동작 중인 버전 상태 확인

---

## 3. 워크플로 관리 (Workflows CRU)

등록된 전체 워크플로 목록을 조회하고, 새 파이프라인 생성 및 편집기로 진입할 수 있는 메인 목록 화면입니다.

![워크플로 목록](./screenshots/03_workflows_list.png)

- **생성(Create)**: `새 워크플로` 다이얼로그를 통해 워크플로 이름과 설명 입력 후 초안 생성
- **조회(Read)**: 워크플로별 활성 버전(`v1`, `v2`), 활성화 상태(`활성`/`비활성`), 최근 실행 결과(`SUCCEEDED`, `FAILED`) 표시
- **수정/열기(Update)**: 더블클릭 또는 편집기 버튼 클릭으로 비주얼 캔버스 이동

---

## 4. 비주얼 워크플로 편집기 (Workflow Editor)

React Flow 기반의 드래그 앤 드롭 캔버스에서 노드를 배치하고 엣지로 흐름을 연결하여 자동화 파이프라인을 설계합니다.

![워크플로 비주얼 편집기](./screenshots/04_workflow_editor.png)

### 주요 구성 요소
- **노드 카탈로그 팔레트 (좌측)**:
  - `TRIGGER`: 수동 트리거(`trigger.manual`), 스케줄(`trigger.schedule`), 웹훅(`trigger.webhook`)
  - `ACTION`: HTTP 요청(`action.http`) - 외부 API 호출 및 멱등성 보장
  - `TRANSFORM`: 필드 매핑(`transform.map`) - 입력 데이터 정제 및 JSON 구조 변환
  - `CONTROL`: 조건 분기(`control.condition`), 병렬 결합(`control.join`), 내구 지연(`control.delay`), 승인 대기(`control.approval`), 외부 콜백(`control.callback`)
  - `AI`: AI 채팅 노드(`ai.chat`) - LLM 연동 텍스트 생성 및 자동 판정
- **중앙 캔버스 & 미니맵**: 그리드 스냅(Snap to grid), 줌/팬 제어, 노드 간 포트 연결
- **노드 설정 패널 (우측 Drawer)**: 노드 클릭 시 파라미터 및 JSON 설정 편집
- **검증 & 버전 관리 (상단 툴바)**:
  - `검증`: 사이클 존재 여부, 유효하지 않은 포트 연결, 필수 필드 누락 검사
  - `저장`: Optimistic Locking(ETag) 기반 초안 안전 저장
  - `게시`: 불변(Immutable) 버전 고정 (`v1`, `v2`...) 생성
  - `활성화`: 특정 게시 버전을 실 서비스 런타임에 바인딩
  - `실행`: 활성화된 버전 즉시 테스트 트리거

![워크플로 검증 및 게시](./screenshots/05_workflow_published.png)

---

## 5. 실행 모니터링 & 노드 상세 (Executions)

워크플로가 실행되면 PostgreSQL 트랜잭셔널 아웃박스와 워커 리스 메커니즘을 통해 각 노드가 원자적으로 처리됩니다.

### 실행 모니터 목록
![실행 모니터 목록](./screenshots/07_executions_monitor.png)

- 실행 ID, 트리거 방식, 대상 워크플로 및 고정 버전(`v1`), 소요 시간, 최종 상태 표시
- Server-Sent Events(SSE) 실시간 스트림 자동 수신으로 새로고침 없이 상태 갱신

### 실행 상세 화면 (Execution Detail)
![실행 상세 화면](./screenshots/06_execution_detail.png)

- **노드별 상태 카드**: 각 노드의 실행 상태(`RUNNING`, `SUCCEEDED`, `WAITING`, `FAILED`), 시도 횟수(Attempt), 임대 워커(Lease Owner) 표시
- **원클릭 오류 재시도**: 실패 지점부터 이어서 재시도(`Replay from failed node`)
- **실행 취소**: 진행 중인 워크플로의 안전한 중단 지원

### 노드별 I/O JSON 인스펙터
![노드 실행 데이터 모달](./screenshots/06_execution_node_modal.png)

- 각 노드 카드를 클릭하여 해당 단계의 입력(`Input`), 출력(`Output`), 오류 원인(`Error`) 원문을 서식화된 JSON 뷰어로 정밀 분석

---

## 6. 암호화 자격증명 관리 (Credentials CRU & Rotation)

외부 시스템 연동에 필요한 API 키, 토큰, AWS 자격증명을 **AES-256-GCM 봉투 암호화**로 안전하게 보관합니다.

![자격증명 관리 목록](./screenshots/08_credentials_list.png)

- **공유 범위 분리**: `personal`(개인), `project`(프로젝트), `tenant`(조직 전체)
- **보안 불변성**: 저장된 비밀값 원문은 UI나 API에 다시 노출되지 않음
- **무중단 키 회전(Rotation)**: `회전` 버튼을 통해 기존 버전 이력을 유지하며 새 비밀값으로 즉시 판올림

![자격증명 키 회전 모달](./screenshots/09_credential_rotate_modal.png)

---

## 7. 검토 및 승인 대기열 (Reviews & Approvals)

관리자 정책에 따라 워크플로 게시나 공용 자격증명 공유 시 상위 책임자의 승인을 요구할 수 있습니다.

![검토 및 승인 대기열](./screenshots/10_reviews_page.png)

- **요청 유형**: 워크플로 게시(`workflow_publish`), 자격증명 공유(`credential_share`), 실행 노드 승인(`execution_node`)
- **원클릭 승인/반려**: 의견(Comment) 작성과 함께 안전한 결재 처리

---

## 8. AI 플레이그라운드 (AI Playground)

관리자가 구성한 OpenAI 호환 엔드포인트를 통해 LLM 스트리밍 질의응답 및 프롬프트 테스트를 수행할 수 있습니다.

![AI 플레이그라운드](./screenshots/11_ai_playground.png)

- **실시간 SSE 스트리밍**: 토큰 생성 즉시 화면에 타이핑 렌더링
- **최대 토큰 슬라이더**: 최대 **262,144 (256K)** 토큰 범위 내에서 세밀한 슬라이더 조절
- **자동화 아이디어 질의**: 플로우 설계, 변환 스크립트 작성, 정규식 추천 질의 지원

---

## 9. 개인화 설정 (Personal Preferences)

개인 사용자별 UI 표시 언어, 시간대, 테이블 뷰 밀도를 맞춤 설정합니다.

![개인화 설정](./screenshots/12_personal_preferences.png)

- **언어 설정**: 한국어 / English 지원
- **시간대(Timezone)**: IANA 시간대(예: `Asia/Seoul`, `UTC`) 기반 날짜/시간 서식화
- **조밀한 표 보기(Dense mode)**: 모니터 해상도에 맞춰 행 간격 압축

---

## 10. 개인 API 키 관리 (API Keys CRU & Scope)

외부 CI/CD(GitHub Actions, ArgoCD), CLI 스크립트 또는 MCP 클라이언트에서 접근할 수 있는 세분화된 Scoped API Key를 발급합니다.

![새 API 키 발급 모달](./screenshots/13_api_keys_create_modal.png)

- **최소 권한 원칙(Least Privilege)**:
  - `workflow:read`, `workflow:write`, `workflow:publish`
  - `execution:read`, `execution:run`, `execution:cancel`
  - `credential:use`, `credential:manage`, `keys:manage`
- **일회성 원문 노출**: 생성 시 1회만 평문 키(`ssak_...`)가 표시되며 이후 단방향 SHA-256 해시로만 보관
- **즉시 회전 및 폐기**: 키 탈취 의심 시 1초 내 폐기 또는 회전 가능

![API 키 관리 목록](./screenshots/14_api_keys_list.png)

---

## 11. 서비스 설정 (Admin Settings)

환경변수 재배포 없이 웹 UI에서 실시간으로 운영 정책과 외부 연동을 갱신합니다.

### 탭 1: 일반 설정 (General)
![일반 설정](./screenshots/15_admin_settings_general.png)
- 서비스 표시 이름, Base URL, 실행 이력 보존 일수(Retention Days), 인라인 페이로드 한도 설정

### 탭 2: Keycloak SSO · OIDC
![Keycloak OIDC 설정](./screenshots/16_admin_settings_oidc.png)
- Issuer URL 기반 OIDC Discovery 자동 연동, Client ID / AES-256 암호화 Secret, 관리자 그룹 클레임 매핑

### 탭 3: AI 연동 (LLM Integration)
![AI 연동 설정](./screenshots/17_admin_settings_ai.png)
- OpenAI 호환 Base URL, 모델명, 시스템 프롬프트 및 타임아웃 구성

### 탭 4: 검토 및 승인 정책
![검토 승인 정책](./screenshots/18_admin_settings_review.png)
- 워크플로 게시 전 승인 필수화, 자격증명 공유 범위 변경 승인, 자가 승인 허용 여부 제어

---

## 12. 사용자 및 역할 관리 (Admin Users CRU)

사내 작업자 계정을 추가하고 RBAC(Role-Based Access Control) 권한과 활성 상태를 관리합니다.

![사용자 관리 목록](./screenshots/19_admin_users_list.png)

- **사용자 생성(Create)**: 아이디, 표시 이름, 이메일, 초기 비밀번호, 역할 지정
- **역할 매핑(Role Mapping)**: `platform_admin`, `tenant_admin`, `designer`, `operator`, `viewer`, `credential_manager`, `member`
- **즉시 계정 비활성화(Active Switch)**: 퇴사자나 이상 계정의 세션을 스위치 하나로 즉시 차단

![로컬 사용자 추가 모달](./screenshots/20_admin_users_create_modal.png)

---

## 13. 불변 감사 로그 (Admin Audit Trail)

모든 중요 활동(로그인, 사용자 등록, 키 회전, 권한 변경, 워크플로 게시, 설정 변경)을 추가 전용(Append-only) 불변 레코드에 기록합니다.

![감사 로그](./screenshots/21_admin_audit_logs.png)

- **상세 내역**: 발생 시각, 행위(`action`), 수행자(`actor`), 대상 리소스(`target`), 고유 추적 ID(`Trace ID`)
- **보안 감사 증적**: 보안 규정 준수 및 장애 사후 분석을 위한 완전한 추적성 제공

---

## 14. 시스템 상태 진단 (Admin System Status)

내부 런타임 큐, PostgreSQL 커넥션 및 내구 타이머의 건강 상태를 실시간 진단합니다.

![시스템 상태 진단](./screenshots/22_admin_system_status.png)

- **PostgreSQL 연동 상태**: DB 커넥션 풀 연결 건전성
- **READY 노드 실행 큐**: 즉시 작업 가능한 노드 큐 적체량 모니터링
- **대기(WAITING) 노드**: 타이머/승인/콜백 대기 노드 수
- **미발행 아웃박스(Pending Outbox)**: 트랜잭셔널 아웃박스 발행 지연(Lag) 점검
- **기한 초과 타이머(Overdue Timers)**: 내구 타이머 정상 동작 여부 실시간 확인
