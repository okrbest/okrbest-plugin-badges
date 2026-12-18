# Data Model: 감사 기록과 잔액 조정

마이그레이션 `000012_audit`(up·down). 배포한 `000001`~`000011`은 고치지 않는다. 시간은 Unix 밀리초, ID는 26자 Mattermost ID다.

## rr_audit_log (새 표, 추가만)

| 열 | 형 | 제약 | 설명 |
|---|---|---|---|
| `id` | VARCHAR(26) | PK | |
| `team_id` | VARCHAR(26) | NOT NULL | |
| `actor_id` | VARCHAR(26) | NULL | 한 사람. 알 수 없거나 시스템이면 NULL(칭찬 숨김은 늘 NULL, research R6) |
| `subject_id` | VARCHAR(26) | NULL | 대상 사람. 조정 대상, 신청자, 더하거나 뺀 담당자, 숨긴 칭찬을 받은 사람 |
| `category` | VARCHAR(32) | NOT NULL, CHECK IN (`adjustment`, `settings`, `reward`, `redemption`, `recognition`) | 화면의 종류 필터 |
| `action` | VARCHAR(48) | NOT NULL, CHECK(아래 목록) | 세부 동작 |
| `entity_type` | VARCHAR(32) | NOT NULL | `team_settings`, `reward`, `redemption`, `recognition`, `adjustment` |
| `entity_id` | VARCHAR(26) | NOT NULL | 설정은 team_id |
| `detail` | JSONB | NOT NULL DEFAULT '{}' | 아래 모양 |
| `request_key` | VARCHAR(64) | NULL | 조정 요청 키(멱등) |
| `created_at` | BIGINT | NOT NULL | |

인덱스:

- `idx_rr_audit_log_team_created (team_id, created_at DESC, id DESC)`
- `idx_rr_audit_log_team_actor (team_id, actor_id, created_at DESC)`
- `idx_rr_audit_log_team_subject (team_id, subject_id, created_at DESC)`
- `uq_rr_audit_log_request (team_id, actor_id, request_key) WHERE request_key IS NOT NULL` (유일)

`action` 목록과 `detail` 모양:

| category | action | subject | detail |
|---|---|---|---|
| `adjustment` | `points_adjusted` | 대상 | `{"delta": 10, "reason": "…", "balance_after": 70}` |
| `settings` | `points_settings_changed` | — | `{"changes": {"monthly_allowance": {"from": 100, "to": 200}, …}}` |
| `settings` | `reward_manager_added` / `reward_manager_removed` | 그 사람 | `{}` |
| `reward` | `reward_created` | — | `{"name": "…", "price": 50, "stock": 2, "limit": {"count": 1, "period": "month"}}` |
| `reward` | `reward_updated` | — | `{"name": "…", "changes": {"price": {"from": 50, "to": 60}, …}}` |
| `reward` | `reward_hidden` / `reward_shown` | — | `{"name": "…"}` |
| `reward` | `reward_image_set` / `reward_image_removed` | — | `{"name": "…"}` |
| `redemption` | `redemption_requested` | 신청자 | `{"reward_name": "…", "price": 50}` |
| `redemption` | `redemption_approved` / `redemption_fulfilled` | 신청자 | `{"reward_name": "…", "price": 50, "note": "…"}`(메모 없으면 빠짐) |
| `redemption` | `redemption_rejected` | 신청자 | `{"reward_name": "…", "price": 50, "reason": "…"}` |
| `redemption` | `redemption_cancelled` | 신청자 | `{"reward_name": "…", "price": 50}` |
| `recognition` | `recognition_hidden` | 받는 사람 | `{}`(보낸 사람·본문을 넣지 않음) |

- `points_settings_changed.changes`의 키: `enabled`, `monthly_allowance`, `per_recipient_max`, `won_per_point`(NULL 가능), `show_on_card`. 바뀐 키만 들어간다.
- `reward_updated.changes`의 키: `name`, `description`, `emoji`, `price`, `stock`(NULL은 무제한), `limit`, `fulfill_note`, `active`. 바뀐 키만.
- 감사 표의 금액·잔액은 DB에만 있다. 운영 로그에는 쓰지 않는다.
- 코드는 이 표에 INSERT만 한다(research R2).

## rr_point_ledger (017 표, 제약만 바꿈)

- `rr_point_ledger_kind_check`: `('recognition', 'recognition_cancel', 'redemption', 'redemption_refund', 'adjustment')`.
- 조정 줄: `kind='adjustment'`, `delta`=±금액, `ref_type='adjustment'`, `ref_id`=조정 감사 줄의 `id`, `actor_id`=조정한 사람, `memo`=사유, `idempotency_key='adjustment:<ref_id>:<user_id>'`.
- down 마이그레이션은 개발용이다. 018 `000011` down과 같은 방식으로 `rr_audit_log`를 지우고 `adjustment` 줄을 지운 뒤 제약을 되돌린다. 조정이 있었으면 잔액이 장부와 맞지 않게 되므로 조정이 없을 때만 쓴다고 파일 머리에 적는다.

## 조정 규칙 (spec FR-005·FR-006)

| 항목 | 규칙 |
|---|---|
| 금액 | 1~100,000. 늘리기 +, 줄이기 − |
| 사유 | 앞뒤 공백을 뺀 1~500자 |
| 줄이기 한도 | `-delta ≤ 잔액 − 받은 지 15분이 안 된 칭찬 포인트`(대상 잔액 잠근 뒤 DB 시계) |
| 대상 | 같은 팀의 활성 구성원, 봇·게스트 아님, 조정한 사람 본인이 아님 |
| 멱등 | 같은 팀·같은 조정한 사람·같은 `request_key`는 한 번만 |

## 바뀌지 않는 것

- `rr_point_balances`, `rr_redemptions`, `rr_rewards`, `rr_team_settings`의 열은 그대로다. 018에서 승인 뒤 반려가 `decided_*`를 덮어쓰는 동작도 그대로이고, 이력은 감사 기록에 남는다.
