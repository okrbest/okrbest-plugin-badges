# Research: 원화 운영 화면(정산)

Technical Context에 NEEDS CLARIFICATION은 없다. 아래는 승인된 설계와 [spec.md](spec.md)를 지금 코드에 맞춘 결정이다.

## R1. 지급 때의 원화 가치 저장

- Decision: `ChangeRedemption`이 지급 완료로 바꿀 때만 같은 트랜잭션에서 `rr_team_settings.points_krw_value`를 읽어 `rr_redemptions.fulfilled_krw_value`에 쓰고 `krw_recorded`를 참으로 한다. 설정 행이 없거나 값이 NULL이면 값은 비우고 `krw_recorded`만 참이다.
- 설정 행은 잠그지 않는다. 그 순간 커밋된 값을 쓴다. 신청 행 잠금 하나만 쓰는 지금 순서가 그대로라 새 교착이 생기지 않는다.
- 핸들러가 값을 넘기지 않고 저장소가 읽는다. 핸들러가 읽은 뒤 값이 바뀌는 틈을 없앤다.
- Alternatives: 설정 행을 `FOR SHARE`로 잠그기. 설정 저장과 지급이 서로 기다리게 되고 얻는 것이 없다. 별도 정산 표. 신청마다 값이 하나라 열로 충분하다.

## R2. 지급 완료 감사 줄의 원화 가치

- Decision: `redemption_fulfilled` 줄의 `detail`에 `won_per_point`(정수)를 더한다. 이름은 019 설정 변경 줄의 키와 같다. 원화 가치가 비어 있으면 키를 넣지 않는다. 019의 `note`와 같은 규칙이다.
- Rationale: FR-006의 "없으면 없음"은 키가 없는 것으로 나타낸다. 020 이전 지급과의 구별은 신청 행의 `krw_recorded`가 맡는다. 기존 시험 `redemption_store_test.go`가 원화 가치 없는 팀의 `detail`을 정확히 비교하므로 그 시험도 그대로 통과한다.
- 화면 문장은 키가 있을 때만 "1P 100원"을 덧붙인다.

## R3. 마이그레이션 `000013_settlement`

- Decision: 새 표 `rr_settlement_managers`, `rr_redemptions`의 새 열 둘과 제약, 지급 완료 조회용 부분 인덱스, `rr_audit_log_action_check` 재작성을 한 번에 한다. 자세한 모양은 [data-model.md](data-model.md).
- `000012`의 `action` 제약은 이름을 붙이지 않아 PostgreSQL이 `rr_audit_log_action_check`로 지었다. 지우고 같은 이름으로 다시 만든다. 왕복 시험에서 새 동작은 들어가고 모르는 동작은 거부되는지 확인해 이름을 검증한다.
- 기존 행은 `krw_recorded = FALSE`로 남는다. 과거 값을 채우지 않는다(FR-007).

## R4. 정산 담당자와 권한

- Decision: 018 리워드 담당자 방식을 따른다. 설정 API `settlement_managers`(빼면 저장 값 유지), 검증은 `validNamedPeople` 재사용, 20명까지. 이미 지정된 사람이 떠났어도 목록에 남겨 저장할 수 있지만 권한은 없다.
- `settlementAccess(userID, teamID)`: `recognitionAccessFor(...).admin`이거나, 지정된 사람이면서 `activeCelebrationMember`(팀의 활성 구성원, 봇·게스트 아님)이면 참이다. 리워드 담당자 여부는 보지 않는다.
- 설정 응답의 `can_view_settlement`는 모두에게, `settlement_managers` 목록은 팀 관리자에게만 준다(`reward_managers`와 같음).
- **설정 탭 읽기(spec Assumptions의 남은 결정):** 바꾸지 않는다. `GET /settings`는 지금도 팀 구성원 누구나 읽고, 저장은 팀 관리자만 한다. 정산 담당자도 구성원으로서 같은 화면을 읽기만 한다. 정산 담당자라서 더 생기거나 줄어드는 읽기 권한은 없다.
- Alternatives: 정산 담당자에게 정산 탭만 보이기. 구성원일 때 보이던 화면이 지정 뒤 사라져 어색하고, 권한상 얻는 것이 없다.

## R5. 담당자 변경 감사

- Decision: `lockSettingsBefore`와 `addSettingsAudit`이 정산 담당자도 비교한다. 리워드 담당자의 추가·제외 비교를 공통 함수로 뽑아 두 목록이 함께 쓴다. 동작은 `settlement_manager_added`·`settlement_manager_removed`, 종류는 `settings`다.

## R6. 달 경계와 시간대

- Decision: 요청의 `month`(`YYYY-MM`)를 팀 시간대의 첫날 0시부터 다음 달 첫날 0시 전까지로 바꿔 `fulfilled_at`(ms)을 거른다. 계산은 Go `time.Date`로 하고 서머타임도 맞는다. `month`가 없으면 이번 달이다.
- 지급일은 서버가 팀 시간대의 날짜 문자열 `fulfilled_date`(`YYYY-MM-DD`)로 준다. 화면이 보는 사람의 시간대로 날짜를 만들면 달 경계의 줄이 다른 달 날짜로 보이기 때문이다.
- 고를 수 있는 달: 응답의 `first_month`(첫 지급 완료의 달, 없으면 null)부터 `current_month`까지 웹앱이 만든다. 형식이 맞지만 범위 밖인 달은 빈 결과다.
- 한계: 달은 **지금** 팀 시간대로 나눈다. 팀 관리자가 시간대를 바꾸면 달 경계 근처의 지난 지급이 이웃 달로 옮겨 갈 수 있다. 원화 금액은 바뀌지 않는다. 시간대를 바꾸는 일이 드물어 지급마다 저장하지 않고, HANDOFF에 한계로 적는다.

## R7. 한 시점의 일관된 읽기

- Decision: 첫 화면은 `GET /settlement` 한 번으로 미교환 잔액, 지급 예정, 달 합계, 첫 쪽을 함께 준다. 저장소 메서드 하나가 `REPEATABLE READ` 읽기 전용 트랜잭션에서 읽어 합계와 줄이 어긋나지 않는다(SC-003).
- 더 보기는 `GET /settlement/payouts`가 줄만 준다. 커서는 `(fulfilled_at, id)` 내림차순이고 형식은 기존 커서와 같다. 한 쪽은 50줄이다(019 감사 기록과 같음).
- CSV는 SELECT 한 문장으로 읽는다. 한 문장은 한 시점만 보므로 내려받는 도중의 지급이 섞이지 않는다.

## R8. 큰 금액

- Decision: 모든 곱셈과 합계를 SQL에서 `BIGINT`로 올려 계산하고 결과를 `::BIGINT`로 받는다. `SUM(BIGINT)`은 NUMERIC이라 명시적으로 바꿔야 한다. Go는 `int64`, JSON은 숫자다.
- 한계: JavaScript가 정확히 다루는 정수는 9,007조까지다. 1P가 상한인 1,000,000원이어도 팀 포인트 90억P까지 정확하다. 5,000명이 모두 월 한도 상한(10,000P)을 다 주어도 15년치다. 문자열로 주지 않는다.

## R9. 사람 이름·이메일·부서

- Decision: `GetUsersByIds`로 한 번에 읽는다(서버 9.8+, 플러그인 최소 버전은 12.2). 비활성 사용자도 나온다. 호스트 코드의 조회에 삭제 조건이 없음을 확인했다.
- 영구 삭제돼 결과에 없는 사람은 이름·이메일을 비우고 아이디 칸에 사용자 ID를 넣는다(FR-019). **조회 자체가 실패하면 500으로 답한다.** 이메일이 조용히 빠진 정산 파일을 만들지 않기 위해서다.
- 부서는 기존 `orgUnitNames`를 쓴다. 조직 읽기가 실패하면 기존처럼 로그를 남기고 부서만 비운다.
- 이메일은 CSV에만 넣는다. 화면 응답에는 넣지 않는다. CSV의 이메일은 호스트의 "이메일 표시" 설정과 상관없이 들어간다. 급여 자료와 맞추는 열쇠로 사용자가 정했고, 받는 사람은 정산 권한이 있는 사람뿐이다.

## R10. CSV 만들기

- Decision: Go 표준 `encoding/csv`(`UseCRLF`)로 메모리에서 만들고 앞에 UTF-8 BOM을 붙인다. 한 달 수백 줄이라 스트리밍하지 않는다. 다 만든 뒤 답하므로 중간에 끊긴 파일이 성공으로 보이지 않는다.
- 셀이 `=`, `+`, `-`, `@`, 탭, CR, LF로 시작하면 앞에 `'`를 붙인다. 글자 칸(이름, 아이디, 이메일, 부서, 항목, 처리한 사람)에 적용하고, 숫자와 날짜 칸은 서버가 만든 값이라 그대로 둔다. 엑셀에서 CSV를 열면 이 `'`가 글자로 보인다. 수식 실행을 막는 값이며 받아들인다.
- 숫자 칸은 쉼표·단위 없이 쓴다. 엑셀이 숫자로 읽어 합계를 낼 수 있다.
- 지급이 없는 달은 404 `rr.settlement.empty`다. 화면 단추도 비활성이다(FR-020).

## R11. 웹앱에서 내려받기

- Decision: `fetch`로 받아 `Blob`과 임시 링크로 저장한다. 파일 이름은 서버의 `Content-Disposition`을 쓴다. 실패하면 화면 안에 이유와 다시 시도할 길을 보인다.
- Alternatives: 주소로 바로 여는 링크. 실패하면 오류 JSON이 열리거나 저장된다. 이 저장소에 파일 내려받기 선례는 없다. 데스크톱 앱에서의 저장은 로컬 확인 항목으로 두고, 확인하지 못하면 미검증으로 적는다.

## R12. 포인트를 끈 팀의 구성원

- Decision: `GET /points/me`가 꺼진 팀에서도 잔액이 0이 아니거나 장부 줄이 있으면 `balance`, `entries`, `next_cursor`를 더해 답한다. 아니면 지금과 똑같이 `{"enabled": false, "open_redemptions": n}`만 답한다. 기존 시험 `points_api_test.go`가 이 모양을 고정한다.
- 웹앱은 `entries`가 있으면 포인트 탭을 읽기 전용으로 보인다. 리워드 탭 조건(`enabled` 또는 열린 신청)은 그대로다.
- 새 값 `enabled: true`처럼 답하지 않는다. 리워드 탭과 예전 웹앱이 포인트가 켜진 것으로 잘못 읽는다.

## R13. 화면

- Decision: 새 탭 `settlement`("정산")을 `redemptions` 뒤, `points` 앞에 둔다. `can_view_settlement`가 참일 때만 보인다. `adminTabs`의 새 인자는 기본값이 거짓이라 기존 탭 시험이 그대로다.
- 내역은 016의 `RecognitionAdmin__table`을 쓴다. 화면 폭이 720px이라 일곱 값을 다섯 열로 묶는다. 부서는 이름 아래, 1P 원화 가치는 원화 금액 아래에 둔다.
- 배치와 문구는 [contracts/ui.md](contracts/ui.md).

## R14. 기록하지 않는 것

- 운영 로그와 오류 문구에 금액·잔액을 쓰지 않는다(FR-022). 저장소 오류는 문장만 감싸고 값을 넣지 않는다.
- 다른 플러그인용 `/papi/v1`, 분석, 교환 API 응답에는 새 필드를 더하지 않는다. 리워드 담당자의 교환 신청 화면에도 원화 가치가 나가지 않는다.
- CSV를 받은 기록은 감사 기록에 남기지 않는다. 명세에 없고, 감사 기록은 값을 바꾼 일만 적는다.
