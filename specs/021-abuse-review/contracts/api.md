# API: 상호 지급 검토 목록

모두 `/plugins/<id>/papi/v1` 아래이고 `team_id`가 필요하다. 팀 관리자·시스템 관리자가 아니면 403 `rr.forbidden`, 형식이 틀리면 400 `rr.request.invalid`다.

## GET /points/reviews?team_id&cursor

```json
{
  "items": [{
    "user_a": "…", "user_b": "…",
    "count_ab": 3, "points_ab": 60, "count_ba": 2, "points_ba": 40,
    "last_at": 1797000000000, "can_review": true
  }],
  "next_cursor": ""
}
```

50건씩, `last_at`이 큰 것부터. `can_review`는 요청한 사람이 둘 중 하나면 false다.

## GET /points/reviews/recognitions?team_id&user_a&user_b&through_at&cursor

센 칭찬을 최근 것부터 20건씩 준다.

```json
{
  "items": [{"id": "…", "sender_id": "…", "recipient_id": "…", "points": 20, "created_at": 1797000000000, "permalink": null}],
  "next_cursor": ""
}
```

- `user_a < user_b`가 아니거나 `through_at`이 1 이상의 정수가 아니면 400.
- `through_at`까지 센 짝이 기준 아래면 409 `rr.reviews.not_listed`, 이미 확인했으면 409 `rr.reviews.already_reviewed`.
- 칭찬 본문은 없다. `permalink`는 요청한 사람이 볼 수 있는 카드에만 있다.

## POST /points/reviews?team_id

```json
{"user_a": "…", "user_b": "…", "through_at": 1797000000000, "note": "상호 프로젝트라 문제없음"}
```

성공은 204다.

| 상황 | 응답 |
|---|---|
| 메모가 500자를 넘음 | 400 `rr.reviews.note_length`, field `note` |
| 자기가 포함된 짝 | 403 `rr.reviews.self` |
| 이미 그 시각까지 확인함 | 409 `rr.reviews.already_reviewed` |
| 기준 아래로 내려감 | 409 `rr.reviews.not_listed` |

## GET /audit 변경

`category=review`를 받는다. `user_id`로 거르면 `review` 줄은 `entity_id`가 그 사람인 것도 나온다.
