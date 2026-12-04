---

description: "005 서버 다국어 실행 태스크"
---

# Tasks: 서버 다국어(슬래시 명령·다이얼로그·봇 알림의 한국어·영어 메시지)

**Input**: `specs/005-server-i18n/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/user-visible-messages.md](contracts/user-visible-messages.md), [quickstart.md](quickstart.md)

**Tests**: 명세가 자동 검사를 요구한다(FR-013, SC-004, SC-005). 모든 코드 태스크는 TDD로 한다(constitution IV).
- 테스트 태스크를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과(실패한 테스트 이름과 이유)를 verification.md에 적는다.
- 카탈로그 검사 함수는 일부러 틀린 작은 카탈로그(테스트 데이터)로 실패를 확인한다.
- 키를 새로 쓰는 태스크는 같은 커밋에서 `server/i18n/en.json`·`ko.json`에 키를 함께 더한다. 각 커밋에서 `go test ./server/i18n/...`가 통과한다.

**Organization**: 사용자 스토리별 phase다. 번역기·언어 결정·알려진 오류는 모든 스토리가 기대므로 Foundational에 둔다. US3의 명령 등록·자동완성은 `command.go`를 고치므로 US1 다음에 한다.

**규칙**(모든 태스크 공통):
- 키 모양과 리터럴 규칙: [data-model.md 메시지 키](data-model.md#메시지-키). 카탈로그 규칙: [data-model.md 메시지 카탈로그](data-model.md#메시지-카탈로그).
- 영어 문구는 기존 하드코딩 문구를 글자 그대로 옮긴다. 예외는 [contracts/user-visible-messages.md](contracts/user-visible-messages.md#바뀌지-않는-것)의 3건뿐이다.
- 한국어 문구는 웹앱 `webapp/i18n/ko.json`의 용어(뱃지, 유형, 부여, 회수, 구독, 사유)를 쓴다(FR-011).
- 명령 이름·인자 이름·다이얼로그 필드 이름·선택지 값·`State`는 바꾸지 않는다(FR-009).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US4)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선 준비

- [X] T001 메인 체크아웃을 `master`로 돌린 뒤 `.worktrees/005-server-i18n`에 `005-server-i18n` 브랜치의 worktree를 준비하고, 그 안에 `.specify/feature.json`(`{"feature_directory": "specs/005-server-i18n"}`)을 만든다. 완료 조건: worktree에서 `git status`가 깨끗하고 `specs/005-server-i18n/`의 spec·plan·tasks가 보인다
- [X] T002 worktree에서 Node 24.13.1로 `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`를 실행하고, 테스트용 PostgreSQL 15 임시 컨테이너를 [004 quickstart 준비](../004-verification-env/quickstart.md#준비)대로 띄운다(로컬 Mattermost가 5432를 쓰면 다른 포트). DSN은 실행 시점에만 환경 변수로 넘기고 기록하지 않는다. 완료 조건: `npm ci` 종료 코드 0, `SELECT version()`이 15.x
- [X] T003 변경 전 기준선을 측정해 `specs/005-server-i18n/verification.md`를 만들고 기록한다: `go vet ./server/...`, `golangci-lint run ./server/...`, DB 필수 조건으로 `go test -race ./server/...`(통과·건너뜀 수), 웹앱 `npm run lint`·`check-types`·`test`, `make dist`, `node .specify/scripts/check-workflow-wiring.mjs`. 분류(전체 결합 흐름), 시작 커밋, 사용한 스킬도 적는다

---

## Phase 2: Foundational

**Purpose**: 번역기, 카탈로그 검사, 플러그인 연결, 알려진 오류 변환. 모든 스토리가 여기에 기댄다

**⚠️ CRITICAL**: 이 phase가 끝나야 스토리 작업을 시작한다

- [X] T004 `go get github.com/nicksnyder/go-i18n/v2@v2.7.0`로 의존성을 더하고 `golang.org/x/text`를 직접 의존성으로 올린 뒤 `go mod tidy`를 실행한다(`go.mod`, `go.sum`). 완료 조건: `go build ./server/...` 통과, x/text 판이 v0.43.0 그대로, 늘어난 모듈 목록을 verification.md에 적는다([research.md R1](research.md#r1-번역-라이브러리와-메시지-파일-형식))
- [X] T005 [P] 언어 결정 테스트를 먼저 쓴다: `server/i18n/i18n_test.go`. 확인 항목: `For("ko")`·`For("ko-KR")`는 한국어, `For("en")`·`For("")`·`For("fr")`는 영어, 한국어에 없는 키는 영어 문구, 두 카탈로그에 없는 키는 키 문자열, 인자가 있으면 printf로 채움, 메시지 파일 해석 실패 시 `New`가 오류를 돌려줌(테스트용 `fs.FS` 주입). RED를 확인한다([data-model.md 번역기와 번역 함수](data-model.md#번역기와-번역-함수))
- [X] T006 `server/i18n/i18n.go`에 `Translator`, `New()`(임베드 카탈로그), `newFromFS(fs.FS)`(테스트용), `For(locale) Func`, 언어 맞추기를 구현하고 `server/i18n/en.json`·`ko.json`을 배열 형식으로 만든다(처음에는 T005 테스트가 쓰는 키만). T005가 GREEN이 된다([research.md R3·R4](research.md#r3-번역-함수-모양)). 같은 커밋에서 `spec-docs/i18n-task.md`에 이 저장소의 실제 구조와 B.2·B.3과 다른 점(위치 `server/i18n`, 영어 원본은 `en.json` 하나, 키 `badges.server.*`)을 적는다(constitution VIII)
- [X] T007 [P] 카탈로그 검사를 `server/i18n/catalog_test.go`에 만든다: 키 집합 일치, (인자 위치, 동사) 목록 일치(`%[n]v` 명시 인덱스 해석), 빈 문구·`{{` 금지, `server/` 아래 `_test.go`가 아닌 `.go` 파일의 `"badges\.server\.[a-z0-9_.]+"` 리터럴과 `en.json` 키의 양방향 일치. 검사 함수를 틀린 테스트 데이터(키 누락, `%s` 누락, 빈 문구, 없는 키 리터럴)로 먼저 실패시켜 RED를 본다([research.md R7](research.md#r7-누락-검사-방법), [data-model.md 메시지 카탈로그](data-model.md#메시지-카탈로그))
- [X] T008 플러그인 연결 테스트를 먼저 쓴다: `server/i18n_helpers_test.go`. `plugintest.API`로 확인: 사용자 `Locale`이 `ko`면 한국어, 비었으면 서버 `DefaultServerLocale`, `GetUser` 오류면 서버 기본 언어, 서버 기본 언어도 비었으면 영어. RED를 확인한다([data-model.md 언어 결정](data-model.md#언어-결정))
- [X] T009 `server/i18n_helpers.go`에 `p.userT(userID)`, `p.tForUser(*model.User)`, `p.serverT()`를 만들고 `server/plugin.go`의 `Plugin`에 번역기 필드를, `OnActivate` 처음에 `i18n.New()` 호출(실패 시 활성화 오류)을 더한다. T008이 GREEN이 된다
- [X] T010 [P] 저장소 sentinel: `server/sqlstore/badge_store.go`·`type_store.go`의 `errors.New("badge not found")`·`errors.New("type not found")`를 내보낸 `ErrBadgeNotFound`·`ErrTypeNotFound`로 바꾸고, `server/store.go`에 `errMissingBadgeType`을 만든다. 먼저 `server/sqlstore`의 DB 테스트에 없는 ID 조회가 `errors.Is(err, ErrBadgeNotFound)`·`ErrTypeNotFound`인지 확인하는 단언을 더해 RED를 본다. 문구는 그대로다([data-model.md 알려진 오류](data-model.md#알려진-오류))
- [X] T011 오류 변환 테스트를 먼저 쓴다: `server/errors_test.go`. 확인 항목: pflag 4종 형식(`unknown flag: --x`, `unknown shorthand flag: 'x' in -x`, `flag needs an argument: --user`, `bad flag syntax: ---x`)이 키·인자로 분류되고 영어 결과가 pflag 원문과 같음, 대조되지 않는 pflag 형식은 알 수 없는 오류, sentinel 4종(`ErrBadgeNotFound`, `ErrTypeNotFound`, `errInvalidBadge`, `errMissingBadgeType`, `pkg/errors.Wrap`으로 감싼 경우 포함)이 한국어·영어로 바뀜, 그 밖의 오류는 알려진 오류가 아님. RED를 확인한다([research.md R5](research.md#r5-사용자에게-보이던-오류-원문-다루기))
- [X] T012 `server/errors.go`에 `parseFlags(fs, args) error`(분류된 오류 반환)와 `knownErrorText(T, err) (string, bool)`를 만들고 `badges.server.error.*` 키를 카탈로그에 더한다. T011이 GREEN이 된다
- [X] T013 서버 흐름 테스트 도우미를 만든다: `server/helpers_test.go`. `Store` 인터페이스를 임베드한 가짜 저장소(테스트가 필요한 메서드만 함수 필드로 덮어씀), `plugintest.API`·`pluginapi.Client`·번역기를 갖춘 `Plugin` 생성 함수, 사용자 언어·서버 기본 언어 설정 도우미. 완료 조건: 도우미를 쓰는 빈 테스트 하나가 통과한다([research.md R8](research.md#r8-대표-흐름-테스트))

**Checkpoint**: 번역기·카탈로그 검사·언어 결정·오류 변환이 준비됨. `go test -race ./server/...` 통과

---

## Phase 3: User Story 1 - 한국어 사용자가 슬래시 명령과 다이얼로그를 한국어로 쓴다 (Priority: P1) 🎯 MVP

**Goal**: 명령 응답·오류·도움말, 다이얼로그 정의, 다이얼로그 제출 오류가 실행한 사용자의 언어로 나온다

**Independent Test**: [quickstart.md 2절](quickstart.md#2-서버-흐름-테스트sc-001004-자동-부분)의 명령·다이얼로그 테스트와 [5절](quickstart.md#5-수동-확인sc-001003-로컬-okrbest-122)의 1·4번

### Tests for User Story 1

- [X] T014 [US1] 명령 흐름 테스트를 먼저 쓴다: `server/command_i18n_test.go`. 한국어·영어 사용자 각각으로 확인: 인자 없는 `/badges`와 잘못된 하위 명령의 도움말, `create`·`edit`·`subscription` 인자 누락·잘못된 대상 안내, `__Error: %s__` 감싸기, `grant --badge x --user y`에서 가짜 저장소가 `ErrBadgeNotFound`를 돌려줄 때 알려진 오류 문구, `--user` 조회 실패 시 `Error getting user %s.`, 가짜 저장소가 임의 오류를 돌려줄 때 알 수 없는 오류 문구와 로그 기록, `grant --nope`의 인자 오류, `test-clean`의 권한 없음 응답, `edit badge --id` 다이얼로그 요청(`OpenInteractiveDialog`)의 제목이 `Edit badge`/`뱃지 수정`이고 필드 이름·값은 그대로. 영어 결과는 기존 문구와 같아야 한다(SC-004 대표 문구). RED를 확인한다
- [X] T015 [US1] 다이얼로그 제출 테스트를 먼저 쓴다: `server/api_i18n_test.go`. 한국어·영어 사용자로 확인: 필수 필드가 빈 제출의 전체·필드 오류, `Error: %s` 감싸기, 유형 만들기의 허용 목록에 없는 사용자 이름을 넣었을 때 필드 오류가 `Error getting user %s.`/한국어이고 내부 원문이 없음, 저장소 임의 오류 시 알 수 없는 오류 문구, 한국어 사용자가 유형 선택 다이얼로그(`dialogSelectType`)를 제출하면 다시 열리는 수정 다이얼로그(명령 실행 경로)의 제목·필드가 한국어. RED를 확인한다

### Implementation for User Story 1

- [X] T016 [US1] `server/command.go`: 처리 함수 시그니처에 `T i18n.Func`를 더하고, `ExecuteCommand`가 `p.userT(args.UserId)`로 `T`를 한 번 만든다. `getHelp`, `ExecuteCommand`의 `__Error: %s__`·알 수 없는 오류, `runClean`, `runCreate`·`runEdit`·`runSubscription`의 안내 문구를 키로 바꾼다. `commandError(err.Error())` 자리는 `knownErrorText`로 알려진 오류만 사용자 오류로 돌리고 나머지는 `isUserError=false`로 돌리는 도우미(`p.commandErr(T, err)`)를 쓴다. `edit` 인자 누락 안내는 영어를 그대로 두고 한국어 키를 따로 둔다([research.md R10 주의](research.md#r10-키-이름))
- [X] T017 [US1] `server/command.go`: `runCreateBadge`·`runEditBadge` 다이얼로그(제목·버튼·필드 `DisplayName`·`HelpText`)와 오류를 키로 바꾸고, 배지 수정 제목을 `Edit badge`/`뱃지 수정`으로 바로잡는다(FR-006). `fs.Parse`는 `parseFlags`로 바꾼다
- [X] T018 [US1] `server/command.go`: `runEditType`·`runCreateType` 다이얼로그와 오류를 키로 바꾼다
- [X] T019 [US1] `server/command.go`: `runGrant`·`runUngrant`(다이얼로그, 선택지 고정 문구, 성공·오류 응답, `--user` 조회 실패는 원문을 로그로)를 키로 바꾼다
- [X] T020 [US1] `server/command.go`: `runCreateSubscription`·`runDeleteSubscription` 다이얼로그와 응답을 키로 바꾼다. T014가 GREEN이 된다
- [X] T021 [US1] `server/api.go`: `dialogError`의 `Error: ` 감싸기, `getDialogSubmissionTextField(T, ...)`, `dialogCreateBadge`·`dialogCreateType`·`dialogSelectType`·`dialogEditType`의 오류를 키로 바꾼다. 다이얼로그 정의는 모두 `command.go`에 있다(`dialogSelectType`·`dialogSelectBadge`는 `/badges edit ...` 명령을 그 사용자로 실행해 다시 연다). 처리 함수는 `p.userT(userID)`로 `T`를 만든다. 사용자 이름 조회 실패 필드 오류는 원문을 로그로 보내고 `Error getting user %s.` 키를 쓴다(FR-007). 알 수 없는 오류는 로그와 알 수 없는 오류 문구로(FR-008)
- [X] T022 [US1] `server/api.go`: `dialogSelectBadge`·`dialogEditBadge`·`dialogGrant`·`dialogUngrant`·`dialogCreateSubscription`·`dialogDeleteSubscription`의 오류를 키로 바꾼다. T015가 GREEN이 된다. `writeAPIError`는 바꾸지 않는다(FR-014)
- [X] T023 [US1] `server/command.go`·`server/api.go`에 사용자에게 보이는 영어 리터럴이 남지 않았는지 확인한다: `DisplayName|HelpText|Placeholder|Title|SubmitLabel|IntroductionText|Text:|commandError\("|dialogError\(w, "|CommandResponse\{Text` 검색 결과를 하나씩 보고, 남은 것(로그·API 오류·사용자 입력·`writeAPIError`)이 번역 대상이 아닌 이유를 verification.md에 적는다

**Checkpoint**: 한국어 사용자의 명령·다이얼로그 흐름에 영어 문구 없음(자동 테스트 기준). `go test -race ./server/...` 통과

---

## Phase 4: User Story 2 - 뱃지를 받거나 잃은 사용자가 봇 알림을 자기 언어로 받는다 (Priority: P2)

**Goal**: 부여·회수 DM은 받는 사람 언어, "이 채널에 알리기" 권한 없음 안내는 부여자 언어

**Independent Test**: [quickstart.md 2절](quickstart.md#2-서버-흐름-테스트sc-001004-자동-부분)의 알림 테스트와 [5절](quickstart.md#5-수동-확인sc-001003-로컬-okrbest-122) 2번

- [X] T024 [US2] 알림 테스트를 먼저 쓴다: `server/notify_test.go`. 확인: 한국어 받는 사람의 부여 DM 제목·본문·사유 머리말이 한국어이고 부여자 이름·뱃지 이름·이모지·사유는 그대로, 영어 받는 사람은 기존 문구(`@%s granted you the %s\`%s\` badge.`, `\nWhy? `, `%sbadge granted!`)와 같음, 회수 DM, 부여자 영어·받는 사람 한국어 조합, 채널 권한이 없는 한국어 부여자의 임시 안내. RED를 확인한다
- [X] T025 [US2] `server/utils.go`: `notifyGrant`의 DM을 `p.tForUser(granted)`로, 권한 없음 임시 안내를 `p.tForUser(granterUser)`로, `notifyUngrant`의 DM을 `p.tForUser(revokedUser)`로 바꾸고 `badges.server.notify.*` 키를 더한다. T024의 US2 항목이 GREEN이 된다

**Checkpoint**: US1·US2가 각각 독립적으로 동작

---

## Phase 5: User Story 3 - 채널 알림과 명령 자동완성은 서버 기본 언어로 나온다 (Priority: P3)

**Goal**: 구독·현재 채널 알림, 명령 등록·자동완성, 봇 프로필이 서버 기본 언어

**Independent Test**: [quickstart.md 5절](quickstart.md#5-수동-확인sc-001003-로컬-okrbest-122) 3번과 아래 테스트

- [X] T026 [US3] 테스트를 먼저 쓴다: `server/notify_test.go`에 서버 기본 언어가 한국어일 때 구독 채널·현재 채널 알림이 한국어이고 부여자·받는 사람 언어와 무관함을, `server/command_i18n_test.go`에 `getCommand(T)`의 `DisplayName`·`Description`·`AutoCompleteDesc`·`AutoCompleteHint`와 `getAutocompleteData(T)`의 하위 명령·인자 설명이 한국어이고 명령 경로·인자 이름은 그대로임을, `server/i18n_helpers_test.go`에 봇 프로필 생성 함수(`botProfile(T)`)가 한국어 표시 이름·설명을 만들고 사용자 이름 `badges`는 그대로임을 더한다. RED를 확인한다
- [X] T027 [US3] `server/utils.go`: 구독·현재 채널 알림(`basePost`)을 `p.serverT()`로 만든다
- [X] T028 [US3] `server/command.go`·`server/plugin.go`: `getCommand(T)`·`getAutocompleteData(T)`로 바꾸고, `OnActivate`에서 `p.serverT()`로 명령을 등록한다. 봇 프로필을 `botProfile(T)`로 만들어 `EnsureBot`에 넘긴다. T026이 GREEN이 된다([research.md R4](research.md#r4-언어-결정))

**Checkpoint**: 서버 측 모든 스토리 완료. `go test -race ./server/...`, golangci-lint 통과

---

## Phase 6: User Story 4 - 웹앱에서 부여자를 찾지 못한 경우도 번역된다 (Priority: P3)

**Goal**: 수여자 목록의 `'unknown'`을 웹앱 메시지 키로

**Independent Test**: `cd webapp && npm test`의 `user_row` 테스트

- [X] T029 [US4] UI 작업 시작 점검: `node .specify/scripts/check-ui-skills.mjs`를 실행하고 자신의 스킬 목록에서 frontend-design·web-design-guidelines·ui-ux-pro-max를 확인한다. `missing`·`differs`가 있으면 항목과 명령을 사용자에게 알리고 실행할지 한 번 묻는다. 결과를 verification.md에 적는다
- [X] T030 [US4] 테스트를 먼저 쓴다: `webapp/src/components/rhs/user_row.test.tsx`(기존 jest 설정·테스트 위치 규칙을 따른다). 부여자를 찾지 못한 행이 영어 `unknown`, 한국어 메시지로 렌더링하면 `알 수 없음`을 `UserRow.grantedBy` 문구 안에 보여 주는지 확인한다. RED를 확인한다
- [X] T031 [US4] `webapp/i18n/en.json`·`ko.json`에 `UserRow.unknownUser`("unknown"/"알 수 없음")를 더하고 `webapp/src/components/rhs/user_row.tsx`에서 `intl.formatMessage`로 쓴다. T030이 GREEN이 되고 `npm run lint`·`check-types`가 통과한다([research.md R9](research.md#r9-웹앱-unknown))
- [X] T032 [US4] web-design-guidelines 기준으로 `user_row.tsx` 변경을 검토하고(없으면 동등한 수동 검토로 대체한 사실을 적는다), 브라우저 확인 여부·검토 범위·미검증 항목을 verification.md에 적는다

**Checkpoint**: 모든 사용자 스토리 완료

---

## Phase 7: Polish & Cross-Cutting Concerns

- [X] T033 한국어 문구 검토: `server/i18n/ko.json` 전체를 웹앱 용어(FR-011)와 맞춤법·어조(합니다체, 짧게)로 검토하고 고친다. 용어 대조표(뱃지·유형·부여·회수·구독·사유)와 예외(없으면 없음)를 verification.md에 적는다
- [X] T034 영어 불변 확인(SC-004): `master`의 `server/command.go`·`api.go`·`utils.go`·`plugin.go`에서 사용자 문구 리터럴을 모아 `server/i18n/en.json` 문구와 대조하고, 계약의 예외 3건 외에 다른 문구가 없음을 verification.md에 적는다(대조 방법과 건수)
- [X] T035 카탈로그 검사가 실제 누락을 잡는지 [quickstart.md 1절](quickstart.md#1-카탈로그-검사sc-005)의 임시 변경 3종으로 확인하고 되돌린다. 결과를 verification.md에 적는다
- [X] T036 [P] 문서: `spec-docs/i18n-task.md`의 서버 측 체크리스트·진행 상황을 갱신한다(구조 차이는 T006에서 기록함). `spec-docs/recognition/HANDOFF.md`의 0-5 상태와 남은 일(매니페스트 문구 예외, 서버 기본 언어 변경 시 재활성화)을 갱신한다
- [X] T037 품질 게이트를 [quickstart.md 4절](quickstart.md#4-품질-게이트sc-006)대로 실행하고 기준선(T003) 대비 새 실패 0개를 verification.md에 적는다
- [X] T038 requesting-code-review로 독립 리뷰를 받는다(diff, spec, contracts, plan의 리뷰 초점). receiving-code-review로 검증하고 Critical·Important를 TDD로 고친 뒤 게이트를 다시 실행한다. 결과와 보류한 Minor를 verification.md에 적는다
- [X] T039 수동 확인: `make dist` 번들을 로컬 OKR.BEST 12.2 서버에 올려 [quickstart.md 5절](quickstart.md#5-수동-확인sc-001003-로컬-okrbest-122) 1~4를 확인한다. 업로드 방법은 사용자와 정하고, 서버 주소·계정은 기록하지 않는다. 화면별 통과·미확인을 verification.md에 적는다
- [X] T040 verification-before-completion과 speckit-converge로 SC-001~007을 최신 증거로 확인하고, 남은 일은 tasks.md에 돌려놓는다
- [ ] T041 finishing-a-development-branch: 사용자 승인 뒤 `--ff-only` 반영·푸시·PR 중 고른 방식으로 마무리하고, 푸시 후 CI 결과를 확인한다

---

## Dependencies & Execution Order

- Setup(T001~T003) → Foundational(T004~T013) → US1(T014~T023) → US2(T024~T025) → US3(T026~T028) → US4(T029~T032) → Polish(T033~T041)
- Foundational 안: T004 → T005 → T006 → T007. T008 → T009(T006 뒤). T010은 T004 뒤 언제든. T011 → T012(T006·T010 뒤). T013은 T009·T012 뒤
- US1: T014·T015(테스트) → T016 → T017 → T018 → T019 → T020 → T021 → T022 → T023. 모두 `command.go`·`api.go`·카탈로그를 고쳐 순서대로 한다
- US2는 Foundational만 필요하지만 `utils.go`와 카탈로그를 고치므로 US1 뒤에 한다. US3의 T028은 `command.go`를 고치므로 US1 뒤
- US4(웹앱)는 서버와 파일이 겹치지 않아 Foundational 뒤 언제든 할 수 있다
- T039 수동 확인과 T041 푸시는 사용자 참여가 필요하다

## Parallel Opportunities

- T005·T007: 서로 다른 테스트 파일(T007은 T006의 카탈로그 파일 형식에 기댐)
- T010: sqlstore 파일만 고쳐 T005~T009와 병렬 가능
- US4(T029~T032)는 서버 phase와 병렬 가능
- T036 문서는 T037~T038과 병렬 가능

실행은 executing-plans로 순서대로 하므로(plan), 위 병렬 가능성은 참고용이다.

## Implementation Strategy

- **MVP**: Setup + Foundational + US1. 이것만으로 한국어 사용자의 명령·다이얼로그 흐름이 한국어가 된다
- 그 뒤 US2(DM) → US3(채널·자동완성·봇) → US4(웹앱) 순으로 더하고, 각 phase 끝 checkpoint에서 `go test -race ./server/...`를 통과시킨다
- 커밋은 plan의 ①~⑧ 단위로 나누고, 커밋마다 카탈로그 테스트가 통과한다

## Phase 8: Convergence

- [X] T042 `server/api.go`의 `dialogUngrant` 부여 시각 해석 실패를 FR-008대로 처리한다(원문은 로그, 받는 사람 언어의 알 수 없는 오류 안내). `badges.server.dialog.ungrant.invalid_grant_time` 키를 없애고 계약의 네 번째 예외를 지운다 per FR-005 (contradicts)
