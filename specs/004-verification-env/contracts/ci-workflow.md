# 계약: CI 워크플로(`.github/workflows/ci.yml`)

pull request 리뷰어와 개발자가 기대할 수 있는 CI의 동작이다.

## 트리거와 권한

| 항목 | 값 |
|---|---|
| 이름 | `CI` |
| 트리거 | `pull_request`(기준 브랜치 제한 없음), `push`(`master`) |
| 권한 | `permissions: contents: read` |
| 러너 | `ubuntu-24.04`(기존 워크플로와 같음) |
| 시간 제한 | 작업 `timeout-minutes: 20` |
| 동시 실행 | pull request는 같은 ref의 이전 실행을 취소한다(`cancel-in-progress: ${{ github.event_name == 'pull_request' }}`). `master` 푸시는 취소하지 않아 커밋마다 결과가 남는다 |

## 작업 `checks`

서비스: `postgres:15`, 고정 테스트 계정, `pg_isready` health check, 5432 포트 매핑. 작업 환경 변수는 [test-environment.md](test-environment.md)의 CI 값이다.

| 순서 | 단계 이름 | 내용 | 실패 시 |
|---|---|---|---|
| 1 | Checkout | `actions/checkout`, `persist-credentials: false` | CI 실패 |
| 2 | Set up Go | `actions/setup-go`, `go-version-file: go.mod` | CI 실패 |
| 3 | Set up Node | `actions/setup-node`, `node-version-file: .nvmrc`, npm 캐시(`webapp/package-lock.json`) | CI 실패 |
| 4 | Install golangci-lint | `golangci/golangci-lint-action`, `version: v2.15.0`, `install-only: true` | CI 실패 |
| 5 | Verify golangci-lint config | `golangci-lint --version`, `golangci-lint config verify` | CI 실패 |
| 6 | Install webapp dependencies | `npm ci --ignore-scripts --legacy-peer-deps`(webapp) → `touch webapp/node_modules` | CI 실패 |
| 7 | Go vet | `go vet ./server/... ./badgesmodel/...` | 검사 1 실패 |
| 8 | Check style | `make check-style` | 검사 2~4 실패 |
| 9 | Test | `make test` | 검사 5~6 실패 |
| 10 | Build distribution | `make dist` | 검사 7 실패 |

- Actions는 [research.md R2](research.md#r2-actions-판-고정)의 커밋 SHA로 고정하고 줄 끝에 판 주석을 단다.
- 비밀값(`secrets.*`)을 쓰지 않는다.
- 산출물 업로드, 커버리지, 배포는 하지 않는다.

## 기존 워크플로

`.github/workflows/workflow-check.yml`(Workflow wiring)은 그대로 둔다. 두 워크플로는 서로 의존하지 않는다(FR-011, SC-008).

## 보장하는 것

1. 7가지 검사 중 하나라도 실패하면 실행 결과가 실패다(FR-001).
2. 저장소 DB 테스트는 건너뛰지 않는다. DSN 연결이 빠지면 테스트가 실패한다(FR-004).
3. 웹앱 의존성은 lockfile 그대로 설치된다(FR-002).
