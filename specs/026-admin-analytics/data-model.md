# Data Model: 관리자 분석

새 표와 마이그레이션은 없다. 읽는 표와 계산하는 값만 적는다.

## 읽는 표

| 표 | 쓰는 열 | 쓰임 |
|---|---|---|
| `rr_recognitions` | id, team_id, sender_id, visibility, post_missing_at, created_at | 세는 칭찬, 보낸 사람, 주별 |
| `rr_recognition_recipients` | recognition_id, user_id, relation, same_unit, sender_unit_id, recipient_unit_id | 받은 사람, 관계, 부서 짝 |
| `rr_recognition_cosigns` | recognition_id, user_id, created_at | 함께 칭찬한 참여자 |
| `rr_recognition_values`, `rr_values` | recognition_id, value_id, name | 가치 분포 |
| `rr_award_winners` | recognition_id | 수상 카드 빼기 |
| 호스트 `teammembers`, `users`, `bots` | 읽기만 | 구성원(`NudgeMembers`) |
| 호스트 조직 표 | 읽기만 | 부서와 소속(012 어댑터) |

## AnalyticsQuery(저장소 입력)

| 필드 | 뜻 |
|---|---|
| TeamID | 팀 |
| From, To | ms, 시작 포함·끝 제외 |
| Members | 구성원 ID 배열(범위 안) |
| Scoped | true면 Members가 낀 칭찬·짝만 센다(부서로 좁힘) |
| WeekStarts | 주 경계(ms) 배열. 첫 값은 From |

## AnalyticsCounts(저장소 출력)

| 필드 | 뜻 | 규칙 |
|---|---|---|
| Recognitions | 칭찬 수 | research R3 |
| ParticipantIDs | 참여한 구성원 | 보냄 ∪ 받음 ∪ 함께 칭찬, Members 안만, 한 번씩 |
| RecipientIDs | 받은 구성원 | Members 안만 |
| Relations | up, down, peer, unknown 짝 수 | `relation` |
| SameUnit, CrossUnit, UnknownUnit | 짝 수 | `same_unit` true, false, NULL |
| Flows | (sender_unit_id, recipient_unit_id, count) | 두 열이 모두 있는 짝 |
| Values | (value_id, name, count) | 가치가 붙은 칭찬 수, 쓰지 않는 가치 포함 |
| NoValue | 가치 없는 칭찬 수 | |
| Weeks | 주별 칭찬 수 | WeekStarts와 같은 길이 |

## 응답으로 가는 값

[contracts/api.md](contracts/api.md)에 있다. 사람 ID는 응답에 없다.
