# Verification: 서버 기준·의존성 갱신

분류: 전체 결합 흐름(로드맵 0-3) / 작업 위치: `.worktrees/003-dependency-upgrade`(브랜치 `003-dependency-upgrade`)

## 실행 방식

- 격리: using-git-worktrees. 메인 체크아웃을 `master`로 돌리고 `git worktree add .worktrees/003-dependency-upgrade 003-dependency-upgrade`.
- 실행: executing-plans 방식으로 tasks.md를 직접 순차 실행(단계가 같은 `package.json`을 순차로 고친다). 태스크 ID는 tasks.md의 T### 그대로.
- 환경: Node 24.13.1, 로컬 Go 1.24.6(`GOTOOLCHAIN=auto`), golangci-lint 없음(미실행).
- 단계 검사 7개: `go vet ./...`, `go test -race ./server/... ./badgesmodel/...`, `npm run lint`, `npm run check-types`, `npm test`, `npm run build`, `make dist`.

## 기준선(T003, 커밋 `29832ed`, 2026-12-03)

| 검사 | 종료 코드 | 비고 |
|---|---|---|
| go vet | 0 | |
| go test -race | 0 | `server` 패키지 통과. 나머지 패키지는 테스트 파일 없음 |
| npm run lint | 0 | eslint 7 규칙 |
| npm run check-types | 0 | TypeScript 4.9 |
| npm test | 0 | **테스트 파일 0개.** `--passWithNoTests`로 형식적 통과 |
| npm run build | 0 | |
| make dist | 0 | `dist/com.okrbest.badges-0.2.2.tar.gz` |
| check-workflow-wiring | 0 | `Workflow wiring OK: 3 integrations × 11 skills (fork)` |
| golangci-lint | 미실행 | 설치되어 있지 않음 |

- `webapp/dist/main.js`: 2,751,176 bytes
- `npm audit`: 전체 44(critical 2, high 7, moderate 25, low 10)
- 개발용 판(`npm ls`): react 17.0.2, react-intl 5.25.1, redux 4.0.5, react-redux 7.2.3, react-dom 없음(타입만)

## 단계 ① 서버 기준(T004~T007)

- T004: `plugin.json` `min_server_version` 5.12.0 → 12.2.0, `make apply`로 `server/manifest.go` 생성(같은 값 확인).
- T005: `go get github.com/mattermost/mattermost/server/public@v0.6.0` → go 지시어 1.22 → 1.26.10, toolchain 줄 제거(도구가 go1.26.11을 자동으로 받음). `go mod tidy` 종료 코드 0. 간접 의존성 다수 갱신(grpc 1.84, x/crypto 0.58 등).
  - RED: `go build ./...` 실패 — `server/utils.go:151:25: undefined: model.SlackAttachment` 외 3건.
- T006: `server/utils.go`의 `SlackAttachment`·`ParseSlackAttachment` → `MessageAttachment`·`ParseMessageAttachment`.
  - GREEN: `grep -rn SlackAttachment --include=*.go server badgesmodel` 0건, `go build`·`go vet` 0, `go test -race` 통과.
- T007 단계 검사: go vet 0, go test -race 0, lint 0, check-types 0, npm test 0(테스트 0개), build 0, make dist 0. 웹앱 결과·`main.js` 크기(2,751,176)·audit(44/critical 2)는 기준선과 같다.
- 범위: `git diff master -- badgesmodel/ server/sqlstore/ build/ Makefile .github/` 출력 없음.
