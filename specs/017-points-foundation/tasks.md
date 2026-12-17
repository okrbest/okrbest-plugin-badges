---

description: "017 감사 포인트 기반 실행 태스크"
---

# Tasks: 감사 포인트 기반

**Input**: `specs/017-points-foundation/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 저장소, 한도·잔액 규칙, 파서, 보내기 검사, API, 대조 일, 웹앱은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 장부·잔액·한도는 실제 DB 테스트로 확인한다(`BADGES_TEST_REQUIRE_DB=true`). 로컬 서버 확인과 브라우저 확인은 자동 테스트와 따로 기록한다.

**Organization**:
- 마이그레이션, 팀 포인트 설정 읽기·쓰기, 저장소 인터페이스, 이번 달 시작 계산은 여러 스토리가 기대므로 Foundational에 둔다.
- US1(포인트 붙여 보내기)·US2(취소 환불)는 P1, US3(패널 탭)·US4(팀 설정)·US5(장부·잔액 일치)는 P2, US6(꺼진 팀 그대로)은 P3이다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/store.go`, `server/plugin.go`, `webapp/src/index.tsx`)은 바꾸지 않는다. `server/api.go`에는 `initializePointsAPI(apiRouter)` 등록 한 줄만 더한다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 배포한 `000001`~`000009`는 고치지 않는다. 장부(`rr_point_ledger`)는 UPDATE·DELETE하지 않는다
- 포인트가 꺼진 팀의 칭찬 보내기·카드·패널 동작은 바뀌지 않는다(한 줄 명령 `+N` 거부만 예외, FR-022). 기존 테스트를 고쳐서 통과시키지 않는다
- 잔액·내역 값은 로그와 오류 문자열에 쓰지 않는다. 다른 사람의 잔액·내역을 돌려주는 경로를 만들지 않는다(FR-020)
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 추가한다
- 스타일을 고치면 `cd webapp && npx jest src/styles`를 돌린다
- 로컬 서버 DB에 SQL로 쓰는 일(시험 데이터 정리 포함)은 사용자 승인 뒤에 한다. push, PR 생성과 `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US6)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree(`.worktrees/017-points-foundation`)를 준비하고 `.specify/feature.json`이 `specs/017-points-foundation`을 가리키게 한다. 테스트 DB 컨테이너 `badges-test-pg-017`(postgres:15-alpine)을 띄우고 기준선(`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test` DB 있음, `make dist`, `cd webapp && npx jest src/styles`)을 잰 뒤 `specs/017-points-foundation/verification.md`를 시작한다.

---

## Phase 2: Foundational

**Purpose**: 모든 스토리가 기대는 스키마·설정·인터페이스

- [X] T002 마이그레이션 `server/sqlstore/migrations/000010_points.{up,down}.sql`을 만든다. [data-model.md](data-model.md)의 팀 포인트 설정 `rr_team_settings.points_enabled`·`points_monthly_allowance`·`points_per_recipient_max`·`points_krw_value`·`points_show_on_card`, 받는 사람 포인트 `rr_recognition_recipients.points`, 포인트 거래 `rr_point_ledger`(data-model.md `rr_point_ledger.kind`, `rr_point_ledger.delta`, `rr_point_ledger.ref_type`, `rr_point_ledger.ref_id`, `rr_point_ledger.actor_id`, `rr_point_ledger.memo`, `rr_point_ledger.idempotency_key`, 내역 인덱스), 잔액 `rr_point_balances`(data-model.md `rr_point_balances.balance`, `rr_point_balances.updated_at`, PK), `rr_recognitions(team_id, sender_id, created_at)` 인덱스. 실제 DB 왕복 테스트(up·down·up, 기존 칭찬 `points`=0)를 `server/sqlstore/points_store_test.go`에 둔다.
- [X] T003 팀 포인트 설정을 읽고 쓴다(`server/sqlstore/recognition_store.go`). `sqlstore.PointSettings`와 `WeeklySettings.Points`, 저장한 적 없는 팀은 기본값, `Points`가 nil인 저장은 포인트 열을 건드리지 않음(research R6). 실제 DB 테스트를 먼저 쓴다.
- [X] T004 저장소 인터페이스 `server/points_store.go`(`PointsStore`, `RecognitionStore`에 포함)와 어댑터를 만들고, 테스트용 메모리 저장소가 컴파일되게 맞춘다.
- [X] T005 [P] 이번 달 시작(팀 시간대 1일 0시)과 남은 한도 계산을 순수 함수로 만든다(`server/points.go`, `server/points_test.go`). 표 테스트: 월 경계(1월 31일 23:59 → 2월 1일 00:00), 시간대 차이(서울·UTC·하와이), 한도를 줄인 뒤 남은 한도 0 아래 없음(FR-009).

**Checkpoint**: 스키마·설정·인터페이스가 준비됐다.

---

## Phase 3: User Story 1 - 칭찬에 포인트를 붙여 보낸다 (Priority: P1) 🎯 MVP

**Goal**: 포인트가 켜진 팀에서 다이얼로그·한 줄 명령으로 포인트를 붙여 보내고, 장부·잔액·한도가 한 트랜잭션으로 바뀐다.

**Independent Test**: 두 사람에게 10P씩 보내면 장부 두 줄, 두 사람 잔액 +10, 보낸 사람 남은 한도 -20. 한도를 넘으면 아무것도 남지 않는다.

- [X] T006 [US1] `CreateRecognition`에 포인트를 더한다(`server/sqlstore/recognition_store.go`, `server/sqlstore/points_store.go`). research R1·R2·R4 순서: 잔액 행 만들기·ID 순서 잠금(data-model.md `rr_point_balances`의 잠금 행 규칙, `rr_point_balances.updated_at` 갱신) → 이번 달 쓴 양 → 한도·최대 검사(`*PointsAllowanceError{Remaining}`) → 칭찬·받는 사람(data-model.md `rr_recognition_recipients.points`)·가치 → 장부 `recognition` 줄(data-model.md `rr_point_ledger.kind`, `rr_point_ledger.delta`, `rr_point_ledger.ref_type`·`rr_point_ledger.ref_id`·`rr_point_ledger.actor_id`, `rr_point_ledger.idempotency_key`) → 잔액(data-model.md `rr_point_balances.balance`). 포인트 0이면 장부·잔액 변화 없음. `GetRecognition`이 포인트를 돌려준다. 실제 DB 테스트를 먼저 쓴다(US1 AC1·AC2·AC8).
- [X] T007 [US1] `DeleteRecognition`(게시 실패 되돌림)을 트랜잭션으로 바꾸고 칭찬 행을 지우기 전에 받는 사람마다 `recognition_cancel` 줄(data-model.md `rr_point_ledger.kind`, `rr_point_ledger.delta`, `rr_point_ledger.idempotency_key`)과 잔액 감소를 남긴다(`server/sqlstore/recognition_store.go`, research R3). 실제 DB 테스트(US1 AC9, SC-003).
- [X] T008 [P] [US1] 한 줄 명령 파서에 `+N`을 더한다(`server/recognition_send_parse.go`, 테스트 `server/recognition_send_parse_test.go`). contracts/ui.md §2 문법: `@` 뒤 `#` 앞·뒤 위치, 두 번이면 표시(`pointsTwice`), `+abc`·`+`는 메시지, 기존 사례 그대로(research R8).
- [X] T009 [US1] 보내기 검사와 저장을 연결한다(`server/recognition_send.go`, `server/recognition_send_command.go`). 팀 설정을 읽어 포인트 검사(정수·0 이상·최대·남은 한도, 꺼진 팀의 `+N`·두 번 거부), `storeRecognition`이 한도 정보를 넘기고 `PointsAllowanceError`를 `points_over_allowance`로 바꾼다. 오류 키는 contracts/api.md §4·contracts/messages.md. plugintest 테스트를 먼저 쓴다(US1 AC2~AC5).
- [X] T010 [US1] 다이얼로그에 포인트 칸을 더한다(`server/recognition_send_dialog.go`). 켜진 팀만 숫자 칸·도움말(남은 한도·최대), 빈 값 0, 오류는 `points` 칸 오류. 꺼진 팀의 다이얼로그는 지금과 같다(US1 AC6). 테스트 `server/recognition_send_dialog_test.go`.
- [X] T011 [US1] 서버 문구에 포인트 줄을 넣는다(`server/recognition_send_messages.go`, `server/recognition_send.go`, `server/i18n/{ko,en}.json`). contracts/messages.md의 키와 넣는 곳(공개 게시물 `Message`, 비멤버 DM, 감사 메시지 카드, 보낸 사람 사본), 설정 조합별 넣기·빼기. 테스트를 먼저 쓴다(US1 AC7, FR-018).
- [X] T012 [US1] 칭찬 상태 API의 `recipients[].points`를 채운다(`server/recognition_card.go`). 켜짐+카드 표시 켜짐+포인트>0일 때만 값, 아니면 `null`, 요청 시점 설정(research R9, contracts/api.md §3). 테스트 `server/recognition_card_test.go`(패널 목록 항목 포함).
- [X] T013 [P] [US1] 웹앱 카드에 포인트 칩을 더한다(`webapp/src/types/recognition.ts`, `webapp/src/components/recognition_card/card_view.tsx`, `webapp/i18n/{ko,en}.json` `rr.card.points_one`·`rr.card.points_each`). contracts/ui.md §3: 값이 있을 때만, 한 명·여러 명 문구, 접근 이름, 기존 칩 모양. jest를 먼저 쓴다.

**Checkpoint**: 포인트를 붙여 보내고 카드에서 본다.

---

## Phase 4: User Story 2 - 15분 안에 취소하면 포인트가 돌아간다 (Priority: P1)

**Goal**: 모든 15분 안 취소 경로에서 환불하고 한도를 그 달로 돌린다.

**Independent Test**: 10P 칭찬을 보내고 취소하면 잔액 원상, 장부 +10·-10, 한도 원상.

- [X] T014 [US2] `CancelRecognition`이 칭찬 행을 지우기 전에 같은 트랜잭션에서 환불한다(`server/sqlstore/recognition_card_store.go`, research R3·R4). 실제 DB 테스트: 두 사람 환불, 포인트를 끈 뒤 취소해도 환불, 월 경계 취소 시 이번 달 한도 변화 없음, 두 번째 취소는 `ErrRecognitionNotFound`이고 되돌림 줄 하나(US2 AC1·AC4·AC5·AC6).
- [X] T015 [US2] 취소 경로 테스트를 더한다(`server/recognition_card_api_test.go`, `server/recognition_card_hooks_test.go`). 보낸 사람 취소, 보낸 사람이 아닌 사람의 15분 안 카드 삭제가 모두 환불 저장소 경로를 탄다. 15분 뒤 삭제는 포인트를 그대로 둔다(US2 AC2·AC3, FR-011·FR-012). 모자란 곳이 있으면 고친다.

**Checkpoint**: 칭찬과 포인트가 함께 사라진다.

---

## Phase 5: User Story 3 - 패널 "포인트" 탭에서 내 잔액과 내역을 본다 (Priority: P2)

**Goal**: 본인의 잔액·남은 한도·내역을 패널에서 본다.

**Independent Test**: 두 번 받고 한 번 취소된 사람이 탭에서 잔액과 세 줄 내역을 본다.

- [X] T016 [US3] 저장소 `PointsSummary(teamID, userID, monthStart)`(잔액·쓴 양)와 `ListPointEntries(teamID, userID, cursor, limit)`(`(created_at, id)` 내림차순)를 만든다(`server/sqlstore/points_store.go`). 실제 DB 테스트를 먼저 쓴다.
- [X] T017 [US3] `GET /points/me`를 만든다(`server/points_api.go`, `server/api.go`에 `initializePointsAPI(apiRouter)` 한 줄). contracts/api.md §2: 꺼진 팀 `{enabled:false}`, 요약, 20개 커서, 잘못된 커서 400, `permalink`는 남아 있고 볼 수 있는 칭찬만(010 보기 판정), 게스트·비멤버 403. 테스트 `server/points_api_test.go`를 먼저 쓴다(US3 AC3~AC7, SC-006).
- [X] T018 [P] [US3] 웹앱 클라이언트와 형식을 더한다(`webapp/src/client/api.ts` `getMyPoints`, `webapp/src/types/recognition.ts` `MyPoints`, `webapp/src/types/general.ts` `PanelTab`에 `points`).
- [X] T019 [US3] 패널 "포인트" 탭을 만든다(`webapp/src/components/recognition_panel/points_tab.tsx`, `panel_tabs.tsx`, `panel.tsx`, `recognition_panel.scss`, `webapp/i18n/{ko,en}.json` `rr.panel.tab_points`·`rr.points.*`). contracts/ui.md §4: `enabled`일 때만 탭, 요약·내역·링크 있는 줄과 없는 줄·더 보기·빈 화면·오류·키보드 탭 이동, 색으로 구분하지 않음, `tabular-nums`. jest를 먼저 쓴다(US3 AC1·AC2·AC5·AC6). 스타일 규칙 검사를 돌린다.

**Checkpoint**: 받은 포인트가 보인다.

---

## Phase 6: User Story 4 - 팀 관리자가 포인트를 켜고 수치를 정한다 (Priority: P2)

**Goal**: 설정 API와 설정 탭으로 포인트를 켜고 수치를 정한다.

**Independent Test**: 포인트를 켜고 한도 50P로 저장하면 다이얼로그 도움말과 패널 탭이 새 값을 따른다.

- [X] T020 [US4] 설정 GET·PUT에 `points`를 더한다(`server/recognition_api.go`). contracts/api.md §1: GET 기본값, PUT 빼면·`null`이면 유지, 필드 빠짐·범위(data-model.md 팀 포인트 설정 `points_monthly_allowance`·`points_per_recipient_max`·`points_krw_value`)·최대>한도 400, 구성원 403. 테스트 `server/recognition_api_test.go`를 먼저 쓴다(US4 AC1·AC2·AC5·AC6·AC7).
- [X] T021 [US4] 웹앱 설정 탭에 "포인트" 묶음을 더한다(`webapp/src/components/recognition_admin/points_fields.tsx`, `settings_tab.tsx`, `webapp/src/client/api.ts`, `webapp/src/types/recognition.ts`, `webapp/i18n/{ko,en}.json` `rr.settings.points.*`). contracts/ui.md §5: 기본값, 숫자 칸 `inputmode`, 범위 오류와 `aria-invalid`, 바뀐 경우에만 `points` 전송, 구성원 읽기 전용 줄. jest를 먼저 쓴다(US4 AC1~AC5). 스타일 규칙 검사를 돌린다.

**Checkpoint**: 팀 관리자가 포인트를 운영한다.

---

## Phase 7: User Story 5 - 장부와 잔액이 항상 맞는다 (Priority: P2)

**Goal**: 동시 요청에서도 한도·장부·잔액이 맞고, 매일 대조한다.

**Independent Test**: 동시 시험 뒤 한도 초과 0건, 사람마다 장부 합계 = 잔액.

- [X] T022 [US5] 동시 시험을 실제 DB로 쓴다(`server/sqlstore/points_store_test.go`). 남은 한도 30P에서 10P 칭찬 5개 동시 → 3개 성공, A→B·B→A 동시 반복 → 교착 없음, 지급과 취소 겹침 → 사람마다 `SUM(delta) = balance`(US5 AC1~AC3, SC-001). 실패하면 T006·T014를 고친다.
- [X] T023 [US5] 대조를 만든다. 저장소 `PointMismatches(teamID)`(`server/sqlstore/points_store.go`)와 일 `points_reconcile`(`Daily{3,0}`, `server/points.go`, `server/notification_kinds.go`). 어긋난 사람의 수와 사용자 ID만 경고 로그, 값은 고치지 않음, nil 반환(research R11). 테스트를 먼저 쓴다(US5 AC4, FR-016).

**Checkpoint**: 장부가 믿을 만하다.

---

## Phase 8: User Story 6 - 포인트를 켜지 않은 팀은 그대로다 (Priority: P3)

**Goal**: 포인트 기능이 다른 기능을 바꾸지 않는다.

**Independent Test**: 포인트를 켜지 않은 팀에서 기존 자동 검사가 모두 통과한다.

- [X] T024 [US6] 기존 동작을 테스트로 확인한다(FR-022, SC-007): 꺼진 팀의 다이얼로그·명령·메시지 메뉴·팝오버 보내기 결과가 같음(`+N` 거부만 예외), 켜진 팀에서도 함께 칭찬·15분 수정은 포인트를 바꾸지 않음, 주간 감사 타임·개인 요약·리더 독려 집계가 같음, 다른 플러그인용 API에 포인트 없음(`server/*_test.go`). 모자란 곳이 있으면 고친다.

---

## Phase 9: Polish & Cross-Cutting Concerns

- [X] T025 [P] 웹앱 i18n 키 일치(FR-021)와 서버 i18n 카탈로그 검사를 확인한다(`webapp/i18n/{ko,en}.json`, `server/i18n/{ko,en}.json`).
- [X] T026 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`, `cd webapp && npx jest src/styles`. 기준선 대비 새 실패 0(SC-007)
- [X] T027 독립 코드 리뷰(Opus)를 받고 중요 지적을 해결한다. Review Focus는 [plan.md](plan.md) "프로젝트 검토"의 목록이다. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [X] T028 web-design-guidelines로 카드 칩·패널 탭·설정 묶음 변경 파일과 문구를 검토한다. 브라우저 확인과 동작 테스트 결과를 따로 적는다.
- [X] T029 로컬 12.2 서버에서 [quickstart.md](quickstart.md) 5절을 실행하고 verification.md에 적는다(SC-004, SC-005). SC-004는 같은 서버·같은 사람으로 포인트 없이 보내기와 포인트 붙여 보내기 시간을 각각 세 번 재어 중앙값 차이를 적는다. 시험 데이터는 API로 지울 수 있는 것은 API로 지우고, SQL이 필요한 정리는 사용자 승인 뒤 한다.
- [X] T030 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-007별 결과를 verification.md에 적는다.
- [X] T031 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(3단계 진행 절, 017 상태, 018로 넘기는 사항: 음수 잔액 규칙, 장부 kind 추가 방법, 잠금 순서), `spec-docs/recognition/03-roadmap.md`(017 완료), `spec-docs/recognition/02-design.md` 5.5(팀 시간대 초기화, 함께 칭찬 포인트 제외, 표시 설정 규칙).
- [ ] T032 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree와 테스트 DB 컨테이너를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US1 → US2 → US3 → US4 → US5 → US6 → Polish
- T002 → T003·T006·T007·T014·T016. T003·T004 → T009·T012·T017·T020. T005 → T009·T017
- T006 → T007·T009 → T010·T011. T008 → T009. T012 → T013(필드 계약만 따르므로 T013을 먼저 시작해도 된다)
- T006·T007 → T014 → T015. T014 → T022
- T016 → T017 → T019. T018 → T019. T020 → T021
- T006·T014 → T022. T016 → T023
- T024는 T023 뒤에 한다. T025~T032는 순서대로 한다. T033(수렴)은 T031 전에 한다

## Parallel Opportunities

- T005(순수 함수)는 T002~T004와 동시에 할 수 있다.
- T008(파서)은 T006·T007과 동시에 할 수 있다. T013(카드 칩)·T018(웹앱 형식)은 서버 태스크와 동시에 할 수 있다.
- T006·T007·T014·T016·T023은 같은 `server/sqlstore/points_store.go`를 바꾸므로 같은 실행자가 차례로 한다.
- 실행자는 executing-plans로 순서대로 직접 실행하므로 실제로는 순차다.

## Implementation Strategy

- MVP는 US1+US2다. 포인트를 붙여 보내고 취소하면 환불된다. 둘 중 하나만으로는 장부가 칭찬과 어긋나므로 함께 끝낸 뒤 배포할 수 있다.
- 그다음 US3으로 받은 포인트를 보이고, US4로 팀 관리자가 화면에서 켜게 한다(그 전에는 테스트에서 설정 저장소로 켠다). US5로 동시성과 대조를 확인하고 US6으로 기존 기능을 확인한다.
- 팀이 실제로 켤 수 있는 화면(US4)이 있어야 하므로 배포는 US1~US5가 끝난 뒤에 한다.

---

## Phase 10: Convergence

- [X] T033 quickstart 5절 6단계의 한 줄 명령 예시를 남은 한도만 넘고 1인당 최대 안인 포인트와 10자 이상 메시지로 고친다(`specs/017-points-foundation/quickstart.md`) per FR-006 (contradicts)
