# Contract: 다이얼로그 배지 칸과 수정 명령·다이얼로그

008 계약(`specs/008-recognition-send/contracts/command.md`)에 더하는 것만 적는다. 오류 문구는 서버 i18n 키(`badges.server.rr.*`)이고 ko·en을 함께 쓴다.

## 보내기 다이얼로그의 `badge` 칸

| 속성 | 값 |
|---|---|
| `name` | `badge` |
| `type` | `select`, `data_source: dynamic`, 다중 선택 아님, `optional: true` |
| `data_source_url` | `/plugins/com.okrbest.badges/dialog/recognition/badges` |
| 위치 | 공개 범위 칸 다음 |
| 도움말 | "채널에 공개하는 칭찬에만 붙어요. 받는 사람 모두가 받아요." (`badges.server.rr.dialog.badge_help`) |
| 보이는 조건 | 보낸 사람이 줄 수 있는 배지가 하나 이상일 때만 |

- 검색 주소는 008 받는 사람 검색과 같은 요청 형식이다. `filterGrantBadges(요청한 사람)`을 이름(대소문자 무시)으로 거르고, 이름순으로 최대 20개를 돌려준다. 항목 글은 `:<emoji>: 이름`(이모지 배지) 또는 이름이고, 값은 배지 ID다. 게스트이거나 `state`의 팀 활성 멤버가 아니면 빈 목록이다.
- 한 줄 명령과 메시지·프로필 진입 경로의 미리 채우기는 바뀌지 않는다. 한 줄 명령에는 배지 문법이 없다(FR-020).

제출 검사(008 검사에 더함):

| 경우 | 칸 | 키 |
|---|---|---|
| 배지가 없거나 지워졌다 | `badge` | `badges.server.rr.send.badge_not_found` |
| 보낸 사람이 그 배지를 줄 수 없다 | `badge` | `badges.server.rr.send.badge_not_allowed` |
| "받는 사람에게만"인데 배지를 골랐다 | `badge` | `badges.server.rr.send.badge_private` |

## 숨은 수정 명령 `/kudos --edit <id>`(`/칭찬`도 같다)

- 웹앱 카드의 "수정"이 실행한다. 자동완성 힌트에 넣지 않는다(008 `--post`와 같다).
- `--edit`는 첫 인자로만 알아본다. ID가 없거나 형식이 틀리면 008의 한 줄 명령 오류처럼 보낸 사람에게만 안내한다.
- 검사: 칭찬이 보이고(api.md 공통), 실행한 사람이 보낸 사람이고, 15분 안. 실패하면 보낸 사람에게만 이유를 보인다.

| 경우 | 키 |
|---|---|
| 없음·보이지 않음 | `badges.server.rr.edit.not_found` |
| 보낸 사람이 아님 | `badges.server.rr.edit.not_sender` |
| 15분 지남 | `badges.server.rr.edit.window_closed` |

## 수정 다이얼로그

| 속성 | 값 |
|---|---|
| `callback_id` | `rr_edit` |
| 제출 경로 | `/plugins/com.okrbest.badges/dialog/recognition/edit` |
| 제목 | "칭찬 고치기" (`badges.server.rr.edit.title`) |
| 안내 | "메시지와 가치만 고칠 수 있어요. {시각}까지 고칠 수 있어요." (`badges.server.rr.edit.introduction`, 시각은 보낸 사람의 시간대) |
| 제출 버튼 | "고치기" (`badges.server.rr.edit.submit`) |
| `state` | `{"recognition_id": "…"}` |

칸:

- `message`: 008과 같은 `textarea`, 기본값은 지금 메시지.
- `values`: 008과 같은 다중 선택. 선택지는 팀의 사용 중 가치에 이미 붙어 있는 가치(사용 안 함이어도)를 더한 것이다. 기본값은 이미 붙은 가치. 선택지가 없으면 칸을 두지 않는다.

제출 검사(모두 다시 한다):

- 위 수정 명령 검사 세 가지(칸 없는 오류).
- 메시지: 008 `checkMessage`.
- 가치: 0~3개. 이미 붙어 있던 가치는 사용 안 함이어도 허용하고, 새 가치는 팀의 사용 중 가치여야 한다. 키는 008과 같다.
- 통과하면 저장 → 카드 게시물 글 수정 → 이벤트(api.md). 결과 확인 메시지는 보내지 않는다. 카드가 바뀐 것이 확인이다.

## 호스트 기본 수정 거절

- `custom_rr_recognition` 게시물을 사용자가 고치면 `MessageWillBeUpdated`가 거절한다(research R3).
- 거절 이유: "칭찬 카드는 카드의 '수정'으로만 고칠 수 있어요." (`badges.server.rr.post.edit_refused`, 서버 기본 언어 — 훅에서는 수정한 사람을 알 수 없다).
