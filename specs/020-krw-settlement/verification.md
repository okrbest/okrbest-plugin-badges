# Verification: 원화 운영 화면(정산)

DB 연결 값과 로컬 서버 주소·계정은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 실행 방식

- 분류: 기존 작업 재개(전체 결합 흐름의 implement 단계).
- 격리: using-git-worktrees로 `.worktrees/020-krw-settlement`를 만들었다. 메인 체크아웃은 `master`로 돌렸다. `.specify/feature.json`은 `specs/020-krw-settlement`.
- 실행: executing-plans(순차, TDD). 원장은 `.superpowers/sdd/tasks/progress.md`(git 무시).
- 테스트 DB: 컨테이너 `badges-test-pg-020`(postgres:15-alpine).

## T001 기준선 (2026-12-20, 커밋 `aedc7e8`)

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 통과 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0 | `=== RUN` 984, SKIP 0, FAIL 0. jest 45 suites / 485 tests |
| `make dist` | 0 | 배포판 생성 |
| `cd webapp && npx jest src/styles` | 0 | 26 tests |

## T002 마이그레이션 `000013_settlement`

- RED: `TestSettlementMigrationRoundTrip`(파일 없음)과 `TestSettlementTableRules`(`rr_settlement_managers` 없음)가 실패했다.
- GREEN: `go test -race ./server/sqlstore`(DB 필수) → ok. up·down·up 왕복, 020 이전 지급은 `krw_recorded` 거짓, 원화 제약의 어긋난 조합·범위 거부, 새 동작 둘과 기존 16개 허용, 모르는 동작 거부(자동 이름 `rr_audit_log_action_check`가 맞음)를 확인했다.

## T003 달 계산

- RED: `settlement_test.go`가 컴파일되지 않았다(`parseSettlementMonth`·`settlementDate` 없음).
- GREEN: `go test ./server -run Settlement` → ok. 자정 전후 1분, 12월 → 1월, 뉴욕의 서머타임 시작·끝 달 길이, 다른 형식 11가지 거부.
