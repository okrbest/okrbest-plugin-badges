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

## T004 담당자 읽기와 권한 판정

- RED: `TestSettlementAccess`가 컴파일되지 않았다(`settlementAccess` 없음).
- GREEN: `go test ./server` → ok. 팀·시스템 관리자와 지정된 활성 구성원만 참이고, 리워드 담당자·구성원·지정된 게스트·봇·비활성·떠난 사람·다른 팀 사람은 거짓이다. 두 역할을 겸하면 둘 다 참이다.

## T005 정산 읽기 저장소

- RED: `settlement_store_test.go`가 컴파일되지 않았다(`GetSettlement`·`ListPayouts`·`Payout` 없음).
- GREEN: `go test -race ./server/sqlstore -run Settlement`(DB 필수) → ok. 떠난 사람 잔액 포함, 다른 팀 제외, 상태별 지급 예정, 달 시작 포함·끝 제외, 원화 상태별 건수, 기록된 줄이 없으면 원화 합 NULL, 합계 = 모든 쪽 줄의 합(같은 시각의 줄 포함), INT 범위를 넘는 금액, 데이터가 없는 팀을 확인했다.
- 판정: `ListPayouts`의 `limit` 0이 그 달 전체를 한 문장으로 읽는다. T013의 CSV가 이를 쓴다. 지금 1P 원화 가치도 같은 트랜잭션에서 읽는다. 미교환 잔액·지급 예정의 곱셈은 Go `int64`로 한다(research R8의 범위 조건은 같다).

## T006 정산 API

- RED: `settlement_api_test.go`의 시험이 404로 실패했다(라우트 없음).
- GREEN: `go test ./server` → ok. 권한 표의 두 호출, 400 조건, 달 경계와 팀 시간대 날짜, 원화 상태 셋, 지금 원화 가치가 없을 때, 빈 달, 120줄을 50·50·20으로 읽기, 비활성·영구 삭제된 사람, 사람 조회 실패 500, 꺼진 팀 200, 이메일·처리한 사람이 응답에 없음을 확인했다.

## T007 설정 응답의 `can_view_settlement`

- RED: `TestSettingsSayWhoSeesTheSettlement`가 값 없음으로 실패했다.
- GREEN: `go test ./server` → ok, 기존 설정 시험 그대로 통과. `server/sqlstore` 전체(-race, DB 필수) 177 통과·0 실패·0 건너뜀, `golangci-lint run ./server/...` 0건.

## T008 웹앱 클라이언트와 타입

- RED: `getSettlement`·`getSettlementPayouts` 시험 2개가 실패했다(메서드 없음).
- GREEN: `npx jest src/client` 통과, `tsc` 0.

## T009 정산 탭

- RED: `settlement_tab.test.tsx`가 모듈 없음으로, 탭 순서와 패널 시험 2개가 실패했다.
- GREEN: jest 전체 46 suites·503개 통과(`src/styles` 포함), `tsc` 0, eslint 0.
- 날짜 시험은 `timeZone: 'UTC'`를 잠시 빼면 실패한다(10월 31일로 밀림). 확인 뒤 되돌렸다.
- 검사는 같은 파일을 리눅스 디스크에 동기화한 사본에서 돌렸다. 마지막 품질 검사(T026)는 작업 폴더에서 `make`로 돌린다.

## T010 지급 완료가 원화 가치를 저장

- RED: `TestDeliveryKeepsThePointValue`가 `krw_recorded` 거짓으로 실패했다. `TestDeliveryIsUndoneWhenItCannotBeAudited`는 구현 전에도 통과하는 되돌림 시험이다(구현 뒤에도 통과).
- GREEN: `server/sqlstore` 전체(-race, DB 필수) 179 통과·0 실패·0 건너뜀. 설정 행 없음·값 없음·값 있음, 승인·반려·취소는 그대로, 설정을 바꾸고 비우고 다시 정해도 줄과 달 합계 그대로(SC-002), 감사 `won_per_point` 있음·없음을 확인했다.

## T011 감사 문장의 1P 원화 가치

- RED: 문장에 "1P 1,000원"이 없어 실패했다. GREEN: `audit_lines.test.ts` 통과. 키가 없는 기존 문장은 그대로다.

## T012 CSV 만들기

- RED: `settlementCSV` 없음으로 컴파일 실패. GREEN: `go test ./server ./server/i18n` → ok. 시작 글자 일곱 가지, 쉼표·따옴표·줄바꿈, 한·영 머리글, BOM·CRLF를 확인했다.

## T013 CSV 주소

- RED: 라우트가 없어 `TestSettlementFile*` 5개가 404 또는 본문 없음으로 실패했다.
- GREEN: `go test ./server ./server/i18n` → ok, `golangci-lint` 0건. 머리말, 130줄 달의 전체 줄과 합계가 화면과 같음(SC-004), 떠난·영구 삭제된 받은 사람과 처리한 사람, 사람 조회 실패 500, 빈 달 404, 400 조건, 꺼진 팀 200, 권한 표, 언어를 확인했다. 저장소의 전체 달 읽기는 T005의 `TestSettlementPagesAddUpToTheTotals`가 확인한다.

## T014 CSV 내려받기 단추

- RED: `utils/download`와 `getSettlementFile`이 없어 세 시험 파일이 실패했다.
- GREEN: jest 전체 47 suites·512개 통과, `tsc` 0, eslint 0. 받은 Blob을 글자로 바꾸지 않고 그대로 저장한다(BOM 유지). 받는 동안 단추는 `aria-disabled`이고 다시 눌러도 요청하지 않는다. 초점을 잃지 않게 `disabled` 대신 썼다. 빈 달과 읽는 중에는 `disabled`다.

## T015 담당자 저장과 감사

- RED: `SettlementManagerIDs`와 새 감사 동작이 없어 컴파일되지 않았다.
- GREEN: `server/sqlstore` 전체(-race, DB 필수) 181 통과·0 실패·0 건너뜀. 추가 둘·제외 하나가 세 줄, 같은 목록·빠진 목록은 0줄, 빈 목록은 모두 뺌, 리워드 담당자와 함께 바꿔도 따로 기록, 감사 실패 때 목록 그대로(FR-004)를 확인했다. 추가·제외 비교는 리워드 담당자와 한 함수로 묶었고 기존 `TestSaveSettingsAuditsRewardManagers`를 고치지 않고 통과했다.

## T016 설정 API의 `settlement_managers`

- RED: 목록 없음, 21명·중복·봇 등이 200으로 받아들여져 실패했다. `TestSettlementManagersDoNothingElse`(FR-003)는 기존 권한 검사를 지키는 시험이라 처음부터 통과한다.
- GREEN: `go test ./server ./server/i18n` → ok, `golangci-lint` 0건. 서로 다른 20명은 저장되고 21명은 거부된다.

## T017 설정 탭의 정산 담당자 칸, T018 담당자 감사 문장

- RED: 칸과 문구가 없어 시험 8개가 실패했고, `AuditAction`에 새 동작이 없어 타입 오류 2건이 났다.
- GREEN: jest 전체 47 suites·521개 통과, `tsc` 0, eslint 0. 목록을 받을 때만 보임, 더하기·빼기·20명 한도, 바꿨을 때만 요청에 넣음, 저장 뒤 갱신, 서버 오류의 칸 표시와 초점을 확인했다. 저장 응답의 `can_view_settlement`는 기존 `onSaved` 경로로 탭에 반영된다.

## T019 끈 팀의 `GET /points/me`

- RED: `TestMyPointsWhenOffKeepWhatIsLeft`의 경우들과 `TestMyPointsWhenOffPages`가 잔액·줄이 없어 실패했다.
- GREEN: `go test ./server` → ok, `golangci-lint` 0건. 잔액과 줄, 줄만, 잔액만, 음수 잔액, 조정한 사람·사유, 커서 이어 읽기를 확인했다. 응답 필드는 다섯 개뿐이다(한도·교환 필드 없음). 둘 다 없는 경우는 고치지 않은 `TestMyPointsWhenOff`가 지킨다.

## T020 포인트 탭 읽기 전용

- RED: 새 시험 5개 중 4개가 실패했다. 나머지 하나(켜진 팀에는 안내 없음)는 무변경을 지키는 시험이라 처음부터 통과한다.
- GREEN: jest 전체 47 suites·526개 통과(`src/styles` 포함), `tsc` 0, eslint 0.

## T021 교환 응답 무변경

- `TestDeliveryAnswersHaveNoWonValue`는 처음부터 통과한다. 응답에 `fulfilled_krw_value`를 잠시 넣자 이 시험과 기존 `TestListHandlerRedemptionsAPI`가 "extra elements"로 실패했다. 되돌린 뒤 다시 통과했고 `server/redemptions_api.go`에는 차이가 없다.

## T022 바뀌지 않는 것 대조

- 기존 시험에서 지워진 줄은 세 줄뿐이다. 두 줄은 모의 저장소 필드의 정렬이고, 한 줄은 오류 키 개수(56 → 58)다. 기존 단언은 바뀌지 않았다.
- 원본 소유 파일은 그대로이고 `server/api.go`는 라우트 등록 한 줄만 늘었다. 마이그레이션은 000013만 더했다.
- `/papi/v1`과 분석을 다루는 파일에 원화·정산 값이 없다(`server/api.go`의 라우트 등록 줄 제외).
- 새 오류 문자열 11개에 금액·잔액 값이 없고 새 로그 줄은 없다.
- `PointMismatches` 대조 시험을 포함한 `server/sqlstore` 전체(-race, DB 필수) 181 통과·0 실패·0 건너뜀.

## T023 i18n

- 웹 594개, 서버 329개로 한국어·영어 키 집합이 같다. 자리표시자 차이는 기존 10개 문구의 한국어 조사뿐이고 새 키(웹 37, 서버 12)에는 없다. 기존 문구는 바뀌지 않았다.
- 새 키는 모두 쓰인다. `rr.audit.action.settlement_manager_*`는 `audit_lines.ts`가 동작 이름으로 만들어 쓴다.

## T024 품질 게이트

리뷰 지적을 고친 뒤 작업 폴더에서 다시 돌린 결과다.

- `go vet ./server/... ./badgesmodel/...` 0, `make check-style` 0, `make dist` 0.
- `make test`(DB 필수): Go 1,026개 통과·0 실패·0 건너뜀(기준선 984), jest 47 suites·526개 통과(기준선 485). 새 실패 0. 주석만 바뀐 Go 패키지 둘(`server`, `server/sqlstore`)은 직전 전체 실행의 캐시 결과다.
- `npx jest src/styles` 26개 통과, `check-workflow-wiring.mjs` OK.

## T025 독립 코드 리뷰

서브에이전트(Opus)가 `4ea0af3..7a8b328`을 Review Focus로 검토했다. Critical 0, Important 0, Minor 4, 병합 가능 판정이다. DB 시험은 리뷰어가 돌리지 않고 SQL과 시험 코드를 읽어 판단했다.

| 지적 | 판정 |
|---|---|
| 달을 옮긴 뒤 CSV가 실패하면 아무 안내가 없다 | Important로 올려 고쳤다. 급여 담당자가 실패를 놓칠 수 있다. 안내에 실패한 달을 넣는다. 시험 2개 RED → GREEN, 전체 통과 |
| 운영에서 쓰지 않는 `SaveTeamRecognitionSettings`가 담당자 감사만 쓰고 목록은 바꾸지 않는다 | 미룸. 리워드 담당자도 같은 기존 모양이고 API는 이 경로를 쓰지 않는다 |
| "더 보기"·"다시 시도"가 사라질 때 초점이 사라지고 더해진 줄을 알리지 않는다 | 미룸. 포인트 관리 탭의 "더 보기"와 같은 기존 모양이라 함께 고치는 편이 낫다 |
| 주석의 요구 번호 세 곳이 틀렸다 | 고쳤다 |

리뷰어가 판단하지 않은 항목은 그대로 둔다: 시간대 변경 때 달 이동(T029에서 문서화), 수식 막기 작은따옴표와 이메일(research R10), 전각 기호(FR-018의 글자 목록 밖), 표시 이름 설정, CSV 내려받기 감사(R14), 관리자 권한 봇(계약), 화면을 연 채 담당자에서 빠진 사람의 오류 문구, 첫 설정 저장 둘이 동시에 올 때의 잠금(기존 모양).

## T026 web-design-guidelines 검토

대상: `settlement_tab.tsx`, `settlement_manager_fields.tsx`, `points_tab.tsx`, 바뀐 `.scss` 둘, 공통 `PeopleFields`(`celebration_fields.tsx`).

- 고침: 받는 중 문구가 "…"로 끝나지 않았다(`rr.settlement.csv_busy`).
- 통과: 표·`dl`·`label` 의미 요소, `focus-visible` 테두리, 숫자 열 `tabular-nums`, 긴 이름 줄바꿈, `Intl` 날짜·숫자, 빈 상태, 오류 `role='alert'`, 달 변경 알림.
- 미룸: "더 보기" 뒤의 초점과 알림(T025 표), 고른 달이 주소에 남지 않음(관리 화면의 다른 탭과 같다).
- 어두운 테마와 좁은 화면은 T027에서 브라우저로 본다.

## T027 로컬 서버 확인 (2026-12-20)

사용자가 배포와 SQL 쓰기(시험 줄 만들기·정리)를 승인했다. 로컬 12.2 서버에 `b67e104` 코드의 번들을 배포했고 마이그레이션 13이 적용됐다. 화면은 헤드리스 Chromium으로 봤다.

1. 시험 팀·사용자 일곱 명을 만들고 포인트를 켰다(1P 100원).
2. 설정 화면에서 정산 담당자를 더해 저장했다. 포인트 관리 탭에 "정산 담당자에 … 님을 더했어요" 줄이 보였다.
3. 리워드 세 건을 신청해 두 건을 지급하고 한 건은 승인만 했다. 지급 응답 필드는 018과 같다.
4. 1P를 120원으로 바꾸자 지급 줄과 달 합계(80P, 8,000원)는 그대로이고 미교환 잔액(870P)은 87,000원에서 104,400원이 됐다.
5. 1P를 비우고 지급한 줄은 "원화 가치 없음"이고 합계에서 1건을 뺐다는 안내가 보였다. 감사 줄의 `won_per_point`는 100·100·없음이다.
6. SQL로 시험 줄 124개를 만들었다. 11월 30일 23:59:59와 11월 1일 0시(팀 시각)는 11월, 12월 1일 0시는 12월에 들어갔다. 기록이 없는 줄은 "당시 가치 미상"이다. 10월 120줄은 "더 보기" 두 번으로 모두 보였고 줄의 합과 달 합계가 8,340P로 같다.
7. **SC-001:** 화면 열기부터 지난달 CSV 받기까지 4.3초(화면 로드 3.9초, 스크립트 입력).
8. 세 달의 CSV를 Python `csv`로 읽었다. BOM·CRLF, 열 10개, 줄 수·포인트·원화 합이 화면과 같다(12월 4줄·140P·9,000원, 11월 3줄·110P·7,000원, 10월 120줄·8,340P·834,000원). `=SUM(A1)`은 `'=SUM(A1)`로 들어 있다. CSV 실패 안내에 달 이름이 나왔다.
9. 정산 API 세 주소: 팀 관리자·정산 담당자 200, 리워드 담당자·구성원·다른 팀 사람 403. 정산 담당자의 한 사람 내역·조정·감사 기록·설정 저장은 모두 403. 리워드 담당자와 구성원 화면에 정산 탭이 없다.
10. 포인트를 끈 뒤에도 정산 탭이 남았다. 받은 적 있는 구성원의 패널은 포인트 탭에 안내·잔액·내역·조정 사유만 보이고 리워드 탭은 없다. 받은 적 없는 구성원에게는 포인트 탭이 없다.
11. 영어 사용자의 화면 문구와 CSV 머리글이 영어다. 밝은 테마, 어두운 테마, 폭 400px을 캡처해 봤다. 좁은 화면에서 표만 옆으로 밀리고 화면은 넘치지 않는다. 어두운 테마의 달 선택 칸도 배경과 글자색이 테마를 따른다. 화면 오류(pageerror) 0건.
12. 정리: 소켓 API로 시험 사용자 7명과 팀 2개를 영구 삭제하고, SQL 한 트랜잭션으로 두 팀의 `rr_` 행 162개를 지웠다. 남은 행 0. 다른 팀의 행은 그대로다. 임시 비밀번호·토큰 파일과 받은 CSV를 지웠다.

미검증: 엑셀·LibreOffice로 CSV 열기(이 환경에 LibreOffice가 없고, 사용자 PC의 엑셀은 열지 않았다), 사람이 직접 쓴 SC-001 시간, 일반 데스크톱 브라우저, 모바일 앱, 게스트 계정(자동 시험으로만 확인).

## T028 수렴 (speckit-converge)

spec FR-001~024와 plan의 결정, tasks T001~T027을 현재 코드와 대조했다(읽기 전용). **수렴**이고 덧붙인 일은 없다.

- SC-001: 통과. 4.3초(스크립트 입력). 사람의 입력 시간은 재지 않았다.
- SC-002: 통과. T010 시험과 T027 4·5단계에서 바뀐 줄 0건.
- SC-003: 통과. T005 달 경계·쪽 합계 시험과 T027 6단계.
- SC-004: 값·줄 수·합계·BOM·수식 막기는 통과. 엑셀 호환 프로그램에서 여는 확인은 미검증이다.
- SC-005: 통과. 권한 표 시험(T004·T006·T013·T016)과 T027 9단계, 응답 필드 시험.
- SC-006: 통과. T024의 결과, 새 실패 0건. 그 뒤로 코드는 바뀌지 않았다.

## T029 문서

`spec-docs/recognition/HANDOFF.md` 4-3절(020 상태, 021·022로 넘기는 사항), `03-roadmap.md`(020 완료), `02-design.md` 5.5(원화 고정·정산 담당자 [결정])·7절(`rr_redemptions`·`rr_settlement_managers`·감사 동작 18종)을 고쳤다.

## T030 마무리

- 사용자 승인(2026-12-20)을 받아 `020-krw-settlement`를 push하고 PR #24(https://github.com/okrbest/okrbest-plugin-badges/pull/24)를 만들었다. 병합은 승인받지 않았다. 반영은 rebase merge로 한다.
- 병합 뒤 worktree와 테스트 DB 컨테이너 `badges-test-pg-020`을 정리한다.
