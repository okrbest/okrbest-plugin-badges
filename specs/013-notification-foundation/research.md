# Research: 알림 기반

설계 근거는 `docs/superpowers/specs/2026-12-11-notification-foundation-design.md`(로컬 문서)와 [spec.md](spec.md)다. 이 문서는 plan에 남은 기술 선택만 정한다.

## R1. 발송 관문의 원자성(상한·중복)

- **Decision**: 기록 표 `rr_notification_log`에 `(team_id, user_id, kind, period_key)` 유일 키를 둔다. 관문은 다음 순서로 동작한다.
  0. 같은 키 행이 이미 있으면 읽기 없이 `duplicate`를 돌려준다(회차를 다시 돌 때 비용을 줄인다. T015 리뷰).
  1. 판정 대상인지 확인한다(활성·봇 아님·팀 멤버, FR-002). 아니면 기록 없이 `ineligible`을 돌려준다. 사용자·팀 멤버 읽기의 일시 오류는 오류로 돌려준다.
  2. 개인 설정을 읽는다. 읽기 실패면 오류를 돌려주고 기록하지 않는다(FR-003).
  3. 트랜잭션 안에서 받는 사람 단위 잠금(`pg_advisory_xact_lock`)을 잡는다. 같은 키 행이 있으면 `duplicate`를 돌려준다. 2에서 끈 상태였으면 `skipped_off`를 기록한다. 오늘 건수(`sent`·`pending`)가 2 이상이면 `skipped_cap`을 기록한다. 아니면 `pending`을 기록한다.
  4. 트랜잭션 밖에서 DM을 보낸다. 성공하면 `sent`로 바꾸고, 실패하면 `pending` 행을 지워 다음 실행에서 다시 시도하게 한다(FR-006).
- **Rationale**: 받는 사람 단위 잠금으로 여러 팀·여러 서버에서 같은 사람의 건수를 동시에 세도 2건을 넘지 않는다(SC-002). 유일 키가 중복을 막는다(SC-003). DM 호출을 트랜잭션 밖에 두어 잠금 시간이 짧다.
- **남는 위험**: DM이 나간 뒤 `sent`로 바꾸기 전에 서버가 멈추면 `pending`이 남는다. 이 행은 보낸 것으로 센다. 그 사람은 다시 받지 않는다(중복 0이 우선, SC-003).
- **Alternatives considered**: 유일 키만 쓰고 건수는 잠금 없이 세는 안은 두 팀의 실행이 겹칠 때 3건이 나갈 수 있어 버렸다. `SERIALIZABLE` 격리는 재시도 처리가 늘어 버렸다.

## R2. "오늘"의 범위

- **Decision**: 보내는 팀의 표준 시간대로 오늘 0시부터 24시간의 절대 시각 범위를 구하고, 그 범위에 만든 받는 사람의 모든 팀 행(`sent`·`pending`)을 센다.
- **Rationale**: FR-004는 날짜 경계를 보내는 팀 시간대로 정하고 건수는 모든 팀을 합친다. 행에 날짜 열을 저장하면 팀마다 시간대가 다를 때 비교할 수 없으므로 절대 시각(`created_at`, ms)으로 센다. 시간대를 바꾸면 다음 판정부터 새 경계를 쓴다(Edge Case).
- **Alternatives considered**: 행에 `local_day`를 저장하는 안은 두 팀의 시간대가 다르면 날짜가 어긋나 버렸다.

## R3. 개인 설정 저장과 읽기

- **Decision**: 호스트 사용자 환경설정에 저장한다. 범주는 `pp_com.okrbest.badges`(호스트가 `registerUserSettings`에 붙이는 이름), 이름은 `notify_<kind>`, 값은 `on`·`off`다. 서버는 `GetPreferencesForUser`로 읽고 범주·이름으로 고른다. 값이 없거나 `off`가 아닌 값이면 켜진 것으로 본다.
- **Rationale**: `GetPreferenceForUser`는 값이 없을 때와 DB 오류일 때 같은 400 오류를 돌려주고, RPC를 거치면 원인 오류가 사라져 둘을 나눌 수 없다. `GetPreferencesForUser`는 값이 없으면 빈 목록이고 오류는 오류다. 그래서 FR-003의 "없으면 켜짐, 읽기 실패면 이번에는 보내지 않음"을 지킬 수 있다.
- **Alternatives considered**: 플러그인 표에 설정을 따로 저장하는 안은 호스트 설정 화면과 이중 저장이 되어 버렸다(사용자 결정 A).

## R4. 정기 실행기

- **Decision**: `pluginapi/cluster.Schedule`에 키 `rr_notification_runner`와 `MakeWaitForRoundedInterval(5분)`을 준다. 깨어날 때마다 등록된 일마다 모든 팀을 돈다. 팀 시간대로 지금 시각을 구해 일정이 회차 키와 "때가 됐는지"를 돌려준다. 때가 됐고 `rr_notification_runs`에 그 `(kind, team_id, period_key)` 완료 행이 없으면 일을 실행한다. 일이 오류 없이 끝나면 완료 행을 남긴다. 오류면 남기지 않아 다음 깨어남에서 다시 돈다. 관문이 이미 보낸 사람을 걸러낸다(FR-012).
- **Rationale**: `Schedule`은 클러스터 잠금과 KV 메타데이터로 한 서버에서만 돈다(FR-011). 5분 간격이면 정해진 시각부터 10분 안에 보낸다(SC-004, 한 사이클 실행 시간 포함). 완료 행이 있어 회차 동안 매 사이클 전체 구성원을 다시 돌지 않는다. 팀·일마다 오류를 잡아 로그로 남기고 다음으로 넘어간다(FR-013).
- **Alternatives considered**: 1분 간격은 팀·일 수만큼 DB 읽기가 늘어 버렸다. 일마다 따로 `Schedule`을 만드는 안은 014~016마다 KV 키와 잠금이 늘어 버렸다.

## R5. 일정과 회차 키

- **Decision**: 일정은 `Due(localNow) (periodKey string, due bool)` 하나를 가진 인터페이스다. 013은 014가 쓸 `Weekly{Weekday, Hour, Minute}`만 둔다. 회차 키는 ISO 주(`2026-W50`)이고, 그 주의 정한 요일·시각이 지났으면 `due`다. 회차가 지나면(다음 주) 키가 바뀌므로 놓친 회차는 건너뛴다(Edge Case).
- **Rationale**: 015·016은 일별·월별 일정이 필요할 수 있지만 지금 만들면 시험할 사용처가 없다. 인터페이스만 열어 둔다.
- **Alternatives considered**: cron 문자열 파서는 새 의존성이 필요해 버렸다(원칙 III).

## R6. 알림 종류 목록(서버·웹앱)

- **Decision**: 서버는 `server/notification_kinds.go`의 목록, 웹앱은 `webapp/src/notifications/kinds.ts`의 목록을 쓴다. 013에서는 둘 다 비어 있다. 같은 종류를 두 곳에 함께 더하는 것이 계약이다([contracts/notification.md](contracts/notification.md)).
- **Rationale**: 웹앱은 시작할 때 `registerUserSettings`를 한 번 부른다. 서버에서 목록을 받아 오면 시작 순서와 실패 처리가 늘어난다. 종류는 플러그인 버전과 함께 바뀌므로 같은 번들에 둔다.
- **Alternatives considered**: 서버 API(`GET /notifications/kinds`)는 요청 실패 시 칸이 사라지는 문제가 있어 버렸다.

## R7. 설정 칸 등록

- **Decision**: 종류가 하나 이상일 때만 `registerUserSettings`를 부른다(FR-015). `uiName`은 `rr.notify.settings.name`("칭찬")이고, 종류마다 섹션 하나(제목은 종류 이름)와 `radio` 설정 하나(켜기 `on`/끄기 `off`, 기본 `on`)를 둔다. 호스트는 닫힌 섹션에 첫 설정의 값만 보이므로 종류를 한 섹션에 모으지 않는다(T015 리뷰). 문구는 다른 등록과 같이 시작 시 사용자의 언어로 만든다(`webapp/src/index.tsx`의 `intl`). 호스트에 `registerUserSettings`가 없으면 부르지 않는다.
- **Rationale**: 호스트 형식은 radio와 custom만 지원한다. 켜기·끄기는 radio 두 선택지가 가장 단순하다. 호스트가 값을 `pp_<pluginId>` 범주에 저장하므로 서버가 바로 읽을 수 있다.

## R8. DM 끝의 안내

- **Decision**: 관문이 보내는 DM 본문 끝에 빈 줄과 함께 한 줄을 붙인다. 문구는 받는 사람의 언어로 `badges.server.rr.notify.footer`("이 알림은 설정 > 칭찬에서 끌 수 있어요.")다. 위치 이름은 호스트 설정 창 제목("설정", 영어 "Settings". "계정 설정"은 프로필 창의 제목이다)과 플러그인 칸 이름("칭찬")을 쓴다.
- **Rationale**: 모바일에서는 설정을 바꿀 수 없으므로 웹·데스크톱에서 찾을 위치를 알려야 한다(Clarifications). 링크는 호스트에 설정 창을 여는 URL이 없어 쓰지 않는다.

## R9. 기록 보관

- **Decision**: 정기 실행기가 매 사이클 끝에 120일보다 오래된 `rr_notification_log`·`rr_notification_runs` 행을 지운다. 회차 길이는 90일을 넘지 않아야 한다(계약).
- **Rationale**: 중복 판정은 현재 회차, 상한은 오늘 행만 필요하다. 120일이면 분기 단위 회차까지 덮고 조사용 기록도 남는다. `created_at` 색인으로 지우기는 가볍다.

## R10. 검증 방법

- **Decision**: 관문·실행기·일정은 Go 테스트(실제 PostgreSQL)에서 시험용 종류와 가짜 DM 발송 함수로 시험한다. 설정 칸은 jest에서 시험용 종류 목록을 넘겨 등록 인자를 확인한다. 로컬 서버에서는 마이그레이션 적용, 실행기 시작, 설정 칸이 보이지 않음, 기존 DM이 그대로임을 확인한다. 실제 종류로 DM을 받는 확인과 SC-006은 014에서 한다.
- **Rationale**: 013은 실제 종류가 없다. 운영 코드에 시험용 종류나 디버그 경로를 넣지 않는다.
