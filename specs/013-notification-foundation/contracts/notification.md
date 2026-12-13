# Contract: 정기 알림 관문·실행기(서버 내부)

014~016이 정기 알림을 더할 때 지키는 계약이다. HTTP API는 새로 만들지 않는다.

## 알림 종류 더하기

한 종류는 다음 세 곳에 함께 더한다.

1. 서버 `server/notification_kinds.go`의 목록: 종류 ID, 일정, 일.
2. 웹앱 `webapp/src/notifications/kinds.ts`의 목록: 같은 종류 ID와 설정 칸 문구의 메시지 ID. 관문을 거치지 않는 채널 게시 일(014 감사 타임)은 개인 설정이 없어 넣지 않는다.
3. i18n: 서버 `server/i18n/{en,ko}.json`(DM 본문), 웹앱 `webapp/i18n/{en,ko}.json`(설정 칸 문구).

종류 ID는 소문자·숫자·`_`, 1~64자다([data-model.md](../data-model.md) NotificationKind.ID). 등록 시 형식이 틀리거나 ID가 겹치면 플러그인 활성화가 실패한다.

## 일정

014에서 팀 설정을 받도록 바꿨다(`specs/014-weekly-thanks/contracts/schedule.md`).

```go
type NotificationSchedule interface {
    // Due는 팀 설정과 팀 시간대의 지금 시각을 받아 회차 키와 실행할 때인지를 돌려준다.
    Due(team *sqlstore.TeamRecognitionSettings, localNow time.Time) (periodKey string, due bool)
}

// Weekly는 ISO 주마다 한 회차다. 키는 "2006-W02" 형식이고, 그 주의 Weekday Hour:Minute이 지나면 due다.
// SameDay면 그날 끝(다음 날 0시 전)까지만 due다.
type Weekly struct { Weekday time.Weekday; Hour, Minute int; SameDay bool }

// WhenEnabled는 Enabled가 거짓인 팀에서 늘 due가 아니다. 그 동안 회차는 끝나지 않는다.
type WhenEnabled struct { Schedule NotificationSchedule; Enabled func(*sqlstore.TeamRecognitionSettings) bool }
```

- 회차 길이는 90일을 넘지 않는다(보관 120일, research R9).
- 같은 인자에는 같은 결과를 돌려주는 순수 함수여야 한다.
- 실행기는 일·팀마다 팀 설정을 한 번 읽어 시간대와 함께 넘긴다.

## 일

```go
type NotificationJob struct {
    Kind     string
    Schedule NotificationSchedule
    // Run은 한 팀·한 회차에서 받는 사람마다 p.sendPeriodicNotification을 부른다.
    // nil을 돌려주면 그 회차는 끝난 것으로 기록된다. 오류면 다음 사이클에 다시 돈다.
    Run func(p *Plugin, teamID, periodKey string) error
}
```

- 정기 실행기는 5분마다(시계 기준 정렬) 한 서버에서 깨어난다. 등록된 일마다 모든 팀을 돈다.
- 팀 시간대는 칭찬 설정의 표준 시간대이고, 없으면 `Asia/Seoul`이다. 시간대 이름이 틀리면 그 팀은 건너뛰고 로그를 남긴다.
- 한 팀·한 일의 오류나 panic은 로그로 남기고 다음으로 넘어간다(FR-013).
- 일에서 받는 사람 한 명의 DM 실패가 있었으면 오류를 돌려줘 회차를 끝내지 않는다. 다음 사이클에 관문이 이미 보낸 사람을 걸러낸다.

## 발송 관문

```go
type PeriodicNotification struct {
    TeamID    string
    UserID    string
    Kind      string
    PeriodKey string
    // Build는 받는 사람과 그 사람의 언어 번역 함수를 받아 DM을 만든다. 관문이 끝에 안내 한 줄을 붙인다.
    Build func(user *model.User, t i18n.Func) (*model.Post, error)
}

type NotificationResult string // "sent" | "skipped_off" | "skipped_cap" | "duplicate" | "ineligible"

func (p *Plugin) sendPeriodicNotification(n PeriodicNotification) (NotificationResult, error)
```

판정 순서(research R1):

| 순서 | 조건 | 결과 | 기록 |
|---|---|---|---|
| 0 | 같은 키 행이 이미 있음(잠금 없이 먼저 확인) | `duplicate` | 바꾸지 않음 |
| 1 | 받는 사람이 없음·비활성·봇·게스트·팀 멤버 아님(404·`DeleteAt`) | `ineligible` | 없음 |
| 2 | 사용자·팀 멤버·설정 읽기의 일시 오류 | 오류 | 없음 |
| 3 | 같은 키 행이 있음 | `duplicate` | 바꾸지 않음 |
| 4 | 설정이 `off` | `skipped_off` | 새 행 |
| 5 | 오늘 건수 ≥ 2(상한 예외 종류는 건너뜀) | `skipped_cap` | 새 행 |
| 6 | 통과 | `pending` 기록 → DM | 성공 `sent`, 실패 행 삭제 후 오류 |

- 0은 회차를 다시 돌 때 이미 판정한 사람을 읽기 없이 건너뛰게 한다.
- 3~6은 받는 사람 단위 잠금 안에서 판정한다(4의 설정 값은 2에서 읽은 값).
- `Build` 오류는 `pending` 행을 지우고 오류를 돌려준다.
- 오늘 건수는 모든 팀의 `sent`·`pending` 행을 보내는 팀 시간대의 오늘 범위로 센다(FR-004).
- 상한 예외(015): 서버 목록 `uncappedNotificationKinds`(`server/notification_kinds.go`)에 있는 종류는 5를 건너뛰고, 다른 종류의 오늘 건수에도 들어가지 않는다. 지금은 `leader_nudge` 하나다. 0~4와 6, DM 끝 안내는 그대로다. 저장소 입력은 `NotificationClaim.Uncapped`·`UncountedKinds`다(`specs/015-leader-nudge/contracts/schedule.md`).
- 기존 사건 알림 경로(`recognition_send.go`, `recognition_card.go`, `utils.go`의 DM)는 이 관문을 쓰지 않는다(FR-017).

## DM 끝 안내(FR-008)

`Build`가 만든 `post.Message` 끝에 빈 줄 하나와 받는 사람 언어의 `badges.server.rr.notify.footer` 한 줄을 붙인다(서버 카탈로그의 키 접두사를 따른다).

| 키 | ko | en |
|---|---|---|
| `badges.server.rr.notify.footer` | 이 알림은 설정 > 칭찬에서 끌 수 있어요. | You can turn off this notification in Settings > Recognition. |

## 개인 설정 읽기

범주 `pp_com.okrbest.badges`, 이름 `notify_<kind>`의 값이 `off`이면 끈 것이다. 값이 없거나 다른 값이면 켜진 것이다(research R3).
