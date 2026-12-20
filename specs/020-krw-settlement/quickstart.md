# Quickstart: 원화 운영 화면(정산)

검증 시나리오다. DB 연결 값, 로컬 서버 주소·계정·토큰은 문서에 적지 않고 명령줄 환경 변수로만 준다.

## 1. 준비

- worktree `.worktrees/020-krw-settlement`, 테스트 DB 컨테이너 `badges-test-pg-020`(PostgreSQL 15).
- 서버 시험: `BADGES_TEST_POSTGRES_DSN=<명령줄> BADGES_TEST_REQUIRE_DB=true go test -race ./server/...`
- 웹앱: `cd webapp && npm test`, `npm run check-types`, `npm run lint`.

## 2. 자동 검사로 확인하는 것

| 확인 | 시험 위치 | 기대 |
|---|---|---|
| 마이그레이션 up·down 왕복 | `server/sqlstore/settlement_store_test.go` | 018 지급 줄은 `krw_recorded` 거짓. 새 감사 동작은 들어가고 모르는 동작은 거부 |
| 원화 가치 고정 | `server/sqlstore/redemption_store_test.go` | 값 있음·비어 있음·설정 행 없음. 값을 바꾼 뒤 지난 줄과 합계가 그대로 (SC-002) |
| 달 경계와 합계 | `server/settlement_test.go`, `server/sqlstore/settlement_store_test.go` | 자정 전후 1분, 연말, 서머타임 시간대. 합계 = 줄의 합 (SC-003) |
| 큰 금액 | `server/sqlstore/settlement_store_test.go` | 1P 1,000,000원에서 INT 범위를 넘는 금액이 정확 |
| 미교환 잔액·지급 예정 | 같은 파일 | 떠난 사람 포함, 다른 팀 제외, 상태별로 나뉨 |
| CSV | `server/settlement_csv_test.go`, `server/settlement_api_test.go` | BOM, CRLF, 쉼표·따옴표·줄바꿈, 수식 시작 글자, 한·영 머리글. 줄 수·합계가 화면 응답과 같음 (SC-004) |
| 사람 읽기 | `server/settlement_api_test.go` | 비활성 사용자는 이름·이메일 있음, 영구 삭제는 ID만, 조회 실패는 500 |
| 권한·비공개 | `server/settlement_api_test.go` | 권한 표의 모든 칸. 응답에 이메일·처리한 사람·메모·사람별 잔액 없음 (SC-005) |
| 담당자 저장·감사 | `server/settlement_access_test.go`, `server/sqlstore/audit_store_test.go` | 20명 한도, 봇·게스트 거부, 사람마다 한 줄, 감사 실패 시 되돌림 |
| 교환 응답 무변경 | 기존 `server/redemptions_*_test.go` | 고치지 않고 통과. 원화 필드가 응답에 없음 |
| 끈 팀의 포인트 | `server/points_api_test.go`, `webapp/src/components/recognition_panel/*.test.tsx` | 잔액만, 내역만, 둘 다 없음, 더 보기 |
| 화면 | `webapp/src/components/recognition_admin/settlement_tab.test.tsx` 등 | 탭 조건, 달 바꾸기, 늦은 답 버리기, 빈 달, 빠진 건수, 내려받기 실패 |

## 3. 게이트 (SC-006)

`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB), `make dist`, `cd webapp && npx jest src/styles`. 기준선은 구현 전 `make test` 결과와 비교한다.

## 4. 로컬 서버 확인 (배포와 SQL 쓰기는 각각 사용자 승인 뒤)

1. 팀 관리자 A, 리워드 담당자 M, 정산 담당자가 될 F, 구성원 B·C를 준비하고 포인트를 켠다. 1P를 100원으로 정한다.
2. A가 설정 화면에서 F를 정산 담당자로 더한다. 감사 기록에 줄이 생기는지 본다.
3. B가 리워드 세 건을 신청한다. 항목 하나의 이름은 `=SUM(A1)`이다. M이 두 건을 지급 완료하고 한 건은 승인만 한다.
4. A가 1P를 120원으로 바꾼다. F의 정산 탭에서 지급 줄과 달 합계는 100원 기준, 미교환 잔액은 120원 기준인지 본다.
5. A가 1P를 비우고 M이 남은 한 건을 지급 완료한다. "원화 가치 없음" 줄, 빠진 건수, 설정 안내를 본다.
6. 지난달 지급과 020 이전 지급은 승인받은 SQL로 시험 줄을 만든다. 달을 바꿔 보고 "당시 가치 미상"을 본다.
7. **SC-001:** F가 칭찬 관리 화면을 열어 지난달을 고르고 CSV를 받기까지 시간을 잰다.
8. CSV를 LibreOffice로 연다. 한글, 수식 처리, 합계를 화면과 견준다. 엑셀로 열지 못했으면 미검증으로 적는다.
9. M, B, 다른 팀 사람으로 정산 탭이 없고 API가 403인지 본다. F로 포인트 관리 탭, 조정, 감사 기록, 설정 저장이 막히는지 본다.
10. 포인트를 끈다. F의 정산 탭이 남는지, B의 패널 포인트 탭이 읽기 전용인지, C에게는 탭이 없는지 본다(C는 받은 적이 없어야 한다).
11. 영어 사용자로 화면과 CSV 머리글을 본다. 기본·어두운 테마와 좁은 화면에서 표를 본다.
12. 시험 데이터는 API로 지우고, `rr_` 행 정리는 사용자 승인 뒤 SQL로 한다.
