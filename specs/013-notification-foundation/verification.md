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

## T016 web-design-guidelines

스킬 사본 `.claude/skills/web-design-guidelines`(고정 판)의 규칙으로 `webapp/src/notifications/`, 웹앱 문구, DM 안내 문구를 검토했다. 화면은 호스트가 그리므로 접근성·포커스·애니메이션 규칙은 해당이 없다.

- 지적 1(고침): 한국어 DM 안내가 "계정 설정 > 칭찬"이었다. 호스트에서 플러그인 칸은 "설정"(영어 Settings) 창에 있고 "계정 설정"은 프로필 창의 제목이다. 테스트를 먼저 바꿔 실패를 보고(`should not contain "계정 설정"`) 문구를 "이 알림은 설정 > 칭찬에서 끌 수 있어요."로 고쳤다. 계약·연구·계획·quickstart 문서도 맞췄다(`c4fbd1b`).
- 판단: 섹션 제목 "Scheduled notifications"는 규칙의 Title Case 대신 호스트 설정 창의 문장형 표기를 따른다.
- 통과: 능동형·2인칭 문구, 선택지 "On/Off"·"받기/받지 않기"가 하는 일을 말한다.
- 미검증: 실제 설정 칸의 브라우저 표시. 013에는 종류가 없어 칸이 나오지 않는다. 014에서 확인한다.

## 구현 판단

- 관문 테스트(`server/`)는 SQL 저장소와 같은 규칙의 메모리 저장소를 쓴다. 잠금과 동시성은 `server/sqlstore/notification_store_test.go`가 실제 PostgreSQL로 확인한다.
- 시계(`notificationNow`)와 실행기 핸들은 패키지 변수에 둔다. 원본 소유 파일 `server/plugin.go`의 `Plugin` 구조체에 필드를 더하지 않기 위해서다. `plugin.go`에는 시작 호출과 새 `OnDeactivate`만 더했다.
- 서버 문구 키는 카탈로그 규칙에 따라 `badges.server.rr.notify.footer`다. 계약 문서를 맞췄다.
- 실행기 시작 실패 경로(`cluster.Schedule` 오류)는 키가 비었을 때만 생겨 시험하지 않았다. 클러스터 잠금을 다른 서버가 오래 잡고 있으면 `OnDeactivate`가 그 사이클이 끝날 때까지 기다린다(pluginapi 동작).
