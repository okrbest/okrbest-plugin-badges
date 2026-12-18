# Quickstart: 감사 기록과 잔액 조정

검증 시나리오다. DB 연결 값, 로컬 서버 주소·계정·토큰은 문서에 적지 않고 명령줄 환경 변수로만 준다.

## 1. 준비

- worktree `.worktrees/019-audit-adjustment`, 테스트 DB 컨테이너 `badges-test-pg-019`(PostgreSQL 15).
- 서버 시험: `BADGES_TEST_POSTGRES_DSN=<명령줄> BADGES_TEST_REQUIRE_DB=true go test -race ./server/...`
- 웹앱: `cd webapp && npm test`, `npm run check-types`, `npm run lint`.

## 2. 자동 검사로 확인하는 것

| 확인 | 시험 위치 | 기대 |
|---|---|---|
| 마이그레이션 up·down 왕복, 장부 종류 제약 | `server/sqlstore/*migration*_test.go` | `adjustment` 줄이 들어가고, 다른 종류는 거부 |
| 감사 표 추가만 | `server/sqlstore/audit_store_test.go` | 저장소 코드에 `rr_audit_log` UPDATE·DELETE 없음 |
| 경로별 감사 줄 수 | 각 저장소 시험 | FR-012의 일마다 정확한 줄 수, 같은 값 저장·이미 숨긴 칭찬은 0줄 (SC-003) |
| 감사 쓰기 실패 시 되돌림 | 저장소 시험(감사 표 제약을 일부러 어기는 값) | 변경 0건 (SC-003) |
| 조정 규칙 | `server/sqlstore/adjustment_store_test.go`, `server/points_admin_api_test.go` | 금액·사유·자기 자신·대상·줄이기 한도·요청 키 |
| 동시성 | `adjustment_store_test.go` `TestRace…` | 줄이기와 교환 신청, 줄이기와 15분 경계 칭찬 취소, 같은 키 중복: 음수 0, 중복 0, 장부 합계=잔액 (SC-004) |
| 권한·비공개 | `server/points_admin_api_test.go`, `server/audit_api_test.go` | 담당자·구성원·게스트·다른 팀 403, 감사 메시지 줄에 보낸 사람 없음 (SC-005) |
| 매일 대조 | 기존 `PointMismatches` 시험에 조정 사례 | 어긋남 없음 |
| 화면 | `webapp/src/components/recognition_admin/points_admin_tab.test.tsx` 등 | 탭 노출 조건, 내역 문구, 조정 대화상자, 감사 칩·사람 필터 |

## 3. 게이트 (SC-006)

`go vet ./server/...`, `make check-style`, `make test`(DB), `make dist`, `cd webapp && npx jest src/styles`. 기준선은 구현 전 `make test` 결과와 비교한다.

## 4. 로컬 서버 확인 (사용자 승인 뒤 `make deploy`)

1. 팀 관리자 A, 리워드 담당자 M, 구성원 B·C를 준비하고 포인트를 켠다. C가 B에게 공개 칭찬 30P, 감사 메시지 20P를 보낸다.
2. A가 설정에서 월 지급 한도를 바꾸고, M을 담당자로 더한다. M이 항목 가격을 바꾸고, B가 신청하고, M이 승인한 뒤 반려한다.
3. A가 포인트 관리 탭에서 B를 찾는다. 감사 메시지 줄에 보낸 사람이 없는지 본다. **SC-001: 탭을 열어 내역이 보이기까지 시간**.
4. A가 B에게 +10P 조정한다(사유 적기). **SC-002: 대화상자를 열어 조정을 마치기까지 시간**. B의 DM(조정한 사람·사유·지금 포인트)과 패널 포인트 탭 줄을 본다.
5. A가 B의 포인트를 지금 쓸 수 있는 포인트보다 많이 줄이려 할 때 거부되는지 본다(C가 방금 보낸 칭찬이 있을 때). A가 자기 자신을 조정할 수 없는지 본다.
6. 감사 기록에서 2~4의 줄을 종류·사람으로 걸러 본다. 승인 줄과 반려 줄이 모두 있는지 본다.
7. 15분 지난 공개 칭찬 카드를 지우고 칭찬 숨김 줄을 본다.
8. M과 B로 들어가 포인트 관리 탭이 없는지 본다. 포인트를 끄고 A에게 탭이 남는지 본다.
9. 기본·어두운 테마에서 탭과 대화상자를 본다. 시험 데이터는 API로 지우고, `rr_` 행 정리는 사용자 승인 뒤 SQL로 한다.
