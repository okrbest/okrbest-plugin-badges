# Data Model: 동료 피드백

마이그레이션 `000018_feedback`. 배포한 `000001`~`000017`은 고치지 않는다. 시각은 BIGINT 밀리초, 날짜는 팀 시간대의 DATE다. 외래 키는 없다(research R1).

## FeedbackRequest (`rr_feedback_requests`)

| 필드 | 형 | 규칙 |
|---|---|---|
| id | VARCHAR(26) | PK |
| team_id | VARCHAR(26) | NOT NULL |
| requester_id | VARCHAR(26) | NOT NULL |
| topic | VARCHAR(400) | NOT NULL. 앞뒤 공백을 지우고 1~100자(앱) |
| source_post_id | VARCHAR(26) | NULL. 요청자가 읽을 수 있는 메시지 |
| due_on | DATE | NOT NULL. 만든 날 기준 내일~30일 뒤(앱) |
| due_until | BIGINT | NOT NULL. `due_on` 다음 날 0시(팀 시간대). 이 시각 전까지 응답 |
| status | VARCHAR(16) | NOT NULL DEFAULT `open`. `open`·`closed`(CHECK) |
| reminded_at | BIGINT | NULL. 마감 알림을 차지한 시각 |
| closed_at | BIGINT | NULL. 닫은 시각 |
| created_at | BIGINT | NOT NULL |

색인: `(team_id, requester_id, created_at)`, `(status, due_until)`.

```text
open ─(마감일 9시, 오늘 전에 만듦)→ open + reminded_at
open ─(due_until 지남, 다음 9시 작업)→ closed + closed_at
```

## FeedbackAsk (`rr_feedback_asks`)

| 필드 | 형 | 규칙 |
|---|---|---|
| request_id | VARCHAR(26) | NOT NULL |
| user_id | VARCHAR(26) | NOT NULL. 요청자가 아닌 활성 구성원(앱) |

PK `(request_id, user_id)`. 색인 `(user_id)`. 한 요청에 1~5행(앱).

## Feedback (`rr_feedback`)

| 필드 | 형 | 규칙 |
|---|---|---|
| id | VARCHAR(26) | PK |
| team_id | VARCHAR(26) | NOT NULL |
| request_id | VARCHAR(26) | NULL이면 먼저 주기 |
| giver_id | VARCHAR(26) | NOT NULL |
| receiver_id | VARCHAR(26) | NOT NULL. CHECK `giver_id <> receiver_id`. 요청 응답이면 요청자 |
| topic | VARCHAR(400) | NULL. 먼저 주기의 주제(0~100자, 앱). 응답이면 NULL이고 요청의 주제를 쓴다 |
| strengths | TEXT | NOT NULL. 10~1,000자(앱) |
| suggestions | TEXT | NOT NULL DEFAULT ''. 0~1,000자(앱) |
| publish_state | VARCHAR(16) | NULL·`asked`·`declined`·`published`(CHECK) |
| publish_asked_at | BIGINT | NULL |
| publish_decided_at | BIGINT | NULL |
| recognition_id | VARCHAR(26) | NULL. 공개로 만든 칭찬 |
| created_at | BIGINT | NOT NULL |

부분 유일 색인 `(request_id, giver_id) WHERE request_id IS NOT NULL`. 색인 `(team_id, receiver_id, created_at)`, `(team_id, giver_id, created_at)`.

공개 상태(research R8·R10):

```text
NULL ─받은 사람 요청→ asked ─준 사람 동의→ published(칭찬 있음)
                         └─준 사람 거절→ declined
published인데 칭찬 행이 없음 → 화면에서 withdrawn
```

## 보이는 범위

| 값 | 요청자/받은 사람 | 요청 대상/준 사람 | 다른 사람·관리자 |
|---|---|---|---|
| 요청 주제·마감일·원본 | 봄 | 봄(자기가 대상인 요청) | 못 봄 |
| 요청 대상 목록과 응답 여부 | 봄 | 자기 것만 | 못 봄 |
| 피드백 내용 | 봄 | 자기가 준 것 | 못 봄 |
| 공개 칭찬 | 칭찬 채널의 다른 칭찬과 같음 | | |
