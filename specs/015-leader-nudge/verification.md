# Verification: 리더 독려

DB 연결 값, 로컬 서버 주소·계정·토큰은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 분류와 실행 방식

- 분류: 전체 결합 흐름(새 정기 알림 종류, 013 관문 계약 변경, 설정 API·DB 변경)
- 단계: brainstorming → specify → clarify → plan → tasks → analyze → implement
- 격리: `.worktrees/015-leader-nudge`(브랜치 `015-leader-nudge`). `.specify/feature.json`은 `specs/015-leader-nudge`
- 실행: executing-plans(순차, 이 세션이 직접 실행), test-driven-development. 태스크별 서브에이전트는 쓰지 않는다. 최종 리뷰는 독립 서브에이전트로 받는다
- 테스트 DB: 컨테이너 `badges-test-pg-015`(PostgreSQL 15)
- UI 스킬: `check-ui-skills.mjs`에서 Cursor용 세 스킬 `missing` 3. 사용자가 설치하지 않기로 해(2026-12-07) 프로젝트 사본(`.claude/skills`)을 썼다

## T001 기준선(구현 전, 커밋 `3bfbea7`)

| 검사 | 결과 |
|---|---|
| `go vet ./server/... ./badgesmodel/...` | 종료 0 |
| `make check-style` | 0 issues, 종료 0 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | Go PASS 517(server, i18n, sqlstore ok), jest 27 suites / 219 tests, 종료 0 |
| `make dist` | 종료 0 |

- 웹앱 의존성은 Makefile 규칙(`npm install --ignore-scripts --legacy-peer-deps`)으로 설치했다. `npm ci`는 기존 peer 충돌(`react-custom-scrollbars`)로 실패하므로 쓰지 않는다.

## 태스크 기록

### T002 설정 저장

- RED: `LeaderNudgeEnabled` 필드만 더한 상태에서 `TestWeeklySettingsDefaults`(기본값 불일치), `TestLeaderNudgeSettingSavedAlone`(저장 안 됨), `TestLeaderNudgeMigrationRoundTrip`(마이그레이션 파일 없음) 실패
- GREEN: 마이그레이션 `000008_leader_nudge`, 읽기·저장 SQL에 열 추가. `go test ./server/sqlstore/`(DB) ok
- 결정: 서버 API 테스트 `TestPutSettingsSavesWeeklySettings`가 `LeaderNudgeEnabled:true`로 실패했다. PUT이 리더 독려 값을 보내지 않으면 저장된 값을 유지하는 것이 명세(FR-012)대로이고, 테스트의 기대값이 새 필드를 몰랐던 것이다. 기대값을 고쳤다(`c80de0b`). 첫 커밋 `70e97c2`는 이 실패를 확인하기 전에 커밋되었다(파이프 뒤 종료 코드를 보지 못함). 이후 커밋은 테스트 종료 코드를 확인한 뒤에만 한다

### T003 팀원 조회

- RED: `NudgeMember`·`NudgeMembers` 없음(컴파일 실패)
- GREEN: `server/sqlstore/nudge_store.go`. 테스트는 012 조직 표처럼 테스트 스키마에 호스트 표(`teammembers`·`users`·`bots`)의 필요한 열만 만든다. 활성 멤버만, 나간 멤버·비활성 사용자·게스트·봇·다른 팀 제외, `schemeguest`가 NULL이면 게스트 아님, 합류 시각 0 유지
- 서버 테스트의 가짜 저장소는 `Store` 인터페이스를 nil로 품고 있어 새 메서드가 없어도 컴파일된다(호출 시에만 실패). 기존 방식 그대로다
- `go test ./server/...`(DB) ok

### T004 격주 일정

- RED: 안쪽 일정만 따르는 `EvenWeeks`로 홀수 주 세 경우(W51, W53, 2027-W01) 실패
- GREEN: ISO 주 번호 짝수일 때만 때. 2026년(53주)의 W52 짝수 → W53·2027-W01 홀수 → 2027-W02 짝수(3주 간격, 명세 Edge Cases)
- `go test ./server/` ok

### T005 리더별 목록 계산

- RED: 빈 결과를 돌려주는 껍데기로 `TestLeaderNudgeLists` 실패(`TestLeaderNudgeListsWithoutLeaders`는 껍데기로도 통과: 리더가 없을 때의 기대가 빈 결과이기 때문)
- GREEN: `server/leader_nudge.go` `leaderNudgeLists`. 본부 리더는 하위 부서 전체, 공동 리더·하위 리더 포함, 리더 본인 제외, 비활성 부서·부서 없는 구성원 제외, 리더 직책 없음·조직 정보 nil이면 리더 0, 부서 이름 → 사용자 이름 정렬
- `go test ./server/` ok

### T006 리더 독려 일과 DM

- RED: 아무것도 보내지 않는 껍데기로 메시지·20명·빈 목록·끄기·등록 테스트 실패(조직 정보 없음 테스트는 껍데기로도 통과)
- GREEN: `leaderNudgeJob`(`WhenEnabled{EvenWeeks{Weekly{Monday 10:00, SameDay}}}`)을 `notificationJobs`에 등록, `sendLeaderNudges`, `leaderNudgeMessage`, 서버 문구 `badges.server.rr.nudge.*` ko·en
- 확인: ko·en 문구, 합류 12일 표시, 합류 시각 0이면 표시 없음, 합류 30일이면 표시 없음, 21명이면 20줄과 "외 1명"·첫 줄 21명, 빈 목록 리더는 발송·기록 없음, 조직 정보 없으면 받은 사람 조회도 안 함, 끈 리더 `skipped_off`, 받은 사람 조회 범위 `[지금-30×24h, 지금)`
- 결정: 한국어 마무리 문장은 감사 타임 게시물처럼 `/칭찬`(또는 `/kudos`)로 썼다. `contracts/messages.md`를 같이 고쳤다
- 서버 카탈로그는 완전히 정렬되어 있지 않아 다시 정렬하지 않고 `badges.server.rr.notify.footer` 뒤에 넣었다(기존 서식 그대로인지 확인)
- `go test ./server/...` ok

### T007 사이클·겹침·부분 실패

- 테스트가 처음부터 통과했다(T006 구현과 013 관문의 잠금·중복 판정이 이미 동작을 만든다). 그래서 일부러 코드를 망가뜨려 테스트가 잡는지 확인했다
  - 짝수 주 판정 제거 → `TestLeaderNudgeCycleSendsOncePerPeriod` 실패("week 51 is odd")
  - 오류 문구의 ID 제한 제거 → `TestLeaderNudgeErrorNamesOnlyTheFirstFailures` 실패
  - 팀 설정 무시 → `TestLeaderNudgeTurnedBackOnTheSameDay` 실패
  - 되돌린 뒤 `go test -race ./server/...` ok
- 겹친 실행 테스트(8개 동시 실행에서 리더당 1건)는 관문의 가짜 저장소 잠금에 기대며, 실제 PostgreSQL 잠금은 013 `sqlstore/notification_store_test.go`가 시험한다. 이 테스트는 망가뜨려 보지 않았다

### T008 저장소 상한 예외

- RED: `Uncapped`·`UncountedKinds` 필드만 더한 상태에서 `TestClaimNotificationUncappedKind` 실패("the cap does not hold back the uncapped kind")
- GREEN: `Uncapped`면 상한 판정을 건너뛰고, 오늘 건수 쿼리에 `kind <> ALL($4)`. 목록이 비어도 NULL이 아닌 빈 배열을 넘겨 모든 행을 센다. `UncountedKinds` 없이 부르는 기존 상한 테스트가 그대로 통과한다
- 확인(실제 DB): 오늘 2건인 사람에게 예외 종류 `pending`, 같은 회차 다시 `duplicate`, 예외 종류가 `sent`인 사람은 다른 종류 2건 `pending`·세 번째 `skipped_cap`, 끈 사람 `skipped_off`

### T009 관문

- RED: 관문 테스트 두 개 실패(US2-1, US2-2). 가짜 알림 저장소도 SQL처럼 `Uncapped`·`UncountedKinds`를 따르게 하고, 받은 판정 요청을 기록하게 했다
- GREEN: `uncappedNotificationKinds = [leader_nudge]`, 관문이 `Uncapped`와 `UncountedKinds`를 모든 판정에 싣는다
- 확인: 오늘 2건 뒤 리더 독려 `sent`, 다른 종류는 여전히 `skipped_cap`(SC-004), 리더 독려 뒤 다른 종류 2건 `sent`, 끈 리더 `skipped_off`(US2-3)
- `go test -race ./server/...` ok

### T010 개인 설정 칸

- RED: `register.test.ts` 섹션 수 1(기대 2)
- GREEN: `NOTIFICATION_KINDS`에 `leader_nudge`, 문구 `rr.notify.leader_nudge.*` ko·en. 웹앱 카탈로그도 다시 정렬하지 않고 기존 위치 규칙대로 두 줄씩 넣었다
- `npx jest src/notifications` 5/5

### T011 문서

- `specs/013-notification-foundation/contracts/notification.md` 판정 순서 5와 상한 절, `spec-docs/recognition/02-design.md` 5.9에 상한 예외를 적었다

### T012 설정 API

- RED: 새 테스트가 `leader_nudge` 필드 없음으로 실패
- GREEN: GET 본문에 `leader_nudge.enabled`, PUT 선택 객체, `enabled` 없으면 400 `rr.request.invalid`. 같은 모양인 개인 요약 본문 타입을 `enabledBody`·`enabledRequest`로 묶었다
- 판단: 테스트는 `server/recognition_api_test.go` 대신 새 파일 `server/leader_nudge_api_test.go`에 두었다. 기존 파일이 길고 기능별로 찾기 쉽게 하려는 것이며, 다루는 경우는 tasks.md 목록과 같다
- `go test ./server/...` 통과(커밋 `74ad973`)

### T013 설정 탭

- RED: 새 테스트 7개 실패(묶음 없음)
- GREEN: "리더 독려" `fieldset`, 체크박스·도움말, 리더 직책 없음·조직 정보 없음 안내(저장은 막지 않음), 구성원 읽기 전용 줄, 예전 서버 응답이면 묶음 없음·PUT에서 뺌. 스타일은 더하지 않았다
- `npx jest src/components/recognition_admin` 87/87, 웹앱 전체 jest 27 스위트 228/228, `npm run check-types` 종료 0, eslint 종료 0, `npx jest src/styles` 종료 0

### T014 기존 동작

- 개인 주간 요약 상한: `TestPeriodicNotificationWeeklySummaryKeepsTheCap`을 더했다. 리더 독려·감사 타임·다른 종류를 받은 날 개인 요약은 `skipped_cap`. 바로 통과해서 `weekly_summary`를 상한 예외 목록에 넣는 변이로 실패하는 것을 확인하고 되돌렸다
- 새 필드 없는 저장: 서버는 T012의 "새 필드 없는 PUT이 값 유지", 웹앱은 T013의 "필드 없는 응답" 테스트로 확인
- 칭찬 보내기 분리: 리더 독려 코드는 `leader_nudge.go`·`notification_kinds.go`·`notification_schedule.go`·`recognition_api.go`·`weekly_store.go`에만 있고 보내기 경로(`recognition_send*.go`)는 건드리지 않는다. 014와 같이 구조로 확인했고 따로 테스트를 더하지 않았다
- 013·014 관문·실행기 테스트 무수정 통과. `go test -race -count=1 ./server/...`(DB 있음) 종료 0

### T015 i18n

- 웹앱 `ko.json`·`en.json` 키 187개로 같고 차집합 없음. 서버 카탈로그 253개로 같고 차집합 없음. 서버 `server/i18n` 카탈로그 테스트 통과

### T016 품질 게이트

| 검사 | 결과 | 기준선 대비 |
|------|------|-------------|
| `go vet ./server/... ./badgesmodel/...` | 종료 0 | 같음 |
| `make check-style` | golangci-lint 0 issues, 종료 0 | 같음 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | Go PASS 555, FAIL 0, jest 27 suites / 228 tests, 종료 0 | Go +38, jest +9, 새 실패 0 |
| `make dist` | 종료 0 | 같음 |
| `cd webapp && npx jest src/styles` | 종료 0 | 같음 |

### T017 독립 코드 리뷰

- 리뷰어: 새 문맥의 Opus 서브에이전트(읽기 전용), 범위 `5aac7d6..2bf8380`, tasks.md Review Focus 6개 항목을 따로 확인
- 결과: Critical 0, Important 0, Minor 4. Review Focus 6개 항목(다른 종류 상한·팀 사이 상한, 짝수 주·53주·그날 기한, 범위, 20명·첫 줄 인원, 부분 실패 재시도, PUT 값 유지)은 모두 맞고 테스트가 있다고 판단
- 등급 조정 후 수정: Minor 1 `teammembers.createat`이 호스트에서 NULL 허용(호스트 마이그레이션 000092, NOT NULL 없음)인데 조회가 `int64`로 읽어서 NULL 한 줄이면 팀 전체 독려가 막힌다. 영향이 팀 전체 발송 실패라 Important로 올려 고쳤다. `TestNudgeMembers`에 NULL 행을 넣고 시험 스키마 컬럼을 NULL 허용으로 바꿔 RED(`converting NULL to int64`) → `COALESCE(tm.createat, 0)`로 GREEN. `go test -count=1 ./server/...`(DB 있음) 종료 0, check-style 0 issues
- 미룬 Minor:
  - 한 리더 DM이 계속 실패하면 그날 자정까지 주기마다 팀 계산과 오류 로그를 반복한다. 014 개인 요약과 같은 방식이라 그대로 둔다
  - 설정 탭 저장이 바뀌지 않은 `leader_nudge`도 보내서, 두 관리자가 동시에 고치면 마지막 저장이 이긴다. 014 `weekly`와 같은 동작이며 기능을 가로지르는 후속으로 넘긴다
  - DB 상한 테스트에 빈 `UncountedKinds` 경우가 따로 없다. 기존 013 상한 테스트가 그 호출 방식으로 통과한다
- 리뷰어가 판단하지 않은 항목에 대한 판단:
  - 롤링 업그레이드 중 예전 플러그인이 `leader_nudge` 기록을 상한에 세는 일 — 이 플러그인은 단일 서버 배포라 해당 없음, 생겨도 하루 한정
  - 관리자 동시 PUT 덮어쓰기 — 014부터 있던 동작, 이번 범위 아님
  - DM의 `@username`이 그 사람에게 알림을 주지 않음 — 봇 DM이라 의도한 동작이고 계약대로다
  - 부서 이름의 마크다운 — 관리자가 정한 값이라 그대로 둔다
  - 원격(shared channel) 사용자 — 드물고 관문의 자격 확인이 막는다
  - 직책이 없는 조직에 저장된 리더 직책 ID — 안내가 안 보일 수 있지만 아무도 받지 않는다. 012 데이터 규칙 범위
  - 월요일 중 팀 시간대 변경 — 명세대로 새 시간대를 따른다
  - 리더×구성원 계산 비용 — 격주 한 번이고 크지 않다

### T018 web-design-guidelines 검토

- 사용 스킬: `.claude/skills/web-design-guidelines`(프로젝트 사본, 고정 스냅샷). 범위: `weekly_fields.tsx`의 `NudgeFields`·`NudgeValue`, `settings_tab.tsx` 변경 부분, `rr.settings.nudge.*`·`rr.notify.leader_nudge.*` 문구, 서버 `badges.server.rr.nudge.*` DM 문구
- 통과: `fieldset`+`legend`로 묶음, 체크박스를 `label`이 감싸 누르는 영역 하나, 도움말을 `aria-describedby`로 연결, 기존 `RecognitionAdmin__check`·`__note`·`__help` 클래스만 써서 새 스타일 없음(포커스 표시는 기존 스타일 그대로), 안내는 저장을 막지 않는 정적 문구라 `aria-live` 불필요, 문구는 능동형·2인칭이고 다음 할 일을 말한다("리더 직책을 정해야 리더 독려가 가요")
- 해당 없음으로 둔 규칙: Title Case(디자인 시스템이 문장형 대소문자를 쓴다), 숫자·날짜 `Intl` 형식(시각은 문구 안 고정 "10:00", 팀 시간대는 같은 탭의 시간대 칸이 정한다)
- 남긴 작은 점: 영어 DM `joined %[3]d days ago`는 0·1일에 "0 days"·"1 days"가 된다. 계약(messages.md)에 정한 문구이고 한국어 기본 사용자에게는 영향이 없어 바꾸지 않았다
- 브라우저 확인은 T019에서 따로 적는다. 동작 테스트는 T013의 jest 결과(87/87)

### T019 로컬 12.2 서버

`make deploy`로 올린 플러그인에서 quickstart 5절을 실행했다. 서버 주소·소켓·계정·토큰은 적지 않는다. 시험 계정 비밀번호는 작업 중 임시 파일에만 두었고 끝난 뒤 지웠다.

| 단계 | 결과 |
|---|---|
| 스키마 | `badges_schema_migrations` 최대 8, `rr_team_settings.leader_nudge_enabled` 기본값 `true`, NOT NULL |
| 준비 | 시험 팀과 계정 2개(관리자·구성원). 로컬 소켓 API로 팀 관리자 역할을 줄 수 없어서 014와 같이 관리자에게 시스템 관리자 역할을 줬다. 조직 데이터(부서·리더 직책)는 넣지 않았다. 리더별 목록과 DM은 서버 테스트로 확인한다 |
| 관리 화면(SC-005) | Playwright로 칭찬 관리 > 설정 탭을 열었다. 묶음 "주간 감사 타임"·"개인 주간 요약"·"리더 독려", 체크박스 기본 켜짐, 도움말, 리더 직책이 없어서 "리더 직책을 정해야 리더 독려가 가요." 안내가 보였다. 끄고 저장한 뒤 다시 열어도 꺼짐, 설정 API GET이 `leader_nudge: {"enabled":false}`를 돌려주고 `weekly_summary`는 켜짐 그대로였다. 체크 하나와 저장 버튼 하나로 끝난다. 페이지 오류 0 |
| 구성원 화면 | 같은 탭에서 체크박스 없이 "리더 독려 / 꺼짐" 읽기 전용 줄만 보였다 |
| 개인 설정(SC-007) | 계정 메뉴 > 설정 > 칭찬 탭에 "리더 독려" 칸이 있고 닫힌 칸에 "받기"가 보였다. "받지 않기"로 저장하자 닫힌 칸이 "받지 않기"로 바뀌었고, DB 읽기 조회로 `pp_com.okrbest.badges / notify_leader_nudge = off`를 확인했다. 저장은 1.6초 |
| 리더 독려 DM | 격주 월요일 10시를 기다리지 않았다. 내용·대상·일정은 서버 테스트(`server/leader_nudge_test.go`, `notification_schedule_test.go`)로 확인했다. 실제 서버의 DM 발송은 확인하지 않았다 |

정리: 시험 사용자 2명과 팀은 API로 영구 삭제했다. 사용자·팀·환경설정 행 0, 플러그인 테이블 중 `rr_team_settings`에 이 시험 팀 행 1개가 남았다. 로컬 DB에 쓰는 일이라 사용자 승인을 받은 뒤 지운다(결과는 이 절 아래에 덧붙인다).

정리 결과(2026-12-16, 사용자 승인): 팀이 없는 `rr_team_settings` 행 중 이 시험 팀 행(2026-12-13 저장, 리더 독려 꺼짐) 하나만 한 트랜잭션으로 지웠다. 이 팀 ID의 `rr_` 행은 모든 플러그인 테이블에서 0이다. 이전 기능 시험에서 남은 팀 없는 설정 행 7개는 승인 범위가 아니어서 그대로 두었다.

### T020 수렴 확인

speckit-converge 절차로 spec의 FR-001~FR-015와 SC-001~SC-007, plan의 결정, constitution을 현재 코드와 맞춰 봤다. 남은 작업이 없어 tasks.md에 수렴 단계를 더하지 않았다(결과: converged).

| 성공 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 정한 시각부터 10분 안 | 충족 | 실행기는 5분마다 돌고 `EvenWeeks{Weekly{Monday,10,SameDay}}`가 10:00부터 그날 안을 때로 본다. 일정 테스트(W50·W51·W52·W53·2027-W01·W02), `TestLeaderNudgeOnlyOnTheDay` |
| SC-002 목록 100% 일치 | 충족 | `TestLeaderNudgeLists`(본부 범위, 공동·하위 리더, 리더 본인 제외, 부서 없는 구성원 제외, 정렬), 받은 사람 판정은 014 `WeeklySummaryRecipients`(비공개 포함, 지워진 카드 제외, 실제 DB 테스트), 합류 일수는 `TestLeaderNudgeMessage`·`TestNudgeMembers`(NULL 포함) |
| SC-003 중복·빈 목록·끈 리더 0건 | 충족 | `TestLeaderNudgeCycleSendsOncePerPeriod`, `TestLeaderNudgeOverlappingRunsSendOnce`, `TestLeaderNudgeSkipsLeadersWithEmptyLists`, `TestLeaderNudgeRespectsTheOffSetting`, 관문의 `LeaderNudgeFollowsTheSetting` |
| SC-004 상한 예외 | 충족 | `TestPeriodicNotificationLeaderNudgeIsUncapped`·`CountsNothing`·`WeeklySummaryKeepsTheCap`, 실제 DB `TestClaimNotificationUncappedKind`(두 팀) |
| SC-005 1분 안에 끄기 | 충족 | 로컬 브라우저에서 체크 하나와 저장 버튼으로 끄고 다시 열어 꺼짐 확인, 설정 탭 테스트 |
| SC-006 기존 검사 새 실패 0 | 충족 | T016 게이트(vet 0, check-style 0 issues, make test DB Go PASS 555 / jest 228, dist 0, styles 0), T017 수정 뒤 `go test ./server/...`(DB) 종료 0 |
| SC-007 1분 안에 독려 끄기 | 충족 | 로컬 브라우저에서 설정 > 칭찬 > 리더 독려 "받지 않기" 저장(1.6초), `notify_leader_nudge=off` |

미확인: 실제 서버에서 격주 월요일 10시 리더 독려 DM이 나가는 것은 보지 않았다(서버 테스트로 대신, T019 참고).

### T021 문서

- `spec-docs/recognition/HANDOFF.md`: 첫머리의 진행 단계 안내를 2단계로 고쳤다. 4-2절 014를 `master` 반영(PR #17)으로, 015 행과 "015에서 016 이후로 넘기는 사항"(상한 예외, 격주 일정, 구성원 읽기와 합류 시각, 로컬 흔적, 미룬 개선, 미검증)을 더했다
- `spec-docs/recognition/03-roadmap.md`: 014 PR 반영 대기 표시를 지우고 015 완료(PR 반영 대기)를 적었다
