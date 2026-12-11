# 계약: 정기 실행 일정(013 계약 변경)

013 `specs/013-notification-foundation/contracts/notification.md` "일정"을 바꾼다. 구현 때 013 계약 문서도 같은 내용으로 고친다.

## 일정

```go
type NotificationSchedule interface {
    // Due는 팀 설정과 팀 시간대의 현재 시각을 받아 회차와 실행할 때인지 돌려준다.
    // team은 nil이 아니고 Weekly가 채워져 있다. localNow와 team만으로 정해지는 순수 함수여야 한다.
    Due(team *sqlstore.TeamRecognitionSettings, localNow time.Time) (periodKey string, due bool)
}

// Weekly는 ISO 주마다 한 번, 팀 시각 Weekday Hour:Minute부터 실행한다.
// SameDay가 참이면 그날 끝(다음 날 0시 전)까지만, 거짓이면 주 끝까지 때가 된다.
type Weekly struct {
    Weekday time.Weekday
    Hour    int
    Minute  int
    SameDay bool
}

// WhenEnabled는 Enabled가 거짓인 팀에서 늘 때가 아니다. 그 동안 완료 표시는 남지 않는다.
type WhenEnabled struct {
    Schedule NotificationSchedule
    Enabled  func(team *sqlstore.TeamRecognitionSettings) bool
}
```

- 회차 키는 ISO 주 `%04d-W%02d`다.
- 실행기는 일·팀마다 팀 설정을 한 번 읽고, 그 시간대로 `localNow`를 만든다. 시간대 오류는 013처럼 그 팀을 건너뛰고 로그를 남긴다.

## 일 목록

| 일 ID | 일정 | 개인 설정 |
|---|---|---|
| `thanks_time_start` | 감사 타임 시작 구간 | 없음 |
| `thanks_time_progress` | 감사 타임 중간 구간 | 없음 |
| `thanks_time_close` | 감사 타임 마감 구간 | 없음 |
| `weekly_summary` | `WhenEnabled{Weekly{Monday, 9, 0, true}, 개인 요약 켜짐}` | `notify_weekly_summary` |

- 일 ID 형식과 겹침 검사는 013 그대로다.
- 개인 알림 종류(관문을 거치는 일)의 ID만 웹앱 `NOTIFICATION_KINDS`와 같아야 한다. 채널 게시 일은 웹앱 목록에 넣지 않는다.
- 단계 구간은 [data-model.md](../data-model.md) ThanksTimeStage.
