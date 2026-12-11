# 계약: 리더 독려 일정과 발송 관문 예외

013 일정 계약(`specs/013-notification-foundation/contracts/notification.md`)과 014 변경(`specs/014-weekly-thanks/contracts/schedule.md`) 위에 더한다.

## 일정 `EvenWeeks`

```go
// EvenWeeks is due when its inner schedule is due in an even ISO week.
type EvenWeeks struct {
    Schedule NotificationSchedule
}
```

- `Due(team, localNow)`는 안쪽 `Due`의 결과가 때이고 `localNow`의 ISO 주 번호가 짝수일 때만 때다. 회차 키는 안쪽 키(ISO 주) 그대로다.
- 홀수 주에는 때가 아니므로 완료 표시를 남기지 않는다.

## 일 `leader_nudge`

| 항목 | 값 |
|---|---|
| Kind | `leader_nudge` |
| Schedule | `WhenEnabled{EvenWeeks{Weekly{Monday, 10, 0, SameDay: true}}, LeaderNudgeEnabled}` |
| Run | 리더마다 `sendPeriodicNotification`(research R6) |
| 웹앱 `NOTIFICATION_KINDS` | 추가(제목·설명, `contracts/ui.md`) |

- `notificationJobs`(`server/notification_kinds.go`)와 웹앱 `NOTIFICATION_KINDS`(`webapp/src/notifications/kinds.ts`)에 같은 ID로 더한다(013 "종류 더하기").

## 발송 관문 예외(013 계약 변경)

- 서버 목록 `uncappedNotificationKinds`에 있는 종류는 하루 상한(구성원당 2건) 판정을 건너뛰고, 다른 종류의 하루 건수에도 들어가지 않는다. 이번에 넣는 종류는 `leader_nudge` 하나다.
- 대상 확인, 개인 끄기, 같은 회차 중복 방지, 결과 기록, 끄는 곳 안내 한 줄은 그대로다.
- 결과 `skipped_cap`은 예외 종류에서 나오지 않는다.
- 이 변경은 `specs/013-notification-foundation/contracts/notification.md`의 상한 절과 `spec-docs/recognition/02-design.md` 5.9 "하루 최대 횟수"에 예외로 함께 적는다.
