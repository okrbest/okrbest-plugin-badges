# Data Model: 떠난 사람의 포인트 정산

마이그레이션 `000015_departed_settlements`. 배포한 `000001`~`000014`는 고치지 않는다.

## DepartedSettlement (`rr_departed_settlements`)

넣기만 한다. 코드에서 UPDATE·DELETE하지 않는다.

| 필드 | 형 | 규칙 |
|---|---|---|
| id | VARCHAR(26) | PK. 장부 줄의 ref_id와 감사 줄의 entity_id로도 쓴다 |
| team_id | VARCHAR(26) | NOT NULL |
| user_id | VARCHAR(26) | NOT NULL. 정산한 사람 |
| outcome | VARCHAR(16) | NOT NULL. `paid` 또는 `none` |
| points | INTEGER | NOT NULL, > 0. 정산한 잔액 전부 |
| krw_value | INTEGER | NULL 또는 1~1,000,000. 정산한 시각의 1P 원화 가치. 팀에 값이 없으면 NULL |
| actor_id | VARCHAR(26) | NOT NULL. 처리한 관리자. `actor_id <> user_id` |
| created_at | BIGINT | NOT NULL. 데이터베이스 시각 |

인덱스: `(team_id, created_at DESC, id DESC) WHERE outcome = 'paid'`.

## DepartedBalance (계산, 저장하지 않음)

| 필드 | 뜻 |
|---|---|
| UserID | 떠난 사람(research R1) |
| Balance | 잔액, 1 이상 |
| LeftAt | 떠난 시각, 모르면 0 |
| OpenRequests | `requested`·`approved` 교환 신청 수 |

## 장부와 감사

- 장부 `kind` CHECK에 `departed_settlement`를 더한다. delta는 `-points`, ref_type은 `departed_settlement`, memo는 없다.
- 감사 category CHECK에 `departure`(7종), action CHECK에 `departed_settled`(20종)를 더한다.

| 감사 필드 | 값 |
|---|---|
| actor_id / subject_id | 처리한 관리자 / 정산한 사람 |
| entity_type / entity_id | `departed_settlement` / 정산 id |
| detail | `outcome`, `points`, `won_per_point`(값이 있을 때만), `note`(있을 때만) |

`note`는 앞뒤 공백을 없애고 500자(유니코드 문자)까지다.

down은 개발용이다. 새 표와 관련 감사 줄·장부 줄을 지우고, 그만큼 잔액을 되돌린 뒤 이전 CHECK로 돌린다.
