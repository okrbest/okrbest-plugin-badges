# Contract: 명령·다이얼로그·검색

## 명령

| 트리거 | 자동완성 | 동작 |
|---|---|---|
| `/칭찬` | 켬. 설명·힌트는 서버 기본 언어(`badges.server.rr.command.*`) | 아래 규칙 |
| `/kudos` | 켬. `/칭찬`과 같은 설명 | `/칭찬`과 같다 |
| `/badges` | 기존 그대로 | 바뀌지 않음(FR-023) |

명령 원문(트리거 뒤)을 다음 순서로 읽는다(research R5).

```text
[--post <postId>] (@username)* (#가치이름)* [메시지]
```

| 입력 | 결과 |
|---|---|
| 비어 있음 | 빈 다이얼로그 |
| `--post <id>`만 | 원본 연결 + 작성자를 받는 사람으로 채운 다이얼로그(작성자가 자신·봇이면 비움) |
| `@…`(·`#…`)만, 메시지 없음 | 읽은 받는 사람·가치를 채운 다이얼로그 |
| `@…` + 메시지(·`#…`) | 다이얼로그 없이 공개 칭찬. 게시 위치는 조직 칭찬 채널, 없으면 지금 채널 |
| `#…` + 메시지, `@` 없음 | 오류: 받는 사람 없음 |

- `#` 토큰: 사용 중인 가치 이름 중 가장 길게 맞는 것(대소문자·앞뒤 공백 무시, 이름 안 공백 허용). 같은 가치를 두 번 쓰면 한 번으로 센다.
- 게스트가 실행하면 어떤 입력이든 `badges.server.rr.send.guest` 임시 메시지만 보인다.
- 한 줄 명령의 오류는 칭찬을 저장하지 않고 임시 메시지 하나에 모든 이유와 예시(`badges.server.rr.send.usage`)를 담는다.

## 다이얼로그

`OpenInteractiveDialog`, `URL = {플러그인}/dialog/recognition/send`, `CallbackId = "rr_send"`.

`state`(JSON 문자열, 클라이언트를 거치므로 제출 때 다시 검사):

```json
{"team_id": "…", "channel_id": "…", "source_post_id": "…"}
```

| 이름 | 형식 | 필수 | 내용 |
|---|---|---|---|
| `recipients` | select, `data_source: dynamic`, `multiselect: true`, `data_source_url: /plugins/com.okrbest.badges/dialog/recognition/recipients` | 예 | 값 = username. 기본값 = 미리 채운 username을 쉼표로 |
| `message` | textarea, `min_length 10`, `max_length 1000` | 예 | |
| `values` | select, 정적 옵션, `multiselect: true` | 아니오 | 사용 중인 가치(관리 순서). 옵션 문구 `:emoji: 이름`. 값 = 가치 ID. 기본값 = 한 줄 명령에서 읽은 가치 ID를 쉼표로(없으면 비움). 가치가 없으면 칸을 넣지 않는다 |
| `visibility` | radio `public`·`private`, 기본 `public` | 예 | `private` 도움말 `badges.server.rr.dialog.visibility_private_help` |
| `destination` | radio `org`·`here`, 기본 `org` | 아니오 | 조건(FR-008)을 만족할 때만 넣는다. 지금 채널이 비공개·DM·그룹이면 `here` 도움말에 그 채널 사람만 본다고 쓴다 |

- 제목 `badges.server.rr.dialog.title`, 제출 버튼 `badges.server.rr.dialog.submit`, 안내(원본이 있을 때) `introduction_text`에 원본 메시지 앞 80자를 인용한다.
- 다이얼로그 문구는 실행한 사용자의 언어다.

### 제출 응답

| 경우 | 응답 |
|---|---|
| 성공 | 빈 응답(다이얼로그 닫힘) + 보낸 사람 임시 메시지 |
| 칸 오류 | `{"errors": {"recipients": "…", "message": "…", "values": "…"}}` 다이얼로그 유지 |
| 칸 밖 오류(원본 읽기 불가, 게시 위치 쓰기 불가, 게시 실패) | `{"error": "…"}` 다이얼로그 유지 |

칸 오류 키(`badges.server.rr.send.*`):

| 키 | 칸 | 조건 |
|---|---|---|
| `recipients_required` | recipients | 0명 |
| `recipients_too_many` | recipients | 중복 제거 뒤 11명 이상 |
| `recipient_self` | recipients | 자기 자신 |
| `recipient_not_allowed` | recipients | 다른 팀, 비활성, 봇, 게스트, 없는 사용자(이름 포함) |
| `message_too_short` / `message_too_long` | message | 10자 미만 / 1000자 초과 |
| `values_too_many` | values | 4개 이상 |
| `value_not_usable` | values | 다른 팀이거나 사용 안 함(이름 포함) |
| `source_not_readable` | (error) | 원본이 없거나 읽을 수 없거나 다른 팀 |
| `channel_not_writable` | (error) | 지금 채널에 쓸 수 없음 또는 보관됨 |
| `post_failed` | (error) | 게시물 생성 실패, 칭찬 되돌림 |
| `guest` | (error) | 게스트 |

## 받는 사람 검색

`POST /plugins/com.okrbest.badges/dialog/recognition/recipients` (호스트 `lookupDialog`가 호출, `Mattermost-User-Id` 헤더 필요)

- 요청: 호스트 `SubmitDialogRequest`. 쓰는 값은 `state.team_id`, `submission.query`, 요청 사용자.
- 응답: `{"items": [{"text": "민지 (@minji)", "value": "minji"}]}` 최대 20개. 이름 일치를 앞에 둔다.
- 요청 사용자가 그 팀의 활성 멤버가 아니거나 게스트면 `{"items": []}`.
- 결과에서 봇, 게스트, 비활성, 요청 사용자 자신을 뺀다.
