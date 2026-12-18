# 계약: 서버 문구

DM은 받는 사람의 언어로 쓴다. API 오류 문구는 요청자 언어이며, 오류 ID는 `recognitionErrorKeys`(`server/recognition.go`)로 서버 i18n 키에 잇는다. 금액·잔액은 당사자에게 가는 DM과 응답 본문에만 넣고, 오류 문구와 로그에는 넣지 않는다.

## DM `server/i18n/{ko,en}.json`

| ID | ko | en |
|---|---|---|
| `badges.server.rr.adjust.dm.increased` | %[1]s 님이 포인트를 %[2]dP 늘렸어요. 지금 포인트는 %[3]dP예요. | %[1]s added %[2]dP to your points. You now have %[3]dP. |
| `badges.server.rr.adjust.dm.decreased` | %[1]s 님이 포인트를 %[2]dP 줄였어요. 지금 포인트는 %[3]dP예요. | %[1]s removed %[2]dP from your points. You now have %[3]dP. |
| `badges.server.rr.adjust.dm.reason` | 사유: %s | Reason: %s |

사유는 DM 둘째 줄에 인용(`> `)으로 붙인다(018 메모와 같은 방식).

## API 오류 `badges.server.rr.*`

| 오류 ID | ko | en |
|---|---|---|
| `rr.adjust.amount_invalid` | 조정할 포인트는 1~100,000P로 적어 주세요. | Enter between 1 and 100,000 points. |
| `rr.adjust.reason_required` | 조정 사유를 적어 주세요. | Enter a reason. |
| `rr.adjust.reason_length` | 사유는 500자까지 적을 수 있어요. | The reason can be up to 500 characters. |
| `rr.adjust.self` | 자기 포인트는 조정할 수 없어요. | You can't adjust your own points. |
| `rr.adjust.not_enough_redeemable` | 지금 쓸 수 있는 포인트보다 많이 줄일 수 없어요. 받은 지 15분이 안 된 포인트는 줄일 수 없어요. | You can't remove more than the points available now. Points received in the last 15 minutes can't be removed. |
| `rr.points.person_not_found` | 이 팀의 구성원을 찾을 수 없어요. | We couldn't find that member of this team. |

## 로그

- 조정 DM 실패: `"Failed to send an adjustment DM", "user_id", "kind"`(kind는 `increased`·`decreased`).
- 감사 쓰기 실패는 각 저장 경로의 기존 오류 로그로 남는다. 금액·잔액은 쓰지 않는다.
