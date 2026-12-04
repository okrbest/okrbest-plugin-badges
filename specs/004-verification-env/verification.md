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
