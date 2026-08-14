# ssak 실행 아키텍처

## 경계

단일 오프라인 이미지 안에서 API, 스케줄러, 아웃박스 발행기와 워커가 독립 고루틴으로 실행됩니다. PostgreSQL이 유일한 최종 상태 기준입니다. 운영 규모가 커지면 같은 테이블 계약을 유지한 채 프로세스를 분리하고 외부 브로커 어댑터를 추가할 수 있습니다.

```text
React UI / REST / MCP / Webhook
              │
          Go control API
              │
 PostgreSQL transaction + outbox
              │
      READY → lease → worker
              │
 edge activation / durable timer / SSE
```

## 불변 조건

1. 실행 생성 시 활성 게시 버전을 `executions.workflow_version`에 고정합니다.
2. 게시 버전은 수정하지 않고 새 버전만 추가합니다.
3. 후속 노드는 `node_runs(PENDING)`와 `outbox_events`를 한 트랜잭션에 기록합니다.
4. 워커는 `FOR UPDATE SKIP LOCKED`로 작업을 임대하며 리스를 주기적으로 갱신합니다.
5. 리스 만료 작업은 다른 워커가 다시 가져갈 수 있고, `(execution_id,node_id,iteration_key)` 고유 키가 중복 결과를 막습니다.
6. 조건 분기는 모든 엣지의 선택 여부를 `edge_runs`에 기록합니다. 병렬 결합은 모든 유입 엣지 판정 뒤 한 번만 준비됩니다.
7. 지연·승인·콜백 만료는 `durable_timers`에 저장하므로 프로세스 메모리 타이머에 의존하지 않습니다.
8. 콜백 원문 토큰과 API 키 원문은 생성 응답에서 한 번만 제공하며 DB에는 SHA-256 해시만 저장합니다.
9. 기본 256KB를 넘는 노드 출력은 `payload_objects`에 저장하고 실행 출력에는 `pg://payloads/{id}` 참조만 남깁니다.

## 전달과 실패

내부 작업 전달은 최소 1회입니다. 노드 오류는 검증/인증/권한/네트워크/호출 제한/원격 서버/업무/시간 초과/리소스/취소로 구분할 수 있으며, 재시도 가능 오류는 지수 백오프와 지터를 적용합니다. 외부 HTTP 호출에는 멱등성 키를 전달합니다.

## 오프라인 운영 선택

초기 기본 배포가 NATS, S3, Vault를 필수로 요구하면 네 개 환경변수만으로 기동할 수 없고 반입 이미지도 늘어납니다. 따라서 작업 큐와 객체 페이로드는 PostgreSQL 어댑터, 비밀값은 내장 AES-GCM 저장소가 기본입니다. 도메인 경계(`nodesdk.CredentialProvider`, outbox, payload 참조)는 외부 Vault/KMS, NATS JetStream, S3 호환 저장소로 교체할 수 있게 분리되어 있습니다.
