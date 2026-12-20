# 계약: 서버 문구

문구는 요청한 사람의 언어로 쓴다. 새 DM은 없다. 오류 ID는 `recognitionErrorKeys`(`server/recognition.go`)로 서버 i18n 키에 잇는다. 금액·잔액은 오류 문구와 로그에 넣지 않는다.

## API 오류 `server/i18n/{ko,en}.json`

| 오류 ID | i18n 키 | ko | en |
|---|---|---|---|
| `rr.settlement.empty` | `badges.server.rr.settlement_empty` | 이 달에 지급한 리워드가 없어요. | No rewards were delivered this month. |
| `rr.settings.settlement_managers_invalid` | `badges.server.rr.settings_settlement_managers_invalid` | 정산 담당자는 이 팀의 활성 구성원 중에서 20명까지 고를 수 있어요. 봇과 게스트는 고를 수 없어요. | Choose up to 20 settlement managers from this team's active members. Bots and guests can't be chosen. |

## CSV 머리글 `badges.server.rr.settlement_csv_*`

| 키 끝부분 | ko | en |
|---|---|---|
| `date` | 지급일 | Delivery date |
| `name` | 이름 | Name |
| `username` | 아이디 | Username |
| `email` | 이메일 | Email |
| `department` | 부서 | Department |
| `reward` | 항목 | Reward |
| `points` | 포인트 | Points |
| `krw_value` | 1P 원화 가치 | KRW per point |
| `krw_amount` | 원화 금액 | KRW amount |
| `handler` | 처리한 사람 | Delivered by |

## 로그

새 로그 문구는 없다. 읽기 실패는 기존 `"Recognition request failed"`로 남고, 저장소 오류 문자열에 포인트·금액을 넣지 않는다.
