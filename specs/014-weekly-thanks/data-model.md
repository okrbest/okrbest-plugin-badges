# Data Model: 주간 감사 타임과 개인 주간 요약

## TeamRecognitionSettings(확장)

표 `rr_team_settings`(000002)에 마이그레이션 `000007_weekly_thanks`로 열을 더한다. 행이 없는 팀은 아래 기본값을 쓴다.

| 필드 | 열 | 형식 | 기본 | 제약 |
|---|---|---|---|---|
| ThanksTimeEnabled | `thanks_time_enabled` | BOOLEAN NOT NULL | `TRUE` | |
| ThanksTimeWeekday | `thanks_time_weekday` | SMALLINT NOT NULL | `5`(금) | `0`(일)~`6`(토) |
| ThanksTimeStartMinute | `thanks_time_start_minute` | SMALLINT NOT NULL | `900`(15:00) | `0`~`1439` |
| ThanksTimeEndMinute | `thanks_time_end_minute` | SMALLINT NOT NULL | `1080`(18:00) | `0`~`1439`, `> thanks_time_start_minute` |
| WeeklySummaryEnabled | `weekly_summary_enabled` | BOOLEAN NOT NULL | `TRUE` | |

- 제약은 DB `CHECK`로도 둔다(요일 범위, 시각 범위, 마감 > 시작).
- Go에서는 `TeamRecognitionSettings.Weekly *WeeklySettings`에 담는다. 읽으면 늘 채워진다. 저장할 때 `nil`이면 이 열들을 바꾸지 않는다(research R5).
- down 마이그레이션은 다섯 열을 지운다.
- 기존 열(`recognition_channel_id`, `timezone`)은 그대로다. 감사 타임 게시 위치는 `recognition_channel_id`, 날짜 경계는 `timezone`이다.

## ThanksTimeStage(코드 상수)

| 단계 | 일 ID | 실행 구간(팀 시각, 정한 요일) |
|---|---|---|
| start | `thanks_time_start` | `start ≤ m < end` |
| progress | `thanks_time_progress` | `start+120 < end`일 때 `start+120 ≤ m < end` |
| close | `thanks_time_close` | `end ≤ m < 1440` |

`m`은 팀 시각의 하루 분. 회차는 ISO 주. 완료 표시는 013 `rr_notification_runs(kind, team_id, period_key)`.

## ThanksTimeStats(계산 결과, 저장하지 않음)

| 필드 | 뜻 |
|---|---|
| Recognitions | 범위 안 공개 칭찬 수(`post_missing_at IS NULL`) |
| Participants | 그 칭찬의 보낸 사람 ∪ 범위 안에 함께 칭찬한 사람(같은 조건 칭찬) |
| TopValues | 가치 이름 최대 3개. 칭찬 수 내림차순, 같으면 `sort_order`, 이름 |

범위: 중간은 `[그날 start, 지금)`, 마감은 `[그 주 월요일 0시, 그날 end)` (팀 시각, 밀리초).

## WeeklySummary(계산 결과, 저장하지 않음)

| 필드 | 뜻 |
|---|---|
| Count | 지난주 그 사람이 받은 칭찬 수(비공개 포함, 지워진 카드의 공개 칭찬 제외) |
| TopValues | 가치 이름 최대 3개(위와 같은 순서) |
| Recent | 최근 5건: SenderID, CosignCount, Message, CreatedAt |

범위: `[지난주 월요일 0시, 이번 주 월요일 0시)` (팀 시각).

## 개인 알림 종류

`weekly_summary`. 개인 설정 `pp_com.okrbest.badges`/`notify_weekly_summary`(013). 발송 기록 `rr_notification_log`(013).
