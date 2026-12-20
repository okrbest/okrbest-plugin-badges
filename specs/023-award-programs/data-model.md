# Data Model: 시상 프로그램

마이그레이션 `000016_awards`. 배포한 `000001`~`000015`는 고치지 않는다. 시각은 BIGINT 밀리초, 날짜는 팀 시간대의 DATE다.

## AwardProgram (`rr_award_programs`)

| 필드 | 형 | 규칙 |
|---|---|---|
| id | VARCHAR(26) | PK |
| team_id | VARCHAR(26) | NOT NULL |
| name | VARCHAR(40) | NOT NULL, 앞뒤 공백을 뺀 1~40자 |
| description | VARCHAR(300) | NOT NULL, 빈 문자열 허용 |
| cadence | VARCHAR(16) | `monthly`·`quarterly`·`once` |
| start_on, end_on | DATE | NOT NULL. 기준 추천 기간. `start_on <= end_on`, 90일 이내, 다음 회차 시작 전에 끝남 |
| opened | INTEGER | NOT NULL, 0 이상. 기준일 뒤로 열었거나 건너뛴 회차 수 |
| scope_unit_id | VARCHAR(26) | NULL이면 팀 전체 |
| badge_id | VARCHAR(26) | NOT NULL |
| active | BOOLEAN | NOT NULL. 끝내면 false, 다시 켜지 않는다 |
| created_by, created_at, updated_by, updated_at | | NOT NULL |

인덱스: `(team_id)`.

기간이나 주기를 바꾸면 새 기준일과 `opened = 0`이 된다. 바꾸지 않으면 그대로 둔다.

## AwardCommittee (`rr_award_committee`)

`program_id`(FK, ON DELETE CASCADE), `user_id`. PK 둘. 프로그램마다 1~10명(앱에서 확인).

## AwardCycle (`rr_award_cycles`)

| 필드 | 형 | 규칙 |
|---|---|---|
| id | VARCHAR(26) | PK |
| program_id | VARCHAR(26) | FK |
| team_id, name, description, scope_unit_id, badge_id | | 열 때 프로그램에서 복사 |
| starts_on, ends_on | DATE | NOT NULL |
| nominate_until | BIGINT | NOT NULL. 마감일 다음 날 0시. 이 시각 전까지 추천 |
| status | VARCHAR(16) | `open`·`decided`·`no_award` |
| announced_at, reminded_at, notified_at | BIGINT | NULL이면 아직 |
| decided_by | VARCHAR(26) | NULL이면 자동으로 끝남 |
| decided_at | BIGINT | `open`일 때만 NULL |
| created_at | BIGINT | NOT NULL |

UNIQUE `(program_id, starts_on)`. 인덱스 `(team_id, status)`.

화면의 상태: `open`이고 마감 전이면 `nominating`, 마감 뒤면 `selecting`.

```text
(열기) → open ──위원 확정──→ decided
              └─위원이 수상 없이 마침 / 추천 0건 마감──→ no_award
```

## Nomination (`rr_nominations`)

| 필드 | 형 | 규칙 |
|---|---|---|
| cycle_id | VARCHAR(26) | FK. PK (cycle_id, nominator_id) |
| nominator_id | VARCHAR(26) | NOT NULL |
| nominee_id | VARCHAR(26) | NOT NULL, `nominee_id <> nominator_id` |
| reason | VARCHAR(500) | 앞뒤 공백을 뺀 10~500자 |
| created_at, updated_at | BIGINT | NOT NULL |

인덱스 `(cycle_id, nominee_id)`. 회차가 열려 있고 마감 전일 때만 넣고 고치고 지운다(데이터베이스 시각).

## AwardWinner (`rr_award_winners`)

| 필드 | 형 | 규칙 |
|---|---|---|
| cycle_id, user_id | VARCHAR(26) | PK. 1~5명(앱에서 확인) |
| recognition_id | VARCHAR(26) | NOT NULL, UNIQUE. 확정할 때 만든다. 칭찬이 취소돼도 남는다(FK 없음) |
| posted_at | BIGINT | NULL이면 카드를 올려야 한다 |

down은 개발용이다. 다섯 표를 지운다.
