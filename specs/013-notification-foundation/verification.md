# Verification: 알림 기반

로컬 서버 주소·소켓·계정·DSN은 이 문서에 쓰지 않는다. 테스트 DB 환경 변수(`BADGES_TEST_POSTGRES_DSN`, `BADGES_TEST_REQUIRE_DB=true`)는 명령줄에만 둔다.

## 실행 방식

- 분류: 전체 결합 흐름. 새 데이터(마이그레이션 `000006`), 새 정기 실행, 새 설정 칸이 있다.
- 설계: brainstorming에서 사용자가 두 가지를 정했다.
  - 개인 설정과 상한은 정기 알림에만 적용(결정 A)
  - 개인 설정은 호스트 계정 설정에만 둔다(결정 A)

  승인된 설계는 로컬 `docs/superpowers/specs/2026-12-11-notification-foundation-design.md`이다. 저장소에 들어가지 않으므로 내용은 spec·plan·research에 옮겼다.
- 산출물 커밋: spec `43ea939`, plan `9cae93a`, tasks `4e60619`. 체크리스트 `checklists/requirements.md` 16/16 통과.
- 격리: using-git-worktrees. 메인 체크아웃을 `master`로 돌리고 `.worktrees/013-notification-foundation`에 브랜치를 체크아웃했다. `.specify/feature.json`은 worktree로 복사했다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다. TDD는 test-driven-development를 따른다.
- UI 스킬: `check-ui-skills.mjs`가 Cursor 스킬 3개 없음을 보고했다. 사용자가 전에 설치하지 않기로 해 프로젝트 사본(`.claude/skills`)으로 진행한다.

## T001 기준선

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test`(DB 있음, 컨테이너 `badges-test-pg-013`) | 0 | Go 3개 패키지 통과(PASS 384줄), jest 26 suites, 200 tests |
| `make dist` | 0 | 번들 생성 |

## TDD 기록

각 태스크는 실패 테스트를 먼저 돌려 실패 이유를 확인한 뒤 구현했다.

| 태스크 | RED(실패 확인) | GREEN |
|---|---|---|
| T002 마이그레이션 | `rr_notification_log` 없음(42P01) | 상태 CHECK, 기본 키 두 개, 색인 3개, down→up 왕복 |
| T003 기록 저장소 | `undefined: ClaimResult`(컴파일 실패) | 결과 네 가지, 다른 팀 합산·`skipped_*` 제외·범위 밖 제외, 동시 10건에서 `pending` 2건, 같은 키 동시 8건에서 1건, 보관 정리. `-race -count=3` |
| T004 일정 | `undefined: Weekly` | 시각 전·후, 일요일, ISO 53주·새해, 시간대가 다른 두 팀 |
| T005 종류 형식 | `undefined: NotificationJob` | 형식·겹침·일정·일 없음 거부, 운영 목록(빈 목록) 통과 |
| T006 관문 뼈대 | `undefined: notificationNow` | 대상 아님 6가지, 끔·값 없음·알 수 없는 값, 다시 켬은 다음 회차, 설정 읽기 실패, 받는 사람 언어 안내, DM·`Build` 실패 시 기록 없음 |
| T007 설정 칸 등록 | `Cannot find module './kinds'` | 빈 목록·호스트 함수 없음이면 등록 안 함, 시험용 종류의 등록 인자. jest 27 suites, 204 tests |
| T008 상한 | 처음부터 통과(상한은 T003·T006에서 구현). 상한을 3으로, 날짜 경계를 UTC로 바꾸면 각각 2개·3개 테스트가 실패함을 확인하고 되돌렸다 | 같은 날 3건 중 2건, 두 팀 합산과 시간대별 날짜, 다음 날 다시, 넘친 알림은 미루지 않음, 틀린 시간대 오류 |
| T009 중복 | 처음부터 통과(T003·T006에서 구현). 실패 시 기록 해제를 빼면 2개 테스트가 실패함을 확인하고 되돌렸다 | 같은 키 다시, 겹친 6건 중 1건만 발송, 실패 뒤 재시도 |
| T010 실행기 사이클 | `runNotificationCycle undefined` | 팀 시간대별 회차, 끝낸 회차 건너뜀, 실패한 팀만 다시, panic 격리, 틀린 시간대 팀 건너뜀, 관문 경유, 120일 정리 |
| T011 시작·정지 | `startNotificationRunner undefined` | 잘못된 종류면 활성화 실패, 클러스터 작업이 사이클을 한 번 돌고 `OnDeactivate`로 멈춤 |
| T012 기존 알림 | 처음부터 통과(사건 알림 경로를 바꾸지 않았다) | 칭찬 DM이 그대로 가고 관문의 설정 읽기를 부르지 않음. 관문을 부르면 빈 저장소에서 panic한다 |

## T013·T014 i18n과 품질 게이트

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| 웹앱 `i18n/{en,ko}.json` 키 비교 | - | 166개, 같음 |
| 서버 카탈로그 테스트(`server/i18n`) | 0 | 키·형식 일치 |
| `go vet ./server/... ./badgesmodel/...` | 0 | 문제 없음 |
| `make check-style` | 0 | 첫 실행에서 gofmt 1건(`notification_gate_test.go`)을 고친 뒤 0 issues |
| `make test`(DB 있음) | 0 | Go 3개 패키지 통과(PASS 442줄, 기준선 384), jest 27 suites, 204 tests(기준선 26/200). 새 실패 0 |
| `make dist` | 0 | 번들 생성 |

## T015 독립 코드 리뷰

requesting-code-review로 독립 서브에이전트(Opus)에게 `e0a5cb4..df4f162`를 맡겼다. 판정은 "수정 후 병합 가능", Critical 0건이었다. 지적은 효과 기준으로 다시 등급을 매겼다.

| 지적 | 등급 | 처리 |
|---|---|---|
| 1. 팀 멤버 조회의 일시 오류를 "멤버 아님"으로 보아 그 회차에서 빠짐 | Important | 고침. 404·`DeleteAt`만 대상 아님, 그 밖의 오류는 오류로 돌려 다음 사이클에 다시 판정. `TestPeriodicNotificationRetriesWhenMembershipCannotBeRead` RED(`An error is expected but got nil`)→GREEN (`e4d1322`) |
| 2. 여러 종류를 한 섹션에 두면 호스트의 닫힌 섹션이 첫 종류 값만 보임(`plugin_setting.tsx`에서 확인) | Important(계획 문제) | 고침. 종류마다 섹션 하나. jest 2건 RED→GREEN, 계약·연구·계획 갱신, 안 쓰는 `rr.notify.settings.section` 삭제 (`55d8fc5`) |
| 3. 한 사람의 DM 실패로 회차 내내 팀 전체를 5분마다 다시 읽음 | Minor → Important로 올림(구성원 5,000명이면 사이클마다 읽기 1.5만 번) | 고침. 관문 맨 앞에서 이미 판정한 회차를 읽기 없이 `duplicate`로 돌려줌. `TestNotificationDecided`(DB) RED(정의 없음)→GREEN, `TestPeriodicNotificationRerunOfADecidedPeriodIsCheap` RED(설정 읽기 2번)→GREEN (`4de0147`) |
| 4~10 | Minor | 고치지 않고 아래 "남긴 Minor"에 적었다 |

**남긴 Minor**
- 사이클의 팀 반복·보관 정리 구간에는 `recover`가 없다(일·팀 단위에만 있다).
- `Weekly`의 시·분 범위를 검사하지 않고, 일요일 23:56 이후 시각은 회차가 끝나기 전에 실행되지 않는다. 014에서 종류를 더할 때 계약에 적는다.
- 잠금은 READ COMMITTED(PostgreSQL 기본)에 기대어 잠금 뒤 읽기가 최신 행을 본다.
- 호스트는 설정 범주를 32자로 자른다. 지금 `pp_com.okrbest.badges`는 21자다.
- DM 실패 뒤 기록 해제까지 실패하면 그 회차는 보내지 않는다(로그만 남는다).
- `OnDeactivate` 중에 잠금을 얻은 작업이 사이클 하나를 마저 돌 수 있다.
- 웹앱 i18n의 `rr.notify.*` 키 위치가 가나다순이 아니다.

**리뷰가 판단하지 않은 항목**(모두 spec·계약대로라 그대로 둔다): 다시 켠 종류는 다음 회차부터, 상한을 넘은 알림은 미루지 않음, 팀 시간대별 날짜로 24시간 창에 2건을 넘을 수 있음, 회차 중간에 배포한 종류는 그날 보냄, 게스트 제외, 전송 오류가 모호하면 다시 보낼 수 있음, 설정 문구는 플러그인 시작 때의 언어, 패키지 변수(시계·작업 핸들), 칭찬 외 사건 알림 경로의 우회 테스트 없음(파일을 바꾸지 않음), 설정 칸 브라우저 표시 미확인.

수정 뒤 게이트: `go vet` 0, `make check-style` 0 issues, `make test`(DB) 통과(Go PASS 445줄, jest 27 suites, 205 tests), `make dist` 성공.

## T017 로컬 서버

로컬 12.2 서버에 `make deploy`로 올리고 확인했다. 시험 팀·계정은 로컬 소켓으로 만들고 끝에 영구 삭제했다(남은 시험 팀·계정 0건 확인).

| 확인 | 결과 |
|---|---|
| 마이그레이션 | `badges_schema_migrations` 최신 6, `rr_notification_log`·`rr_notification_runs` 생성 |
| 실행기 | 활성화 직후 한 사이클, 이후 5분 경계(13:40)에 다시 실행(KV `cron_rr_notification_runner`의 `LastFinished`). 종류가 없어 기록 0건 |
| 끄고 켜기 | `pluginctl disable`·`enable` 종료 코드 0, 플러그인 오류 로그 없음(로컬 배포의 "No signature" 경고만) |
| 설정 창(FR-015) | Playwright로 사용자 메뉴 > 설정을 열었다. 탭은 알림·화면·사이드바·고급이고 "플러그인 환경설정"·"칭찬" 칸 없음. 메뉴 이름이 "설정"이어서 DM 안내 위치("설정 > 칭찬")와 맞음 |
| 사건 알림(FR-017, SC-005) | 한 줄 명령(`/kudos`)으로 채널 밖 사람을 칭찬: 칭찬 1건, 받는 사람에게 봇 DM 1건(본문에 칭찬 메시지, 정기 알림 안내 없음), `rr_notification_log` 0→0 |
| 미확인 | 실제 종류의 DM 수신·끄기(SC-006)는 014에서 한다 |

## T016 web-design-guidelines

스킬 사본 `.claude/skills/web-design-guidelines`(고정 판)의 규칙으로 `webapp/src/notifications/`, 웹앱 문구, DM 안내 문구를 검토했다. 화면은 호스트가 그리므로 접근성·포커스·애니메이션 규칙은 해당이 없다.

- 지적 1(고침): 한국어 DM 안내가 "계정 설정 > 칭찬"이었다. 호스트에서 플러그인 칸은 "설정"(영어 Settings) 창에 있고 "계정 설정"은 프로필 창의 제목이다. 테스트를 먼저 바꿔 실패를 보고(`should not contain "계정 설정"`) 문구를 "이 알림은 설정 > 칭찬에서 끌 수 있어요."로 고쳤다. 계약·연구·계획·quickstart 문서도 맞췄다(`c4fbd1b`).
- 판단: 섹션 제목 "Scheduled notifications"는 규칙의 Title Case 대신 호스트 설정 창의 문장형 표기를 따른다. 뒤에 종류마다 섹션을 두면서(`55d8fc5`) 이 문구를 없앴고, 섹션 제목은 각 종류의 제목이 된다.
- 통과: 능동형·2인칭 문구, 선택지 "On/Off"·"받기/받지 않기"가 하는 일을 말한다.
- 미검증: 실제 설정 칸의 브라우저 표시. 013에는 종류가 없어 칸이 나오지 않는다. 014에서 확인한다.

## T018 수렴 점검(speckit-converge)

spec·plan·tasks를 기준으로 현재 코드를 읽기 전용으로 맞춰 보았다. FR-001~FR-018, 수용 시나리오 16개, 경계 사례 8개, plan 결정 9개, constitution I~IX를 확인했다. 보호 대상 파일(`server/api.go`·`server/store.go`, 사건 알림 경로 `recognition_send.go`·`recognition_card.go`·`utils.go`, 마이그레이션 `000001`~`000005`, `components/rhs/`·`components/user_popover/`)은 `e0a5cb4` 대비 바뀐 줄이 0이다.

- 발견 1건(contradicts, LOW): plan Summary와 research R1의 관문 판정 순서가 리뷰 수정 전 순서였다. T021로 더하고 계약 표에 맞춰 고쳤다. 코드는 바꾸지 않았다.
- 그 밖의 차이는 없다.

| 성공 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 끈 종류 수신 0건 | 충족 | 관문 테스트: `off`면 `skipped_off`, DM 0건. 값 없음·알 수 없는 값은 보냄 |
| SC-002 하루 2건 초과 0건 | 충족 | 관문 테스트(같은 날 3종류, 두 팀 합산, 시간대별 날짜)와 실제 DB 동시 10건에서 `pending` 2건 |
| SC-003 같은 회차 두 번 수신 0건 | 충족 | 같은 키 재실행 `duplicate`, 겹친 6건 중 1건 발송, DM 실패 뒤 재시도 1건, 실제 DB 같은 키 동시 8건에서 1행 |
| SC-004 팀 시각부터 10분 안 | 충족 | 5분 경계마다 깨어나는 실행기(로컬 서버에서 5분 경계 실행 확인), 실행기 테스트의 팀 시간대별 회차 판정 |
| SC-005 사건 알림 누락 0건·새 실패 0건 | 충족 | T012 테스트, T017 로컬 확인(`rr_notification_log` 0→0), T015 뒤 게이트 통과 |
| SC-006 안내를 보고 1분 안에 끄기 | 014로 넘김 | 013에는 종류가 없다. 설정 칸의 등록 인자·문구·저장 이름은 jest로 확인했다 |

## T020 마무리 전 게이트

문서 갱신(`f887b3b`) 뒤 다시 돌렸다. `make check-style` 0 issues(종료 코드 0), `make test`(DB 있음) 종료 코드 0(Go PASS 445줄, jest 27 suites, 205 tests), `make dist` 종료 코드 0. T015 뒤 결과와 같다.

## 구현 판단

- 관문 테스트(`server/`)는 SQL 저장소와 같은 규칙의 메모리 저장소를 쓴다. 잠금과 동시성은 `server/sqlstore/notification_store_test.go`가 실제 PostgreSQL로 확인한다.
- 시계(`notificationNow`)와 실행기 핸들은 패키지 변수에 둔다. 원본 소유 파일 `server/plugin.go`의 `Plugin` 구조체에 필드를 더하지 않기 위해서다. `plugin.go`에는 시작 호출과 새 `OnDeactivate`만 더했다.
- 서버 문구 키는 카탈로그 규칙에 따라 `badges.server.rr.notify.footer`다. 계약 문서를 맞췄다.
- 실행기 시작 실패 경로(`cluster.Schedule` 오류)는 키가 비었을 때만 생겨 시험하지 않았다. 클러스터 잠금을 다른 서버가 오래 잡고 있으면 `OnDeactivate`가 그 사이클이 끝날 때까지 기다린다(pluginapi 동작).
