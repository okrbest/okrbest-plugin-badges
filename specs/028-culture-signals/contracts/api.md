# 계약: dashboard 연동

기준 경로는 `/plugins/com.okrbest.badges/api/v1`이다. dashboard 웹앱이 사용자 세션으로 부른다. 플러그인이 없거나 꺼져 있으면 호스트가 404를 준다.

## GET /culture/summary

| 질의 | 뜻 |
|---|---|
| `team_id` | 필수 |
| `period` | `week`(기본, 최근 7일) 또는 `month`(최근 30일) |

권한: 그 팀의 활성 구성원. 게스트, 봇, 비활성 계정은 403이다.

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
- `top_values`는 3개까지, 건수 많은 순서다. 이름은 지금의 이름이다(이름을 바꿨거나 쓰지 않게 된 가치도 나온다).
- `trend.direction`은 `up`, `down`, `flat`이고 `delta`는 차이의 크기(0 이상)다.
- 사람, 칭찬 내용, 포인트는 없다.

| 경우 | 상태 | id |
|---|---|---|
| `team_id` 형식이 틀림, `period`가 `week`·`month`가 아님 | 400 | `rr.request.invalid` |
| 팀의 활성 구성원이 아님(게스트·봇 포함) | 403 | `rr.forbidden` |

## 최근 칭찬 목록

기존 `GET /recognitions?team_id=&tab=all`(010)을 쓴다. 응답의 `items`는 최신순이다. dashboard가 쓰는 값은 `id`, `sender`·`recipients`(`id`, `username`, `display_name`), `message`, `values`, `badge`, `created_at`, `post_link`, `award`다.

요약과 다른 점(dashboard가 알아야 한다):

- **보는 사람마다 다르다.** 목록은 그 사람이 읽을 수 있는 채널의 공개 칭찬만 준다. 요약은 팀 전체의 수다. 그래서 "5건"인데 목록이 3개일 수 있다.
- **수상 카드가 들어 있다.** `award`가 있는 항목은 요약의 칭찬 수에 들어가지 않는다.
- **포인트가 들어 있을 수 있다.** 팀이 카드에 포인트를 보이면 `recipients[].points`와 `award.bonus_points`가 온다. dashboard는 이 값을 화면에 쓰지 않는다(설계 3절 "대시보드에는 포인트를 노출하지 않는다").
- **빈 쪽이 올 수 있다.** `items`가 비어도 `next_cursor`가 있으면 뒤에 더 있다. dashboard는 첫 쪽만 쓰고, 비어 있으면 목록 없이 요약만 보인다.
- 그 밖의 값(`visibility`, `channel`, `cosign_count`, `viewer`, `source_post_link`)도 오지만 dashboard는 쓰지 않는다.

## 웹소켓 이벤트

- 이름: `custom_com.okrbest.badges_rr_culture_changed`(플러그인 이벤트 `rr_culture_changed`)
- 받는 사람: 그 팀
- 내용: `{"team_id": "<팀 ID>"}`
- 때: 공개 칭찬이 바뀔 때마다 보낸다. 올라갔을 때, 보낸 사람이 취소했을 때, 카드가 지워졌을 때, 내용을 고쳤을 때, 함께 칭찬을 더하거나 뺐을 때, 수상 카드가 올라갔을 때다. 비공개 감사에는 보내지 않는다.
- 함께 칭찬처럼 수가 바뀌지 않는 변화에도 오므로, 듣는 쪽은 이벤트를 묶어서(예: 2초) 요약과 목록을 한 번 다시 읽는다.
- 이벤트 없이도 값이 바뀐다(자정이 지나 기간이 넘어갈 때, 팀 시간대나 가치 이름을 바꿀 때). 듣는 쪽은 화면을 다시 열거나 새로 고칠 때도 읽는다.
