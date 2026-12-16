# Data Model: 생일·입사기념일 축하

마이그레이션 `000009_celebrations` 하나로 표 셋과 팀 설정 열 둘을 더한다. down은 더한 것을 모두 지운다. 배포한 `000001`~`000008`은 고치지 않는다.

## CelebrationProfile — `rr_celebration_profiles`

| 열 | 형식 | 규칙 |
|---|---|---|
| `team_id` | `varchar(26) NOT NULL` | 기본 키 일부 |
| `user_id` | `varchar(26) NOT NULL` | 기본 키 일부 |
| `birth_month` | `smallint NULL` | 1~12 |
| `birth_day` | `smallint NULL` | 그 달의 날짜. 2월은 29까지 |
| `hire_date` | `date NULL` | 1900-01-01 이후. 미래 날짜 허용 |
| `updated_by` | `varchar(26) NOT NULL` | 마지막으로 고친 사람 |
| `updated_at` | `bigint NOT NULL` | ms |

- 기본 키 `(team_id, user_id)`.
- CHECK: `birth_month`와 `birth_day`는 함께 NULL이거나 함께 값이 있다. 월·일 범위는 서버에서 검사하고 CHECK로도 막는다(`birth_month BETWEEN 1 AND 12`, `birth_day BETWEEN 1 AND 31`). `hire_date`도 서버에서 검사하고 CHECK `hire_date >= DATE '1900-01-01'`로 막는다. 화면 저장과 CSV는 같은 검사 함수를 쓴다.
- 생일과 입사일이 모두 NULL이 되는 저장은 행을 지운다.
- 팀을 떠난 사람의 행도 남는다. 축하 탭의 `left` 목록에서 지운다.
- Go: `sqlstore.CelebrationProfile{TeamID, UserID string; BirthMonth, BirthDay *int; HireDate *string /* YYYY-MM-DD */; UpdatedBy string; UpdatedAt int64}`.

## CelebrationManager — `rr_celebration_managers`

| 열 | 형식 | 규칙 |
|---|---|---|
| `team_id` | `varchar(26) NOT NULL` | 기본 키 일부 |
| `user_id` | `varchar(26) NOT NULL` | 기본 키 일부 |

- 기본 키 `(team_id, user_id)`. 팀마다 최대 20명(서버 검사).
- 저장은 통째로 바꾼다(012 `rr_leader_duties`와 같다). 팀 설정 저장과 한 트랜잭션이다.

## CelebrationPost — `rr_celebration_posts`

| 열 | 형식 | 규칙 |
|---|---|---|
| `team_id` | `varchar(26) NOT NULL` | 기본 키 일부 |
| `user_id` | `varchar(26) NOT NULL` | 축하받는 사람. 기본 키 일부 |
| `kind` | `varchar(16) NOT NULL` | `birthday`·`anniversary`. 기본 키 일부 |
| `year` | `integer NOT NULL` | 원래 축하 날짜의 연도. 기본 키 일부 |
| `status` | `varchar(16) NOT NULL` | `pending`·`posted` |
| `post_id` | `varchar(26) NULL` | `posted`일 때 |
| `celebration_date` | `date NOT NULL` | 원래 축하 날짜 |
| `created_at` | `bigint NOT NULL` | ms |

- 기본 키 `(team_id, user_id, kind, year)` → 팀·사람·종류마다 해마다 한 번(FR-010).
- 상태 변화: 없음 → `pending`(차지) → `posted`(게시 성공). 게시 실패면 `pending` 행을 지운다(다음 사이클에 다시 차지).
- 보관: 400일이 지난 행은 013 실행 기록 정리와 같은 때에 지운다.

## TeamRecognitionSettings.Weekly에 더하는 필드

| 열 | Go | 기본 |
|---|---|---|
| `celebrations_enabled boolean NOT NULL DEFAULT true` | `WeeklySettings.CelebrationsEnabled bool` | `true` |
| `anniversary_years varchar(16) NOT NULL DEFAULT 'default'` CHECK `IN ('default','every')` | `WeeklySettings.AnniversaryYears string` | `"default"` |

- 읽기는 014처럼 늘 `Weekly`를 채운다. `Weekly`가 nil인 저장은 이 열들을 건드리지 않는다.

## 본인 축하 설정(코어 `preferences`, 읽기만)

| 범주 | 이름 | 값 | 없을 때 |
|---|---|---|---|
| `pp_com.okrbest.badges` | `celebrate_birthday` | `on`·`off` | 꺼짐 |
| `pp_com.okrbest.badges` | `celebrate_anniversary` | `on`·`off` | 켜짐 |

- 웹앱 설정 창이 쓴다. 서버는 팀 멤버의 값을 한 번에 SELECT한다(`userid = ANY(...)`, `category`, `name IN (...)`).

## 계산 값(저장 안 함)

- **celebrationPerson**: 팀 활성 멤버(`teammembers.deleteat = 0`, `users.deleteat = 0`, 게스트·봇 아님)와 그 프로필, 두 본인 설정. 015 `NudgeMembers`의 멤버 규칙을 따른다.
- **civilDate**: 팀 시각 기준 날짜(연·월·일). 회차 날짜에서 축하 날짜 집합을 만든다(월~목: 그날, 금: 금·토·일, 토·일: 없음).
- **celebrationCard**: `{UserID, Username, Kind, Years, Date /* 원래 축하 날짜 */, PostedEarly bool /* 금요일에 미리 */}`.
- **연차 규칙**: `default` = 1, 3, 5, 10과 10보다 큰 5의 배수. `every` = 1 이상 모든 해.
