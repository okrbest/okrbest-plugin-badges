# UI 계약: 리더 분석과 CSV 내보내기

026의 [계약](../../026-admin-analytics/contracts/ui.md)에 더하는 것만 적는다.

- "분석" 탭은 `can_view_analytics`인 사람에게 보인다(값이 없으면 `can_manage`).
- 리더(`viewer: leader`)에게는 부서 고르기 대신 "범위: 개발팀"을 보인다. 첫 줄 아래에 "내 부서 범위의 수치예요."를 더한다.
- 기간 줄에 [CSV 내보내기]를 둔다(수치가 보일 때만). 누르면 화면에 보이는 수치의 날짜와 범위로 파일을 받는다(서버가 거절한 기간이나 자정을 넘긴 "최근 30일"이 아니다).
- 리더의 범위가 작으면 "나를 뺀 구성원이 3명보다 적어 수치를 보이지 않아요."(en "Numbers aren't shown for fewer than 3 members besides you.")를 보인다.

| 상태 | 글(ko) | 글(en) |
|---|---|---|
| 단추 | CSV 내보내기 | Export CSV |
| 내보내는 중 | 내보내는 중… | Exporting… |
| 실패 | 내보내지 못했어요. 다시 시도해 주세요. | Couldn't export. Try again. |
| 리더 범위 | 범위: {name} | Scope: {name} |
| 리더 안내 | 내 부서 범위의 수치예요. | These are the numbers of your department. |

- 내보내는 동안 단추는 비활성이고 글이 바뀐다. 실패 글은 `role=alert`이다. 다시 읽는 동안에는 단추를 누를 수 없다.
