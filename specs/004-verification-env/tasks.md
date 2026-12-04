---

description: "004 검증 환경 실행 태스크"
---

# Tasks: 검증 환경(CI 저장소 테스트·웹앱 테스트·lint)

**Input**: `specs/004-verification-env/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/ci-workflow.md](contracts/ci-workflow.md), [contracts/test-environment.md](contracts/test-environment.md), [quickstart.md](quickstart.md)

**Tests**: 이 기능의 산출물이 테스트다(FR-004, FR-006, FR-007). 새 테스트는 RED를 먼저 본다(constitution IV).
- 도우미의 DB 필수 조건: 조건을 넣기 전에 DB 없이 `BADGES_TEST_REQUIRE_DB=true`로 실행해 건너뜀(RED)을 확인한다.
- 대표·KV 테스트: 대상 코드가 이미 있으므로, 핵심 단언 하나를 잠시 틀리게 바꿔 실패하는지 보고 되돌린다. 결과를 verification.md에 적는다.
- 테스트가 실제 저장소 결함으로 실패하면 단언을 고치지 않는다. 구현을 멈추고 사용자에게 알린 뒤 `master`에서 국소 버그 수정을 한다([research.md R9](research.md#r9-대표-저장소-테스트의-단언)).

**Organization**: 사용자 스토리별 phase다. CI(US1, P1)는 lint 0건과 저장소 테스트가 모두 통과해야 초록이 되므로, US2·US3 다음에 둔다. US4는 측정값이 모두 나온 뒤에 한다.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US4)
- DB 테스트 명령: [quickstart.md 4절](quickstart.md#4-db를-지정해-저장소-테스트sc-004-us2us3). DSN은 화면·기록에 남기지 않는다([contracts/test-environment.md](contracts/test-environment.md))

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선 준비

- [X] T001 메인 체크아웃을 `master`로 돌린 뒤 `.worktrees/004-verification-env`에 `004-verification-env` 브랜치의 worktree를 준비하고, 그 안에 `.specify/feature.json`(`{"feature_directory": "specs/004-verification-env"}`)을 만든다. 완료 조건: worktree에서 `git status`가 깨끗하고 `specs/004-verification-env/`의 spec·plan·tasks가 보인다
- [X] T002 worktree에서 Node 24.13.1로 `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`를 실행하고, 테스트용 PostgreSQL 15를 준비한다. 먼저 `docker --version`을 확인한다. 있으면 [quickstart.md 준비](quickstart.md#준비)의 임시 `postgres:15` 컨테이너를 쓴다. 없으면 설치하지 않고 멈춘 뒤, 로컬 Mattermost 서버 DB(그 DB에 `badgestest_*` 임시 스키마를 만들고 지움)를 쓸지 사용자에게 확인받는다. 로컬 DB를 쓰면 DSN은 실행 시점에 서버 설정에서 읽어 환경 변수로만 넘기고 화면·파일·기록에 남기지 않는다. 새 설치·홈 디렉터리 변경은 사용자 동의 뒤에 한다. 고른 방식(컨테이너/로컬 DB)과 판만 verification.md에 적는다. 완료 조건: `npm ci` 종료 코드 0, `SELECT version()`이 15.x
- [X] T003 변경 전 기준선을 측정해 `specs/004-verification-env/verification.md`를 만들고 기록한다: `go vet ./server/... ./badgesmodel/...`, `golangci-lint --version`·`config verify`·`run ./server/...`(위반 목록), DB 없이·있게 `go test -v -race ./server/...`(통과·건너뜀 수), 웹앱 `npm run lint`·`check-types`·`test`, `make dist`, `node .specify/scripts/check-workflow-wiring.mjs`. 분류(전체 결합 흐름)와 시작 커밋도 적는다

---

## Phase 2: Foundational

**Purpose**: 모든 스토리가 기대는 lint 설정과 테스트 도우미

- [X] T004 `.golangci.yml`을 v2 형식으로 옮긴다: `linters.default: none`, `issues.exclude-dirs`·`exclude-rules`를 `linters.exclusions.paths`·`rules`로, goimports `local-prefixes`를 `[github.com/larkox/mattermost-plugin-badges]`로([research.md R4](research.md#r4-golangciyml을-v2-형식으로-바로잡기)). 활성 linter 목록과 제외 의미는 그대로 둔다. 완료 조건: `golangci-lint config verify` 종료 코드 0. 이어서 `golangci-lint run ./server/...`로 위반을 다시 재 verification.md에 기록한다
- [X] T005 T004에서 잰 위반을 동작 변경 없이 고친다: `server/sqlstore/migrate.go`의 `defer engine.Close()` 반환값 처리, `server/store.go`의 쓰지 않는 `errBadgeNotFound` 제거, 새로 나온 import 순서 등(`golangci-lint fmt` 또는 `goimports -local`). 동작을 바꿔야만 고칠 수 있으면 `//nolint:<linter> // <이유>`로 끄고 위치·이유를 verification.md에 적는다(FR-008). 완료 조건: `golangci-lint run ./server/...` 종료 코드 0, `go vet`·`go test -race ./server/...` 통과
- [X] T006 `server/sqlstore/type_store_test.go`의 `testDSNEnv`·`newTestStore`를 `server/sqlstore/helpers_test.go`로 옮긴다(동작 그대로). 완료 조건: DB 있음·없음 두 조건에서 `go test -v ./server/sqlstore/...` 결과가 T003 기준선과 같다
- [X] T007 RED: DB 없이 `BADGES_TEST_REQUIRE_DB=true go test -v ./server/sqlstore/...`를 실행해 지금은 `--- SKIP`·종료 코드 0임을 확인하고 기록한다
- [X] T008 `server/sqlstore/helpers_test.go`에 DB 필수 조건을 넣는다: `BADGES_TEST_REQUIRE_DB`가 정확히 `true`이고 DSN이 비면 `t.Fatalf`([contracts/test-environment.md](contracts/test-environment.md), `data-model.md`의 `테스트용 데이터베이스.없을 때`). 완료 조건: [quickstart.md 2·3절](quickstart.md#2-db-없이-저장소-테스트us2-시나리오-2)이 기대대로(2절 종료 코드 0·SKIP, 3절 종료 코드 1·SKIP 0건) 나온다
- [X] T009 커밋 두 개로 나눈다: ① lint 설정·위반 수정(T004~T005) ② 테스트 도우미(T006~T008)

**Checkpoint**: lint 0건, DB 필수 조건 동작. 스토리 작업을 시작할 수 있다

---

## Phase 3: User Story 2 - 저장소 계층이 실제 데이터베이스에서 검증된다 (Priority: P1)

**Goal**: 배지·부여·구독·시스템 값의 대표 흐름을 PostgreSQL에서 검증한다(FR-005, FR-006)

**Independent Test**: [quickstart.md 4절](quickstart.md#4-db를-지정해-저장소-테스트sc-004-us2us3)에서 5개 영역 테스트가 모두 `--- PASS`, 임시 스키마 0개

- [X] T010 [P] [US2] `server/sqlstore/badge_store_test.go`: 유형 하나를 만든 뒤 `InsertBadge` → `GetBadge`·`GetBadgesByType` → `UpdateBadge` → `GetBadge` → `DeleteBadge` → 조회 실패를 확인한다. `data-model.md`의 `badges.multiple`, `badges.image_type`이 왕복 후 같은지 단언한다. 단언 하나를 틀리게 해 RED를 보고 되돌린다
- [X] T011 [P] [US2] `server/sqlstore/ownership_store_test.go`: `multiple` 배지에 `InsertOwnership` → `IsOwned`·`GetUserOwnership`·`GetBadgeOwnership` → 같은 사용자에게 다른 시각으로 한 번 더 부여 → `DeleteOwnershipEntry`(한쪽 `granted_at`) → 나머지 한 행만 남는지 확인한다(US2 시나리오 4). 사유가 빈 부여와 있는 부여를 섞어 `data-model.md`의 `badge_ownership.reason`, `badge_ownership.granted_at` 왕복을 단언한다. RED 확인 후 되돌린다
- [X] T012 [P] [US2] `server/sqlstore/subscription_store_test.go`: `InsertSubscription` → `GetChannelSubscriptionTypes`·`GetTypeSubscriptionChannels` → `DeleteSubscription` → 두 조회가 비는지 확인한다(`data-model.md`의 `badge_subscriptions.type_id`, `badge_subscriptions.channel_id`). RED 확인 후 되돌린다
- [X] T013 [P] [US2] `server/sqlstore/system_test.go`: 없는 키는 `getSystemValue`가 `""`, `setSystemValue` → 조회 → 다른 값으로 `setSystemValue` → 덮어쓴 값을 확인한다(`data-model.md`의 `Badges_System.SKey`, `Badges_System.SValue`). RED 확인 후 되돌린다
- [X] T014 [US2] DB를 지정해 [quickstart.md 4절](quickstart.md#4-db를-지정해-저장소-테스트sc-004-us2us3)을 실행한다(`-race`, `BADGES_TEST_REQUIRE_DB=true`). 실제 결함으로 실패하면 멈추고 사용자에게 알린다. 완료 조건: 기존 유형 테스트 포함 5개 영역 PASS, SKIP 0건, 남은 `badgestest_%` 스키마 0개. RED·GREEN 결과를 verification.md에 적고 커밋한다

**Checkpoint**: US2 완료

---

## Phase 4: User Story 3 - 예전 KV 데이터가 SQL 테이블로 그대로 옮겨진다 (Priority: P2)

**Goal**: `MigrateFromKV`의 이전 결과·완료 표시·재실행·빈 KV를 검증한다(FR-007)

**Independent Test**: `go test -v -run KV ./server/sqlstore/...`(DB 지정)에서 세 테스트가 PASS

- [X] T015 [US3] `server/sqlstore/kv_migration_test.go`: `plugintest.API`로 `KVGet`의 `types`·`badges`·`ownership`·`subs`에 JSON을 돌려주는 도우미를 만들고, 최소 구성(유형 1, 배지 2 중 하나 `multiple`, 부여 2 중 하나 사유 없음, 구독 1)으로 이전한다. 네 테이블의 행과 값이 `data-model.md`의 `KV 테스트 데이터.types`·`badges`·`ownership`·`subs` 이전 규칙(빈 `Reason`은 NULL, `granted_at`은 `Time`의 밀리초, 부여 행마다 새 id)과 맞고 `KVMigrationDone`이 `"true"`인지 단언한다(SC-004의 이전 결과·완료 표시, US3 시나리오 1). KV 유형에는 비어 있지 않은 권한 정보(`Everyone`과 `AllowList`를 하나씩)를 넣고, 이전된 유형의 `data-model.md` `badge_types.can_grant`·`badge_types.can_create`를 `GetType`으로 읽어 KV 값과 같은지 단언한다. 이 단언은 0-3 결함(바이너리 매개변수 조건에서 JSONB 권한 정보 손실)이 `migrateTypes`의 별도 INSERT 경로에서 재발하지 않는지 확인한다
- [X] T016 [US3] 같은 파일에 재실행 테스트: T015와 같은 이전 직후 새 mock으로 다시 실행하면 `KVGet`이 불리지 않고(`AssertNotCalled`) 네 테이블 행 수가 그대로임을 단언한다(SC-004 재실행, US3 시나리오 2)
- [X] T017 [US3] 같은 파일에 빈 KV 테스트: 네 키 모두 `nil`이면 오류 없이 끝나고 완료 표시가 남으며 네 테이블이 비어 있음을 단언한다(SC-004 빈 KV, US3 시나리오 3)
- [X] T018 [US3] T015~T017 각각 단언 하나를 틀리게 해 RED를 보고 되돌린 뒤 DB 지정으로 통과를 확인한다. 실제 결함이면 멈추고 사용자에게 알린다. verification.md에 결과와 한계(완료 표시를 지운 재실행은 부여 행 중복, 형식이 틀린 KV·삽입 실패는 범위 밖, 삽입 실패가 트랜잭션 전체를 중단시킬 수 있는 위험)를 적고 커밋한다

**Checkpoint**: US3 완료. SC-004 로컬 확인 가능

---

## Phase 5: User Story 1 - CI가 모든 품질 게이트를 자동으로 돌린다 (Priority: P1)

**Goal**: pull request와 `master` 반영마다 7가지 검사를 실행하는 CI(FR-001~FR-003, FR-011)

**Independent Test**: 작업 브랜치 PR에서 CI 성공, 확인용 변경 3종에서 CI 실패([quickstart.md 8절](quickstart.md#8-ci-확인sc-001sc-003-원격-푸시는-사용자-승인-뒤))

- [ ] T019 [US1] 각 Action의 태그가 [research.md R2](research.md#r2-actions-판-고정)의 SHA를 가리키는지 `gh api repos/<owner>/<repo>/git/ref/tags/<tag>`로 확인한다(주석 태그면 한 번 더 따라간다). 다르면 research.md를 고치고 기록한다
- [ ] T020 [US1] `.github/workflows/ci.yml`을 [contracts/ci-workflow.md](contracts/ci-workflow.md)대로 만든다: 트리거·권한·`concurrency`·`timeout-minutes: 20`, `postgres:15` 서비스(health check), 작업 환경 변수([contracts/test-environment.md](contracts/test-environment.md)의 CI 값), 단계 1~10. `workflow-check.yml`은 건드리지 않는다
- [ ] T021 [US1] 로컬에서 CI와 같은 순서로 [quickstart.md 5절](quickstart.md#5-전체-품질-게이트ci와-같은-순서)을 실행한다(`make test`는 DB 지정·필수 조건). 완료 조건: 모두 종료 코드 0, `make dist` 뒤 추적 파일 변경 없음. YAML 문법은 `node -e`나 `python3 -c 'import yaml'` 등 이미 있는 도구로 확인하고, 없으면 CI 실행으로 확인한다고 적는다. 커밋한다
- [ ] T022 [US1] 사용자에게 작업 브랜치 푸시와 `master` 기준 PR 생성 승인을 받는다. 승인 뒤 올리고 `gh pr checks`로 `CI / checks`·`Workflow wiring` 성공(SC-001, SC-008), `gh run view --log`의 `--- SKIP` 0건(SC-003)을 확인해 verification.md에 적는다. 실패하면 systematic-debugging으로 원인을 찾는다
- [ ] T023 [US1] 사용자 승인 뒤 확인용 브랜치 `ci-check/004`와 작업 브랜치 기준 초안 PR로 깨뜨린 변경 3종(서버 테스트 단언, 웹앱 jest 테스트, `server/`의 쓰지 않는 함수)을 하나씩 `--force-with-lease`로 올려 각 실행이 예상 단계에서 실패하는지 확인한다([research.md R11](research.md#r11-일부러-깨뜨린-변경으로-ci-실패-확인sc-002)). 깨뜨린 테스트 두 종은 eslint·tsc·golangci-lint를 통과하는 형태로 쓴다. 올리기 전에 로컬에서 `make check-style`이 통과하고 해당 테스트만 실패하는지 확인해, 실패가 Check style 단계에서 먼저 나지 않게 한다. CI의 `concurrency`가 같은 ref의 진행 중 실행을 취소하므로, 각 실행이 끝나 결론이 `failure`로 확정된 것을 `gh run watch`·`gh run view`로 본 뒤에 다음 변경을 올린다. 결론이 `cancelled`면 확인으로 치지 않고 다시 실행한다. 확인 뒤 초안 PR을 닫고 원격·로컬 확인용 브랜치를 지운다. 실행 ID와 실패 단계를 verification.md에 적는다(SC-002)

**Checkpoint**: US1 완료

---

## Phase 6: User Story 4 - 다음 작업자가 기준선을 보고 새 실패를 구분한다 (Priority: P3)

**Goal**: 구현 규율 문서에 0-4 기준선(FR-010)

**Independent Test**: [quickstart.md 9절](quickstart.md#9-기준선-문서sc-007) grep 0건, 표의 명령을 실행하면 같은 결과

- [ ] T024 [US4] `.specify/implementation-discipline.md`의 "이 프로젝트의 검증 수단"을 갱신한다: "서버 저장소 계층" 행을 quickstart 4절 명령과 CI 자동 실행 안내로, "서버 lint" 행에 v2.15.0·`config verify`를, 0-4 기준선 표(`data-model.md`의 `기준선` 기록 항목: 측정일·대상 커밋, 명령별 종료 코드·결과, lint 판·위반 수·끈 위반, PostgreSQL 판)를 더한다. "0-4에서 만든다", "아직 측정하지 않았다", "아직 테스트가 없으므로" 같은 미래형·미측정 문장을 바꾸고 이전 기준선 표는 이력으로 둔다. 완료 조건: quickstart 9절 grep 0건, `check-workflow-wiring` 통과
- [ ] T025 [P] [US4] `spec-docs/recognition/HANDOFF.md`의 0-4 행과 `spec-docs/recognition/03-roadmap.md`의 0-4를 완료로 바꾸고 CI·저장소 테스트 실행 방법을 한 줄로 안내한다. T024와 함께 커밋한다

**Checkpoint**: 모든 스토리 완료

---

## Phase 7: Polish & 검증

- [ ] T026 requesting-code-review로 독립 리뷰 서브에이전트에 `master...HEAD` diff, spec·plan·contracts를 주고 명세 준수(FR-004 건너뜀 방지, FR-009 동작 불변, FR-011 권한·SHA)와 테스트 품질을 검토받는다. receiving-code-review로 Critical·Important를 검증해 고치고 검사를 다시 돌린다. 결과를 verification.md에 적는다
- [ ] T027 verification-before-completion: [quickstart.md](quickstart.md) 1~9절을 다시 실행하고 SC-001~SC-008별 결과 표를 verification.md에 적는다. SC-006은 quickstart 6절 diff로 비테스트 변경이 lint 수정뿐인지 근거를 적는다. 실행하지 않은 항목은 미검증으로 적는다
- [ ] T028 speckit-converge로 spec·plan·tasks와 구현의 차이를 확인한다. 남은 일은 새 태스크로 돌린다
- [ ] T029 finishing-a-development-branch: 사용자 결정에 따라 `master`에 `--ff-only`로 반영(또는 PR rebase merge)하고, 승인 뒤 푸시한다. 푸시로 시작된 `master`의 `CI` 실행 결과(`gh run list --branch master --workflow CI`)가 성공인지 확인해 verification.md에 적는다(FR-001의 `master` 반영 트리거). 그다음 worktree를 정리한다

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → (Phase 3, Phase 4) → Phase 5 → Phase 6 → Phase 7
- T004 → T005(설정을 바로잡은 뒤 위반을 잰다). T006 → T007 → T008(옮긴 뒤 RED, 그다음 조건 추가)
- US2와 US3은 서로 독립이다. 둘 다 T008의 도우미에 기댄다
- US1의 CI 초록(T022)은 lint 0건(T005)과 US2·US3 테스트 통과에 기댄다. `ci.yml` 작성(T020)은 Phase 2 뒤 언제든 할 수 있다
- US4는 T022·T023의 CI 결과까지 측정이 끝난 뒤에 쓴다
- 결함이 나오면 Phase 3·4를 멈추고 `master` 국소 수정 → 이 브랜치 rebase → 해당 태스크부터 다시

## Parallel Example: User Story 2

```text
T010 badge_store_test.go
T011 ownership_store_test.go
T012 subscription_store_test.go
T013 system_test.go
```

서로 다른 파일이고 공용 도우미만 읽으므로 동시에 쓸 수 있다. T014는 넷이 끝난 뒤 한 번 실행한다. US3(T015~T018)도 US2와 동시에 진행할 수 있다.

## Implementation Strategy

1. **MVP**: Phase 1·2 → US2 → US1. 저장소 테스트와 이를 건너뛰지 않는 CI가 0-4의 핵심이다
2. **증분**: US3(KV 이전)을 더하고 CI에서 함께 돈다
3. **마무리**: US4 기준선 문서, 리뷰, 검증, converge, ff-only 반영
4. 원격 푸시(T022, T023, T029)는 각각 사용자 승인을 받는다
