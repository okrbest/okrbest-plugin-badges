# API: 떠난 사람의 포인트 정산

기존 화면용 API 아래이고 `team_id`가 필요하다. 팀 관리자·시스템 관리자가 아니면 403 `rr.forbidden`, 형식이 틀리면 400 `rr.request.invalid`다.

## GET /points/departed?team_id&cursor

```json
{
  "krw_value": 100,
  "items": [{"user_id": "…", "balance": 80, "krw_amount": 8000, "left_at": 1797000000000, "open_requests": 1, "can_settle": true}],
  "next_cursor": ""
}
```

50명씩, 최근에 떠난 순서. `left_at`은 모르면 null, 원화 값은 팀에 값이 없으면 null이다. 요청한 사람 자신이면 `can_settle`이 false다.

## GET /points/departed/{user_id}?team_id&cursor

`GET /points/people/{user_id}`와 같은 모양이다. 떠난 사람이 아니면 409 `rr.departed.returned`.

## POST /points/departed/{user_id}?team_id

```json
{"outcome": "paid", "points": 80, "note": "12월 급여에 포함"}
```

`points`는 관리자가 본 잔액이다. 성공은 204다.

| 상황 | 응답 |
|---|---|
| 결과가 `paid`·`none`이 아님, `points`가 1 이상의 정수가 아님 | 400 `rr.request.invalid` |
| 메모가 500자를 넘음 | 400 `rr.departed.note_length`, field `note` |
| 자기 자신 | 403 `rr.departed.self` |
| 떠난 사람이 아님 | 409 `rr.departed.returned` |
| 잔액이 `points`와 다름(이미 정산한 경우 포함) | 409 `rr.departed.changed` |
| 받은 지 15분이 안 된 포인트가 있음 | 409 `rr.departed.recent` |

위에서부터 먼저 맞는 것으로 답한다.

## 기존 응답에 더하는 값

- `GET /settlement`: 떠난 사람의 잔액이 있을 때만 `departed: {points, krw_amount}`. `outstanding`에 들어 있는 몫이다.
- 지급 줄(`GET /settlement`, `/settlement/payouts`): 떠난 사람 정산이면 `departed: true`, `reward_name`은 빈 문자열. 다른 줄에는 필드가 없다.
- `/settlement/payouts.csv`: 열은 그대로다. 리워드 칸에 "떠난 사람 정산"이 들어간다.
- `GET /points`: 내역의 `kind`에 `departed_settlement`. `actor_id`는 null이고 메모는 없다.
- `GET /audit`: `category=departure`를 받는다.

## 바뀌는 기존 동작

- `POST /redemptions`: 그 팀의 활성 구성원이 아니면 403 `rr.forbidden`이다. 전에는 팀 밖의 시스템 관리자가 신청할 수 있었다(FR-005). 저장된 신청의 재시도는 그대로 200이다.
