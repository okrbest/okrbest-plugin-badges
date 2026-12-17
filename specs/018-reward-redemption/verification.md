# Verification: 리워드 교환

DB 연결 값과 로컬 서버 주소·계정은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 실행 방식

- 분류: 기존 작업 재개(전체 결합 흐름의 implement 단계).
- 격리: using-git-worktrees로 `.worktrees/018-reward-redemption`을 만들었다. 메인 체크아웃은 `master`로 돌렸다(같은 브랜치를 두 곳에 체크아웃하지 않기 위해). `.specify/feature.json`은 `specs/018-reward-redemption`.
- 실행: executing-plans(순차, TDD). 원장은 `.superpowers/sdd/tasks/progress.md`(git 무시).
- 테스트 DB: 컨테이너 `badges-test-pg-018`(postgres:15-alpine).

## T001 기준선 (2026-12-17, 커밋 `217574e`)

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | golangci-lint 0 issues, 웹앱 lint·타입 통과 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0 | Go 패키지 3개 ok(`server`, `server/i18n`, `server/sqlstore`), `=== RUN` 787, SKIP 0, FAIL 0. jest 37 suites / 354 tests |
| `make dist` | 0 | 배포판 생성 |
| `cd webapp && npx jest src/styles` | 0 | 2 suites / 26 tests |
