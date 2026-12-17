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

## T002 마이그레이션 `000011_rewards`

- RED: `reward_store_test.go`의 `TestRewardsMigrationRoundTrip`(마이그레이션 파일 없음)과 `TestRewardTableRules`(`rr_rewards` 없음)가 실패했다.
- GREEN: `go test -race ./server/sqlstore/`(DB 필수) → ok. up·down·up 왕복, 017 장부 줄 보존, 새 CHECK가 `redemption`·`redemption_refund`를 받고 다른 값은 거부, down 뒤 017 두 종류로 되돌아감, 활성 이름의 대소문자 무시 유일, 가격·재고·한도 짝·기간 CHECK, 요청 키 유일, 상태 CHECK를 확인했다.

## T003 장부 도우미

- RED: `TestRedemptionLedgerLineIsKeyedByRedemption`·`TestDBNowMillisMovesWithinATransaction`이 컴파일되지 않았다(`pointRefRedemption`·`dbNowMillis` 없음, `addPointLine` 인자 수).
- GREEN: `go test -race ./server/sqlstore/`(DB 필수) → ok. 017 테스트를 고치지 않고 통과했다. `go vet ./server/...` 통과.
- 키 형식은 017부터 `<kind>:<ref_id>:<user_id>`였다. 바뀐 것은 참조 종류를 인자로 받는 것뿐이다.

## T005 순수 함수

- RED: `rewards_test.go`가 컴파일되지 않았다(`rewardInput`·`rewardPeriodStart`·`validateRedemptionNote` 없음).
- GREEN: `go test ./server/` → ok. 분기 경계(3월 31일 23:59 → 1월 1일, 4월 1일 00:00 → 4월 1일), 4분기, 연, 팀 시간대 차이(서울 4월 1일 03:00 = UTC 3월 31일), 이름 공백 제거, 빈 이모지, 한도 짝·범위·기간, 가격·재고·설명·안내 길이, 반려 사유 필수·메모 500자를 표 테스트로 확인했다.
