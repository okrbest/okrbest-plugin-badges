# Data Model: 리더 독려

새 표는 없다. 팀 설정에 열 하나를 더하고, 나머지는 기존 표에서 매번 계산한다.

## TeamRecognitionSettings.Weekly.LeaderNudgeEnabled

- 열: `rr_team_settings.leader_nudge_enabled boolean NOT NULL DEFAULT true`(마이그레이션 `000008_leader_nudge`, down은 열 삭제).
- Go: `sqlstore.WeeklySettings.LeaderNudgeEnabled bool` (`db:"leader_nudge_enabled"`). `DefaultWeeklySettings()`는 `true`.
- 읽기는 014처럼 늘 `Weekly`를 채운다. 행이 없는 팀은 기본값이다.
- `Weekly`가 nil인 저장은 이 열을 건드리지 않는다. `Weekly`가 있는 저장은 014의 다섯 열과 함께 이 열을 쓴다.

## NudgeMember(계산, 저장 안 함)

| 필드 | 출처 | 규칙 |
|---|---|---|
| `UserID` | `teammembers.userid` | 그 팀의 `deleteat = 0` 멤버 |
| `Username` | `users.username` | `users.deleteat = 0`, 게스트(`teammembers.schemeguest`) 아님, 봇(`bots`) 아님 |
| `JoinedAt` | `teammembers.createat` | ms. 0이면 "합류 N일"을 붙이지 않는다 |

## 리더와 범위(012 그대로)

- 리더: `orgSnapshot.profiles[userID].DutyID`가 팀의 리더 직책(`rr_leader_duties`)에 있고 주 부서가 있는 팀원.
- 범위: `orgSnapshot.scope(leaderID)`. 본부(`division`)면 하위 부서 전체.
- 목록 대상: 범위 안 부서를 주 부서로 가진 팀원 중 리더 본인이 아니고 30일 받은 사람 집합에 없는 사람. 같은 부서의 다른 리더와 하위 부서 리더는 넣는다.

## 30일 받은 사람(계산)

- `WeeklySummaryRecipients(teamID, now - 30×24h, now)`. 공개 칭찬과 비공개 감사 메시지를 모두 세고, `post_missing_at`이 있는 공개 칭찬은 뺀다.

## 알림 기록(013 표 그대로)

- 종류 `leader_nudge`, 회차 키 ISO 주(`2026-W50`, 짝수 주만).
- `rr_notification_runs`: 팀·회차마다 1행(실행기 완료 표시).
- `rr_notification_log`: 리더·회차마다 1행. `sent`·`pending`이어도 다른 종류의 하루 건수에 세지 않는다.

## 상한 판정(013 변경)

| 입력 | 의미 |
|---|---|
| `NotificationClaim.Uncapped` | 참이면 하루 건수를 세지 않고 상한 판정을 건너뛴다 |
| `NotificationClaim.UncountedKinds` | 하루 건수 쿼리에서 뺄 종류 목록(`leader_nudge`) |

판정 순서는 그대로다: 중복 → 개인 끄기 → (상한, `Uncapped`가 아닐 때만) → 기록.
