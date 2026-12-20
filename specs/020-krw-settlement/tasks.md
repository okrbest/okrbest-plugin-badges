---

description: "020 원화 운영 화면(정산) 실행 태스크"
---

# Tasks: 원화 운영 화면(정산)

**Input**: `specs/020-krw-settlement/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 저장소, 달 계산, 권한, API, CSV, 웹앱은 TDD로 만든다(constitution IV). 시험을 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다. 무변경 확인 시험(T021)만 예외다.
- 원화 가치 고정, 합계, 담당자 감사의 원자성은 실제 DB 시험으로 확인한다(`BADGES_TEST_REQUIRE_DB=true`). 로컬 서버와 브라우저 확인은 자동 시험과 따로 적는다.

**Organization**:
- 마이그레이션, 담당자 읽기와 권한 판정, 달 계산은 여러 스토리가 기대므로 Foundational에 둔다.
- P1은 US1(정산 탭) → US2(원화 고정) → US3(CSV) → US4(담당자 지정), P2는 US5(끈 팀) → US6(무변경) 순서다. US1의 시험은 원화 가치가 든 신청 행을 직접 만들어 US2 없이 돌린다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `webapp/src/components/rhs/`, `webapp/src/components/user_popover/`)은 바꾸지 않는다. `server/api.go`에는 라우트 등록 한 줄만 더한다
- 배포한 `000001`~`000012`는 고치지 않는다. 감사 표와 장부는 코드에서 UPDATE·DELETE하지 않는다
- 교환 처리의 응답·DM·장부·재고·잠금 순서는 바뀌지 않는다(FR-023). 기존 시험을 고쳐서 통과시키지 않는다. 바뀐 시그니처의 호출부와 오류 키 개수처럼 목록 길이를 세는 값만 맞춘다
- 금액·잔액은 로그와 오류 문자열에 쓰지 않는다(FR-022). 이메일은 CSV에만 넣는다(research R9)
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 더한다
- 스타일을 고치면 `cd webapp && npx jest src/styles`를 돌린다
- 로컬 서버 배포와 로컬 서버 DB에 SQL로 쓰는 일(시험 줄 만들기·정리 포함)은 사용자 승인 뒤에 한다. push, PR 생성, `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US6)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 메인 체크아웃을 `master`로 돌린 뒤 worktree `.worktrees/020-krw-settlement`를 `020-krw-settlement` 브랜치로 만들고, 그 안의 `.specify/feature.json`이 `specs/020-krw-settlement`를 가리키게 한다. 테스트 DB 컨테이너 `badges-test-pg-020`(PostgreSQL 15)을 띄운다. 기준선(`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test` DB 있음, `make dist`, `cd webapp && npx jest src/styles`)을 재고 `specs/020-krw-settlement/verification.md`를 시작한다.

---

## Phase 2: Foundational

**Purpose**: 모든 스토리가 기대는 스키마·권한·달 계산

- [X] T002 마이그레이션 `server/sqlstore/migrations/000013_settlement.{up,down}.sql`을 만든다(research R3). 표 `rr_settlement_managers`는 data-model.md `SettlementManager.team_id`와 data-model.md `SettlementManager.user_id`, 새 열은 data-model.md `Redemption.fulfilled_krw_value`와 data-model.md `Redemption.krw_recorded`를 따른다. `rr_redemptions_krw_check`, `idx_rr_redemptions_team_fulfilled`를 더하고 data-model.md `AuditLine.action`대로 `rr_audit_log_action_check`를 다시 만든다. down은 data-model.md "down 마이그레이션"을 따른다. 시험을 먼저 쓴다(`server/sqlstore/settlement_store_test.go`): up·down·up 왕복, 기존 지급 완료 줄은 기록 없음으로 남음, 원화 제약이 어긋난 조합·범위 거부, 새 동작 둘 허용·기존 16개 동작 허용·모르는 동작 거부.
- [X] T003 [P] 달 계산을 만든다(`server/settlement.go`, 시험 `server/settlement_test.go`, research R6). `YYYY-MM` 읽기와 형식 거부, 팀 시간대의 달 시작·다음 달 시작(ms), 시각 → 달 문자열, 시각 → 날짜 문자열. 시험을 먼저 쓴다: 자정 전후 1분, 12월 → 1월, 서머타임이 있는 시간대, `2026-13`·`2026-1`·빈 값·뒤에 글자가 붙은 값 거부.
- [ ] T004 담당자 읽기와 권한 판정을 만든다(research R4). `SettlementManagerIDs(teamID)`(`server/sqlstore/settlement_store.go`), 인터페이스 `SettlementStore`와 어댑터(`server/settlement_store.go`), `server/recognition_store.go`의 인터페이스에 끼우기, 테스트용 메모리 저장소(`server/recognition_send_test.go`의 `memSendStore`) 맞추기, `settlementAccess`(`server/settlement_access.go`). 시험을 먼저 쓴다(`server/settlement_access_test.go`): 팀 관리자·시스템 관리자·지정된 활성 구성원은 참, 리워드 담당자·구성원·게스트·팀 관리 권한이 없는 봇·비활성 담당자·떠난 담당자·다른 팀 담당자는 거짓, 두 역할을 겸하면 참.

**Checkpoint**: 스키마, 권한 판정, 달 계산이 준비됐다.

---

## Phase 3: User Story 1 - 정산 담당자가 달별 지급 내역과 원화 합계를 본다 (Priority: P1)

**Goal**: 정산 탭에서 미교환 잔액, 지급 예정, 고른 달의 합계와 줄을 본다.

**Independent Test**: 두 달에 걸친 지급 완료 줄(원화 값 있음·없음·기록 없음)을 만들고 달을 바꿔 가며 건수·포인트·원화 합과 줄이 신청 행과 같은지 본다.

- [ ] T005 [US1] 정산 읽기 저장소를 만든다(`server/sqlstore/settlement_store.go`, research R7·R8, data-model.md "읽기 모델"). 한 `REPEATABLE READ` 읽기 전용 트랜잭션에서 미교환 잔액, 상태별 지급 예정, 첫 지급 시각, 달 합계, 첫 쪽을 읽는 메서드와, `(fulfilled_at, id)` 커서로 줄만 더 읽는 메서드를 만든다. 시험을 먼저 쓴다(`server/sqlstore/settlement_store_test.go`): 떠난 사람 잔액 포함, 다른 팀 제외, 승인 전·승인됨 나눔, 반려·취소 제외, 달 시작 포함·끝 제외, 원화 상태 셋의 건수, `recorded` 줄이 없으면 원화 합 NULL, 합계 = 모든 쪽 줄의 합(SC-003), 같은 시각의 줄이 쪽 사이에서 빠지거나 겹치지 않음, 1P 1,000,000원에서 INT 범위를 넘는 합이 정확, 데이터가 없는 팀.
- [ ] T006 [US1] `GET /settlement`와 `GET /settlement/payouts`를 만든다(`server/settlement_api.go`, `server/api.go` 등록 한 줄, 인터페이스·메모리 저장소, [contracts/api.md](contracts/api.md), research R6·R9). 사람은 `GetUsersByIds` 한 번, 부서는 `orgUnitNames`로 읽는다. 시험을 먼저 쓴다(`server/settlement_api_test.go`): 권한 표의 세 정산 호출 중 이 둘의 모든 칸, `/settlement`는 `month`가 없으면 이번 달이고 형식이 틀리면 400, `/settlement/payouts`는 `month`나 `cursor`가 없거나 형식이 틀리면 400, 범위 밖 달은 빈 결과, 자정 전후 지급의 달과 `fulfilled_date`(팀 시간대), 지금 원화 가치가 비면 위쪽 원화만 null이고 줄과 달 합계는 저장된 값, 지급이 없으면 `first_month` null, 50줄과 커서, 비활성 사용자의 이름, 영구 삭제된 사용자의 빈 이름, 사람 조회 실패 500, 포인트 꺼진 팀 200, 응답에 이메일·처리한 사람·메모·사람별 잔액 없음(SC-005).
- [ ] T007 [US1] 설정 응답에 `can_view_settlement`를 더한다(`server/recognition_api.go`, `server/settlement_access.go`, [contracts/api.md](contracts/api.md) "기존 API 변경"). 시험을 먼저 쓴다(`server/settlement_access_test.go`): GET은 역할별로 맞고, PUT 응답은 팀 관리자라 참이다. 기존 설정 API 시험은 그대로 통과한다.
- [ ] T008 [P] [US1] 웹앱 클라이언트와 타입을 더한다(`webapp/src/client/api.ts`, `webapp/src/types/recognition.ts`, 시험 `webapp/src/client/api.test.ts`). `getSettlement`, `getSettlementPayouts`, 정산 응답 형, 설정 형의 `can_view_settlement?`(옛 서버는 없음).
- [ ] T009 [US1] 정산 탭을 만든다(`webapp/src/components/recognition_admin/settlement_tab.tsx`, `tabs.ts`, `index.tsx`, `admin_view.tsx`, `recognition_admin.scss`, [contracts/ui.md](contracts/ui.md) 1절, CSV 단추 제외). 시험을 먼저 쓴다(`settlement_tab.test.tsx`, `tabs.test.ts`): 탭 노출 조건과 순서, `?tab=settlement` 읽기, 두 묶음의 값, 달 목록(첫 달~이번 달 최근순, 첫 달 없음), 달 바꾸기와 늦은 답 버리기, 원화 상태 셋의 글, 빠진 건수 문장(0건인 종류 생략), 원화 합 null, 지금 원화 가치가 빈 안내, 빈 달, 날짜가 보는 사람 시간대와 상관없이 같음, 부서·이름 없음, 더 보기와 실패, 읽기 실패와 [다시 시도], 세무 안내, 달을 바꾼 결과를 `aria-live='polite'`로 알림, 표를 감싼 칸에 키보드 초점이 감. i18n `rr.admin.tab.settlement`, `rr.settlement.*`.

**Checkpoint**: 팀 관리자가 정산 탭을 본다. 이 시점의 실제 지급 줄은 모두 "당시 가치 미상"이므로 US2 없이 배포하지 않는다.

---

## Phase 4: User Story 2 - 지급 금액이 지급 때의 원화 가치로 고정된다 (Priority: P1)

**Goal**: 지급 완료 때의 1P 원화 가치가 신청과 감사 줄에 남고 이후 바뀌지 않는다.

**Independent Test**: 1P 100원에서 지급 완료한 뒤 120원으로 바꾸고, 그 줄과 달 합계는 100원 기준, 미교환 잔액은 120원 기준인지 본다.

- [ ] T010 [US2] 지급 완료가 원화 가치를 저장하게 한다(`server/sqlstore/redemption_store.go`, research R1·R2). 같은 트랜잭션에서 지금 값을 읽어 data-model.md `Redemption.fulfilled_krw_value`와 data-model.md `Redemption.krw_recorded`를 쓰고, 감사 줄에 data-model.md `AuditLine.detail`의 `won_per_point`를 더한다. `redemptionColumns`와 INSERT·UPDATE를 함께 맞춘다. 시험을 먼저 쓴다(`server/sqlstore/redemption_store_test.go`): 값 있음, 값 비어 있음, 설정 행 없음, 승인·반려·취소는 두 열을 바꾸지 않음, 지급 뒤 설정을 바꾸거나 비우거나 다시 정해도 줄과 달 합계가 그대로(SC-002), 감사 `detail`의 키 있음·없음, 감사 쓰기가 실패하면 상태와 원화 가치가 모두 되돌아감.
- [ ] T011 [US2] 감사 문장에 지급 때의 원화 가치를 보인다(`webapp/src/components/recognition_admin/audit_lines.ts`, 시험 `audit_lines.test.ts`, [contracts/ui.md](contracts/ui.md) 3절). 키가 있으면 메모 앞에 "1P 100원", 없으면 지금과 같은 문장이다. i18n `rr.audit.won_per_point`.

**Checkpoint**: 새 지급의 금액이 고정된다. US1·US2를 함께 쓸 수 있다.

---

## Phase 5: User Story 3 - 정산 담당자가 지급 내역 CSV를 내려받는다 (Priority: P1)

**Goal**: 고른 달의 지급 완료 줄 전체를 엑셀에서 바로 여는 CSV로 받는다.

**Independent Test**: 한글 이름과 `=SUM(A1)` 항목이 있는 달의 CSV를 읽어 줄 수·합계가 정산 응답과 같고, 한글이 온전하며 수식으로 시작하는 셀이 없는지 본다.

- [ ] T012 [P] [US3] CSV 만들기를 순수 함수로 만든다(`server/settlement_csv.go`, 시험 `server/settlement_csv_test.go`, research R10). BOM, CRLF, 열 열 개의 순서, 글자 칸의 수식 막기, 숫자 칸은 단위 없는 정수, `recorded`가 아니면 원화 두 칸 빈칸. 머리글 문구를 `server/i18n/{ko,en}.json`에 더한다([contracts/messages.md](contracts/messages.md)). 시험을 먼저 쓴다: 시작 글자 일곱 가지(`=`, `+`, `-`, `@`, 탭, CR, LF), 쉼표·따옴표·줄바꿈이 든 값을 다시 읽으면 같음, 한·영 머리글.
- [ ] T013 [US3] `GET /settlement/payouts.csv`를 만든다(`server/sqlstore/settlement_store.go`, `server/settlement_store.go`, `server/settlement_api.go`, `server/recognition.go`, [contracts/api.md](contracts/api.md)). 한 SELECT로 그 달의 모든 줄과 처리한 사람을 읽고, 오류 ID `rr.settlement.empty`를 더한다. 시험을 먼저 쓴다(`server/settlement_api_test.go`, `server/sqlstore/settlement_store_test.go`): 응답 머리말과 파일 이름, 50줄이 넘는 달의 전체 줄, 줄 수·포인트 합·원화 합이 `GET /settlement`와 같음(SC-004), 떠난 사람·비활성 사람·영구 삭제된 사람(받은 사람과 처리한 사람 각각), 사람 조회 실패 500, 빈 달 404, `month` 없음 400, 포인트 꺼진 팀 200(FR-015), 권한 표의 모든 칸, 요청한 사람의 언어로 된 머리글, 열은 계약의 열 개뿐이고 메모·사람별 잔액이 없음(SC-005).
- [ ] T014 [US3] CSV 내려받기 단추를 만든다(`webapp/src/utils/download.ts`, `webapp/src/client/api.ts`, `webapp/src/components/recognition_admin/settlement_tab.tsx`, [contracts/ui.md](contracts/ui.md) 1절, research R11). 시험을 먼저 쓴다(`webapp/src/utils/download.test.ts`, `webapp/src/client/api.test.ts`, `settlement_tab.test.tsx`): `Content-Disposition`의 파일 이름과 없을 때의 이름, 임시 주소 해제, 고른 달로 요청, 받는 동안 다시 누를 수 없음, 빈 달 비활성, 실패 문구와 다시 시도, BOM이 사라지지 않음.

**Checkpoint**: 달을 골라 CSV를 받는다.

---

## Phase 6: User Story 4 - 팀 관리자가 정산 담당자를 지정한다 (Priority: P1)

**Goal**: 팀 관리자가 설정에서 정산 담당자를 더하고 빼며, 그 사람은 정산 탭과 CSV만 더 쓴다.

**Independent Test**: 구성원 한 명을 지정하고, 그 사람이 정산 호출은 성공하고 포인트 관리·조정·감사 기록·설정 저장은 403인지 본다.

- [ ] T015 [US4] 담당자 저장과 감사를 만든다(`server/sqlstore/recognition_store.go`, `server/sqlstore/org_store.go`, `server/sqlstore/settlement_store.go`, `server/sqlstore/audit_store.go`, research R5). `TeamRecognitionSettings`에 정산 담당자 목록(nil이면 유지)을 더하고, 같은 트랜잭션에서 비교·교체한 뒤 data-model.md `AuditLine.action`의 새 동작 둘을 사람마다 쓴다. 추가·제외 비교는 리워드 담당자와 공통 함수로 묶는다. 시험을 먼저 쓴다(`server/sqlstore/org_store_test.go`, `server/sqlstore/audit_store_test.go`): 둘 더하고 하나 빼면 세 줄이고 줄마다 종류는 `settings`, 대상은 그 사람, 종류 "설정"으로 거른 목록에 나옴(US6/AC3), 같은 목록·목록 없음은 0줄, 빈 목록은 모두 뺌, 리워드 담당자와 함께 바꿔도 줄이 섞이지 않음, `failAuditWrites`에서 목록이 그대로(FR-004).
- [ ] T016 [US4] 설정 API에 `settlement_managers`를 더한다(`server/recognition_api.go`, `server/settlement_access.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`, [contracts/api.md](contracts/api.md) "기존 API 변경"). 인원과 자격은 data-model.md `SettlementManager.user_id`의 규칙이고 `validNamedPeople`을 쓴다. 시험을 먼저 쓴다(`server/settlement_access_test.go`): 20명 저장·21명 거부, 중복·봇·게스트·비활성·다른 팀 사람 거부와 `field`, 이미 지정된 떠난 사람은 그대로 저장, 필드를 빼면 유지, 목록은 팀 관리자에게만, 정산 담당자의 `PUT /settings`·`GET /points/people/{user_id}`·`POST /points/adjustments`·`GET /audit`가 모두 403(FR-003).
- [ ] T017 [US4] 설정 탭에 "정산 담당자" 칸을 만든다(`webapp/src/components/recognition_admin/settlement_manager_fields.tsx`, `settings_tab.tsx`, `webapp/src/types/recognition.ts`, [contracts/ui.md](contracts/ui.md) 2절). 시험을 먼저 쓴다(`settings_tab.test.tsx`에 묶음 추가): 서버가 목록을 줄 때만 보임, 더하기·빼기·한도, 바꿨을 때만 요청에 넣음, 저장 뒤 목록 갱신, 서버 `field` 오류의 칸 표시와 초점. 저장 뒤 `can_view_settlement`가 화면 탭에 반영된다. i18n `rr.settings.settlement_managers.*`.
- [ ] T018 [P] [US4] 담당자 추가·제외의 감사 문장을 더한다(`webapp/src/components/recognition_admin/audit_lines.ts`, `webapp/src/types/recognition.ts`의 `AuditAction`, 시험 `audit_lines.test.ts`, [contracts/ui.md](contracts/ui.md) 3절). i18n `rr.audit.action.settlement_manager_added`·`rr.audit.action.settlement_manager_removed`.

**Checkpoint**: 경영지원이 자기 계정으로 정산 탭과 CSV를 쓴다. P1이 끝났다.

---

## Phase 7: User Story 5 - 포인트를 끈 팀의 구성원이 남은 잔액과 내역을 본다 (Priority: P2)

**Goal**: 포인트를 끈 팀에서 잔액이나 내역이 있는 구성원이 포인트 탭을 읽기 전용으로 본다.

**Independent Test**: 포인트를 켜고 칭찬을 받은 뒤 끈다. 받은 사람에게는 안내가 있는 탭이 보이고, 받은 적 없는 사람에게는 탭이 없다.

- [ ] T019 [US5] 끈 팀의 `GET /points/me`를 넓힌다(`server/points_api.go`, research R12, [contracts/api.md](contracts/api.md) "기존 API 변경"). 줄 만들기는 켜진 팀과 같은 함수로 묶는다. 시험을 먼저 쓴다(`server/points_api_test.go`): 잔액과 줄, 줄만(잔액 0), 잔액만, 둘 다 없으면 기존 모양 그대로, 조정 줄의 조정한 사람·사유, 커서 이어 읽기, 한도·교환 필드 없음. 기존 `TestMyPointsWhenOff`는 고치지 않는다.
- [ ] T020 [US5] 패널 포인트 탭의 읽기 전용 모양을 만든다(`webapp/src/components/recognition_panel/index.tsx`, `points_tab.tsx`, `recognition_panel.scss`, `webapp/src/types/recognition.ts`의 `MyPoints`, [contracts/ui.md](contracts/ui.md) 4절). 시험을 먼저 쓴다(`points_tab.test.tsx`, `connected_panel.test.tsx`): 안내·잔액·줄이 보이고 남은 한도 없음, 잔액만 있을 때 빈 상태 문구 없음, `entries`가 없으면 탭 없음, 더 보기, 리워드 탭 조건 그대로, 켜진 팀 그대로. i18n `rr.points.off_notice`.

**Checkpoint**: 끈 팀의 구성원이 남은 포인트를 확인한다.

---

## Phase 8: User Story 6 - 기존 동작은 바뀌지 않는다 (Priority: P2)

**Goal**: 교환 처리, 감사·조정, 포인트를 켜지 않은 팀의 동작이 그대로다.

**Independent Test**: 기존 시험을 고치지 않고 모두 통과하고, 교환 응답에 원화 필드가 없다.

- [ ] T021 [US6] 교환 응답 무변경 시험을 더한다(`server/redemptions_handle_test.go`). 원화 가치가 저장된 신청의 지급 완료 응답, 내 신청 목록, 담당자 목록에 원화 가치 필드가 없고 필드 집합이 018 계약과 같은지, 지급 완료 DM 문구가 원화 가치와 상관없이 같은지 본다(FR-022, FR-023). 무변경 확인이라 처음부터 통과하는 시험이다. RED 대신 응답에 원화 필드를 잠시 넣어 시험이 실패하는지 확인하고 되돌린 결과를 `specs/020-krw-settlement/verification.md`에 적는다.
- [ ] T022 [US6] 바뀌지 않는 것을 대조해 `specs/020-krw-settlement/verification.md`에 적는다. `git diff master -- '*_test.go' '*.test.ts' '*.test.tsx'`에서 기존 단언이 바뀌거나 지워지지 않았는지, 원본 소유 파일이 그대로이고 `server/api.go`가 한 줄인지, `/papi/v1`·분석 코드에 정산 값이 없는지, 새 로그·오류 문자열에 금액이 없는지, 017 대조(`PointMismatches`) 시험이 통과하는지 확인한다. 차이가 나오면 원인을 찾아 고친다.

**Checkpoint**: 기존 동작이 그대로임을 확인했다.

---

## Phase 9: Polish & Cross-Cutting Concerns

- [ ] T023 i18n을 검사한다(FR-024). `webapp/i18n/{ko,en}.json`과 `server/i18n/{ko,en}.json`의 키 집합과 자리표시자가 같고 새 키가 모두 쓰이는지 확인해 verification.md에 적는다.
- [ ] T024 품질 게이트를 돌린다(SC-006). `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB), `make dist`, `cd webapp && npx jest src/styles`. T001 기준선 대비 새 실패가 0인지 `specs/020-krw-settlement/verification.md`에 적는다.
- [ ] T025 독립 코드 리뷰(서브에이전트, requesting-code-review)를 받는다. [plan.md](plan.md)의 Review Focus를 넘긴다. Critical·Important는 회귀 시험을 먼저 실패시킨 뒤 고치고(receiving-code-review), Minor는 판정과 함께 `specs/020-krw-settlement/verification.md`에 남긴다.
- [ ] T026 web-design-guidelines로 `settlement_tab.tsx`, `settlement_manager_fields.tsx`, `points_tab.tsx`, 바뀐 `.scss`와 관련 공통 컴포넌트(`webapp/src/components/recognition_admin/`, `webapp/src/components/recognition_panel/`)를 검토한다. 지적을 고치거나 판정을 verification.md에 적는다.
- [ ] T027 로컬 12.2 서버에서 [quickstart.md](quickstart.md) 4절 1~12단계를 실행한다(배포와 SQL 쓰기는 각각 사용자 승인 뒤). SC-001 시간을 재고, LibreOffice로 CSV를 열고, 기본·어두운 테마와 좁은 화면을 본다. 시험 사용자·팀은 로컬 API로 지우고 임시 비밀번호·토큰 파일도 지운다. 하지 못한 확인은 미검증으로 적는다.
- [ ] T028 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-006별 결과를 `specs/020-krw-settlement/verification.md`에 적는다. 남은 일은 tasks.md에 덧붙인다.
- [ ] T029 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(020 상태, 021·022로 넘기는 사항, 팀 시간대를 바꾸면 달 경계 근처 지급이 옮겨 가는 한계), `spec-docs/recognition/03-roadmap.md`(020 완료), `spec-docs/recognition/02-design.md` 5.5(지급 때 원화 고정, 정산 담당자)·7절(새 표와 열).
- [ ] T030 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 `specs/020-krw-settlement/verification.md`에 기록한다. 병합 뒤 worktree와 테스트 DB 컨테이너를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → Phase 3(US1) → Phase 4(US2) → Phase 5(US3) → Phase 6(US4) → Phase 7(US5) → Phase 8(US6) → Phase 9.
- 스토리 의존:
  - US1은 Phase 2만 필요하다.
  - US2는 T002만 필요하다. 달 합계 고정 시험은 T005를 쓴다.
  - US3은 US1의 저장소·API·탭 위에 더한다.
  - US4는 T002·T004·T007이 필요하고, CSV 권한 확인은 T013 뒤에 완성된다.
  - US5는 다른 스토리와 독립이다.
  - US6은 US1~US5 뒤다.
- T002 → T004. T003은 T002와 병렬로 할 수 있다.
- T005 → T006 → T007 → T009. T008은 계약만 보고 T005~T007과 병렬로 할 수 있고, T009보다 먼저 끝나야 한다.
- T012 → T013 → T014. T012는 T010·T011과 병렬로 할 수 있다.
- T015 → T016 → T017. T018은 T015·T016과 병렬로 할 수 있지만 `types/recognition.ts`를 함께 고치는 T017과는 순서대로 한다.
- T019 → T020.
- T023~T030은 순서대로 한다. 수렴(T028)은 문서 갱신(T029) 전에 한다.

## Parallel Example

```text
# Phase 2
T002 마이그레이션 (server/sqlstore/migrations/, server/sqlstore/settlement_store_test.go)
T003 달 계산 (server/settlement.go)

# US1
T005 정산 읽기 저장소 (server/sqlstore/settlement_store.go)
T008 웹앱 클라이언트·타입 (webapp/src/client/api.ts, webapp/src/types/recognition.ts)

# US2·US3
T010 원화 가치 저장 (server/sqlstore/redemption_store.go)
T012 CSV 만들기 (server/settlement_csv.go)

# US4
T016 설정 API (server/recognition_api.go, server/settlement_access.go)
T018 감사 문장 (webapp/src/components/recognition_admin/audit_lines.ts)
```

US2, US5는 혼자 돌려볼 수 있다. US5의 서버(T019)는 Phase 2 뒤 언제든 시작할 수 있다.

## Implementation Strategy

- **MVP**: Phase 1~4(US1 + US2). 팀 관리자가 달별 지급 금액을 보고, 그 금액이 바뀌지 않는다. US1만 배포하면 새 지급까지 "당시 가치 미상"으로 남고 나중에 되살릴 수 없으므로 둘을 함께 낸다.
- **증분**: US3(CSV)으로 자료를 넘기고, US4(담당자 지정)로 경영지원이 직접 쓴다. US5는 끈 팀의 구성원을 돕고, US6은 무변경을 증명한다.
- 각 Checkpoint에서 해당 스토리의 시험과 기존 시험을 함께 돌린다.
- 실행 방식은 executing-plans(순차, TDD)다. [P]는 병렬로 할 수 있다는 표시이고 반드시 나눠 맡기라는 뜻이 아니다.
