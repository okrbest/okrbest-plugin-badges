# Research: 주간 감사 타임과 개인 주간 요약

설계 근거는 `docs/superpowers/specs/2026-12-11-weekly-thanks-design.md`(로컬 문서)와 [spec.md](spec.md)다. 이 문서는 plan에 남은 기술 선택만 정한다.

## R1. 일정이 팀 설정을 받는다

- **Decision**: 013 `NotificationSchedule`을 `Due(team *sqlstore.TeamRecognitionSettings, localNow time.Time) (periodKey string, due bool)`로 바꾼다. 실행기는 일·팀마다 팀 설정을 한 번 읽어 시간대를 얻고 그 설정을 `Due`에 넘긴다.
  - `Weekly`에 `SameDay bool`을 더한다. 참이면 정한 시각부터 그날 끝(다음 날 0시 전)까지만 때가 된다. 거짓이면 013처럼 주 끝까지다.
  - `WhenEnabled{Schedule, Enabled func(*TeamRecognitionSettings) bool}`는 꺼진 팀에서 늘 "때 아님"을 돌려준다(FR-017). 꺼진 동안은 완료 표시가 남지 않는다.
  - 감사 타임 단계는 `thanksTimeStage{stage}`가 팀 설정의 켜기·요일·시작·마감과 칭찬 채널을 읽어 판정한다(R3).
- **Rationale**: 사용자 결정 1. 013 장치(한 서버, 회차당 한 번, 오류 격리, 재시도)를 그대로 쓴다. 아직 운영 종류가 없어 계약을 바꾸는 비용이 작다. 015·016도 팀 설정 일정이 필요하다.
- **Alternatives considered**: 일정에 팀 ID만 넘겨 일정이 직접 읽기(읽기 횟수가 늘고 시험이 어려움), 감사 타임 전용 실행기(장치가 둘), 일 안에서 판정(완료 표시가 무의미).

## R2. 일 ID

- **Decision**: 일 네 개를 `notificationJobs`에 둔다.

  | 일 ID | 종류 | 일정 | 관문 |
  |---|---|---|---|
  | `thanks_time_start` | 채널 게시 | `thanksTimeStage{start}` | 거치지 않음 |
  | `thanks_time_progress` | 채널 게시 | `thanksTimeStage{progress}` | 거치지 않음 |
  | `thanks_time_close` | 채널 게시 | `thanksTimeStage{close}` | 거치지 않음 |
  | `weekly_summary` | 개인 DM | `WhenEnabled{Weekly{Monday, 9, 0, SameDay}, 개인 요약 켜짐}` | 거침 |

- 웹앱 `NOTIFICATION_KINDS`에는 `weekly_summary`만 둔다. 채널 게시 일은 개인 설정이 없다. 013 계약의 "일 ID는 웹앱 목록과 같다"는 "개인 알림 종류의 ID는 웹앱 목록과 같다"로 고친다.
- 회차는 ISO 주(`2026-W50`)다. 완료 표시는 일·팀·회차마다 하나라서 각 단계는 한 주에 많아야 한 번이다(FR-005).

## R3. 감사 타임 단계 판정

- **Decision**: `localNow`의 요일이 설정 요일이고, 감사 타임이 켜져 있고, 칭찬 채널 ID가 있을 때만 판정한다. 분 단위 하루 시각 `m = 시*60+분`으로:
  - 시작: `start ≤ m < end`
  - 중간: `start+120 < end`이고 `start+120 ≤ m < end`
  - 마감: `end ≤ m`(그날 끝까지)
- 요일이 다르면 때가 아니다. 그날을 넘기면 그 주에는 실행되지 않는다(FR-018).
- 칭찬 채널이 정해지지 않은 팀은 판정하지 않는다(로그 없음, 5분마다 로그가 쌓이지 않게). 정해졌지만 쓸 수 없는 채널(지움·보관·비공개)은 일이 로그를 남기고 `nil`을 돌려 그 단계를 끝낸다(FR-006). 같은 날 다시 시도하지 않는다.
- **Rationale**: 단계를 시각 구간으로 나누면 서버가 잠시 멈췄다 켜져도 늦게나마 그날 한 번 나간다. 시작·중간은 마감 뒤에 의미가 없다.

## R4. 세는 규칙과 조회

- **Decision**: `sqlstore`에 조회 세 개를 더한다. 모두 `rr_recognitions.team_id`와 `created_at` 범위(밀리초, 시작 포함·끝 제외)를 쓴다.
  - `ThanksTimeStats(teamID, from, to)`: 공개(`visibility='public'`)이고 `post_missing_at IS NULL`인 칭찬의 수, 참여한 사람 수(그 칭찬들의 `sender_id` ∪ 같은 조건 칭찬에 `rr_recognition_cosigns.created_at`이 범위 안인 `user_id`), 가치 상위 3개(가치별 칭찬 수 내림차순, 같으면 `rr_values.sort_order`, 이름).
  - `WeeklySummaryRecipients(teamID, from, to)`: 범위 안 칭찬(비공개 전부 + 공개 중 `post_missing_at IS NULL`)의 받는 사람 중복 없는 목록.
  - `WeeklySummaryFor(teamID, userID, from, to, limit)`: 그 사람이 받은 칭찬 수, 가치 상위 3개, 최근 `limit`건(보낸 사람, 함께 칭찬한 사람 수, 본문, 시각).
- 함께 칭찬은 칭찬보다 늦게 생길 수 있어 참여 시각을 `cosigns.created_at`으로 본다. 감사 타임 중간 게시의 "시작 이후 참여"를 정확히 센다.
- 칭찬 수는 칭찬 행 수다. 받는 사람이 여럿이어도 1건이다(FR-004).
- **Rationale**: 기존 색인 `idx_rr_recognitions_team_created`, `idx_rr_recognition_recipients_user`로 충분하다. 팀 하나 5,000명 기준 받은 사람 목록 하나와 사람마다 짧은 조회 하나다. 새 색인은 만들지 않는다.

## R5. 설정 저장

- **Decision**: 새 마이그레이션 `000007_weekly_thanks`가 `rr_team_settings`에 열 다섯 개를 기본값과 함께 더한다(data-model). 시각은 하루 분(`0`~`1439`)으로 저장한다.
  - `TeamRecognitionSettings`에 `Weekly *WeeklySettings`를 더한다. 저장할 때 `nil`이면 새 열을 건드리지 않는 SQL을 쓴다(삽입은 기본값). 기존 저장 경로와 테스트가 바뀌지 않는다.
  - 읽을 때는 늘 값을 채운다. 행이 없는 팀은 기본값이다.
- **Rationale**: 설정 행 하나에 함께 둬 읽기 한 번으로 시간대와 일정을 얻는다(R1). 분 정수는 비교가 쉽고 시간대와 섞이지 않는다.
- **Alternatives considered**: 새 표(조인 하나 더, 행 없는 팀 처리 중복), `HH:MM` 문자열(검사·비교가 번거로움).

## R6. 설정 API

- **Decision**: `GET /settings`에 `thanks_time{enabled, weekday, start_minute, end_minute}`와 `weekly_summary{enabled}`를 더한다. `PUT`은 두 객체를 선택으로 받는다. 빠지면 저장된 값을 둔다(FR-014, 012와 같은 규칙).
  - `weekday`는 0(일)~6(토), JavaScript `Date.getDay()`·Go `time.Weekday`와 같다.
  - 검사: 요일 0~6, 시각 0~1439, `end_minute > start_minute`. 틀리면 400, 오류 ID `rr.settings.thanks_time_invalid`·`rr.settings.thanks_time_order`, `field: "thanks_time"`.
  - 권한은 기존과 같다. 팀 관리자만 PUT.

## R7. 게시와 DM

- **Decision**: 감사 타임 게시물은 봇(`p.BotUserID`)이 `p.mm.Post.CreatePost`로 칭찬 채널에 일반 게시물로 올린다. 문구는 서버 기본 언어(`serverT`, FR-016). `from_plugin` 속성을 붙인다. 카드 형식(`recognitionPostType`)은 쓰지 않는다.
- 개인 요약은 `sendPeriodicNotification`의 `Build`에서 받는 사람 언어로 만든다. 보낸 사람은 `@username`, 함께 칭찬은 "외 N명", 본문은 첫 줄을 80자에서 자르고 `…`을 붙인다.
- 문구와 형식은 [contracts/messages.md](contracts/messages.md)에 있다.
- **Rationale**: 기존 카드는 보낸 사람 이름으로 게시된다. 감사 타임은 사람이 아닌 팀 의례라 봇이 올린다. 봇은 공개 채널에 멤버가 아니어도 플러그인 API로 게시할 수 있다(기존 배지 알림과 같다).

## R8. 일의 오류 처리

- **Decision**:
  - 감사 타임 일: 통계 조회 오류는 오류로 돌려 다음 사이클에 다시 한다. 게시 실패도 오류로 돌린다(그날 안에 재시도). 채널을 쓸 수 없으면 로그 뒤 `nil`(R3).
  - 개인 요약 일: 받는 사람 목록을 읽고 사람마다 관문을 부른다. 한 사람의 오류는 모아 두고 다음 사람으로 넘어간다. 오류가 하나라도 있으면 끝에 오류를 돌려 다음 사이클에 다시 돈다. 이미 판정한 사람은 관문이 읽기 없이 건너뛴다(013 T015 수정).
- **남는 위험**: 게시 성공 뒤 완료 표시가 실패하면 그 단계가 한 번 더 게시될 수 있다(013 실행기와 같은 한계, 로그만). 개인 요약은 관문 기록으로 중복이 막힌다.

## R9. 관리 화면

- **Decision**: 칭찬 관리 > 설정 탭에 `fieldset` 두 개를 더한다.
  - "주간 감사 타임": 켜기 체크박스, 요일 `select`, 시작·마감 `select`(30분 단위, 00:00~23:30). 마감 목록은 시작 뒤 시각만 고를 수 있게 하지 않고 저장 때 검사해 오류를 보인다(서버 검사와 같은 문구). 칭찬 채널이 없으면 도움말이 "칭찬 채널을 정해야 올라가요"로 바뀐다.
  - "개인 주간 요약": 켜기 체크박스와 "구성원은 설정 > 칭찬에서 끌 수 있어요" 도움말.
  - 구성원 화면(관리 권한 없음)은 기존처럼 안내와 읽기 전용 요약 줄을 보인다.
- 기존 `RecognitionAdmin__field`·`__label`·`__help`·`__checks`·`__check` 클래스를 그대로 쓴다. 새 스타일 값이 필요하면 `spec-docs/design.md` "쓰는 값"에서만 고른다. 저장 값이 서버에 없던 예전 버전 응답이면(필드 없음) 기본값으로 보이고 PUT에서 빼 보낸다.
- 시각 표기는 사용자 언어의 24시간제(`15:00`)다.
- **Rationale**: 기존 폼과 같은 저장 버튼·오류 흐름을 쓴다. 30분 단위 목록 48개는 `select`로 충분하다.

## R10. 테스트

- 일정: 표 테스트(요일·구간 경계, 중간 생략, 그날 넘김, 꺼짐, 채널 없음, `Weekly.SameDay`).
- 저장소: 실제 PostgreSQL. 공개·비공개, 지워진 카드, 여러 받는 사람, 함께 칭찬 시각, 다른 팀, 범위 경계, 가치 동률.
- 일: 013 `gateEnv`와 메모리 저장소로 게시 횟수·문구·관문 경유를 확인한다. 실행기 사이클로 단계가 한 번씩만 도는지 확인한다.
- API: 기본값, 저장·유지, 검사 오류, 권한.
- 웹앱: jest로 폼 렌더·저장 요청 본문·오류 표시, 설정 칸 등록(`weekly_summary`).
- 로컬 12.2 서버: 시험 팀에서 설정 시각을 몇 분 뒤로 잡아 세 단계와 요약 DM을 실제로 확인한다.
