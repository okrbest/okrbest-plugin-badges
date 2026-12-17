# 계약: API

경로 앞부분은 `/plugins/com.okrbest.badges/api/v1`. 모든 요청은 로그인한 사용자다. 오류 본문과 ID는 기존 `writeRecognitionError` 형식(`rr.request.invalid`, `rr.forbidden`, `rr.not_found` 등)을 따른다.

## 1. 칭찬 설정 확장 — `GET/PUT /settings?team_id=`

### GET 응답에 더하는 필드

```json
{
  "celebrations": {"enabled": true, "anniversary_years": "default"},
  "celebration_managers": [
    {"user_id": "u1", "active": true}
  ],
  "can_manage_celebrations": false
}
```

- `celebrations`: 늘 있다. 저장한 적 없는 팀은 `{true, "default"}`.
- `celebration_managers`: 지정된 사람과 지금 팀 활성 멤버인지. 팀 멤버면 읽을 수 있다(이름은 웹앱이 사용자 정보로 그린다).
- `can_manage_celebrations`: 요청한 사람이 팀 관리자이거나 활성 인사 담당자이면 참.

### PUT 요청에 더하는 필드(선택)

```json
{
  "celebrations": {"enabled": false, "anniversary_years": "every"},
  "celebration_manager_ids": ["u1", "u2"]
}
```

- 둘 다 빼거나 `null`이면 저장된 값을 그대로 둔다.
- `celebrations`를 보내면 두 필드가 모두 있어야 한다. `anniversary_years`는 `default`·`every`만. 어기면 400 `rr.request.invalid`.
- `celebration_manager_ids`는 그 팀 활성 멤버(게스트·봇 제외)만, 중복 없이, 20명까지. 어기면 400 `rr.request.invalid`. 빈 배열은 모두 지정 해제다. 이미 지정된 사람은 팀을 떠났거나 비활성이어도 목록에 남길 수 있다(권한은 없고 표시만 남음, research R6). 웹앱은 목록이 바뀌었을 때만 이 필드를 보낸다.
- 팀 관리자만 PUT할 수 있다(기존 403). 응답은 GET과 같다.

## 2. 축하 탭 — `GET /celebrations?team_id=`

권한: 팀 관리자 또는 활성 인사 담당자. 아니면 403 `rr.forbidden`.

```json
{
  "members": [
    {"user_id": "u1", "birthday": {"month": 3, "day": 14}, "hire_date": "2023-05-02",
     "updated_by": "u9", "updated_at": 1765000000000}
  ],
  "left": [
    {"user_id": "u7", "birthday": null, "hire_date": "2019-01-07", "updated_by": "u9", "updated_at": 1760000000000}
  ],
  "upcoming": [
    {"user_id": "u1", "kind": "birthday", "years": 0, "date": "2026-12-19",
     "post_date": "2026-12-18", "skipped": "birthday_off"}
  ]
}
```

- `members`: 팀 활성 멤버(게스트·봇 제외) 전원. 정보가 없으면 `birthday`·`hire_date`가 `null`이고 `updated_*`가 빠진다.
- `left`: 정보가 있지만 팀 활성 멤버가 아닌 사람.
- `upcoming`: 오늘(팀 시각)부터 7일 동안 올라갈 카드. `post_date`는 실제 게시 날짜(토·일이면 금요일). 본인 설정으로 빠지는 카드는 `skipped`(`birthday_off`·`anniversary_off`)를 붙인다. 그해 게시 기록(`rr_celebration_posts`, 올라갔거나 올리는 중)이 있는 카드는 다시 올라가지 않으므로 넣지 않는다. 팀이 축하를 껐거나 칭찬 채널이 없으면 응답에 `"paused": "disabled"` 또는 `"paused": "no_channel"`을 더한다.

## 3. 한 사람 저장 — `PUT /celebrations/{user_id}?team_id=`

```json
{"birthday": {"month": 3, "day": 14}, "hire_date": "2023-05-02"}
```

- 권한은 2와 같다. 대상은 팀 활성 멤버이거나 `left`에 있는 사람이다.
- `birthday`·`hire_date`는 필수 키이고 `null`이면 그 값을 지운다. 둘 다 `null`이면 행을 지운다.
- 생일: 월 1~12, 그 달에 있는 날(2월은 29까지). 입사일: `YYYY-MM-DD`이고 실제 날짜, 1900-01-01 이후(4의 CSV와 같은 검사).
- 응답: 저장 뒤 그 사람의 줄(2의 `members` 항목 형식). 지웠으면 204.

## 4. CSV 등록 — `POST /celebrations/import?team_id=`

```json
{"csv": "username,birthday,hire_date\nminji,03-14,2023-05-02\n", "apply": false}
```

- 권한은 2와 같다. 본문은 2 MiB까지, 데이터 줄은 5,000줄까지. 넘으면 400 `rr.celebrations.csv_too_large`.
- 형식: UTF-8(앞의 BOM은 지움). CP949 파일은 웹앱이 UTF-8로 바꿔 보낸다. 첫 줄은 머리글. 영어 `username,birthday,hire_date` 또는 한국어 `사용자명,생일,입사일`. 열 순서는 자유, 대소문자와 앞뒤 공백 무시. 모르는 열과 이름 없는 열은 무시하고, 아는 열이 두 번 나오면 머리글 오류다. `username`(사용자명) 열은 필수이고 나머지 둘 중 하나 이상이 있어야 한다. 어기면 400 `rr.celebrations.csv_header`.
- 사람 찾기: 값이 `@`를 포함하고 `@`로 시작하지 않으면 이메일, 아니면 앞의 `@`를 뗀 사용자 이름.
- 칸: 생일 `MM-DD`, 입사일 `YYYY-MM-DD`(둘 다 한 자리 월·일 허용, 예: `3-14`, `2023-5-2`). 한 사람 저장(3)의 입사일은 그대로 `YYYY-MM-DD`다. 빈 칸은 "그대로 두기".
- 틀린 줄과 이유 코드:
  - `user_not_found`: 사용자가 없다
  - `not_member`: 그 팀 활성 멤버가 아니거나 게스트·봇이다
  - `bad_birthday`: 생일 형식·날짜가 틀렸다(연도가 붙은 값 포함)
  - `bad_hire_date`: 입사일 형식·날짜가 틀렸거나 1900-01-01 이전이다(3의 한 사람 저장과 같은 검사)
  - `duplicate`: 같은 파일에서 같은 사람이 이미 나왔다(두 번째 줄부터)
  - `empty`: 생일·입사일이 모두 비었다
- 응답(`apply`와 상관없이 같은 형식):

```json
{
  "added": 3, "changed": 1, "unchanged": 2,
  "errors": [{"line": 5, "value": "nobody", "reason": "user_not_found"}],
  "applied": false
}
```

- `apply: false`는 아무것도 저장하지 않는다. `apply: true`는 같은 내용을 다시 검사하고 맞는 줄만 한 트랜잭션으로 저장한 뒤 `applied: true`를 돌려준다. `line`은 머리글을 1로 센 파일 줄 번호다.

## 5. 본인 정보 — `GET /celebrations/me?team_id=`

- 팀 활성 멤버면 누구나. 응답은 요청한 사람 본인의 정보뿐이다.

```json
{"birthday": {"month": 3, "day": 14}, "hire_date": null}
```

- 정보가 없으면 두 값 모두 `null`.

## 6. 축하하기 — `POST /celebrations/cheer`

```json
{"post_id": "p1", "message": "생일 축하해요!"}
```

- 게시물이 없거나, `custom_rr_celebration`이 아니거나, 플러그인 봇이 올린 것이 아니면 404 `rr.not_found`.
- 누른 사람이 그 채널 팀의 활성 멤버가 아니거나 게스트면 403 `rr.celebrations.cannot_cheer`.
- 누른 사람이 축하받는 본인이면 400 `rr.celebrations.own_card`.
- 메시지는 앞뒤 공백을 지우고 1~200자. 어기면 400 `rr.celebrations.message`.
- 채널이 공개 채널이고 멤버가 아니면 채널에 넣는다. 넣기 실패나 비공개 채널의 비멤버면 403 `rr.celebrations.cannot_post`.
- 성공하면 누른 사람 이름으로 카드의 댓글(`RootId = post_id`)을 만들고 `{"post_id": "<reply id>"}`를 돌려준다.
- 댓글을 만든 뒤 카드 단위 잠금 안에서 카드 props `rr_cheered_by`(사용자 ID 배열)에 누른 사람을 더한다(이미 있으면 그대로). 이 갱신이 실패해도 댓글은 남고 응답은 성공이며 경고 로그만 남긴다.
