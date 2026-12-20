# Data Model: 원화 운영 화면(정산)

마이그레이션 `000013_settlement`(up·down). 배포한 `000001`~`000012`는 고치지 않는다. 시간은 Unix 밀리초, ID는 26자 Mattermost ID다.

## SettlementManager: `rr_settlement_managers` (새 표)

| 열 | 형 | 제약 |
|---|---|---|
| `team_id` | VARCHAR(26) | NOT NULL, PK(`team_id`, `user_id`) |
| `user_id` | VARCHAR(26) | NOT NULL |

- 팀마다 20명까지. 새로 더하는 사람은 그 팀의 활성 구성원이고 봇·게스트가 아니다. 같은 사람을 두 번 넣지 않는다. 서버 핸들러가 검사한다.
- 떠난 사람은 팀 관리자가 뺄 때까지 목록에 남지만 권한은 없다.

## Redemption: `rr_redemptions` (018 표, 열 추가)

| 열 | 형 | 제약 | 설명 |
|---|---|---|---|
| `fulfilled_krw_value` | INTEGER | NULL, 1~1,000,000 | 지급 완료 때의 1P 원화 가치 |
| `krw_recorded` | BOOLEAN | NOT NULL DEFAULT FALSE | 지급 완료 때 원화 가치를 기록했는지 |

- 제약 `rr_redemptions_krw_check`: `fulfilled_krw_value`는 NULL이거나, `krw_recorded`가 참이면서 1~1,000,000이다.
- 부분 인덱스 `idx_rr_redemptions_team_fulfilled (team_id, fulfilled_at DESC, id DESC) WHERE status = 'fulfilled'`.
- 지급 완료로 바꾸는 트랜잭션만 두 열을 쓴다. 지급 완료는 끝 상태라 이후 바뀌지 않는다.

지급 완료 줄의 원화 상태(저장하지 않고 두 열에서 정한다):

| `krw_recorded` | `fulfilled_krw_value` | 상태 `krw_status` | 화면 | 원화 합 |
|---|---|---|---|---|
| 참 | 값 | `recorded` | 금액 = `price` × 값 | 더함 |
| 참 | NULL | `none` | 원화 가치 없음 | 뺌 |
| 거짓 | NULL | `unknown` | 당시 가치 미상 | 뺌 |

## AuditLine: `rr_audit_log` (019 표, 제약만 바꿈)

`rr_audit_log_action_check`를 지우고 기존 16개 동작에 아래 둘을 더해 같은 이름으로 다시 만든다. 종류 제약은 그대로다.

| category | action | subject | detail |
|---|---|---|---|
| `settings` | `settlement_manager_added` / `settlement_manager_removed` | 그 사람 | `{}` |
| `redemption` | `redemption_fulfilled`(기존) | 신청자 | 기존 값 + `"won_per_point": 100`. 원화 가치가 비어 있었으면 키가 없다 |

## down 마이그레이션

개발용이다. 새 인덱스, 두 열과 제약, 새 표를 지우고 새 동작 두 가지의 감사 줄을 지운 뒤 `000012`의 동작 제약을 되돌린다. 저장한 원화 가치와 담당자 기록이 사라진다고 파일 머리에 적는다.

## 읽기 모델 (저장하지 않음)

| 값 | 계산 |
|---|---|
| 미교환 잔액 | 팀의 `rr_point_balances.balance` 합. 떠난 사람 포함 |
| 지급 예정 | `status`가 `requested`·`approved`인 신청을 나눈 건수와 `price` 합 |
| 미교환 잔액·지급 예정의 원화 | 포인트 × 지금 `points_krw_value`. 값이 NULL이면 NULL |
| 달 합계 | `status = 'fulfilled'`이고 `fulfilled_at`이 달 안인 줄의 건수, `price` 합, `price × fulfilled_krw_value` 합(`recorded`만), `unknown`·`none` 건수 |
| 첫 달 | 팀의 지급 완료 중 가장 이른 `fulfilled_at`의 팀 시간대 달 |

- 원화 계산은 `BIGINT`로 한다(research R8).
- `recorded` 줄이 하나도 없으면 달 원화 합은 NULL이다. 0원과 구별한다.

## 바뀌지 않는 것

- `rr_team_settings`, `rr_point_ledger`, `rr_point_balances`의 열과 제약은 그대로다. 017 매일 대조도 그대로 맞는다.
