# 계약: 서버 문구

게시물 `Message`(모바일·알림·검색 대체 문구)는 서버 언어, DM과 다이얼로그는 받는 사람·보낸 사람 언어다. 포인트 줄은 보낼 때 팀이 포인트와 카드 표시를 모두 켰고 포인트가 0보다 클 때만 넣는다. DM은 카드 표시와 관계없이 포인트가 켜졌으면 넣는다(받는 사람 본인에게 가는 알림이므로). 나중에 다시 쓰지 않는다.

## 새 문구 `server/i18n/{ko,en}.json`

| ID | ko | en |
|---|---|---|
| `badges.server.rr.post.points` | 한 사람에게 %dP | %dP each |
| `badges.server.rr.dm.points` | 포인트 %dP를 받았어요. | You received %dP. |
| `badges.server.rr.dialog.points` | 포인트 | Points |
| `badges.server.rr.dialog.points_help` | 한 사람에게 줄 포인트예요. 이번 달 남은 한도 %[1]dP, 1인당 최대 %[2]dP | Points for each person. %[1]dP left this month, up to %[2]dP each |
| `badges.server.rr.send.points_invalid` | 포인트는 0 이상의 정수로 적어 주세요. | Enter points as a whole number of 0 or more. |
| `badges.server.rr.send.points_over_max` | 한 사람에게 %dP까지 줄 수 있어요. | You can give up to %dP to each person. |
| `badges.server.rr.send.points_over_allowance` | 이번 달 남은 한도는 %[1]dP예요. 이 칭찬에는 %[2]dP가 필요해요. | You have %[1]dP left this month. This recognition needs %[2]dP. |
| `badges.server.rr.send.points_disabled` | 이 팀은 포인트를 쓰지 않아요. 포인트 없이 다시 보내 주세요. | Points are off in this team. Send it again without points. |
| `badges.server.rr.send.points_twice` | 포인트는 한 번만 적어 주세요. | Enter points only once. |

## 문구를 넣는 곳

- 공개 칭찬 `publicPostMessage`: 가치 줄 다음에 `post.points` 한 줄.
- 감사 메시지 받는 사람 카드 `privateRecipientDM`, 공개 칭찬 비멤버 DM `publicRecipientDM`: 인용 다음에 `dm.points` 한 줄.
- 보낸 사람 사본 `privateSenderCopy`: 가치 줄 다음에 `post.points` 한 줄(보낸 사람 언어).
- 슬래시 명령 자동완성 힌트(`/칭찬`, `/kudos`): 포인트가 켜진 팀에서는 `[+포인트]`를 넣는 것을 빌더가 정한다(호스트 명령 등록은 팀 구분이 없으므로 일반 힌트에 `[+N]`을 더해도 된다).
