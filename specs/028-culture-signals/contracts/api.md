# 계약: dashboard 연동

기준 경로는 `/plugins/com.okrbest.badges/api/v1`이다. dashboard 웹앱이 사용자 세션으로 부른다. 플러그인이 없거나 꺼져 있으면 호스트가 404를 준다.

## GET /culture/summary

| 질의 | 뜻 |
|---|---|
| `team_id` | 필수 |
| `period` | `week`(기본, 최근 7일) 또는 `month`(최근 30일) |

권한: 그 팀의 활성 구성원.

```json
{
  "period": "week",
  "from": "2026-12-17", "to": "2026-12-23",
  "previous_from": "2026-12-10", "previous_to": "2026-12-16",
  "recognitions": 5,
  "givers": 3,
  "receivers": 4,
  "participants": 6,
  "top_values": [{"id": "v1", "name": "협업", "count": 3}],
  "previous_recognitions": 2,
  "trend": {"direction": "up", "delta": 3}
}
```

- 세는 것: 사람이 보낸 공개 칭찬 가운데 카드가 남아 있는 것. 날짜는 팀 시간대다.
- `participants`는 보냈거나 받은 사람을 한 번씩 센 수다.
- `top_values`는 3개까지, 건수 많은 순서다.
- `trend.direction`은 `up`, `down`, `flat`이고 `delta`는 차이의 크기(0 이상)다.
- 사람, 칭찬 내용, 포인트는 없다.

| 경우 | 상태 | id |
|---|---|---|
| `team_id` 형식이 틀림, `period`가 `week`·`month`가 아님 | 400 | `rr.request.invalid` |
| 팀의 활성 구성원이 아님 | 403 | `rr.forbidden` |

## 최근 칭찬 목록

기존 `GET /recognitions?team_id=&tab=all`(010)을 쓴다. 응답의 `items`는 최신순이고 항목마다 `id`, `sender`·`recipients`(`id`, `username`, `display_name`), `message`, `values`, `badge`, `created_at`, `post_link`가 있다. dashboard는 앞의 몇 개만 쓴다.

## 웹소켓 이벤트

- 이름: `custom_com.okrbest.badges_rr_culture_changed`(플러그인 이벤트 `rr_culture_changed`)
- 받는 사람: 그 팀
- 내용: `{"team_id": "<팀 ID>"}`
- 때: 공개 칭찬이 올라갔을 때, 보낸 사람이 취소했을 때, 카드가 지워졌을 때. 비공개 감사와 수상 카드에는 보내지 않는다.
- 듣는 쪽은 이벤트를 받으면 요약과 목록을 다시 읽는다.
