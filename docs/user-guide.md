# ssak 사용자 가이드 (User Guide)

`ssak`을 활용하여 안정적인 내구성 자동화 워크플로를 작성하고, 모니터링하며, 자격증명 및 API를 관리하는 실무 가이드입니다.

---

## 1. 워크플로 작성 및 생명주기

`ssak`의 워크플로는 초안(Draft) 작성 → 유효성 검증(Validate) → 버전 게시(Publish) → 활성화(Activate) → 실행(Execute)의 안전한 단계를 거칩니다.

```mermaid
stateDiagram-v2
    [*] --> Draft: 새 워크플로 생성
    Draft --> Draft: 노드/엣지 편집 & 저장
    Draft --> Validated: 검증 (Cycle & Schema Check)
    Validated --> Published_vN: 버전 게시 (Immutable Hash)
    Published_vN --> Active: 활성화 (Active Version 바인딩)
    Active --> Running: 트리거 발생 (Manual / Schedule / Webhook / API / MCP)
    Running --> Succeeded: 모든 노드 정상 완료
    Running --> Failed: 노드 오류 (재시도 한도 초과)
```

### 1.1 노드 카탈로그 명세

| 노드 유형 | 카테고리 | 설명 | 주요 설정값 |
| :--- | :--- | :--- | :--- |
| `trigger.manual` | TRIGGER | 사용자가 UI 또는 API로 직접 시작 | 없음 |
| `trigger.webhook` | TRIGGER | 외부 HTTP 웹훅 수신 시 트리거 | `method`: POST/GET |
| `trigger.schedule` | TRIGGER | 주기적 크론/인터벌 트리거 | `intervalSeconds` (최소 10초) |
| `action.http` | ACTION | 외부 REST API 호출 및 응답 수신 | `method`, `url`, `headers`, `body`, `timeoutSeconds` |
| `transform.map` | TRANSFORM | JSON 표현식을 활용한 데이터 필드 변환 | `value`: 매핑 JSON 템플릿 |
| `control.condition` | CONTROL | 조건 비교 및 참/거짓 분기 | `path`, `operator` (`eq`, `ne`, `gt`, `lt`), `value` |
| `control.join` | CONTROL | 병렬로 실행된 여러 브랜치 결합 | 모든 유입 노드 완료 시 진행 |
| `control.delay` | CONTROL | 지정 시간 동안 대기 (DB 내구 타이머) | `seconds` (초 단위) |
| `control.approval` | CONTROL | 상위 검토자 승인 완료 시까지 대기 | `title`, `expiresInHours` |
| `control.callback` | CONTROL | 외부 시스템의 비동기 웹훅 콜백 대기 | `expiresInHours` (일회성 콜백 URL 발급) |
| `ai.chat` | AI | OpenAI 호환 LLM 스트리밍 추론 | `prompt`, `maxTokens`, `temperature` |

---

## 2. 캔버스 사용 팁

1. **포트 연결**:
   - 노드 우측의 출력 포트(Source Handle)를 드래그하여 다른 노드 좌측의 입력 포트(Target Handle)에 연결합니다.
   - 조건 노드(`control.condition`)는 `true` 포트와 `false` 포트가 각각 제공됩니다.
2. **단축키**:
   - `Backspace` 또는 `Delete`: 선택된 노드 또는 엣지 삭제
   - 휠 스크롤 / 핀치 줌: 캔버스 확대 및 축소
   - 우측 미니맵(MiniMap): 전체 파이프라인 영역 빠른 탐색
3. **자동 임시저장**:
   - 캔버스에서 노드를 이동하거나 설정을 수정하면 1.5초 후 자동으로 초안이 안전하게 저장됩니다.

---

## 3. 실행 모니터링 및 장애 복구

- **실시간 상태 수신**: SSE(Server-Sent Events)를 통해 새로고침 없이 노드별 진행 상황이 실시간 반영됩니다.
- **노드 I/O 확인**: 노드 카드를 클릭하면 해당 스텝에 전달된 `Input`, 생성된 `Output`, 발생한 `Error` JSON을 즉시 확인할 수 있습니다.
- **지점 재시도 (Replay)**: 외부 네트워크 단절이나 일시적 오류로 실패한 경우, 전체를 다시 실행할 필요 없이 **실패한 노드부터 이어서 재시도**할 수 있습니다.

---

## 4. 자격증명 및 API 키 사용법

- **자격증명 참조**: 워크플로 노드 설정에서 `{{ $credentials.slack_token }}` 형태로 안전하게 암호화된 비밀값을 주입합니다.
- **API 키 인증**: 외부 스크립트에서 호출 시 HTTP 헤더에 `Authorization: Bearer ssak_...`를 포함합니다.
