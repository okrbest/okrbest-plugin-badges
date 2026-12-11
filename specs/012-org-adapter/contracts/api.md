# Contract: API

경로 앞부분은 `/plugins/com.okrbest.badges/api/v1`이다. 오류 형식은 기존 칭찬 API와 같다(`{id, message, field?}`, 보는 사람 언어).

## `GET /settings?team_id=` (확장)

응답에 다음을 더한다. 기존 필드는 그대로다.

```json
{
  "leader_duty_ids": ["duty1"],
  "org": {
    "available": true,
    "duties": [{"id": "duty1", "name": "팀장"}, {"id": "duty2", "name": "파트장"}]
  }
}
```

- `leader_duty_ids`: 저장된 것 중 지금 팀의 활성 직책인 것만
- `org.available`: 조직 정보를 읽을 수 있는지(research R2). 거짓이면 `duties`는 빈 배열
- `org.duties`: 팀의 활성 직책, 이름순
- 권한: 기존과 같다(팀 멤버 읽기)

## `PUT /settings?team_id=` (확장)

요청에 선택 필드 `leader_duty_ids`(문자열 배열)를 더한다.

- 빠지거나 `null`이면 저장된 리더 직책을 유지한다.
- 배열이면 그 목록으로 바꾼다. 빈 배열은 모두 해제한다.
- 각 ID는 그 팀의 활성 직책이어야 한다. 아니면 400 `rr.leader_duty.invalid`, `field: "leader_duty_ids"`. 조직 정보가 없으면 빈 배열만 받는다.
- 권한·나머지 검사·응답은 기존과 같다. 응답은 `GET`과 같은 형식이다.

## `GET /org/me?team_id=` (새)

```json
{"available": true, "unit": {"id": "u1", "name": "플랫폼팀", "type": "department"}}
```

- `team_id`가 올바른 ID가 아니면 400 `rr.request.invalid`. 팀 활성 멤버가 아니면 403 `rr.forbidden`.
- 조직 정보가 없으면 `{"available": false, "unit": null}`, 유효한 소속이 없으면 `{"available": true, "unit": null}`.
- 조직 읽기 오류는 500(기존 내부 오류 형식).

## `GET /recognitions?team_id=&tab=&cursor=` (확장)

- `tab`에 `department`를 더한다.
- 대상: 지금 팀의 공개 칭찬 중 받는 사람 행의 `sender_unit_id` 또는 `recipient_unit_id`가 보는 사람의 부서 범위(research R4)에 있는 것
- 보기 판정, 숨김 규칙, 정렬, 커서, 묶음 크기, 후보 상한은 `all` 탭과 같다.
- 범위가 비면 `{"items": [], "next_cursor": ""}`을 돌려준다.

## 바뀌지 않는 것

보내기 다이얼로그·명령·메시지 메뉴의 요청과 응답, 칭찬 상태 API, 변경 이벤트
