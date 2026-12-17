# 계약: 서버 문구

DM은 받는 사람의 언어로 쓴다. API 오류 문구는 요청자 언어이며, 오류 ID는 `recognitionErrorKeys`(`server/recognition.go`)로 서버 i18n 키에 잇는다. 문구에 잔액은 넣지 않고, 가격과 남은 포인트는 당사자에게 가는 DM·응답에만 넣는다. 로그에는 신청 ID와 종류만 남긴다.

## DM `server/i18n/{ko,en}.json`

| ID | ko | en |
|---|---|---|
| `badges.server.rr.reward.dm.requested` | **%[1]s**(%[2]dP) 교환을 신청했어요. 남은 포인트는 %[3]dP예요. 담당자가 확인하면 알려 드릴게요. | You asked to redeem **%[1]s** (%[2]dP). You have %[3]dP left. We'll let you know when it's reviewed. |
| `badges.server.rr.reward.dm.new_request` | %[1]s 님이 **%[2]s**(%[3]dP) 교환을 신청했어요. [교환 신청 보기](%[4]s) | %[1]s asked to redeem **%[2]s** (%[3]dP). [View requests](%[4]s) |
| `badges.server.rr.reward.dm.approved` | **%s** 교환 신청이 승인됐어요. | Your request for **%s** was approved. |
| `badges.server.rr.reward.dm.rejected` | **%[1]s** 교환 신청이 반려됐어요. %[2]dP를 돌려드렸어요. | Your request for **%[1]s** was declined. %[2]dP was returned. |
| `badges.server.rr.reward.dm.fulfilled` | **%s** 지급을 마쳤어요. | **%s** has been delivered. |
| `badges.server.rr.reward.dm.cancelled` | **%[1]s** 교환 신청을 취소했어요. %[2]dP를 돌려드렸어요. | You canceled your request for **%[1]s**. %[2]dP was returned. |
| `badges.server.rr.reward.dm.note` | 메모: %s | Note: %s |
| `badges.server.rr.reward.dm.reason` | 사유: %s | Reason: %s |
| `badges.server.rr.reward.dm.fulfill_note` | 받는 방법: %s | How to get it: %s |

- 메모·사유·받는 방법 줄은 값이 있을 때만 본문 아래에 인용(`> `)으로 붙인다. 사용자 입력은 마크다운 링크·멘션이 작동하지 않게 기존 인용 도우미로 넣는다.
- 담당자 DM의 링크는 칭찬 관리 화면 주소에 `?tab=redemptions`를 붙인 것이다.

## API 오류 문구

| 오류 ID | ko | en |
|---|---|---|
| `rr.settings.reward_managers_invalid` | 리워드 담당자는 이 팀의 활성 구성원으로 20명까지 고를 수 있어요. | Reward managers must be active members of this team, up to 20. |
| `rr.rewards.name_length` | 이름은 1~64자로 적어 주세요. | Enter a name of 1 to 64 characters. |
| `rr.rewards.name_taken` | 같은 이름의 리워드가 이미 있어요. | A reward with this name already exists. |
| `rr.rewards.description_length` | 설명은 500자까지 쓸 수 있어요. | The description can be up to 500 characters. |
| `rr.rewards.emoji_format` | 이모지를 목록에서 골라 주세요. | Pick an emoji from the list. |
| `rr.rewards.price_range` | 가격은 1~1,000,000P로 정해 주세요. | Set a price from 1 to 1,000,000P. |
| `rr.rewards.stock_range` | 재고는 0~1,000,000개로 정하거나 무제한으로 두세요. | Set stock from 0 to 1,000,000, or leave it unlimited. |
| `rr.rewards.limit_invalid` | 1인당 한도는 기간과 1~100회를 함께 정해 주세요. | Set both a period and 1 to 100 times for the per-person limit. |
| `rr.rewards.note_length` | 받는 방법은 1,000자까지 쓸 수 있어요. | How to get it can be up to 1,000 characters. |
| `rr.rewards.not_found` | 리워드를 찾을 수 없어요. | We couldn't find that reward. |
| `rr.rewards.image_too_large` | 이미지는 1MB까지 올릴 수 있어요. | Images can be up to 1 MB. |
| `rr.rewards.image_type` | PNG나 JPEG 이미지만 올릴 수 있어요. | Only PNG or JPEG images can be uploaded. |
| `rr.redemptions.points_disabled` | 이 팀은 지금 포인트를 쓰지 않아요. | Points are off in this team right now. |
| `rr.redemptions.sold_out` | 품절된 리워드예요. | This reward is sold out. |
| `rr.redemptions.limit_reached` | 이 리워드는 이번 기간에 더 신청할 수 없어요. | You can't request this reward again this period. |
| `rr.redemptions.not_enough_points` | 교환할 수 있는 포인트가 부족해요. | You don't have enough points to redeem this. |
| `rr.redemptions.price_changed` | 가격이 바뀌었어요. 새 가격을 확인하고 다시 신청해 주세요. | The price changed. Check the new price and try again. |
| `rr.redemptions.no_handler` | 지금은 이 신청을 처리할 담당자가 없어요. 팀 관리자에게 문의해 주세요. | No one can handle this request right now. Ask a team admin. |
| `rr.redemptions.not_found` | 교환 신청을 찾을 수 없어요. | We couldn't find that request. |
| `rr.redemptions.already_decided` | 이미 처리된 신청이에요. | This request was already handled. |
| `rr.redemptions.own_request` | 내 신청은 다른 담당자가 처리해요. | Another manager has to handle your own request. |
| `rr.redemptions.reason_required` | 반려 사유를 1~500자로 적어 주세요. | Enter a reason of 1 to 500 characters. |
| `rr.redemptions.note_length` | 메모는 500자까지 쓸 수 있어요. | A note can be up to 500 characters. |

- 017 칭찬 취소의 `rr.recognitions.edit_window_closed` 문구는 그대로 쓴다.
