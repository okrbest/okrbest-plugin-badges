# API: 시상 투표와 보너스 포인트

023의 API(`specs/023-award-programs/contracts/api.md`)에 더한다. 바뀌지 않은 값과 오류는 023과 같다.

## 관리자

### GET /award_programs?team_id

`programs[]`에 더함:

```json
{"selection": "vote", "vote_days": 3, "bonus_points": 50}
```

`cycles[]`에 `"vote_ends_on": "2026-12-13"`(투표 마지막 날, 위원 선정이면 null)과 `"voters": 12`를 더한다. `voters`는 투표가 끝난 뒤에만 투표한 사람 수이고, 투표 중이면 null이다. 위원 선정 회차는 두 값을 뺀다. 맨 위에 `"points_enabled": true`를 더한다.

### POST·PUT /award_programs

요청에 더함(빼면 새 프로그램은 기본값, 고칠 때는 저장 값):

```json
{"selection": "vote", "vote_days": 3, "bonus_points": 50}
```

| 상황 | 응답 |
|---|---|
| `selection`이 `committee`·`vote`가 아님 | 400 `rr.request.invalid` `selection` |
| `vote_days`가 1~14가 아님 | 400 `rr.awards.vote_days_invalid` `vote_days` |
| 투표 기간이 다음 회차 시작일과 겹침 | 400 `rr.awards.period_invalid` `vote_days` |
| `bonus_points`가 0~10,000이 아님 | 400 `rr.awards.bonus_invalid` `bonus_points` |
| 포인트를 끈 팀에서 저장 값과 다른 `bonus_points` | 400 `rr.awards.bonus_points_off` `bonus_points` |

끝낸 프로그램의 위원 바꾸기(023 I1)는 세 값도 저장 값과 같아야 한다. 다르면 409 `rr.awards.ended`.

## 구성원

### GET /awards, GET /awards/cycles/{id}

회차 항목에 더함:

```json
{
  "status": "voting", "selection": "vote", "vote_ends_on": "2027-01-13", "bonus_points": 50,
  "can_vote": true, "my_vote": {"id": "…", "username": "…", "display_name": "…"}, "voters": null
}
```

- `status`에 `voting`이 더해진다(추천 마감 뒤 투표 마감 전).
- `vote_ends_on`: 투표 마지막 날. 위원 선정이면 null.
- `bonus_points`: 회차의 보너스. 0이면 없음.
- `can_vote`: 투표 기간이고 요청한 사람이 대상의 활성 구성원일 때 true.
- `my_vote`: 내 표의 후보. 없으면 null.
- `voters`: 투표한 사람 수. 관리자와 위원이 투표가 끝난 뒤에만 숫자, 그 밖에는 null.
- 위원 선정 회차는 투표 값(`selection`~`voters`)을 빼고, 보너스가 0이면 `bonus_points`도 뺀다. 023과 같은 응답이 된다. 웹앱은 빠진 값을 위원 선정·보너스 없음으로 읽는다.

`results[]`는 그대로다(득표수 없음).

`GET /awards`는 열린 회차 가운데 보너스가 있는 회차가 있으면 맨 위에 `"points_enabled": true|false`를 더한다. 패널은 포인트가 켜졌을 때만 보너스를 보인다. 없으면 빠진다(023과 같은 응답).

### GET /awards/cycles/{id}/candidates → 200

```json
{"candidates": [{"id": "…", "username": "…", "display_name": "…"}]}
```

투표 기간에 대상의 활성 구성원에게만 답한다. 추천받은 활성 구성원을 이름순으로 보이고 요청한 사람 자신은 뺀다. 사유와 득표수는 없다.

| 상황 | 응답 |
|---|---|
| 투표 기간이 아님 | 409 `rr.awards.not_voting` |
| 대상이 아님 | 403 `rr.awards.not_eligible` |

### PUT /awards/cycles/{id}/vote `{"nominee_id": "…"}` → 200 회차 항목

### DELETE /awards/cycles/{id}/vote → 200 회차 항목. 표가 없어도 200

거두기는 활성 구성원이면 된다(023의 추천 거두기와 같다).

| 상황 | 응답 |
|---|---|
| 투표 기간이 아님 | 409 `rr.awards.not_voting` |
| 요청한 사람이 대상이 아님 | 403 `rr.awards.not_eligible` |
| 자기 자신 | 400 `rr.awards.vote_self` `nominee_id` |
| 추천받지 않았거나 활성 구성원이 아님 | 400 `rr.awards.candidate_invalid` `nominee_id` |

## 위원

### GET /awards/cycles/{id}/nominations

`nominees[]`에 `"votes": 3`을 더한다. 투표 방식 회차에서 투표가 끝난 뒤에만 있고(0표도 숫자), 그 밖에는 빠진다. 숫자가 있으면 득표가 많은 순, 같으면 023의 순서다. 누가 투표했는지는 응답에 없다.

회차에 보너스가 있으면 `"points_enabled": true|false`를 더한다. 지금 확정하면 보너스가 지급되는지 미리 보이는 값이다. 보너스가 없으면 빠진다(023과 같은 응답).

### POST /awards/cycles/{id}/decision

| 상황 | 응답 |
|---|---|
| 추천 기간이거나 투표 기간 | 409 `rr.awards.still_open` |

응답의 `cycle`에 위 회차 항목 값이 있다. 성공하면 수상자마다 보너스가 지급된다(`data-model.md` 보너스 지급). 포인트가 꺼져 있으면 지급하지 않고 성공한다.

## 기존 응답에 더하는 값

- 칭찬 카드의 `award`: `{"name": "이달의 동료", "bonus_points": 50}`. `bonus_points`는 실제로 지급한 양이고 0이면 없다. 팀의 포인트나 카드 표시가 꺼져 있으면 0으로 보낸다.
- `GET /points/me`, `GET /points/people/{user_id}`의 내역: 새 종류 `award_bonus`. `award_name`에 회차 이름이 있다. 보낸 사람은 없다.
- `GET /audit`: 종류 `award`, 동작 `award_bonus_paid`. detail은 `points`, `program`.
