# Data Model: 리워드 교환

스키마 `000011_rewards`. 시간은 Unix 밀리초, ID는 26자 Mattermost ID. 모든 표에 `team_id`가 있다.

## RewardManager (`rr_reward_managers`)

| 열 | 형 | 규칙 |
|---|---|---|
| team_id | VARCHAR(26) | PK |
| user_id | VARCHAR(26) | PK |

- 팀마다 최대 20명(앱 검사, 016 인사 담당자와 같음). 설정 저장 때 목록을 통째로 바꾼다.
- 지정 조건: 그 팀의 활성 멤버, 봇·게스트 아님. 이미 지정된 사람은 떠나도 목록에 남고 권한은 없다(research R8).

## Reward (`rr_rewards`)

| 열 | 형 | 규칙 |
|---|---|---|
| id | VARCHAR(26) | PK |
| team_id | VARCHAR(26) | NOT NULL |
| name | VARCHAR(64) | 1~64자(앞뒤 공백 제거 뒤). 같은 팀 활성 항목끼리 대소문자 무시 유일(부분 유일 인덱스 `WHERE active`) |
| description | TEXT | 0~500자 |
| emoji | VARCHAR(64) NULL | 회사 가치와 같은 이모지 이름 형식 |
| price | INTEGER | 1~1,000,000 (CHECK) |
| stock | INTEGER NULL | NULL = 무제한, 0~1,000,000 (CHECK `stock >= 0`) |
| limit_count | INTEGER NULL | NULL = 한도 없음, 1~100 |
| limit_period | VARCHAR(16) NULL | `month`·`quarter`·`year`. `limit_count`와 함께 NULL이거나 함께 값 (CHECK) |
| fulfill_note | TEXT | 0~1,000자 |
| active | BOOLEAN | 기본 TRUE |
| image_updated_at | BIGINT NULL | NULL = 이미지 없음. 이미지 주소의 버전 |
| created_at, updated_at | BIGINT | |

- 지우지 않는다. 숨김은 `active = false`.
- 재고는 신청 때 1 줄고 반려·취소 때 1 는다(무제한이면 그대로). CHECK가 0 아래를 막는다.
- 인덱스: `(team_id, active, name)`.

## RewardImage (`rr_reward_images`)

| 열 | 형 | 규칙 |
|---|---|---|
| reward_id | VARCHAR(26) | PK, `rr_rewards(id)` 참조, 항목과 함께 지움(down만) |
| content_type | VARCHAR(32) | `image/png`·`image/jpeg` |
| data | BYTEA | 1~1,048,576바이트 |
| updated_at | BIGINT | |

- 목록 조회에서 읽지 않는다. 이미지를 지우면 행을 지우고 `rr_rewards.image_updated_at`을 NULL로 둔다.

## Redemption (`rr_redemptions`)

| 열 | 형 | 규칙 |
|---|---|---|
| id | VARCHAR(26) | PK |
| team_id | VARCHAR(26) | NOT NULL |
| user_id | VARCHAR(26) | 신청자 |
| reward_id | VARCHAR(26) | `rr_rewards(id)` |
| reward_name | VARCHAR(64) | 신청 때 항목 이름 |
| price | INTEGER | 신청 때 가격, 1 이상 |
| status | VARCHAR(16) | `requested`·`approved`·`fulfilled`·`rejected`·`cancelled` (CHECK) |
| request_key | VARCHAR(64) | 중복 신청 방지. `(team_id, user_id, request_key)` 유일 |
| requested_at | BIGINT | |
| decided_by, decided_at, decision_note | NULL 가능 | 승인 또는 반려한 사람·시각·메모(반려는 사유 1~500자 필수, 승인 메모 0~500자) |
| fulfilled_by, fulfilled_at, fulfill_memo | NULL 가능 | 지급 완료 처리. 메모 0~500자 |
| cancelled_at | BIGINT NULL | 신청자 취소 |

- 인덱스: `(team_id, status, requested_at)`(담당자 목록), `(team_id, user_id, requested_at DESC)`(내 신청), `(team_id, reward_id, user_id, requested_at)`(기간 한도·지급 횟수).
- 승인 뒤 반려하면 `decided_*`를 반려 값으로 덮어쓴다. 승인 기록은 DM으로 이미 나갔고, 감사 기록은 019 범위다(설계 판단).

### 상태 전환

```text
requested ──approve──→ approved ──fulfill──→ fulfilled
   │                      │
   ├──reject(사유)──→ rejected ←──reject(사유)──┘
   └──cancel(신청자)──→ cancelled
```

| 전환 | 누가 | 장부 | 재고 |
|---|---|---|---|
| (신청) → requested | 신청자 | `redemption` −price | −1 |
| requested → approved | 처리자(본인 아님) | 없음 | 없음 |
| approved → fulfilled | 처리자(본인 아님) | 없음 | 없음 |
| requested·approved → rejected | 처리자(본인 아님) | `redemption_refund` +price | +1 |
| requested → cancelled | 신청자 | `redemption_refund` +price | +1 |

## PointLedger (`rr_point_ledger`, 017) 변경

- `kind` CHECK: `recognition`, `recognition_cancel`, `redemption`, `redemption_refund`.
- `ref_type`: `recognition` 또는 `redemption`. `ref_id`: 칭찬 ID 또는 신청 ID. `actor_id`: 교환은 신청자, 환불은 처리자 또는 신청자.
- 멱등 키: `<kind>:<ref_id>:<user_id>`.

## PointBalance (`rr_point_balances`, 017)

- 바뀌지 않는다. 교환할 수 있는 포인트는 저장하지 않고 계산한다(research R2).
