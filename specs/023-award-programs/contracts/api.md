# API: 시상 프로그램

기존 화면용 API 아래다. 형식이 틀리면 400 `rr.request.invalid`, 권한이 없으면 403 `rr.forbidden`, 다른 팀이거나 없으면 404 `rr.awards.not_found`.

## 관리자(팀 관리자·시스템 관리자)

### GET /award_programs?team_id

```json
{
  "today": "2026-12-20",
  "channel_ready": true,
  "programs": [{
    "id": "…", "name": "이달의 동료", "description": "", "cadence": "monthly", "active": true,
    "next": {"start_on": "2027-01-01", "end_on": "2027-01-10"},
    "scope_unit": {"id": "…", "name": "개발본부"}, "badge": {"id": "…", "name": "…", "image": "…", "image_type": "emoji"},
    "committee": [{"id": "…", "username": "…", "display_name": "…", "active": true}],
    "cycles": [{"id": "…", "starts_on": "…", "ends_on": "…", "status": "selecting", "nominations": 4}]
  }],
  "units": [{"id": "…", "name": "개발본부"}],
  "badges": [{"id": "…", "name": "…", "image": "…", "image_type": "emoji"}]
}
```

`next`는 더 열 회차가 없으면 null. `scope_unit`은 팀 전체면 null, 없어진 부서면 이름이 빈 문자열. `cycles`는 프로그램마다 열려 있는 회차 전부와 마지막으로 끝난 회차 하나. `badges`는 요청한 관리자가 줄 수 있는 배지.

### POST /award_programs?team_id → 201, PUT /award_programs/{id}?team_id → 200

```json
{"name": "이달의 동료", "description": "", "cadence": "monthly", "start_on": "2027-01-01", "end_on": "2027-01-10",
 "scope_unit_id": null, "badge_id": "…", "committee_ids": ["…"]}
```

응답은 프로그램 하나(위 `programs`의 모양). PUT에서 `start_on`·`end_on`이 둘 다 null이면 다음 회차 일정을 그대로 둔다. 다음 회차가 없는 프로그램은 새 날짜를 보내면 다시 열린다. 저장한 뒤 시작일이 된 회차를 바로 연다.

| 상황 | 응답 |
|---|---|
| 이름 / 소개 길이 | 400 `rr.awards.name_length` `name` / `rr.awards.description_length` `description` |
| 기간이 거꾸로이거나 90일을 넘거나 다음 회차와 겹침, 종료일이 날짜가 아님 | 400 `rr.awards.period_invalid` `end_on` |
| 시작일이 없거나 날짜가 아님, 이미 연 회차와 겹침 | 400 `rr.awards.period_invalid` `start_on` |
| 시작일이 오늘보다 앞(바꾸지 않은 값 제외) | 400 `rr.awards.start_past` `start_on` |
| 없는 부서(바꾸지 않은 값 제외) | 400 `rr.awards.scope_invalid` `scope_unit_id` |
| 없거나 줄 수 없는 배지(바꾸지 않은 값 제외) | 400 `rr.awards.badge_invalid` `badge_id` |
| 위원이 0명, 10명 초과, 중복, 활성 구성원이 아님(이미 위원인 사람 제외) | 400 `rr.awards.committee_invalid` `committee_ids` |
| 끝낸 프로그램을 고침. 단 진행 중인 회차가 있으면 위원만 바꿀 수 있다(다른 값은 그대로, 날짜는 둘 다 null) | 409 `rr.awards.ended` |

### POST /award_programs/{id}/end?team_id → 204

이미 끝났어도 204다.

## 구성원

### GET /awards?team_id

```json
{
  "cycles": [{
    "id": "…", "name": "이달의 동료", "description": "", "starts_on": "…", "ends_on": "…", "status": "nominating",
    "scope_unit": null, "badge": {"…": "…"}, "can_nominate": true, "is_committee": false,
    "my_nomination": {"nominee": {"id": "…", "username": "…", "display_name": "…"}, "reason": "…"}
  }],
  "results": [{"id": "…", "name": "이달의 동료", "decided_at": 0, "winners": [{"user": {"…": "…"}, "permalink": "…"}]}]
}
```

열려 있는 회차 전부(마감이 이른 순)와 최근에 끝난 20회. 수상 없이 끝난 회차(`winners: []`)는 관리자와 그 위원에게만 있다. 카드가 없으면 `permalink`는 빈 문자열. 게스트에게는 둘 다 빈 목록이다(추천 대상이 아니고 칭찬 채널을 못 볼 수 있다).

### GET /awards/cycles/{id} → 위 `cycles`의 항목 하나. 끝난 회차도 답한다(`status`: `decided`·`no_award`)

### PUT /awards/cycles/{id}/nomination `{"nominee_id": "…", "reason": "…"}` → 200 회차 항목

### DELETE /awards/cycles/{id}/nomination → 200 회차 항목. 추천이 없어도 200

추천 기간이 끝났으면 409. 활성 구성원이면 거둘 수 있다: 추천한 뒤 시상의 부서를 떠난 사람도 거둘 수 있다(게스트는 403).

| 상황 | 응답 |
|---|---|
| 마감됐거나 끝남 | 409 `rr.awards.closed` |
| 요청한 사람이 대상이 아님 | 403 `rr.awards.not_eligible` |
| 자기 자신 | 400 `rr.awards.nominee_self` `nominee_id` |
| 추천받을 수 없는 사람 | 400 `rr.awards.nominee_invalid` `nominee_id` |
| 사유 길이 | 400 `rr.awards.reason_length` `reason` |

## 위원(그 프로그램의 활성 위원)

### GET /awards/cycles/{id}/nominations

```json
{"cycle": {"…": "…"}, "nominees": [{
  "user": {"id": "…", "username": "…", "display_name": "…"}, "can_win": true,
  "nominations": [{"nominator": {"…": "…"}, "reason": "…"}]
}]}
```

추천이 많은 순, 같으면 먼저 추천받은 순. `can_win`은 활성 구성원이고 요청한 위원 자신이 아닐 때 true.

### POST /awards/cycles/{id}/decision `{"winner_ids": ["…"]}` → 200 `{"cycle": {…}, "unposted": 0}`

빈 목록이면 수상 없이 마친다. `unposted`는 올리지 못한 카드 수다.

| 상황 | 응답 |
|---|---|
| 아직 추천 기간 | 409 `rr.awards.still_open` |
| 이미 정해짐 | 409 `rr.awards.already_decided` |
| 자기 자신 | 403 `rr.awards.winner_self` |
| 5명 초과, 중복, 추천받지 않았거나 활성 구성원이 아님 | 400 `rr.awards.winners_invalid` `winner_ids` |
| 수상자가 있는데 칭찬 채널을 쓸 수 없음 | 409 `rr.awards.channel_required` |

## 기존 응답에 더하는 값

- 칭찬 카드(`GET /recognitions/{id}`, 패널 목록): 수상 카드면 `award: {"name": "이달의 동료"}`, 아니면 필드가 없다.
