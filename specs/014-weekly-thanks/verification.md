# Verification: 주간 감사 타임과 개인 주간 요약

분류: 전체 결합 흐름(새 기능, 013 일정 계약·스키마·설정 API 변경). 설계 `docs/superpowers/specs/2026-12-11-weekly-thanks-design.md`(로컬), 명세 `spec.md`, 계획 `plan.md`, 태스크 `tasks.md`.

## 실행 방식

- 격리: `.worktrees/014-weekly-thanks`(브랜치 `014-weekly-thanks`). `.specify/feature.json`은 worktree에서 다시 썼다.
- 실행: executing-plans(순차, TDD). 원장은 `.superpowers/sdd/tasks/progress.md`(git 무시).
- 테스트 DB: 컨테이너 `badges-test-pg-014`(PostgreSQL 15). 연결 값은 명령줄 환경 변수로만 줬다.
- UI 스킬: `check-ui-skills.mjs` 결과 Cursor용 세 스킬 `missing`. 사용자가 설치하지 않기로 해(2026-12-07) 프로젝트 사본으로 진행했다.
- analyze(구현 전): CRITICAL·HIGH 0건. MEDIUM 1(FR-006 채널 미지정 처리)·LOW 3(비활성 가치 테스트, 시간대 변경 테스트, 시작 문구 명령)을 고쳤다(`d5b5d6c`).

## T001 기준선

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `make check-style` | 0 | 0 issues |
| `make test`(DB 있음) | 0 | Go 3개 패키지 통과(PASS 445줄), jest 27 suites, 205 tests |
| `make dist` | 0 | 번들 생성 |

웹앱 의존성은 Makefile 규칙(`npm install --ignore-scripts --legacy-peer-deps`)으로 설치했다. `npm ci`는 피어 의존성 충돌로 실패한다(기존 상태).

## TDD 기록

| 태스크 | RED(실패 확인) | GREEN |
|---|---|---|
| T002 일정 계약 | 빌드 실패 `too many arguments in call to monday9.Due` | `go test -race ./...`(DB) 통과, 새 테스트 3개 PASS |
| T003 설정 저장 | 빌드 실패 `got.Weekly undefined`, `undefined: WeeklySettings` | sqlstore 전체(DB) 통과, down→up 왕복 포함 |
| T004 통계 조회 | 빌드 실패 `s.ThanksTimeStats undefined` | 새 테스트 5개 PASS(실제 DB), 전체 통과 |
| T005 단계 일정 | 빌드 실패 `undefined: thanksTimeStage` | 표 테스트 3개 PASS |
| T006 감사 타임 게시 | 빌드 실패 `postThanksTime undefined` | 게시 문구·범위·채널 불가·재시도 테스트 PASS |
| T007 사이클 | T005·T006 동작을 검증하는 테스트라 먼저 통과했다. 마감 구간을 `end-60`으로 바꾼 변이에서 3개 실패를 확인하고 되돌렸다 | 5개 PASS |
| T008 개인 요약 | 빌드 실패 `sendWeeklySummaries undefined` | 9개 PASS. 다른 팀(뉴욕) 판정 때문에 틀린 단언 하나를 팀별 기록으로 고쳤다 |
| T009 웹앱 종류 | 운영 목록으로 `registerUserSettings`가 불리지 않음 | `src/notifications` 5/5 |
| T010 설정 API | 새 API 테스트 5개 실패 | `go test -race ./server/...`(DB) 통과 |
| T011 설정 탭 | 새 테스트 11개 실패(기존 30개 통과) | settings_tab·styles 67/67, tsc·eslint 깨끗 |

## T012 기존 동작

- 원본·이벤트 경로 파일(`server/plugin.go`, `server/api.go`, `server/store.go`, `server/recognition_send.go`, `server/recognition_card.go`, `server/utils.go`, `webapp/src/index.tsx`, `webapp/src/components/rhs/`, `webapp/src/components/user_popover/`)은 `master...HEAD`에서 바뀌지 않았다. 마이그레이션은 `000007`만 더했다.
- 새 필드 없는 PUT이 값을 유지한다: `TestPutSettingsKeepsWhatIsNotSent`. 예전 서버 응답이면 설정 탭이 두 묶음을 숨긴다: settings_tab 테스트.
- 기존 설정 탭 저장(채널·시간대·리더) 요청 본문은 새 필드가 없는 응답에서 그대로다(리더 저장 테스트 통과).
- 감사 타임 일은 칭찬 보내기와 코드를 나누지 않고 실행기 안에서만 돈다. 그래서 게시가 실패해도 보내기에는 영향이 없다. 이를 따로 시험하는 테스트는 더하지 않았다(구조로 확인).
- 013 관문·실행기 테스트는 그대로 통과한다.

## T013 문구

- 웹앱 `ko`·`en` 키 181개가 같다. 서버 `ko`·`en` ID 248개가 같고 중복이 없다.
- 설정 탭·주간 칸·알림 종류에서 쓰는 ID 37개가 모두 카탈로그에 있다.

## T014 품질 게이트

| 명령 | 종료 코드 | 결과 | 기준선 대비 |
|---|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 문제 없음 | 같음 |
| `make check-style` | 0 | eslint·tsc 통과, golangci-lint 0 issues | 같음 |
| `make test`(DB 있음) | 0 | Go PASS 515줄, jest 27 suites / 218 tests | Go +70, jest +13, 새 실패 0 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` | 같음 |
| `cd webapp && npx jest src/styles` | 0 | 2 suites / 26 tests | 같음 |

## T016 web-design-guidelines 검토

프로젝트 사본 `.claude/skills/web-design-guidelines/references/command.md`의 규칙으로 직접 검토했다(Cursor용 사본 없음, 위 실행 방식 참고). 대상은 `webapp/src/components/recognition_admin/weekly_fields.tsx`, `settings_tab.tsx`의 변경, `recognition_admin.scss`의 새 클래스, `webapp/i18n`·`server/i18n`의 새 문구다.

| 항목 | 결과 |
|---|---|
| 폼 컨트롤 레이블 | 요일·시작·마감 `select`는 `label htmlFor`, 체크박스는 감싼 `label`(누르는 자리 하나). 통과 |
| 오류 위치·포커스 | 시각 오류는 시각 줄 아래, 마감 칸에 `aria-invalid`·`aria-describedby`, 저장 때 마감 칸으로 포커스. 통과(기존 칸과 같은 방식) |
| 포커스 표시 | 기존 `select:focus-visible` 규칙이 적용된다. 통과 |
| 꺼짐 상태 | 감사 타임을 끄면 요일·시각이 `disabled`(계약대로 보이되 비활성). 통과 |
| 요일 이름 | `Intl.DateTimeFormat`(보는 사람 언어). 통과 |
| 시각 표기 | `HH:MM` 24시간제를 직접 만든다. 규칙은 `Intl` 사용을 권하지만, 계약(ui.md)이 정한 형식이고 채널 게시물의 시각과 같아야 해서 그대로 둔다 |
| `name`·`autocomplete` | 새 `select`에 `name`이 없다. 기존 칸도 없고 폼을 직접 전송하지 않아 바꾸지 않았다 |
| 네이티브 `select` 색 | 호스트 `form-control` 클래스가 테마 색을 준다. 어두운 테마 실제 확인은 T017 브라우저 확인에 넘긴다 |
| 문구 | 영어 시작 게시물을 "Use `/kudos` to recognize a teammate who helped you this week."로 다듬었다. 감사 타임 검사 오류에 다음 행동("목록에서 다시 고르세요")을 더했다 |
| 대소문자 | 영어 legend는 문장형 대소문자다. 기존 설정 탭("Time zone", "Leader roles")과 디자인 문서를 따른다 |

브라우저 확인과 동작 확인은 아직 하지 않았다(T017에서 한다).

## T015 독립 리뷰

새 맥락의 리뷰어(Opus, general-purpose 서브에이전트)가 `ad3a876..d950e8b` 전체를 검토했다. 받은 자료는 리뷰 묶음, spec·plan·tasks 경로, 원장의 판단 기록이다. 리뷰어 판정은 Critical 0, Important 0, Minor 4였다. 등급은 사용자가 겪는 효과로 다시 매겼다.

| 지적 | 다시 매긴 등급 | 처리 |
|---|---|---|
| 감사 타임 게시가 시계를 다시 읽는다. 일요일 마감 게시가 자정을 넘기면 새 주를 세어 채널에 0건이 올라간다 | Important(채널에 틀린 숫자가 공개됨) | 고침. 게시 범위를 "오늘까지 중 가장 최근의 감사 타임 요일" 기준으로 잡는다. `TestThanksTimeClosePostAfterMidnightCountsTheThanksTimeWeek`, `TestThanksTimeProgressPostAfterMidnightCountsFromTheStart` RED→GREEN |
| 시각 순서를 틀리게 고른 뒤 감사 타임을 끄면 저장이 막히고, 오류 포커스가 비활성 칸을 가리킨다 | Important(관리자가 화면에서 풀 수 없는 오류) | 고침. 꺼진 상태에서 순서가 틀린 시각은 마지막 저장 시각으로 바꿔 보낸다. `turning the thanks time off after picking times out of order still saves, with the saved times` RED→GREEN |
| 받은 사람 조회와 요약 읽기 사이에 카드가 지워지면 "0건" 요약이 갈 수 있다 | Minor(몇 초 사이 삭제가 겹쳐야 함) | 미룸 |
| 주간 요약 실패 오류 문자열이 실패한 사람 수만큼 길어진다 | Minor(로그 길이) | 미룸 |

리뷰어가 판단하지 않은 9개 항목은 원장에 판단으로 남겼다(일일 상한, 이후 공감 수, 이전 칭찬의 공감, 꺼진 감사 타임 검사, 채널 없는 팀의 멤버 보기, 동시 저장, 사람별 설정 읽기, 보내기와의 결합, DM 속 원문).

수정 후 게이트:

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `make check-style` | 0 | golangci-lint 0 issues, eslint·tsc 통과 |
| `make test`(DB 있음) | 0 | Go PASS 517줄(+2), jest 27 suites / 219 tests(+1) |

## T017 로컬 12.2 서버

`make deploy`로 올린 플러그인에서 quickstart 5절을 실행했다. 서버 주소·소켓·계정·토큰은 적지 않는다. 시험 계정 비밀번호와 토큰은 작업 중 임시 파일에만 두었고 끝난 뒤 지웠다.

| 단계 | 결과 |
|---|---|
| 스키마 | `badges_schema_migrations` 최대 7, `rr_team_settings`에 새 열 5개 |
| 준비 | 시험 팀·공개 채널·구성원 3명. 로컬 소켓 API로 팀 관리자 역할을 줄 수 없어서 관리자 구성원에게 시스템 관리자 역할을 줬다. 설정 API(PUT)로 칭찬 채널, 감사 타임 금요일 16:55–17:20(중간 생략 구성)을 저장했고 응답에 저장 값이 그대로 나왔다 |
| 칭찬 | 공개 칭찬 3건(가치 "고객 중심"), 함께 칭찬 1건, 비공개 칭찬 1건 |
| 시작 게시물(SC-001) | 16:55:07에 봇이 칭찬 채널에 한 번 올렸다. `from_plugin` 있음, 서버 언어(한국어) 문구, 마감 시각 17:20 표시 |
| 마감 게시물(SC-001) | 17:20:04에 한 번 올렸다. "이번 주 칭찬 요약: 칭찬 3건, 참여한 사람 3명 / 많이 나온 가치: 고객 중심". 비공개 칭찬은 세지 않았고, 함께 칭찬한 사람이 참여자에 들어갔다 |
| 실행 기록 | `rr_notification_runs`에 `thanks_time_start`·`thanks_time_close` 각 1행(기간 `2026-W50`). 중간 단계는 생략 구성이라 행이 없다 |
| 중복 없음 | 마감 뒤 플러그인을 다시 올린 뒤에도 감사 타임 게시물은 2개 그대로였다 |
| 관리 화면(SC-005) | Playwright로 칭찬 관리 > 설정 탭을 열었다. "주간 감사 타임"·"개인 주간 요약" 칸, 저장 값(금요일·16:55·17:20·요약 켜짐)이 보였다. 밝은 테마와 Onyx 어두운 테마 모두 선택 칸이 테마 배경·글자 색을 따른다 |
| 개인 설정(SC-007) | 설정 > 칭찬 > "개인 주간 요약"을 "받지 않기"로 저장했다. 닫힌 칸에 "받지 않기"가 보이고 환경설정 값 `notify_weekly_summary=off`가 저장됐다 |
| 개인 요약 DM | quickstart대로 월요일 9시를 기다리지 않았다. 내용은 서버 테스트(`server/weekly_summary_test.go`)로 확인했다. 실제 서버의 DM 발송은 확인하지 않았다 |

브라우저 확인 중 발견한 문제와 처리:

- 개인 설정의 선택지 묶음은 숨긴 legend로 이름을 붙이는데, 설정에 `title`이 없어 화면 낭독기가 `notify_weekly_summary`를 읽었다. 국소 버그 수정으로 분류하고 `webapp/src/notifications/register.ts`에서 종류 제목을 `title`로 넘겼다. `register.test.ts` RED→GREEN, 다시 올린 뒤 브라우저에서 이름이 "개인 주간 요약"으로 바뀐 것을 확인했다(커밋 `9774c5e`).

정리: 시험 사용자 3명과 팀은 API로 영구 삭제했다. 팀을 지워도 플러그인 테이블의 행은 남아서, 사용자 승인을 받고 이 시험 팀 ID의 `rr_` 행만 한 트랜잭션으로 지웠다. 확인 결과 사용자·팀·채널·게시물·`rr_` 테이블의 시험 행 0, 칭찬 하위 테이블의 고아 행 0이다.

## T018 수렴 확인

speckit-converge 절차로 spec의 FR-001~FR-019와 SC-001~SC-007, plan의 결정, constitution을 현재 코드와 맞춰 봤다. 남은 작업이 없어 tasks.md에 수렴 단계를 더하지 않았다(결과: converged).

| 성공 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 정한 시각부터 10분 안 | 충족 | 로컬 서버에서 시작 7초, 마감 4초 뒤 게시. 단계 창 테스트(`TestThanksTimeStageWindows`)와 요약 일정 테스트 |
| SC-002 중복 0건 | 충족 | 실행 반복·시간 변경·시간대 변경 순환 테스트(`TestThanksTimeCycle*`), 요약 재시도 테스트, 로컬에서 재배포 뒤 중복 없음 |
| SC-003 수치 100% 일치 | 충족 | 실제 DB 저장소 테스트(함께 칭찬·여러 받는 사람·비공개·지워진 카드), 로컬 마감 게시물 3건·3명·고객 중심 |
| SC-004 받은 칭찬 없는 사람·끈 사람 0건 | 충족 | `WeeklySummaryRecipients` 테스트, 013 관문의 끔 처리 테스트, `TestWeeklySummary*` |
| SC-005 1분 안에 요일·시각 변경 | 충족 | 설정 탭에서 선택 칸 3개와 저장 버튼 하나(브라우저 확인), 설정 탭 테스트 |
| SC-006 기존 검사 새 실패 0 | 충족 | vet 0, check-style 0 issues, make test(DB) Go PASS 517 / jest 27 suites 219, dist 0 |
| SC-007 1분 안에 요약 끄기 | 충족 | 로컬 브라우저에서 설정 > 칭찬 > 개인 주간 요약 "받지 않기" 저장, `notify_weekly_summary=off` |

미확인: 실제 서버에서 월요일 9시 개인 요약 DM이 나가는 것은 보지 않았다(서버 테스트로 대신, T017 참고).
