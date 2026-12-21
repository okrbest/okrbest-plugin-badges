# Data Model: 시상 투표와 보너스 포인트

마이그레이션 `000017_award_votes`. 배포한 `000001`~`000016`은 고치지 않는다. 시각은 BIGINT 밀리초, 날짜는 팀 시간대의 DATE다. 023의 표는 `specs/023-award-programs/data-model.md`에 있다.

## AwardProgram (`rr_award_programs`에 더함)

| 필드 | 형 | 규칙 |
|---|---|---|
| selection | VARCHAR(16) | NOT NULL DEFAULT `committee`. `committee`·`vote` |
| vote_days | INTEGER | NOT NULL DEFAULT 3, 1~14(CHECK). `committee`이면 쓰지 않지만 값은 남는다 |
| bonus_points | INTEGER | NOT NULL DEFAULT 0, 0~10,000(CHECK). 0이면 보너스 없음 |

기존 행은 `committee`, 3, 0이 된다(FR-001).

기간 규칙(023에 더함): `vote`이면 모든 회차에서 `마감일 + vote_days`가 다음 회차 시작일보다 앞선다(FR-002).

## AwardCycle (`rr_award_cycles`에 더함)

| 필드 | 형 | 규칙 |
|---|---|---|
| selection | VARCHAR(16) | NOT NULL DEFAULT `committee`. 열 때 프로그램에서 복사 |
| bonus_points | INTEGER | NOT NULL DEFAULT 0, 0~10,000. 열 때 복사 |
| vote_until | BIGINT | `vote`이면 NOT NULL(CHECK). `마감일 + vote_days` 다음 날 0시. `committee`이면 NULL |
| vote_announced_at | BIGINT | NULL이면 투표 안내를 아직 올리지 않음 |

CHECK `(selection = 'vote') = (vote_until IS NOT NULL)`, `vote_until IS NULL OR vote_until > nominate_until`.

화면의 상태(`awardStatus`에 더함):

| 조건(`status = 'open'`) | 상태 |
|---|---|
| 지금 < nominate_until | `nominating` |
| `vote`이고 nominate_until ≤ 지금 < vote_until | `voting` |
| 그 밖 | `selecting` |

```text
(열기) → open ─(추천 마감)→ [vote이면 voting ─(투표 마감)→] selecting ──위원 확정──→ decided
                                                       └─수상 없이 마침──→ no_award
          추천 0건으로 마감 ─────────────────────────────────────────────→ no_award
```

결정 가능한 시각은 `coalesce(vote_until, nominate_until)` 뒤다. 위원 DM(`notified_at`)도 같은 시각 뒤 첫 9시 작업에서 보낸다.

## AwardVote (`rr_award_votes`, 새 표)

| 필드 | 형 | 규칙 |
|---|---|---|
| cycle_id | VARCHAR(26) | PK (cycle_id, voter_id). FK 없음: 회차는 지우지 않고, FK가 있으면 `000016`의 개발용 down이 회차 표를 지우지 못한다. 회차와의 연결은 저장소가 확인한다 |
| voter_id | VARCHAR(26) | NOT NULL |
| nominee_id | VARCHAR(26) | NOT NULL, `nominee_id <> voter_id`(CHECK) |
| created_at, updated_at | BIGINT | NOT NULL |

인덱스 `(cycle_id, nominee_id)`. 회차가 `voting`일 때만 넣고 고치고 지운다(데이터베이스 시각). 후보는 그 회차에 추천받은 사람이어야 한다(같은 트랜잭션에서 확인).

설계 7절의 `rr_votes`는 이 표다. 이름은 다른 시상 표와 맞춰 `rr_award_votes`로 한다.

## 보너스 지급

새 표 없음. 확정 트랜잭션(`DecideAwardCycle`)에서 수상자마다 다음을 쓴다.

| 곳 | 값 |
|---|---|
| `rr_point_ledger` | kind `award_bonus`, delta `+bonus_points`, ref_type `award`, ref_id 수상의 `recognition_id`, actor_id 확정한 위원, memo 빈 값. 멱등 키 `award_bonus:{recognition_id}:{user_id}` |
| `rr_point_balances` | 같은 양을 더한다. 잠금 순서: 회차 행 → 잔액 행(사용자 ID 순서) |
| `rr_audit_log` | category `award`, action `award_bonus_paid`, actor 확정한 위원, subject 수상자, entity `award_cycle`·회차 id, detail `{"points": N, "program": 이름}` |

`rr_award_winners`에 `bonus_points INTEGER NOT NULL DEFAULT 0`을 더해 실제로 지급한 양을 남긴다(포인트가 꺼져 있으면 0). 카드와 DM은 이 값을 쓴다.

CHECK 갱신: `rr_point_ledger_kind_check`에 `award_bonus`, `rr_audit_log_category_check`에 `award`, `rr_audit_log_action_check`에 `award_bonus_paid`를 더한다(동작 21종, 종류 8종).

## 내보내지 않는 것

표, 득표수, 보너스 금액과 사람의 짝은 다른 플러그인용 API와 분석에 나가지 않는다(FR-013·FR-021). 운영 로그에는 회차 id만 쓴다.

down은 개발용이다. 새 표와 열을 지우고 CHECK를 `000016` 상태로 되돌린다.
