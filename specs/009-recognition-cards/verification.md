# Verification: 칭찬 카드 상호작용

로컬 서버 주소·소켓·계정·DSN은 기록하지 않는다. 명령은 worktree `.worktrees/009-recognition-cards`의 저장소 루트에서 실행했다.

## 실행 방식

- 분류: 전체 결합 흐름(새 데이터·API·훅·카드 화면).
- 격리: using-git-worktrees. 메인 체크아웃은 `master`, 구현은 `.worktrees/009-recognition-cards`(브랜치 `009-recognition-cards`). 기존 브랜치를 체크아웃해야 해서 `git worktree add`로 만들었다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다(plan 결정). 서브에이전트 구현 위임은 쓰지 않는다. executing-plans의 ledger 보조 스크립트는 `### Task N:` 형식을 전제하므로 쓰지 않고, 진행은 tasks.md 체크와 이 문서로 기록한다(구현 규율).
- TDD: test-driven-development. 태스크별 RED 결과를 아래에 적는다.
- 리뷰: 마지막에 requesting-code-review로 독립 리뷰 서브에이전트를 쓴다(T028).
- UI 스킬: frontend-design은 plan의 화면 설계에 썼다. web-design-guidelines는 T030에서 쓴다. Cursor용 UI 스킬은 사용자 결정으로 설치하지 않았다.

## T001 기준선 (2026-12-10, 커밋 `52d766d`)

테스트 DB: PostgreSQL 15 임시 컨테이너. DSN은 실행 시점 환경 변수로만 넘겼다.

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 출력 없음 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint v2.15.0 0 issues. golangci-lint는 Go bin 경로를 `PATH`에 더해 실행 |
| `make test` (DB 연결, `BADGES_TEST_REQUIRE_DB=true`) | 0 | Go `--- PASS` 220(하위 테스트 포함), `--- SKIP` 0, `--- FAIL` 0. jest 12 suites, 64 tests 통과 |
| `make dist` | 0 | 배포판 생성 |
