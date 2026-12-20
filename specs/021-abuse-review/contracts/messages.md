# 문구

## 서버 오류 (`badges.server.rr.*`)

| 키 | ko | en |
|---|---|---|
| `reviews_note_length` | 메모는 500자까지 쓸 수 있어요. | Notes can be up to 500 characters. |
| `reviews_self` | 내가 포함된 기록은 다른 관리자가 확인해야 해요. | Another admin has to review records that include you. |
| `reviews_already_reviewed` | 다른 관리자가 이미 확인했어요. 목록을 새로 불러와 주세요. | This has already been reviewed. Reload the list. |
| `reviews_not_listed` | 이미 확인했거나 기준에 맞는 기록이 줄어 목록에서 빠졌어요. 목록을 새로 불러와 주세요. | This was already reviewed or no longer meets the criteria. Reload the list. |

## 웹앱 (`rr.reviews.*`, `rr.audit.*`)

| 키 | ko | en |
|---|---|---|
| `heading` | 자주 주고받은 두 사람 | Frequent exchanges |
| `help` | 최근 30일에 포인트가 붙은 공개 칭찬을 합쳐 5회 이상, 서로 2회 이상 보낸 두 사람이에요. 살펴볼 단서일 뿐 부정행위라는 뜻은 아니에요. | Two people who sent each other 5 or more public recognitions with points in the last 30 days, at least 2 each way. This is only a prompt to look, not a sign of wrongdoing. |
| `private_help` | 감사 메시지로 주고받은 포인트는 세지 않아요. 당사자에게는 알리지 않아요. | Points sent in thank-you messages aren't counted. The two people aren't notified. |
| `empty` | 지금은 기준에 맞는 두 사람이 없어요. | No one meets the criteria right now. |
| `load_failed` | 목록을 불러오지 못했어요. | Couldn't load the list. |
| `more_failed` | 목록을 더 불러오지 못했어요. | Couldn't load more of the list. |
| `pair` | {a} 님과 {b} 님 | {a} and {b} |
| `direction` | {from} 님 → {to} 님 {count}회, {points} | {from} → {to}: {count} times, {points} |
| `last` | 마지막 {date} | Last on {date} |
| `show` / `hide` | 칭찬 보기 / 칭찬 접기 | Show recognitions / Hide recognitions |
| `recognitions_label` | {a} 님과 {b} 님이 주고받은 칭찬 | Recognitions between {a} and {b} |
| `recognitions_failed` | 칭찬을 불러오지 못했어요. | Couldn't load the recognitions. |
| `recognition` | {from} 님 → {to} 님 | {from} → {to} |
| `self` | 내가 포함되어 다른 관리자가 확인해야 해요. | Another admin has to review this because it includes you. |
| `review` | 확인함으로 표시 | Mark as reviewed |
| `dialog_title` | 확인함으로 표시 · {a} 님과 {b} 님 | Mark as reviewed · {a} and {b} |
| `dialog_help` | 목록에서 빠지고 감사 기록에 남아요. 이후 주고받은 칭찬이 다시 기준을 넘으면 또 보여요. | This leaves the list and is kept in the audit log. It comes back if new recognitions meet the criteria again. |
| `note` | 메모(선택) | Note (optional) |
| `note_help` | 감사 기록을 보는 관리자에게 보여요. | Admins who can see the audit log will see this. |
| `sending` | 표시하는 중… | Marking… |
| `failed` | 확인함으로 표시하지 못했어요. 다시 시도해 주세요. | Couldn't mark it as reviewed. Try again. |
| `done` | {a} 님과 {b} 님을 확인함으로 표시했어요. | Marked {a} and {b} as reviewed. |
| `rr.audit.chip.review` | 검토 | Reviews |
| `rr.audit.action.mutual_reviewed` | {subject} 님과 {other} 님이 주고받은 칭찬 {count}회를 확인했어요 | Reviewed {count} recognitions between {subject} and {other} |

취소, 글자 수, 더 보기, 다시 시도, 카드 보기, 알 수 없는 사용자는 기존 키를 쓴다.
