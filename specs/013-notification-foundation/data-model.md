# Data Model: 알림 기반

새 마이그레이션 `server/sqlstore/migrations/000006_notifications.{up,down}.sql`가 표 두 개를 만든다. 배포한 `000001`~`000005`는 고치지 않는다.

## NotificationLog (`rr_notification_log`)

발송 관문의 결과 한 건. 중복 판정과 하루 건수의 근거다(FR-005, FR-006).

| 열 | 형식 | 규칙 |
|---|---|---|
| `team_id` | VARCHAR(26) NOT NULL | 보내는 팀 |
| `user_id` | VARCHAR(26) NOT NULL | 받는 사람 |
| `kind` | VARCHAR(64) NOT NULL | 알림 종류 ID. 소문자·숫자·`_`, 1~64자 |
| `period_key` | VARCHAR(64) NOT NULL | 회차 키(예: `2026-W50`). 1~64자 |
| `status` | VARCHAR(16) NOT NULL | `pending`·`sent`·`skipped_off`·`skipped_cap` 중 하나(CHECK) |
| `created_at` | BIGINT NOT NULL | 판정 시각(ms). 하루 건수 범위 비교에 쓴다 |
| `updated_at` | BIGINT NOT NULL | 마지막 상태 변경 시각(ms) |

- 기본 키: `(team_id, user_id, kind, period_key)`. 같은 회차는 한 행뿐이다.
- 색인: `(user_id, created_at)`(하루 건수), `(created_at)`(보관 정리).
- 하루 건수: `user_id`가 같고 `status IN ('sent','pending')`이며 `created_at`이 보내는 팀의 오늘 범위에 드는 행 수(research R2).

**상태 전이**

```text
(없음) ──끔──────────────▶ skipped_off
(없음) ──오늘 2건 이상──▶ skipped_cap
(없음) ──통과──────────▶ pending ──DM 성공──▶ sent
                              └──DM 실패──▶ (행 삭제, 다음 실행에서 다시 판정)
```

`sent`·`skipped_off`·`skipped_cap`은 끝 상태다. 같은 키로 다시 오면 `duplicate`를 돌려주고 행을 바꾸지 않는다.

## NotificationRun (`rr_notification_runs`)

정기 실행기가 한 팀에서 한 회차의 일을 끝냈다는 표시(FR-012, research R4).

| 열 | 형식 | 규칙 |
|---|---|---|
| `kind` | VARCHAR(64) NOT NULL | 알림 종류 ID |
| `team_id` | VARCHAR(26) NOT NULL | 팀 |
| `period_key` | VARCHAR(64) NOT NULL | 회차 키 |
| `finished_at` | BIGINT NOT NULL | 끝낸 시각(ms) |

- 기본 키: `(kind, team_id, period_key)`.
- 색인: `(finished_at)`(보관 정리).
- 일이 오류를 돌려주면 행을 만들지 않는다.

## 보관

두 표 모두 120일보다 오래된 행(`created_at`·`finished_at` 기준)은 정기 실행기가 지운다(research R9).

## NotificationKind(코드 상수, 표 없음)

| 필드 | 규칙 |
|---|---|
| `ID` | 소문자·숫자·`_`, 1~64자. 서버 목록(`server/notification_kinds.go`)과 웹앱 목록(`webapp/src/notifications/kinds.ts`)에서 같아야 한다 |
| 일정 | `Due(localNow) (periodKey, due)`. 회차 길이는 90일 이하 |
| 일 | 한 팀·한 회차에서 받는 사람마다 관문을 부른다 |

013에는 종류가 없다.

## 개인 알림 설정(호스트 환경설정, 표 없음)

| 항목 | 값 |
|---|---|
| 범주 | `pp_com.okrbest.badges` |
| 이름 | `notify_<kind ID>` |
| 값 | `on`·`off`. 없거나 다른 값이면 켜짐 |

사람 단위이고 팀마다 따로 두지 않는다.
