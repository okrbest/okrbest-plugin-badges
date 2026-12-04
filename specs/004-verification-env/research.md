# Research: 검증 환경(로드맵 0-4)

입력: [spec.md](spec.md), 승인한 설계(`docs/superpowers/specs/2026-12-04-verification-env-design.md`, 추적하지 않는 임시 문서). 조사일 2026-12-04.

## R1. CI 구성: 자체 워크플로, 작업 하나

- **결정**: `.github/workflows/ci.yml`을 새로 만들고 작업 `checks` 하나에서 7가지 검사를 차례로 실행한다. 트리거는 `pull_request`(기준 브랜치 제한 없음)와 `push`(`master`). 기존 `workflow-check.yml`은 고치지 않는다.
- **근거**: Makefile 대상(`check-style`·`test`·`dist`)이 서버와 웹앱을 함께 돌므로 작업을 나누면 Go·Node 준비를 여러 번 하고 같은 대상을 중복 실행한다. 검사별 실패 위치는 단계(step) 이름으로 구분된다.
- **대안**: Mattermost 공용 plugin-ci 재사용 워크플로(todo 플러그인 방식)는 PostgreSQL 서비스를 띄울 수 없어 저장소 테스트가 건너뛰어진다(설계의 반목표). Makefile에서 docker compose를 부르는 방식은 Makefile을 바꿔야 하고 러너의 서비스 기능을 두고 한 겹을 더한다.

## R2. Actions 판 고정

| Action | 판 | 커밋 SHA |
|---|---|---|
| `actions/checkout` | v7.0.1 | `3d3c42e5aac5ba805825da76410c181273ba90b1`(기존 워크플로와 같음) |
| `actions/setup-go` | v7.1.0 | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| `actions/setup-node` | v7.2.0 | `8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce` |
| `golangci/golangci-lint-action` | v9.3.0 | `ba0d7d2ec06a0ea1cb5fa41b2e4a3ab91d21278a` |

- **결정**: 위 SHA로 고정하고 줄 끝 주석에 판을 적는다(기존 워크플로 형식). `permissions: contents: read`, checkout에 `persist-credentials: false`.
- **근거**: FR-011. 구현 시점에 SHA가 각 판의 태그를 가리키는지 `gh api repos/<owner>/<repo>/git/ref/tags/<tag>`로 다시 확인한다.

## R3. golangci-lint 설치

- **결정**: `golangci/golangci-lint-action`을 `version: v2.15.0`, `install-only: true`로 써서 바이너리만 PATH에 올리고, 실제 실행은 `make check-style`이 한다. 설치 뒤 `golangci-lint --version`과 `golangci-lint config verify`를 별도 단계로 실행한다.
- **근거**: constitution III는 품질 게이트를 Makefile로 통일한다. Makefile은 PATH에서 `golangci-lint`를 찾는다. 로컬 기준 판(2.15.0)과 CI 판을 같게 둔다.
- **대안**: action이 직접 lint를 실행하면 Makefile과 실행 인자가 갈라진다. `go install`은 매번 빌드해 느리다. 공식 설치 스크립트를 `curl | sh`로 받는 방식은 판·무결성 고정이 약하다.

## R4. `.golangci.yml`을 v2 형식으로 바로잡기

`golangci-lint config verify`(2.15.0)가 지금 설정을 거부한다. 거부된 키는 무시되므로 지금의 "2건"은 의도한 규칙 묶음의 결과가 아니다.

| 지금 | 문제 | 바꿀 형식 |
|---|---|---|
| `formatters.settings.goimports.local-prefixes: github.com/mattermost/mattermost-starter-template` | 배열이어야 하고, 템플릿 모듈 경로다 | `local-prefixes: [github.com/larkox/mattermost-plugin-badges]` |
| `linters.disable-all: true` | v2에 없는 키 | `linters.default: none` |
| `issues.exclude-dirs` | v2에 없는 키 | `linters.exclusions.paths`(`webapp/node_modules`는 `./server/...` 밖이라 빼도 결과가 같다. 그대로 옮긴다) |
| `issues.exclude-rules` | v2에 없는 키 | `linters.exclusions.rules`(경로·linter 그대로) |

- **결정**: 위처럼 옮긴 뒤 `config verify`가 통과해야 한다. 활성 linter 목록과 제외 규칙의 의미는 바꾸지 않는다. 바로잡은 설정으로 다시 잰 위반을 기준선으로 삼아 동작 변경 없이 고친다(FR-008).
- **기존 위반 2건**(2026-12-04, 설정 일부 무시 상태):
  - `server/sqlstore/migrate.go:51` `defer engine.Close()` 반환값 무시(errcheck): 닫기 오류를 무시하는 의도를 드러내는 형태(예: 반환값을 버리는 익명 함수)로 바꾼다. 마이그레이션 결과는 바뀌지 않는다.
  - `server/store.go:14` 쓰지 않는 `errBadgeNotFound`(unused): 참조가 없으므로 지운다.
- **끄는 방법**: 동작을 바꿔야만 고칠 수 있는 위반은 해당 줄에 `//nolint:<linter> // <이유>`를 달고, 위치와 이유를 verification.md에 적는다. 파일 단위 제외가 필요하면 `linters.exclusions.rules`에 경로 규칙을 더하고 같은 방식으로 기록한다.
- **위험**: goimports local-prefix가 바뀌면 import 묶음 순서 위반이 새로 나올 수 있다. `golangci-lint fmt`(또는 `goimports -local`)로 고치며 이는 동작 변경이 아니다.

## R5. PostgreSQL 서비스와 DSN

- **결정**: 서비스 컨테이너 `postgres:15`, 고정 테스트 계정(`POSTGRES_USER=badges`, `POSTGRES_PASSWORD=badges`, `POSTGRES_DB=badges_test`), 포트 5432 매핑, `pg_isready` health check. 작업 환경 변수 `BADGES_TEST_POSTGRES_DSN=postgres://badges:badges@localhost:5432/badges_test?sslmode=disable`.
- **근거**: 호스트 DB가 PostgreSQL 15(로컬 서버 15.19)다. 이 계정은 CI 컨테이너 안에서만 존재하는 일회용 값이라 비밀값이 아니다(FR-003). `binary_parameters=yes`와 `search_path`는 테스트 도우미가 덧붙이므로 DSN에 넣지 않는다.
- **대안**: 판을 지정하지 않은 `postgres` 이미지는 판이 바뀌면 결과가 흔들린다. 16 이상은 호스트와 다르다.

## R6. 데이터베이스 필수 조건

- **결정**: 환경 변수 `BADGES_TEST_REQUIRE_DB`가 `true`이면 `BADGES_TEST_POSTGRES_DSN`이 비어 있을 때 `t.Skip` 대신 `t.Fatalf`로 실패한다. CI 작업 환경에서 켠다. `true`·`false`·빈 값이 아니면 오타로 보고 실패한다(리뷰 반영).
- **근거**: FR-004, SC-003. 서비스 연결이 빠지거나 변수 이름이 틀려도 CI가 초록이 되는 것을 막는다. CI 기록에서 `--- SKIP` 0건도 함께 확인한다(`make test`가 `go test -v`를 쓰므로 기록에 남는다).
- **대안**: CI에서만 build tag로 DB 테스트를 켜는 방식은 빠진 태그를 같은 이유로 놓친다.

## R7. 테스트 도우미 위치

- **결정**: `newTestStore`와 DSN 상수를 `server/sqlstore/helpers_test.go`(package `sqlstore`)로 옮기고, R6의 필수 조건을 더한다. `type_store_test.go`에는 테스트만 남긴다.
- **근거**: 도우미가 `SQLStore`의 비공개 필드(`db`, `builder`)를 쓰므로 같은 패키지의 테스트 파일이어야 한다. 테스트마다 `badgestest_<id>` 스키마를 만들고 지우는 0-3 방식을 유지하면 패키지 병렬 실행에서도 서로 간섭하지 않는다.
- **주의**: 0-3에서 확인한 대로 `SetMaxOpenConns(1)`을 쓰면 morph의 잠금과 교착한다. 연결 수를 제한하지 않는다.

## R8. KV 이전 테스트의 가짜 API

- **결정**: `plugintest.API`(`github.com/mattermost/mattermost/server/public/plugin/plugintest`, testify mock)로 `KVGet`의 네 키(`types`, `badges`, `ownership`, `subs`)에 JSON을 돌려준다. `MigrateFromKV`가 부르는 플러그인 API는 `KVGet`뿐이다(2026-12-04 코드 확인).
- **시나리오**(FR-007):
  1. 네 키에 데이터 → 이전 → 네 테이블 행과 값, 완료 표시(`KVMigrationDone`=`"true"`) 확인
  2. 1 직후 다시 실행 → `KVGet` 호출 없음(`AssertNotCalled`), 네 테이블 행 수 그대로
  3. 네 키 모두 `nil` → 오류 없이 끝나고 완료 표시가 남음, 행 0개
- **근거**: 완료 표시가 있으면 건너뛰는 것이 코드가 약속한 멱등성이다. 완료 표시를 지운 뒤의 재실행은 지원 경로가 아니며(부여 행이 매번 새 ID를 받아 중복) 한계로만 기록한다. 형식이 틀린 KV와 삽입 실패는 범위 밖이고, 삽입 실패가 PostgreSQL 트랜잭션 전체를 중단시킬 수 있다는 위험을 기록한다.
- **대안**: 실제 Mattermost 서버의 KV에 데이터를 넣는 통합 검사는 CI에서 서버를 띄워야 해서 범위를 넘는다.

## R9. 대표 저장소 테스트의 단언

| 영역 | 흐름 | 결함으로 볼 결과 |
|---|---|---|
| 배지 | `InsertBadge` → `GetBadge`·`GetBadgesByType` → `UpdateBadge` → `GetBadge` → `DeleteBadge` → 조회 실패 | 필드 손실(특히 `multiple`·`image_type`), 삭제 후 조회 성공 |
| 부여 | `InsertOwnership` → `IsOwned`·`GetUserOwnership`·`GetBadgeOwnership` → `multiple` 배지 두 번 부여 → `DeleteOwnershipEntry`(부여 시각 기준) | 회수가 두 행을 모두 지움, 사유 NULL/빈 값 처리 오류 |
| 구독 | `InsertSubscription` → `GetChannelSubscriptionTypes`·`GetTypeSubscriptionChannels` → `DeleteSubscription` | 삭제 뒤에도 조회됨 |
| 시스템 값 | `setSystemValue` → `getSystemValue` → 다시 `setSystemValue` → 덮어쓴 값, 없는 키는 `""` | 덮어쓰기 대신 오류 또는 중복 |
| 유형 | 기존 `TestInsertAndUpdateTypeStoresPermissionSchemes` 유지 | - |

- **결정**: 영역마다 테스트 함수 하나를 두고, 세부 데이터는 구현 중 정한다. 모든 테스트는 `newTestStore`를 쓴다.
- **결함 처리**: 테스트가 위 "결함" 결과를 보이면 0-4 구현을 멈추고 `master`에서 국소 버그 수정(회귀 테스트 → 수정 → 리뷰 → ff-only 반영)을 한 뒤 0-4 브랜치를 rebase해 이어간다(Clarifications, FR-009). 테스트를 결함에 맞춰 느슨하게 하지 않는다.

## R10. 웹앱 의존성 설치

- **결정**: CI는 `cd webapp && npm ci --ignore-scripts --legacy-peer-deps` 뒤 `touch webapp/node_modules`를 실행한다. setup-node의 npm 캐시는 `webapp/package-lock.json`을 키로 쓴다.
- **근거**: Makefile의 `webapp/node_modules` 대상은 `npm install`이라 lockfile을 바꿀 수 있다. `node_modules`의 시각을 `package.json`보다 새로 만들면 Make가 이 대상을 건너뛴다. Makefile은 바꾸지 않는다(FR-002).

## R11. 일부러 깨뜨린 변경으로 CI 실패 확인(SC-002)

- **결정**: 작업 브랜치를 올리고 연 pull request(기준 `master`)와 별도로, 확인용 브랜치(`ci-check/004`)를 작업 브랜치 위에 만들고 작업 브랜치를 기준으로 한 초안 pull request를 연다. 깨뜨린 커밋 세 종류(서버 테스트 실패, 웹앱 테스트 실패, lint 위반)를 각각 작업 브랜치 끝 위의 단일 커밋으로 만들어 차례로 `--force-with-lease`로 올리고, 실행마다 해당 단계에서 실패하는지 확인한다. 확인 뒤 PR을 닫고 확인용 브랜치를 지운다.
- **근거**: `pull_request` 트리거는 기준 브랜치를 제한하지 않으므로 작업 브랜치를 기준으로 한 PR에서도 CI가 돈다. 깨뜨린 커밋이 `master`와 작업 브랜치 이력에 남지 않는다. force push는 확인용 브랜치에만 쓴다(constitution I).
- **승인**: 원격 푸시와 PR 생성은 사용자 승인 뒤에 한다(spec Assumptions).
- **대안**: `workflow_dispatch`는 워크플로가 기본 브랜치에 있어야 실행할 수 있어 반영 전에는 쓸 수 없다. 작업 브랜치에 깨뜨린 커밋을 넣고 되돌리면 이력이 남는다.
