# Verification: 감사 기록과 잔액 조정

DB 연결 값과 로컬 서버 주소·계정은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 실행 방식

- 분류: 기존 작업 재개(전체 결합 흐름의 implement 단계).
- 격리: using-git-worktrees로 `.worktrees/019-audit-adjustment`를 만들었다. 메인 체크아웃은 `master`로 돌렸다(같은 브랜치를 두 곳에 체크아웃하지 않기 위해). `.specify/feature.json`은 `specs/019-audit-adjustment`.
- 실행: executing-plans(순차, TDD). 원장은 `.superpowers/sdd/tasks/progress.md`(git 무시).
- 테스트 DB: 컨테이너 `badges-test-pg-019`(postgres:15-alpine).

## T001 기준선 (2026-12-18, 커밋 `3ac38d0`)

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | golangci-lint 0 issues, 웹앱 lint·타입 통과 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0 | `=== RUN` 884, SKIP 0, FAIL 0. jest 42 suites / 447 tests |
| `make dist` | 0 | 배포판 생성 |
| `cd webapp && npx jest src/styles` | 0 | 26 tests |

## T002 마이그레이션 `000012_audit`

- RED: `audit_store_test.go`의 `TestAuditMigrationRoundTrip`(마이그레이션 파일 없음)과 `TestAuditTableRules`(`rr_audit_log` 없음)가 실패했다.
- GREEN: `go test -race ./server/sqlstore/`(DB 필수) → ok. up·down·up 왕복, 017·018 장부 줄 보존, 새 CHECK가 `adjustment`를 받고 다른 값은 거부, down 뒤 018 네 종류로 되돌아감, category·action CHECK, 같은 팀·한 사람의 요청 키 유일(키가 없는 줄은 겹치지 않음), `detail` 기본값 `{}`을 확인했다. 018 `TestRewardsMigrationRoundTrip`도 그대로 통과했다.
