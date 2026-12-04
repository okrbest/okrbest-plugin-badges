# Verification: 검증 환경(로드맵 0-4)

## 분류와 실행 방식

- 분류: 전체 결합 흐름(새 CI·테스트·lint 설정). 구현은 기존 spec·plan·tasks의 재개로 진행했다.
- 시작 커밋: `f89b649`(`master` `3d1c68c` 위의 명세·계획·태스크 커밋 4개).
- 격리: `.worktrees/004-verification-env`(git worktree, `.worktrees/`는 무시 대상 확인). 0-3에서 네이티브 worktree 도구가 메인 체크아웃의 git 작업을 막은 적이 있어 계획대로 git worktree를 썼다.
- 실행 스킬: using-git-worktrees, executing-plans(같은 패키지 파일이 이어져 순차 실행), test-driven-development, requesting-code-review·receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch.
- 테스트 DB: 임시 Docker 컨테이너 `postgres:15`(PostgreSQL 15.19). 로컬 Mattermost DB가 5432를 쓰고 있어 다른 포트에 띄웠고 로컬 DB는 쓰지 않았다. DSN은 quickstart의 CI 예시와 같은 계정·DB 이름(포트만 다름)이다.

## 기준선(T003, 2026-12-04, 커밋 `f89b649`)

도구: Go 1.26.10, Node 24.13.1, golangci-lint 2.15.0.

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `golangci-lint config verify` | 3 | 거부: `goimports.local-prefixes`가 문자열(배열이어야 함), `linters.disable-all`, `issues.exclude-dirs`·`exclude-rules`는 v2에 없는 키 |
| `golangci-lint run ./server/...` | 1 | 2건: `server/sqlstore/migrate.go:51` errcheck(`defer engine.Close()`), `server/store.go:14` unused(`errBadgeNotFound`). 설정 일부가 무시된 상태의 결과다 |
| `go test -v -race ./server/...`(DB 없음) | 0 | PASS 2(`TestManifestID`, `TestPluginPathMatchesManifest`), SKIP 1(`TestInsertAndUpdateTypeStoresPermissionSchemes`) |
| `go test -v -race ./server/...`(DB 있음) | 0 | PASS 3, SKIP 0 |
| `npm run lint` | 0 | 통과 |
| `npm run check-types` | 0 | 통과 |
| `npm test` | 0 | 1 suite, 1 test 통과 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.2.2.tar.gz`, 추적 파일 변경 없음 |
| `node .specify/scripts/check-workflow-wiring.mjs` | 0 | 통과 |

참고: `server/sqlstore`에는 DB가 필요 없는 테스트가 없다. DB 없이 실행하면 이 패키지의 테스트는 모두 SKIP이고, DB와 무관한 테스트는 `server` 패키지의 두 개다.

## Phase 2: lint 설정과 테스트 도우미

### T004 `.golangci.yml` v2 형식

- 바꾼 것: `linters.disable-all` → `linters.default: none`, `issues.exclude-dirs`·`exclude-rules` → `linters.exclusions.paths`·`rules`(경로·linter 그대로), goimports `local-prefixes` → `[github.com/larkox/mattermost-plugin-badges]`. 활성 linter 12개와 제외 의미는 그대로다.
- `golangci-lint config verify`: 종료 코드 0(기준선 3).
- 바로잡은 설정으로 잰 위반(`--max-same-issues 0 --max-issues-per-linter 0`): 13건. goimports 11(`server/api.go`, `command.go`, `store.go`, `suggestions.go`, `utils.go`, `sqlstore/badge_store.go`, `kv_migration.go`, `ownership_store.go`, `subscription_store.go`, `type_store.go`, `type_store_test.go`), errcheck 1(`sqlstore/migrate.go`), unused 1(`store.go`). 기본 출력은 linter당 3건으로 잘려 5건만 보인다.

### T005 위반 수정(RED: lint 종료 코드 1 → GREEN: 0)

- goimports 11건: `golangci-lint fmt ./server/...`. 모듈 내부 import를 별도 묶음으로 옮긴 것뿐이다.
- `server/sqlstore/migrate.go`: `defer engine.Close()` → `defer func() { _ = engine.Close() }()`와 주석. 원래도 닫기 오류는 버려졌으므로 동작이 같다.
- `server/store.go`: 참조가 없는 `errBadgeNotFound` 삭제(`grep` 결과 정의 1곳뿐).
- import 줄 외 변경 줄은 위 두 곳뿐임을 `git diff -U0`로 확인했다.
- 끈 위반: 없음(`//nolint`, 새 exclusions 없음).
- 결과: `golangci-lint run ./server/...` 0 issues(종료 코드 0), `go vet` 0, DB 지정 `go test -race ./server/...` 통과.

### T006~T008 테스트 도우미와 DB 필수 조건

- T006: `testDSNEnv`·`newTestStore`를 `server/sqlstore/helpers_test.go`로 옮겼다. DB 없음 SKIP 1·종료 코드 0, DB 있음 PASS 1로 기준선과 같다.
- T007 RED: DSN 없이 `BADGES_TEST_REQUIRE_DB=true go test -count=1 -v ./server/sqlstore/...` → `--- SKIP`, 종료 코드 0. 필수 조건이 아직 없음을 확인했다.
- T008 GREEN: `BADGES_TEST_REQUIRE_DB`가 정확히 `true`이고 DSN이 비면 `t.Fatalf`.
  - quickstart 2절(두 변수 없음): SKIP 1, 종료 코드 0
  - quickstart 3절(필수 조건, DSN 없음): `--- FAIL`(메시지 "BADGES_TEST_POSTGRES_DSN is not set and BADGES_TEST_REQUIRE_DB=true"), SKIP 0, 종료 코드 1
  - DSN 있음 + 필수 조건: PASS 1

## Phase 3: 대표 저장소 테스트(US2)

| 태스크 | 테스트 | 흐름 | RED 확인(단언을 틀리게 바꿈 → 결과) |
|---|---|---|---|
| T010 | `TestBadgeLifecycle`(`badge_store_test.go`) | 유형 생성 → `InsertBadge`(`rel_url`, `multiple=true`) → `GetBadge`·`GetBadgesByType` 전체 필드 일치 → `UpdateBadge`(이름·설명·이미지·`emoji`·`multiple=false`) → 일치 → `DeleteBadge` → 조회 오류, 유형별 조회 비어 있음 | 삭제 뒤 조회를 `NoError`로 → FAIL("Received unexpected error") |
| T011 | `TestOwnershipGrantAndRevokeByGrantTime`(`ownership_store_test.go`) | `multiple` 배지에 사유 있는 부여 → `IsOwned` 참·다른 사용자 거짓 → 사유 NULL인 두 번째 부여 → 사용자별·배지별 조회가 최신순 두 행(사유·`granted_at` 포함 전체 일치) → 첫 부여 시각으로 `DeleteOwnershipEntry` → 두 번째 행만 남고 `IsOwned` 참 | 남은 행 기대값을 첫 부여로 → FAIL("Not equal") |
| T012 | `TestSubscriptionAddQueryDelete`(`subscription_store_test.go`) | 유형 A·채널 1/2, 유형 B·채널 1 구독 → 유형별·채널별 조회 → (A, 1) 삭제 → A는 채널 2만, 채널 1은 B만 | 삭제 뒤 기대값을 두 채널로 → FAIL("elements differ") |
| T013 | `TestSystemValueSetGetOverwrite`(`system_test.go`) | 없는 키 `""` → 저장 → 조회 → 덮어쓰기 → 새 값, 행 1개 | 덮어쓴 값 기대를 `first`로 → FAIL("Not equal") |

- 처음 실행에서 네 테스트 모두 통과했다. 대상 코드가 이미 있으므로 RED는 위처럼 단언을 바꿔 확인하고 되돌렸다(되돌린 뒤 `ok`).
- 저장소 결함: 발견하지 않았다.
- T014(quickstart 4절, `-race`, `BADGES_TEST_REQUIRE_DB=true`): 종료 코드 0, PASS 5(유형·배지·부여·구독·시스템 값), SKIP 0. 남은 `badgestest_%` 스키마 0개. `golangci-lint run ./server/...` 0 issues.

## Phase 4: KV 이전 테스트(US3)

`server/sqlstore/kv_migration_test.go`. 가짜 KV는 `plugintest.API`의 `KVGet` 네 키에 예전 판이 저장하던 모양(`badgesmodel.BadgeTypeDefinition`, `Badge`, `OwnershipList`, `Subscription`)의 JSON을 돌려준다.

| 태스크 | 테스트 | 확인하는 것(SC-004 시나리오) |
|---|---|---|
| T015 | `TestMigrateFromKVCopiesAllData` | 이전 결과·완료 표시. 유형(이름·프레임·생성자, `can_grant`의 `Everyone`, `can_create`의 `AllowList`), 배지 2개 전체 필드, 부여 2행(새 id·서로 다름, 빈 사유는 NULL, 사유 보존, `granted_at`은 `Time`의 밀리초 `1_700_000_000_123`·`1_700_000_500_456`), 구독 1행, `KVMigrationDone`=`"true"`, 네 테이블 행 수 1·2·2·1, `KVGet` 네 번 호출 |
| T016 | `TestMigrateFromKVSkipsWhenAlreadyDone` | 재실행. 완료 뒤 새 mock으로 다시 실행하면 `KVGet` 호출 없음, 행 수 그대로 |
| T017 | `TestMigrateFromKVWithEmptyKV` | 빈 KV. 네 키 모두 `nil`이면 오류 없음, 완료 표시, 행 0 |

T018 RED 확인(바꾼 뒤 FAIL, 되돌린 뒤 통과):

- 0-3 결함 재현: `migrateTypes`가 권한 정보를 `[]byte`로 넘기게 잠시 바꾸면 `TestMigrateFromKVCopiesAllData`가 실패한다(analyze C1). 실패 위치는 105행 `require.NoError(t, s.MigrateFromKV(api))`다(리뷰 지적으로 다시 실행해 정정. 처음 기록한 `GetType`은 틀렸다). 유형 삽입이 실패하면 PostgreSQL 트랜잭션이 중단 상태가 되어, 뒤이은 배지·부여·구독 삽입이 모두 `pq: current transaction is aborted, commands ignored until end of transaction block (25P02)`로 실패하고 이전 전체가 오류로 끝난다. 아래 "위험"이 실제로 일어남을 이 재현에서 확인했다.
- 재실행: `AssertNotCalled`를 `AssertCalled`로 → FAIL("Should have called with given arguments"). 첫 시도는 `mock` import가 안 쓰이게 되어 빌드 실패였으므로 확인으로 치지 않고 다시 했다.
- 빈 KV: 유형 행 기대를 1로 → FAIL("Not equal").
- 빈 사유: `require.Nil(newest.Reason)`을 `NotNil`로 → FAIL("Expected value not to be nil").

결과: DB 지정·`-race`·필수 조건으로 `server/sqlstore` PASS 8(유형 1, 대표 4, KV 3), SKIP 0. 남은 임시 스키마 0개. `go vet`·golangci-lint 0 issues. 저장소 결함은 발견하지 않았다.

판단: `plugintest`가 `testify/mock`을 쓰므로 `go mod tidy`가 `go.mod`에서 `github.com/stretchr/objx v0.8.0 // indirect`를 더하고 `github.com/stretchr/testify v1.12.1`을 직접 의존으로 옮겼다. 판 변경은 없고 `go.sum`은 바뀌지 않았다. `go.mod`는 원본 동기화의 보호 경로이므로 동기화 때 이 두 줄을 유지한다.

한계(검증하지 않음):

- 완료 표시를 지운 뒤 다시 이전하면 부여 행이 새 id로 중복된다. 지원 경로가 아니다.
- 형식이 틀린 KV JSON과 삽입 실패는 다루지 않았다(실제로 옮길 KV 데이터가 없음, 0-2 결정).
- 위험: 이전은 한 트랜잭션 안에서 실행되는데, PostgreSQL에서는 문장 하나가 실패하면 트랜잭션 전체가 중단 상태가 된다. 코드는 삽입 실패를 건너뛰고 계속하지만, 그 뒤 문장과 커밋이 실패해 이전 전체가 되돌려질 수 있다.

## Phase 5: CI(US1)

### T019 Actions SHA

`gh api repos/<repo>/git/ref/tags/<tag>`(주석 태그면 태그 객체를 한 번 더 따라감)로 확인했다. 네 개 모두 research.md R2와 같다.

| Action | 판 | 커밋 |
|---|---|---|
| `actions/checkout` | v7.0.1 | `3d3c42e5aac5ba805825da76410c181273ba90b1` |
| `actions/setup-go` | v7.1.0 | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| `actions/setup-node` | v7.2.0 | `8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce` |
| `golangci/golangci-lint-action` | v9.3.0 | `ba0d7d2ec06a0ea1cb5fa41b2e4a3ab91d21278a`(`action.yml`에 `install-only` 입력 있음) |

### T020~T021 `ci.yml`과 로컬 실행

- `.github/workflows/ci.yml`: contracts/ci-workflow.md의 트리거·권한·`concurrency`·20분 제한·`postgres:15` 서비스·환경 변수·단계 10개. 비밀값 없음. `workflow-check.yml`은 바꾸지 않았다.
- YAML 문법: `python3`의 `yaml.safe_load`로 읽힘, 단계 10개 확인. actionlint는 설치되어 있지 않아 실행하지 않았다(Actions 문법은 CI 실행으로 확인).
- 로컬에서 CI 순서대로 실행(테스트 DB 지정, `BADGES_TEST_REQUIRE_DB=true`):

| 단계 | 종료 코드 | 결과 |
|---|---|---|
| `golangci-lint config verify` | 0 | |
| `npm ci --ignore-scripts --legacy-peer-deps` → `touch webapp/node_modules` | 0 | |
| `go vet ./server/... ./badgesmodel/...` | 0 | |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test` | 0 | Go PASS 10(`server` 2, `server/sqlstore` 8), SKIP 0. jest 1 통과 |
| `make dist` | 0 | 추적 파일 변경 없음(새 `ci.yml` 외) |
| `check-workflow-wiring.mjs` | 0 | |

### T022 PR CI(SC-001, SC-003, SC-008)

사용자 승인(2026-12-04) 뒤 작업 브랜치를 올리고 PR #3(`master` 기준)을 열었다.

- CI 실행 `47253823709`(커밋 `e2048c8`, pull_request): success, 5분 19초. 단계 10개 모두 성공.
- 실행 기록: golangci-lint 2.15.0 `0 issues`, Go `--- PASS` 10개·`--- SKIP` 0개, jest `1 passed`, `make dist` 배포판 생성.
- `gh pr checks 3`: `checks` pass, `Workflow wiring` pass.

### T023 깨뜨린 변경으로 CI 실패 확인(SC-002)

사용자 승인 뒤 확인용 브랜치 `ci-check/004`와 초안 PR #4(기준 `004-verification-env`)를 썼다. 각 변경은 `e2048c8` 위의 단일 커밋이고, 로컬에서 `make check-style`이 통과하는지(1·2) 먼저 봤다. 앞 실행의 결론이 확정된 뒤 다음 변경을 `--force-with-lease`로 올렸다.

| 변경 | 커밋 | CI 실행 | 결론 | 실패 단계 | 근거 |
|---|---|---|---|---|---|
| 서버 테스트(`server/sqlstore/cicheck_test.go`, 틀린 기대값) | `6a12c51` | `47255580685` | failure | Test | `--- FAIL: TestCICheckDeliberateServerFailure` |
| 웹앱 테스트(`webapp/src/cicheck.test.ts`, `expect(1 + 1).toBe(3)`) | `83ca5f9` | `47256103962` | failure | Test | Go 테스트는 모두 PASS, jest `✕ fails on purpose` |
| lint(`server/cicheck.go`, 쓰지 않는 함수) | `ab99aa9` | `47257273333` | failure | Check style | `func ciCheckUnused is unused (unused)` |

취소된 실행은 없다. 확인 뒤 PR #4를 닫고 원격·로컬 `ci-check/004`를 지웠다. 깨뜨린 커밋은 `master`와 작업 브랜치에 없다.

## Phase 6: 기준선·인계 문서(US4)

- T024 `.specify/implementation-discipline.md`: 검증 수단 표의 "서버 저장소 계층" 행을 실제 명령(quickstart 4절)과 컨테이너 예시로 바꾸고, "서버 lint" 행에 v2.15.0과 `config verify`를, "CI" 행을 더했다. 0-4 기준선 표(측정일·커밋·도구 판·명령별 종료 코드와 결과·CI 실행)를 더하고, 미래형·미측정 문장 3개를 고쳤다. 이전 기준선 표는 이력으로 남겼다.
  - quickstart 9절 grep(`0-4에서 만든다`, `아직 측정하지 않았다`): 0건(종료 코드 1). "아직 테스트가 없으므로"도 0건.
  - `check-workflow-wiring.mjs`: 통과.
- T025: `spec-docs/recognition/HANDOFF.md`의 0-4 행과 머리말, `03-roadmap.md`의 0-4를 완료로 바꿨다. 0-4 행의 "KV 이전 경로 전용 테스트는 아직 없다" 등 0-3 출발점 문장은 지웠다.

## Phase 7: 리뷰와 검증

### T026 독립 리뷰

requesting-code-review로 독립 리뷰 서브에이전트(모델 opus)에 `3d1c68c..a99de93` diff와 spec·plan·contracts·tasks·verification·ledger의 판단을 주고 검토받았다. 리뷰어는 읽기 전용으로 DB 필수 조건과 DB 없음 실행, lint, vet을 직접 돌렸다. 판정은 "Ready to merge: Yes", Critical·Important 0건, Minor 7건이었다.

receiving-code-review로 지적마다 재현하고, 사용자가 받는 영향으로 등급을 다시 매겼다.

| # | 지적 | 재현 | 다시 매긴 등급 | 처리 |
|---|---|---|---|---|
| 1 | `BADGES_TEST_REQUIRE_DB`가 `TRUE`·`1`이면 필수 조건이 꺼져 CI가 건너뛴 채 통과할 수 있다 | `TRUE`·`1`·`yes`로 DSN 없이 실행 → SKIP 8, 종료 코드 0 | Important(FR-004 반목표) | `helpers_test.go`가 `true`·`false`·빈 값 외에는 실패한다. RED(위 재현) → GREEN: 세 값 모두 SKIP 0·종료 코드 1, 빈 값·`false`는 SKIP 8, `true`+DSN 없음은 종료 코드 1, DB 지정 PASS 10. contracts/test-environment.md·research R6 갱신 |
| 2 | `concurrency`가 `master` 푸시 실행도 취소해 빠른 연속 반영 때 커밋 결과가 비는 경우가 생긴다 | 설정 확인 | Important(FR-001 "`master` 반영마다") | `cancel-in-progress: ${{ github.event_name == 'pull_request' }}`. contracts/ci-workflow.md 갱신. 확인은 아래 CI 실행과 T029의 `master` 실행으로 한다 |
| 3 | 배지 삭제 뒤 `require.Error`가 어떤 오류든 받는다 | - | Minor | 미반영(Deferred minors) |
| 4 | T018 기록의 실패 위치가 틀렸을 수 있다 | 다시 실행 → 실패는 105행 `MigrateFromKV`, 뒤이은 삽입은 모두 `25P02` | Important(constitution IV 증거 정확성) | Phase 4 기록 정정 |
| 5 | 삽입 실패 시 트랜잭션 중단 위험이 추적되지 않는다 | 4의 재현에서 실제로 일어남을 확인 | Important(추적되지 않는 실제 결함) | FR-009에 따라 0-4에서 코드는 고치지 않고 `HANDOFF.md`에 후속 과제로 등록 |
| 6 | 구현 규율 문서 "빌드" 행의 "서버 바이너리 3종"이 실제(5종)와 다르다 | 확인 | Minor | 미반영(Deferred minors) |
| 7 | golangci-lint가 `badgesmodel/`을 검사하지 않는다(Makefile) | 확인 | Minor | 미반영. Makefile은 이번 범위에서 바꾸지 않는다(FR-002) |

리뷰어가 판단하지 않은 항목(PR CI 실행, SHA와 태그 일치)은 T019·T022·T023에서 이미 GitHub API·실행 기록으로 확인했다.

### T027 완료 전 검증(커밋 `a419629`, 2026-12-04)

quickstart를 최신 커밋에서 다시 실행했다(테스트 DB: 임시 `postgres:15` 컨테이너).

| 절 | 명령 | 결과 |
|---|---|---|
| 1 | `golangci-lint config verify`, `run ./server/...`, `grep -rn nolint` | 0, 0 issues, `nolint` 0건 |
| 2 | DB 없음 `go test -v ./server/sqlstore/...` | 종료 코드 0, SKIP 8 |
| 3 | DB 없음 + `BADGES_TEST_REQUIRE_DB=true` | 종료 코드 1, FAIL 8, SKIP 0 |
| 4 | DB 지정 + 필수 조건 + `-race` | 종료 코드 0, PASS 8, SKIP 0, 남은 임시 스키마 0 |
| 5 | `go vet` → `make check-style` → `make test`(DB 필수) → `make dist` | 모두 0. Go PASS 10·SKIP 0, jest 1 통과, 추적 파일 변경 없음 |
| 6 | `git diff master...HEAD`(비테스트 소스) | 11개 파일. import 묶음 외 변경은 `migrate.go`의 `engine.Close` 처리와 `store.go`의 쓰지 않는 변수 삭제뿐 |
| 7 | `check-workflow-wiring.mjs`, `workflow-check.yml` diff | 통과, 변경 없음 |
| 8 | CI | PR #3 최종 커밋 실행 `47260558203` success, `--- SKIP` 0, `--- PASS` 10. `Workflow wiring` pass. 깨뜨린 변경 3종은 T023 |
| 9 | 미래형 문장 grep | 0건 |

| SC | 결과 | 근거 |
|---|---|---|
| SC-001 CI 7가지 검사 성공 | 통과 | 실행 `47253823709`, `47260558203` success(단계 10개 성공) |
| SC-002 깨뜨린 변경 3종 실패 | 통과 | T023 실행 3개 failure(Test, Test, Check style), 반영 안 함 |
| SC-003 CI 건너뜀 0, 필수 조건에서 DB 없으면 실패 | 통과 | CI 기록 `--- SKIP` 0, quickstart 3절 종료 코드 1. 필수 조건 값 오타도 실패한다(리뷰 1) |
| SC-004 5개 영역 + KV 4시나리오 | 통과 | 유형·배지·부여·구독·시스템 값 PASS. KV: 이전 결과·완료 표시(`TestMigrateFromKVCopiesAllData`), 재실행(`...SkipsWhenAlreadyDone`), 빈 KV(`...WithEmptyKV`) |
| SC-005 lint 0, 끈 위반 기록 | 통과 | 0 issues, 끈 위반 없음 |
| SC-006 동작 변경 0 | 통과 | quickstart 6절. `badgesmodel/`·`webapp/src/` 변경 없음 |
| SC-007 기준선 기록 | 통과 | `.specify/implementation-discipline.md` 0-4 기준선 표 |
| SC-008 구성 검사 | 통과 | 로컬과 CI 모두 통과 |

미검증: `master` 푸시 때의 CI 실행(FR-001의 `master` 트리거, 리뷰 2의 취소 규칙 변경)은 반영 뒤 T029에서 확인한다.

### T028 converge

speckit-converge(읽기 전용 판정): Converged. FR 11·SC 8·수용 시나리오 11·계획 결정 11·constitution 9개를 확인했다. 차이 0건이라 tasks.md에 Convergence 단계를 더하지 않았다. 남은 `master` 푸시 CI 확인은 T029에 있다.

### T029 마무리

- 사용자 결정(2026-12-04): 로컬 `git merge --ff-only`로 `master`에 반영하고 push한다.
- 반영 직전 작업 트리에서 `make test`(DB 필수): 종료 코드 0, PASS 10, SKIP 0. `master`(`3d1c68c`)는 origin과 같고 이 브랜치의 조상이라 fast-forward가 가능하다.
- `master`에는 직접 커밋하지 않으므로, 반영 뒤 `master` 푸시로 실행되는 CI 결과(FR-001의 `master` 트리거, 리뷰 2의 취소 규칙 변경)는 PR #3 코멘트에 기록한다.
