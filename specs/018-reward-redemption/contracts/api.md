# API 계약: 리워드 교환

경로 앞부분은 `/plugins/<플러그인 ID>/api/v1`. 요청 사용자는 `Mattermost-User-Id`. 오류 본문은 기존 형식 `{id, message, status_code, field?, existing_value?}`. 모든 요청에 `team_id`가 필요하고, 다른 팀의 항목·신청 ID는 404로 답한다.

## 권한 요약

| 호출 | 구성원 | 담당자 | 팀 관리자·시스템 관리자 |
|---|---|---|---|
| `GET /rewards` | 활성만(포인트 켜짐일 때) | 전부 | 전부 |
| `POST·PATCH /rewards`, 이미지 올리기·지우기 | 403 | 됨 | 됨 |
| `GET /rewards/{id}/image` | 됨 | 됨 | 됨(시스템 관리자는 팀 멤버가 아니어도) |
| `POST /redemptions` | 됨 | 됨 | 됨 |
| `GET /redemptions?mine=1` | 본인 것 | 본인 것 | 본인 것 |
| `GET /redemptions?status=` | 403 | 됨 | 됨 |
| `approve`·`reject`·`fulfill` | 403 | 본인 신청 제외 | 본인 신청 제외 |
| `cancel` | 본인 대기 신청만 | 같음 | 같음 |

게스트와 비활성 사용자는 모두 403.

## 설정 확장 (`GET·PUT /settings?team_id=`)

- GET 응답에 `can_manage_rewards: boolean`(요청자). 팀 관리자에게만 `reward_managers: [{id, username, display_name, active}]`.
- PUT 요청에 `reward_managers?: string[]`. 빼거나 `null`이면 유지. 최대 20명, 중복 없음, 새로 넣는 사람은 활성 팀 멤버(봇·게스트 아님). 어기면 400 `rr.settings.reward_managers_invalid`.

## 카탈로그

### `GET /rewards?team_id=&include_inactive=1`

```json
{"krw_value": 100, "items": [{
  "id": "…", "name": "커피 쿠폰", "description": "", "emoji": "coffee",
  "image_url": "/plugins/…/api/v1/rewards/…/image?v=1734400000000",
  "price": 50, "stock": 12, "limit_count": 1, "limit_period": "month",
  "fulfill_note": "총무팀에서 받아 가세요", "active": true,
  "my_period_count": 0
}]}
```

- `include_inactive=1`은 담당자만. 구성원 응답에서 `fulfill_note`는 빼지 않는다(신청 전에 받는 방법을 알 수 있게).
- `stock: null`은 무제한. `image_url: null`은 이미지 없음. `my_period_count`는 요청자의 이번 기간 신청 수(한도가 있을 때).
- 포인트가 꺼진 팀에서 구성원은 `items: []`.
- 정렬: 활성 먼저, 가격 오름차순, 이름.

### `POST /rewards?team_id=` / `PATCH /rewards/{id}?team_id=`

요청: `{name, description, emoji, price, stock, limit_count, limit_period, fulfill_note, active}`. PATCH는 보낸 필드만 바꾼다.

| 오류 | 상태 | `field` |
|---|---|---|
| `rr.rewards.name_length` | 400 | name |
| `rr.rewards.name_taken` | 409 | name |
| `rr.rewards.description_length` | 400 | description |
| `rr.rewards.emoji_format` | 400 | emoji |
| `rr.rewards.price_range` | 400 | price |
| `rr.rewards.stock_range` | 400 | stock |
| `rr.rewards.limit_invalid` | 400 | limit_count |
| `rr.rewards.note_length` | 400 | fulfill_note |
| `rr.rewards.not_found` | 404 | |

### 이미지

- `PUT /rewards/{id}/image?team_id=`: `multipart/form-data`, 파일 필드 `image`. 413 `rr.rewards.image_too_large`, 415 `rr.rewards.image_type`. 성공 200 `{image_url}`.
- `DELETE /rewards/{id}/image?team_id=`: 200 `{image_url: null}`.
- `GET /rewards/{id}/image?team_id=&v=`: 이미지 바이트. 헤더는 research R10.

## 교환 신청

### `POST /redemptions?team_id=`

요청: `{reward_id, expected_price, request_key}`. 성공 201(같은 `request_key`면 200과 기존 신청):

```json
{"redemption": {"id": "…", "reward_id": "…", "reward_name": "커피 쿠폰", "price": 50,
  "status": "requested", "requested_at": 1734400000000},
 "redeemable": 70}
```

| 오류 | 상태 | 비고 |
|---|---|---|
| `rr.redemptions.points_disabled` | 409 | 포인트 꺼짐 |
| `rr.rewards.not_found` | 404 | 숨긴 항목 포함 |
| `rr.redemptions.sold_out` | 409 | |
| `rr.redemptions.limit_reached` | 409 | |
| `rr.redemptions.not_enough_points` | 409 | `existing_value`: 교환할 수 있는 포인트 |
| `rr.redemptions.price_changed` | 409 | `existing_value`: 지금 가격 |
| `rr.redemptions.no_handler` | 409 | |
| `rr.request.invalid` | 400 | 키 없음·형식 |

### `GET /redemptions?team_id=&mine=1&cursor=` / `GET /redemptions?team_id=&status=open|approved|closed&cursor=`

- `mine=1`: 본인 신청, 최근 것부터 20개.
- `status=open`: requested, 오래된 것부터. `approved`: approved, 오래된 것부터. `closed`: fulfilled·rejected·cancelled, 최근 것부터. 20개씩.
- 담당자용 항목: `{id, user: {id, username, display_name, org_unit_name}, reward_id, reward_name, price, status, requested_at, decided_by, decided_at, decision_note, fulfilled_by, fulfilled_at, fulfill_memo, cancelled_at, fulfilled_count, mine}`. `fulfilled_count`는 그 사람이 같은 항목을 지급받은 횟수, `mine`은 요청자 본인 신청 여부. 칭찬·잔액 정보는 없다.
- 본인용 항목: 위에서 `user`, `fulfilled_count`를 뺀다.

### `POST /redemptions/{id}/approve|reject|fulfill|cancel?team_id=`

요청: approve·fulfill `{note?}`(0~500자), reject `{reason}`(1~500자), cancel `{}`. 성공 200 `{redemption}`.

| 오류 | 상태 |
|---|---|
| `rr.redemptions.not_found` | 404 |
| `rr.redemptions.already_decided` | 409 |
| `rr.redemptions.own_request` | 403 |
| `rr.redemptions.reason_required` | 400 (`field: reason`) |
| `rr.redemptions.note_length` | 400 |
| `rr.forbidden` | 403 |

## 017 확장

- `GET /points/me`: `redeemable`, `pending_recent`, `open_redemptions` 추가. 꺼진 팀에서도 `open_redemptions`를 준다. 내역 줄에 `reward_name`(교환·환불 줄만).
- `POST /recognitions/{id}/cancel`: 포인트가 있는 칭찬은 잔액을 잠근 뒤 15분을 다시 판정해, 지났으면 기존 409 `rr.recognitions.edit_window_closed`.
- 다른 플러그인용 `/papi/v1`과 분석에는 아무것도 더하지 않는다.
