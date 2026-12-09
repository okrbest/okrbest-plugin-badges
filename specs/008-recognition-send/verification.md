# Verification: 칭찬 보내기

로컬 서버 주소·소켓·계정·DSN은 기록하지 않는다. 명령은 worktree `.worktrees/008-recognition-send`의 저장소 루트에서 실행했다.

## 실행 방식

- 분류: 전체 결합 흐름(새 데이터·명령·다이얼로그·웹앱 진입점).
- 격리: using-git-worktrees. 메인 체크아웃은 `master`, 구현은 `.worktrees/008-recognition-send`(브랜치 `008-recognition-send`).
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다(plan 결정). 서브에이전트 구현 위임은 쓰지 않는다.
- TDD: test-driven-development. 태스크별 RED 결과를 아래에 적는다.
- 리뷰: 마지막에 requesting-code-review로 독립 리뷰 서브에이전트를 쓴다(T021).
- UI 스킬: 새 화면이 없어 frontend-design은 쓰지 않는다(plan). web-design-guidelines는 T020에서 쓴다. Cursor용 UI 스킬은 사용자 결정으로 설치하지 않았다.

## T001 기준선 (2026-12-09, 커밋 `be35732`)

환경: Go 1.26.10 toolchain, Node 24.11.1, golangci-lint 2.15.0, PostgreSQL 15 컨테이너(`BADGES_TEST_REQUIRE_DB=true`).

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues. golangci-lint는 Go bin 경로를 `PATH`에 더해 실행 |
| `make test` | 0 | Go `--- PASS` 94, `--- SKIP` 0. jest 9 suites, 56 tests 통과 |
| `make dist` | 0 | 배포판 생성 |

## 태스크별 TDD 기록

| 태스크 | RED(구현 전) | GREEN |
|---|---|---|
