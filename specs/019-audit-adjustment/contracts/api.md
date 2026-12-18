# API 계약: 감사 기록과 잔액 조정

경로 앞부분은 `/plugins/<플러그인 ID>/api/v1`. 요청 사용자는 `Mattermost-User-Id`. 오류 본문은 기존 형식 `{id, message, status_code, field?}`. 모든 요청에 `team_id`가 필요하다.

## 권한 요약

| 호출 | 구성원 | 리워드 담당자 | 팀 관리자·시스템 관리자 |
|---|---|---|---|
| `GET /points/people/{user_id}` | 403 | 403 | 됨 |
| `POST /points/adjustments` | 403 | 403 | 됨(자기 자신 제외) |
| `GET /audit` | 403 | 403 | 됨 |

게스트, 비활성 사용자, 다른 팀 사람은 모두 403(`rr.forbidden`). 시스템 관리자는 팀 멤버가 아니어도 된다(기존 `manage_team` 규칙).

## `GET /points/people/{user_id}?team_id=&cursor=`

한 사람의 잔액과 장부 내역(관리자용). 대상이 그 팀의 활성 구성원(봇·게스트 아님)이 아니면 404 `rr.points.person_not_found`.

응답 200:

```json
{
  "user_id": "…",
  "balance": 60,
  "redeemable": 60,
  "pending_recent": 0,
  "entries": [
    {"id": "…", "kind": "recognition", "delta": 30, "actor_id": "보낸 사람", "recognition_id": "…", "permalink": "…", "private": false, "created_at": 0},
    {"id": "…", "kind": "recognition", "delta": 20, "actor_id": null, "recognition_id": null, "permalink": null, "private": true, "created_at": 0},
    {"id": "…", "kind": "redemption", "delta": -50, "reward_name": "커피 쿠폰", "created_at": 0},
    {"id": "…", "kind": "adjustment", "delta": 10, "actor_id": "조정한 사람", "reason": "…", "created_at": 0}
  ],
  "next_cursor": "…"
}
```

- 20줄씩, 최근 것부터. 커서는 `/points/me`와 같은 형식이다.
- `private: true`인 줄(감사 메시지 받음·취소)은 `actor_id`, `recognition_id`, `permalink`가 늘 `null`이다(FR-004).
- `permalink`는 요청한 관리자가 그 카드를 볼 수 있을 때만 있다.
- 포인트가 꺼진 팀에서도 답한다.

## `POST /points/adjustments?team_id=`

요청:

```json
{"user_id": "…", "delta": 10, "reason": "행사 상품 지급 누락", "request_key": "클라이언트가 만든 26~64자"}
```

성공 200 `{"user_id", "balance", "redeemable", "entry"}`(`entry`는 위 조정 줄 모양). 같은 `request_key`로 다시 보내면 처음 결과를 200으로 돌려주고 아무것도 바꾸지 않는다.

| 오류 | 상태 | 비고 |
|---|---|---|
| `rr.adjust.amount_invalid` | 400 | `field: delta`. 0, 100,000 초과, 정수 아님 |
| `rr.adjust.reason_required` | 400 | `field: reason`. 비었거나 공백뿐 |
| `rr.adjust.reason_length` | 400 | `field: reason`. 500자 초과 |
| `rr.adjust.self` | 403 | 자기 자신 |
| `rr.points.person_not_found` | 404 | 활성 구성원 아님, 봇·게스트 |
| `rr.adjust.not_enough_redeemable` | 409 | 줄이는 양이 교환할 수 있는 포인트보다 큼. 문구에 금액을 넣지 않는다 |
| `rr.request.invalid` | 400 | 키 없음·형식 |
| `rr.forbidden` | 403 | |

## `GET /audit?team_id=&category=&user_id=&cursor=`

- `category`: 없음(전체) 또는 `adjustment`·`settings`·`reward`·`redemption`·`recognition`. 그 밖의 값은 400 `rr.request.invalid`.
- `user_id`: 그 사람이 한 사람이거나 대상 사람인 줄만.
- 50줄씩, 최근 것부터.

응답 200:

```json
{
  "items": [
    {"id": "…", "actor_id": "…", "subject_id": "…", "category": "redemption", "action": "redemption_rejected",
     "entity_type": "redemption", "entity_id": "…", "detail": {"reward_name": "커피 쿠폰", "price": 50, "reason": "…"}, "created_at": 0}
  ],
  "next_cursor": "…"
}
```

`detail` 모양은 [data-model.md](../data-model.md)의 표를 따른다.

## 기존 API 변경

- `GET /points/me`: 내역 줄에 `kind: "adjustment"`가 나오고, 그 줄에 `actor_id`(조정한 사람)와 `reason`이 있다. 다른 줄은 그대로다.
- `GET /settings`: 바뀌지 않는다. 웹앱은 기존 `can_manage`로 포인트 관리 탭을 보인다.
- 설정 저장, 리워드 API, 교환 신청·처리 API의 요청·응답은 그대로다. 같은 트랜잭션에서 감사 줄을 쓰지 못하면 기존 500 `rr.internal`로 답하고 아무것도 바꾸지 않는다.
- 다른 플러그인용 `/papi/v1`과 분석에는 아무것도 더하지 않는다.
