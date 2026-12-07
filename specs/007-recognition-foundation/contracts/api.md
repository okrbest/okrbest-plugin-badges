# API 계약: 칭찬 설정·회사 가치

경로 앞부분: `/plugins/com.okrbest.badges/api/v1`. 요청자는 호스트가 넣는 `Mattermost-User-Id` 헤더로 식별한다(기존 `extractUserMiddleWare`). 본문과 응답은 JSON이다.

## 공통

권한

| 이름 | 판정 |
|---|---|
| 관리자 | `HasPermissionToTeam(user, team_id, manage_team)` 참 (팀 관리자, 시스템 관리자) |
| 멤버 | 그 팀의 활성 멤버이거나 관리자 |

오류 응답(기존 `APIErrorResponse`에 선택 필드를 더한다)

```json
{
  "id": "rr.values.name_taken",
  "message": "같은 이름의 가치가 있어요.",
  "status_code": 409,
  "field": "name",
  "existing_value": {"id": "…", "name": "주도성", "active": false}
}
```

- `id`는 기계가 읽는 오류 키다. `message`는 요청자 로캘(ko·en)로 번역한 문장이다.
- `field`는 입력 칸 오류일 때만, `existing_value`는 `rr.values.name_taken`일 때만 넣는다.

| 상태 | id | 언제 |
|---|---|---|
| 400 | `rr.request.invalid` | JSON 해석 실패, `team_id` 없음 |
| 400 | `rr.settings.channel_invalid` | 채널이 없거나 다른 팀·비공개·보관됨 (`field: recognition_channel_id`) |
| 400 | `rr.settings.timezone_invalid` | 시간대 이름 오류 (`field: timezone`) |
| 400 | `rr.values.name_length` | 이름 1~30자 위반 (`field: name`) |
| 400 | `rr.values.description_length` | 설명 200자 초과 (`field: description`) |
| 400 | `rr.values.emoji_format` | 이모지 이름 형식 오류 (`field: emoji`) |
| 403 | `rr.forbidden` | 권한 없음 |
| 404 | `rr.values.not_found` | 다른 팀이거나 없는 가치 |
| 409 | `rr.values.name_taken` | 이름 중복 |
| 409 | `rr.values.active_limit` | 사용 중 20개 초과 |
| 409 | `rr.values.total_limit` | 전체 100개 초과 |
| 409 | `rr.values.order_mismatch` | 순서 요청의 id 집합이 현재와 다름 |
| 500 | `rr.internal` | 저장소 오류(원인은 서버 로그에만) |

## 팀 칭찬 설정

### `GET /settings?team_id={team_id}` — 멤버

```json
{
  "team_id": "…",
  "recognition_channel": {
    "id": "…",
    "display_name": "칭찬",
    "name": "praise",
    "valid": true,
    "invalid_reason": ""
  },
  "timezone": "Asia/Seoul",
  "updated_by": "…",
  "updated_at": 1765000000000,
  "can_manage": true
}
```

- 채널이 없으면 `recognition_channel`은 `null`이다.
- `invalid_reason`: `""`, `not_found`, `other_team`, `not_public`, `archived`. `not_found`이면 `display_name`·`name`은 빈 문자열이다.
- 관리자가 아닌 요청자에게는 무효 채널의 `display_name`·`name`을 빈 문자열로 준다. 채널 조회가 요청자 권한을 보지 않으므로, 비공개로 바뀌거나 다른 팀으로 옮긴 채널의 이름이 구성원에게 드러나지 않게 한다(T025 리뷰).
- 저장한 적이 없으면 `timezone: "Asia/Seoul"`, `updated_by: ""`, `updated_at: 0`.

### `PUT /settings?team_id={team_id}` — 관리자

요청

```json
{"recognition_channel_id": "…" , "timezone": "Asia/Seoul"}
```

- `recognition_channel_id`가 `null` 또는 `""`이면 선택 안 함이다.
- 채널 검증은 값이 저장된 값과 다를 때만 한다.
- 응답: `GET /settings`와 같은 본문.

## 회사 가치

가치 객체

```json
{
  "id": "…",
  "team_id": "…",
  "name": "주도성",
  "description": "시키기 전에 먼저 움직이고 결과를 만든다",
  "emoji": "rocket",
  "sort_order": 0,
  "active": true,
  "created_by": "…",
  "created_at": 1765000000000,
  "updated_by": "…",
  "updated_at": 1765000000000
}
```

### `GET /values?team_id={team_id}&include_inactive={true|false}` — 멤버

- `sort_order` 오름차순 배열을 돌려준다.
- `include_inactive=true`는 관리자만 쓸 수 있다. 멤버가 보내면 403.
- 응답: `{"values": [가치…], "active_count": 3, "total_count": 4, "active_limit": 20, "total_limit": 100}`. 멤버 요청에서 `total_count`는 사용 중 수와 같다.

### `POST /values` — 관리자

요청: `{"team_id": "…", "name": "주도성", "description": "…", "emoji": "rocket"}`. 새 가치는 사용 중이고 맨 뒤에 붙는다. 응답 201, 가치 객체.

### `PATCH /values/{id}` — 관리자(가치가 속한 팀 기준)

요청: `name`, `description`, `emoji`, `active` 중 바꿀 필드만 보낸다. 응답 200, 가치 객체. `active: true`로 바꿀 때 사용 중 한도를 검사한다.

### `PUT /values/order?team_id={team_id}` — 관리자

요청: `{"ids": ["…", "…"]}`(팀의 모든 가치, 사용 안 함 포함). 응답 200, `GET /values?include_inactive=true`와 같은 본문.

## 바뀌지 않는 것

- 기존 `/api/v1/getUserBadges`, `/getBadgeDetails`, `/getAllBadges`, `/ungrantBadge`, 플러그인 간 API, 자동완성·다이얼로그 경로는 그대로다.
- `badgesmodel/`은 바꾸지 않는다. 새 형식은 서버 내부 패키지에 둔다.
