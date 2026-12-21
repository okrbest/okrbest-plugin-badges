# API: 동료 피드백

화면용 API(`/api/v1`) 아래다. 형식이 틀리면 400 `rr.request.invalid`, 팀의 활성 구성원이 아니면(게스트·봇 포함) 403 `rr.forbidden`, 없거나 볼 수 없는 요청·피드백은 404 `rr.feedback.not_found`. 볼 수 없는 것과 없는 것을 구별하지 않는다. 사람은 `{"id", "username", "display_name", "active"}`로 보인다.

## GET /feedback?team_id

피드백 탭.

```json
{
  "today": "2026-12-21",
  "due": {"default": "2026-12-28", "min": "2026-12-22", "max": "2027-01-20"},
  "can_publish": true,
  "to_answer": [{"id": "…", "requester": {…}, "topic": "발표 어땠나요", "due_on": "2026-12-28", "source_post_id": "…"}],
  "my_requests": [{
    "id": "…", "topic": "…", "due_on": "…", "status": "open", "source_post_id": null, "created_at": 0,
    "asks": [{"user": {…}, "answered": true}],
    "answers": [/* feedback, 아래 모양 */]
  }],
  "received": [/* feedback */],
  "sent": [/* feedback */]
}
```

- `to_answer`: 내가 대상이고 아직 응답하지 않은 열린 요청 전부(마감일 순).
- `my_requests`: 최근 20개. `received`: 최근 50개(응답과 먼저 주기). `sent`: 최근 20개.
- `can_publish`: 칭찬 채널을 쓸 수 있다.

feedback 모양:

```json
{"id": "…", "request_id": null, "topic": "…", "giver": {…}, "receiver": {…},
 "strengths": "…", "suggestions": "", "publish": "none", "recognition_post_id": null, "created_at": 0}
```

`topic`은 응답이면 요청의 주제. `publish`는 `none`·`asked`·`declined`·`published`·`withdrawn`. `recognition_post_id`는 `published`일 때만 있다.

## POST /feedback/requests?team_id → 201

```json
{"topic": "이번 발표 어땠나요", "user_ids": ["…"], "due_on": "2026-12-28", "source_post_id": null}
```

응답은 `my_requests`의 항목 하나.

| 상황 | 응답 |
|---|---|
| 주제가 비었거나 100자 초과 | 400 `rr.feedback.topic_length` `topic` |
| 대상 0명·6명 이상·중복·자기 자신 | 400 `rr.feedback.asks_invalid` `user_ids` |
| 대상이 활성 구성원이 아님(게스트·봇·비활성·다른 팀) | 400 `rr.feedback.ask_not_allowed` `user_ids` |
| 마감일이 날짜가 아니거나 범위 밖 | 400 `rr.feedback.due_invalid` `due_on` |
| 원본을 읽을 수 없음 | 400 `rr.feedback.source_invalid` `source_post_id` |
| 열어 둔 요청이 10개 | 409 `rr.feedback.too_many_open` |

## GET /feedback/requests/{id}?team_id

요청자와 요청 대상만. 요청 DM 카드와 응답 대화상자가 쓴다.

```json
{"id": "…", "requester": {…}, "topic": "…", "due_on": "…", "status": "open", "source_post_id": null,
 "open": true, "is_requester": false, "answered": false}
```

요청자에게는 `asks`(위 모양)를 더한다. 요청 대상에게는 다른 대상을 보이지 않는다.

## POST /feedback/requests/{id}/answer?team_id → 201

```json
{"strengths": "…", "suggestions": ""}
```

응답은 feedback 하나.

| 상황 | 응답 |
|---|---|
| 좋았던 점 10자 미만·1,000자 초과 | 400 `rr.feedback.strengths_length` `strengths` |
| 더 좋아질 점 1,000자 초과 | 400 `rr.feedback.suggestions_length` `suggestions` |
| 요청 대상이 아님 | 404 `rr.feedback.not_found` |
| 마감이 지났거나 닫힘, 요청자가 활성 구성원이 아님 | 409 `rr.feedback.closed` |
| 이미 응답함 | 409 `rr.feedback.answered` |

## POST /feedback?team_id → 201

먼저 주기.

```json
{"receiver_id": "…", "topic": "", "strengths": "…", "suggestions": ""}
```

| 상황 | 응답 |
|---|---|
| 받는 사람이 자기 자신·활성 구성원이 아님 | 400 `rr.feedback.receiver_invalid` `receiver_id` |
| 주제 100자 초과 | 400 `rr.feedback.topic_length` `topic` |
| 좋았던 점·더 좋아질 점 길이 | 위와 같음 |

## GET /feedback/{id}?team_id

준 사람과 받은 사람만. feedback 하나. 동의 DM 카드가 쓴다.

## POST /feedback/{id}/publish_request?team_id → 200

받은 사람만. 공개 상태를 `asked`로 바꾸고 준 사람에게 동의 DM을 보낸다. 응답은 feedback 하나.

| 상황 | 응답 |
|---|---|
| 받은 사람이 아님 | 404 `rr.feedback.not_found` |
| 이미 요청·거절·공개함 | 409 `rr.feedback.publish_done` |
| 칭찬 채널이 없음 | 409 `rr.feedback.no_channel` |
| 준 사람이 활성 구성원이 아님 | 409 `rr.feedback.giver_inactive` |

## POST /feedback/{id}/publish?team_id → 200

준 사람만. `{"agree": true}`이면 칭찬을 올리고, `false`이면 거절한다. 응답은 feedback 하나.

| 상황 | 응답 |
|---|---|
| 준 사람이 아님 | 404 `rr.feedback.not_found` |
| 공개 상태가 `asked`가 아님(동시 동의 포함) | 409 `rr.feedback.publish_done` |
| 칭찬 채널이 없음 | 409 `rr.feedback.no_channel` |
| 받은 사람이 활성 구성원이 아님 | 409 `rr.feedback.receiver_inactive` |
| 칭찬을 올리지 못함 | 500 `rr.feedback.publish_failed`(상태는 `asked`로 돌아간다) |
