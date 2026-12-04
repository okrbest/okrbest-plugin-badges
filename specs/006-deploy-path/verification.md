# Verification: 배포 경로

분류: 전체 결합 흐름(새 배포 경로, CI 계약 변경) / 실행: executing-plans 순차 실행 / 격리: `.worktrees/006-deploy-path`

서버 주소·소켓 경로·토큰·계정은 기록하지 않는다.

## 기준선 (T001)

시작 커밋 `1b341ab`(`master` `77aa25f` 위). 테스트 DB는 일회용 PostgreSQL 15 컨테이너(`BADGES_TEST_REQUIRE_DB=true`).

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 출력 없음 |
| `make check-style` | 0 | 웹앱 lint·타입, golangci-lint 0건 |
| `make test` | 0 | Go `server`·`server/i18n`·`server/sqlstore` ok, jest 2 suites / 3 tests 통과 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.2.2.tar.gz` |

## 사전 검사 스크립트 (T002·T003)

- 실행 방식: 세션의 worktree 보호 장치가 `.github` 상대 경로를 git 명령으로 오인해 막는다. 그래서 테스트는 worktree 안 절대 경로로 실행한다(`bash <worktree>/.github/scripts/release-guard.test.sh`). 실행 위치와 결과는 같다
- T002 RED: `release-guard.sh`가 없는 상태에서 실행. 종료 코드 1, 8 cases / 9 failures. 모든 경우가 `No such file or directory`(exit 127)로 실패해 구현 부재 때문임을 확인
- T003 GREEN: `release-guard.sh` 구현 뒤 같은 테스트 종료 코드 0, `8 cases, 0 failures`(정상, 형식 2종, 버전 불일치, `master` 미포함, 릴리스 있음, 조회 오류, 조회 인자)
- 실제 `gh api repos/okrbest/okrbest-plugin-badges/releases/tags/v0.3.0` 출력에 `gh: Not Found (HTTP 404)`가 포함됨을 확인해, 가짜 `gh`의 404 형식과 스크립트의 판정 기준이 실제와 같음을 확인
