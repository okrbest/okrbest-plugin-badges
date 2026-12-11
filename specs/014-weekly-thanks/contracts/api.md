# 계약: 칭찬 설정 API 확장

기존 `GET/PUT /plugins/com.okrbest.badges/api/v1/settings?team_id=...`(007·012)에 필드를 더한다. 경로·권한·기존 필드는 바뀌지 않는다.

## GET 응답에 더하는 필드

```json
{
  "thanks_time": {"enabled": true, "weekday": 5, "start_minute": 900, "end_minute": 1080},
  "weekly_summary": {"enabled": true}
}
```

- 늘 들어 있다. 저장한 적 없는 팀은 위 기본값이다.
- 팀 멤버면 읽을 수 있다(기존과 같다).

## PUT 요청에 더하는 필드(선택)

```json
{
  "recognition_channel_id": "...",
  "timezone": "Asia/Seoul",
  "thanks_time": {"enabled": true, "weekday": 4, "start_minute": 960, "end_minute": 1050},
  "weekly_summary": {"enabled": false}
}
```

- `thanks_time`·`weekly_summary`를 빼면 저장된 값을 그대로 둔다. 두 객체 중 하나만 보내도 다른 쪽은 그대로다.
- `thanks_time`을 보내면 네 필드를 모두 보낸다. 빠진 필드는 400이다.
- 검사

  | 조건 | 상태 | 오류 ID | `field` |
  |---|---|---|---|
  | `weekday`가 0~6 밖 | 400 | `rr.settings.thanks_time_invalid`(문구 키 `badges.server.rr.thanks_time_invalid`) | `thanks_time` |
  | `start_minute`·`end_minute`가 0~1439 밖 | 400 | 같음 | `thanks_time` |
  | `end_minute <= start_minute` | 400 | `rr.settings.thanks_time_order`(문구 키 `badges.server.rr.thanks_time_order`) | `thanks_time` |

- 오류 문구는 요청한 사람의 언어다(기존 오류 형식).
- 응답은 GET과 같은 본문이다.
- 팀 관리자만 PUT할 수 있다(기존 403).
