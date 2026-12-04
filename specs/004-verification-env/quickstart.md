# Quickstart: 검증 환경 확인 절차

저장소 루트에서 실행한다. 결과(명령·종료 코드·통과·건너뜀 수)는 `specs/004-verification-env/verification.md`에 기록한다.
서버 주소·DSN·계정은 기록하지 않는다.

## 준비

- Go: `go.mod`의 판(1.26.10). `GOTOOLCHAIN=auto`면 자동으로 받는다.
- Node: `.nvmrc`의 판(`nvm use`). 웹앱 의존성은 `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`.
- golangci-lint v2.15.0이 PATH에 있어야 한다. 없으면 설치는 사용자 동의를 받는다.
- 테스트용 PostgreSQL(선택): 예를 들어 임시 컨테이너 `docker run --rm -d -e POSTGRES_USER=badges -e POSTGRES_PASSWORD=badges -e POSTGRES_DB=badges_test -p 5432:5432 postgres:15`. docker가 없으면 다른 DB(예: 로컬 Mattermost 서버 DB)를 쓸지 먼저 사용자에게 확인한다. 다른 DB를 쓰면 DSN을 실행 시점에 환경 변수로만 넘기고 화면·파일에 출력하지 않는다.

## 1. lint 설정과 위반(SC-005)

```bash
golangci-lint config verify
golangci-lint run ./server/...
```

기대: 둘 다 종료 코드 0. 끈 위반(`//nolint`, `linters.exclusions`)이 있으면 verification.md에 위치와 이유가 모두 있다.

```bash
grep -rn "nolint" server/ badgesmodel/
```

## 2. DB 없이 저장소 테스트(US2 시나리오 2)

```bash
env -u BADGES_TEST_POSTGRES_DSN -u BADGES_TEST_REQUIRE_DB go test -v ./server/sqlstore/...
```

기대: 종료 코드 0. DB 테스트는 `--- SKIP`, DB가 필요 없는 테스트는 실행된다.

## 3. DB 필수 조건에서 DB 없이 실행(SC-003)

```bash
env -u BADGES_TEST_POSTGRES_DSN BADGES_TEST_REQUIRE_DB=true go test -v ./server/sqlstore/...
```

기대: 종료 코드 1. DB 테스트가 `BADGES_TEST_POSTGRES_DSN`이 없다는 메시지로 `--- FAIL`한다. `--- SKIP` 0건.

## 4. DB를 지정해 저장소 테스트(SC-004, US2·US3)

```bash
BADGES_TEST_POSTGRES_DSN='postgres://badges:badges@localhost:5432/badges_test?sslmode=disable' \
BADGES_TEST_REQUIRE_DB=true go test -v -race ./server/sqlstore/...
```

기대: 종료 코드 0, `--- SKIP` 0건. 다음 테스트가 모두 `--- PASS`다.

- 유형(기존), 배지, 부여, 구독, 시스템 값: 5개 영역
- KV 이전: 이전 결과·완료 표시(같은 테스트에서 확인 가능), 완료 후 재실행, 빈 KV

끝난 뒤 남은 임시 스키마가 없는지 확인한다.

```sql
SELECT nspname FROM pg_namespace WHERE nspname LIKE 'badgestest_%';
```

기대: 0행.

## 5. 전체 품질 게이트(CI와 같은 순서)

```bash
go vet ./server/... ./badgesmodel/...
make check-style
BADGES_TEST_POSTGRES_DSN=... BADGES_TEST_REQUIRE_DB=true make test
make dist
git status --short   # make dist의 apply가 생성 파일을 바꾸지 않았는지 확인
```

기대: 모두 종료 코드 0, `git status`에 추적 파일 변경 없음.

## 6. 동작 불변(SC-006)

```bash
git diff --stat master...HEAD -- server/ badgesmodel/ webapp/src/
```

기대: 비테스트 파일의 변경은 lint 수정뿐이다(`server/sqlstore/migrate.go`, `server/store.go`, import 순서 등). 각 변경이 동작을 바꾸지 않는다는 근거를 verification.md에 적는다.

## 7. 워크플로 구성 검사(SC-008)

```bash
node .specify/scripts/check-workflow-wiring.mjs
```

기대: 변경 전과 같이 통과.

## 8. CI 확인(SC-001~SC-003, 원격 푸시는 사용자 승인 뒤)

1. 작업 브랜치를 올리고 `master` 기준 pull request를 연다.
2. `gh pr checks <PR>`에서 `CI / checks`와 `Workflow wiring`이 성공인지 확인한다(SC-001, SC-008).
3. `gh run view <run-id> --log | grep -c -- '--- SKIP'` 결과가 0이다(SC-003).
4. 확인용 브랜치 `ci-check/004`로 깨뜨린 변경 세 가지를 차례로 올린다([research.md R11](research.md#r11-일부러-깨뜨린-변경으로-ci-실패-확인sc-002)).

   | 변경 | 실패해야 할 단계 |
   |---|---|
   | `server/sqlstore`의 테스트에 틀린 단언 하나 | Test(서버) |
   | `webapp/src`에 실패하는 jest 테스트 하나 | Test(웹앱) |
   | `server/`에 쓰지 않는 함수 하나 | Check style(golangci-lint `unused`) |

   - 깨뜨린 테스트는 lint·타입 검사를 통과하는 형태로 쓴다. 올리기 전에 로컬에서 `make check-style`이 통과하는지 본다.
   - 같은 ref의 진행 중 실행은 취소되므로(`concurrency`), 앞 실행의 결론이 `failure`로 확정된 뒤 다음 변경을 올린다. `cancelled`는 확인으로 치지 않는다.

   기대: 세 실행이 모두 실패하고, 실패 위치가 표와 같다. 확인 뒤 초안 PR을 닫고 확인용 브랜치를 지운다. 깨뜨린 커밋은 `master`와 작업 브랜치에 남지 않는다.

## 9. 기준선 문서(SC-007)

```bash
grep -n "0-4에서 만든다\|아직 측정하지 않았다" .specify/implementation-discipline.md
```

기대: 0건. 검증 수단 표에 저장소 테스트 명령(4번)과 golangci-lint v2 기준선이 있다.
