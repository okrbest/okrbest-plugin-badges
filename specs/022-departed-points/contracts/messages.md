# 문구

## 서버 (`badges.server.rr.*`)

| 키 | ko | en |
|---|---|---|
| `departed_note_length` | 메모는 500자까지 쓸 수 있어요. | Notes can be up to 500 characters. |
| `departed_self` | 내 포인트는 다른 관리자가 정산해야 해요. | Another admin has to settle your points. |
| `departed_returned` | 지금은 팀에 있는 사람이에요. 목록을 새로 불러와 주세요. | This person is on the team now. Reload the list. |
| `departed_changed` | 잔액이 바뀌었거나 이미 정산했어요. 목록을 새로 불러와 주세요. | The balance changed or was already settled. Reload the list. |
| `departed_recent` | 받은 지 15분이 지나지 않은 포인트가 있어요. 잠시 뒤에 다시 시도해 주세요. | Some points were received less than 15 minutes ago. Try again shortly. |
| `settlement_csv_departed` | 떠난 사람 정산 | Departed member settlement |

## 웹앱 (`rr.departed.*`)

| 키 | ko | en |
|---|---|---|
| `heading` | 떠난 사람의 포인트 | Points of people who left |
| `help` | 계정이 비활성화됐거나 팀을 떠난 사람의 남은 포인트예요. 정산하기 전까지 그대로 있고, 돌아오면 다시 쓸 수 있어요. | Points left by people whose account is deactivated or who left the team. They stay until you settle them, and can be used again if the person returns. |
| `empty` | 포인트가 남은 떠난 사람이 없어요. | No one who left has points. |
| `load_failed` | 목록을 불러오지 못했어요. | Couldn't load the list. |
| `more_failed` | 목록을 더 불러오지 못했어요. | Couldn't load more of the list. |
| `left` | {date} 떠남 | Left {date} |
| `open_requests` | 처리 중인 교환 신청 {count}건. 반려되면 포인트가 돌아와 다시 보여요. | {count, plural, one {# open reward request} other {# open reward requests}}. If rejected, the points come back and show here again. |
| `show` / `hide` | 내역 보기 / 내역 접기 | Show history / Hide history |
| `self` | 내 포인트라 다른 관리자가 정산해야 해요. | Another admin has to settle this because it's yours. |
| `settle` | 정산하기 | Settle |
| `dialog_title` | {name} 님의 포인트 정산 | Settle points of {name} |
| `dialog_help` | {amount} 전부를 정산하고 잔액을 0으로 만들어요. 되돌릴 수 없어요. | This settles all {amount} and sets the balance to 0. It can't be undone. |
| `outcome` | 결과 | Outcome |
| `paid` | 지급함 | Paid |
| `paid_help` | 회사가 이미 줬거나 주기로 했어요. 이번 달 정산 자료에 들어가요. | The company paid or will pay it. It's included in this month's settlement. |
| `none` | 정산 없음 | Not paid |
| `none_help` | 지급하지 않고 마무리해요. 정산 자료에 들어가지 않아요. | Closed without paying. It isn't included in the settlement. |
| `outcome_required` | 결과를 골라 주세요. | Choose an outcome. |
| `note` | 메모(선택) | Note (optional) |
| `note_help` | 감사 기록을 보는 관리자에게만 보여요. | Only admins who can see the audit log will see this. |
| `sending` | 정산하는 중… | Settling… |
| `failed` | 정산하지 못했어요. 다시 시도해 주세요. | Couldn't settle the points. Try again. |
| `done` | {name} 님의 {points}를 정산했어요. | Settled {points} of {name}. |
| `rr.points.entry_departed` | 팀을 떠났을 때 정산 | Settled when you left |
| `rr.points_admin.entry_departed` | 떠난 사람 정산 · {name} | Departed member settlement · {name} |
| `rr.settlement.departed` | 그중 떠난 사람 몫 | Of which, people who left |
| `rr.settlement.departed_row` | 떠난 사람 정산 | Departed member settlement |
| `rr.audit.chip.departure` | 떠난 사람 정산 | Departures |
| `rr.audit.action.departed_settled_paid` | {subject} 님의 남은 {points}를 지급함으로 정산했어요 | Settled the remaining {points} of {subject} as paid |
| `rr.audit.action.departed_settled_none` | {subject} 님의 남은 {points}를 정산 없음으로 마무리했어요 | Closed the remaining {points} of {subject} without paying |

취소, 글자 수, 더 보기, 다시 시도, 알 수 없는 사용자, 내역 오류는 기존 키를 쓴다.
