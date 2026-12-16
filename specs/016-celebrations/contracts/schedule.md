# 계약: 축하 일정과 게시

013 일정 계약(`specs/013-notification-foundation/contracts/notification.md`)과 014·015 변경 위에 더한다. 축하 카드는 채널 게시물이라 DM 발송 관문(`sendPeriodicNotification`)과 하루 알림 상한을 거치지 않는다.

## 일정 `Daily`

```go
// Daily is due from Hour:Minute in the team's time zone until the end of that day.
// The period key is the local date, YYYY-MM-DD.
type Daily struct {
    Hour, Minute int
}
```

- `Due(team, localNow)`는 `localNow`가 그날 `Hour:Minute` 이후면 `(localNow 날짜, true)`, 아니면 `("", false)`다.
- 그날을 넘기면 키가 다음 날로 바뀌므로 지난 회차는 다시 돌지 않는다.

## 일 `celebrations`

- 종류 ID `celebrations`. 일정 `WhenEnabled{Daily{9, 0}, func(team) bool { return team.Weekly.CelebrationsEnabled }}`.
- `Run(p, teamID, periodKey)`:
  1. 회차 날짜로 축하 날짜 집합을 만든다(월~목: 그날, 금: 금·토·일, 토·일: 없음 → 바로 `nil`).
  2. 칭찬 채널을 확인한다. 정해지지 않았으면 `nil`(회차 끝, 그날 늦게 채널을 정해도 그날은 다시 돌지 않는다). 404면 로그를 남기고 `nil`. 공개 채널이 아니거나 보관됐으면 로그를 남기고 `nil`. 다른 오류는 돌려준다(다음 사이클에 다시).
  3. 팀 활성 멤버, 축하 정보, 본인 설정을 읽어 `celebrationsFor`로 카드 목록을 만든다.
  4. 카드마다 `rr_celebration_posts`를 차지한다. 이미 행이 있으면 건너뛴다. 차지하면 봇으로 게시하고, 성공하면 `posted`·`post_id`를 쓰고, 실패하면 행을 지운다.
  5. 실패가 하나라도 있으면 `"<n> of <m> celebration cards failed (first: <ids up to 5>)"` 오류를 돌려준다. 실행기는 그 회차를 끝내지 않고 다음 사이클에 다시 돈다. 이미 `posted`인 카드는 건너뛴다.
- 팀 관리자가 끈 팀은 때가 아니고 완료로 남지 않는다. 같은 날 다시 켜면 그날 안에 돈다.

## 대상 계산 `celebrationsFor`

```go
func celebrationsFor(dates []civilDate, people []celebrationPerson, years string) []celebrationCard
```

- 생일: `BirthMonth/BirthDay`가 그 날짜(평년의 2월 29일은 2월 28일)이고 `BirthdayOn`인 사람.
- 기념일: `HireDate`의 월·일이 그 날짜(평년 2월 29일은 2월 28일)이고, `연차 = 날짜.연도 − 입사 연도 ≥ 1`, 연차 규칙에 들고, `AnniversaryOn`인 사람.
- 연차 규칙 `default`: 1, 3, 5, 10, 그리고 10보다 큰 5의 배수. `every`: 1 이상 모두.
- 카드의 `Date`는 원래 축하 날짜, `PostedEarly`는 회차 날짜와 다를 때 참이다.
- 정렬: 날짜, 종류(`birthday` 먼저), 사용자 이름, 사용자 ID.
- 같은 함수를 축하 탭의 "다가오는 축하"(7일)에 쓴다. 이때는 본인 설정으로 빠지는 카드도 `Skipped` 표시로 함께 돌려준다.

## 보관

- `rr_celebration_posts`에서 `created_at`이 400일 넘은 행을 013 보관 정리 때 함께 지운다.
- 차지한 지 1시간이 지나도 `pending`인 행(차지와 게시 사이에 서버가 멈춤)은 1시간이 넘은 뒤 첫 사이클에 한 번 경고 로그를 남긴다(실행기 간격만큼의 창으로 찾는다). 다시 게시하지는 않는다(중복보다 누락을 고름, research R2).
