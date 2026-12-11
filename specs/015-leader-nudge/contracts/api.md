# 계약: 칭찬 설정 API 확장

기존 `GET/PUT /plugins/com.okrbest.badges/api/v1/settings?team_id=...`(007·012·014)에 필드 하나를 더한다. 경로·권한·기존 필드는 바뀌지 않는다.

## GET 응답에 더하는 필드

```json
{
  "leader_nudge": {"enabled": true}
}
```

- 늘 들어 있다. 저장한 적 없는 팀은 `true`다.
- 팀 멤버면 읽을 수 있다(기존과 같다).

## PUT 요청에 더하는 필드(선택)

```json
{
  "leader_nudge": {"enabled": false}
}
```

- 빼거나 `null`이면 저장된 값을 그대로 둔다. `thanks_time`·`weekly_summary`와 따로 보낼 수 있다.
- `leader_nudge`를 보내면서 `enabled`가 없으면 400 `rr.request.invalid`다(014 `weekly_summary`와 같은 규칙).
- 응답은 GET과 같은 본문이다. 팀 관리자만 PUT할 수 있다(기존 403).
