---

description: "019 감사 기록과 잔액 조정 실행 태스크"
---

# Tasks: 감사 기록과 잔액 조정

**Input**: `specs/019-audit-adjustment/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 감사 표, 조정 규칙, 경로별 감사 줄, 권한·비공개, API, DM, 웹앱은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 장부·잔액·감사 줄·원자성은 실제 DB 테스트로 확인한다(`BADGES_TEST_REQUIRE_DB=true`). 로컬 서버 확인과 브라우저 확인은 자동 테스트와 따로 기록한다.

**Organization**:
- 마이그레이션, 감사 도우미·읽기, 장부 종류·memo, 저장소 인터페이스, 조정 입력 검증과 오류 ID는 여러 스토리가 기대므로 Foundational에 둔다.
- P1은 US1(한 사람의 내역) → US2(조정) → US3(감사 기록) 순서다. 조정은 내역 화면에서 열고, 감사 기록은 조정을 포함한 모든 경로를 다루므로 이 순서로 한다. P2는 US4(기존 동작·원자성)다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/store.go`, `server/plugin.go`, `webapp/src/index.tsx`)은 바꾸지 않는다. `server/api.go`에는 새 라우트 등록 한 줄만 더한다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 배포한 `000001`~`000011`은 고치지 않는다. 장부(`rr_point_ledger`)와 감사 표(`rr_audit_log`)는 UPDATE·DELETE하지 않는다
- 포인트를 켜지 않은 팀과 018 교환의 기존 동작·응답은 바뀌지 않는다(FR-020). 기존 테스트를 고쳐서 통과시키지 않는다. 시그니처가 바뀐 호출부만 맞춘다
- 잔액·조정 금액은 로그와 오류 문자열에 쓰지 않는다(FR-019). 관리자용 응답에 감사 메시지의 보낸 사람을 넣지 않는다(FR-004)
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 추가한다
- 스타일을 고치면 `cd webapp && npx jest src/styles`를 돌린다
- 로컬 서버 배포와 로컬 서버 DB에 SQL로 쓰는 일(시험 데이터 정리 포함)은 사용자 승인 뒤에 한다. push, PR 생성과 `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US4)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree(`.worktrees/019-audit-adjustment`)를 준비하고 `.specify/feature.json`이 `specs/019-audit-adjustment`를 가리키게 한다. 테스트 DB 컨테이너 `badges-test-pg-019`(postgres:15-alpine)를 띄우고 기준선(`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test` DB 있음, `make dist`, `cd webapp && npx jest src/styles`)을 잰 뒤 `specs/019-audit-adjustment/verification.md`를 시작한다.

---

## Phase 2: Foundational

**Purpose**: 모든 스토리가 기대는 스키마·감사 도우미·장부 확장·인터페이스

- [X] T002 마이그레이션 `server/sqlstore/migrations/000012_audit.{up,down}.sql`을 만든다(research R1·R5). [data-model.md](data-model.md)의 `rr_audit_log.id`, `rr_audit_log.team_id`, `rr_audit_log.actor_id`, `rr_audit_log.subject_id`, `rr_audit_log.category`(CHECK), `rr_audit_log.action`(CHECK, data-model.md의 action 목록), `rr_audit_log.entity_type`, `rr_audit_log.entity_id`, `rr_audit_log.detail`(JSONB), `rr_audit_log.request_key`(부분 유일 인덱스), `rr_audit_log.created_at`과 인덱스 세 개, `rr_point_ledger.kind` CHECK에 `adjustment`를 더해 다시 만든다. down은 개발용 머리말과 함께 data-model.md의 순서를 따른다. 실제 DB 왕복 테스트(up·down·up, 017·018 장부 줄 보존, 새 CHECK가 `adjustment`를 받고 다른 값은 거부, 잘못된 category·action 거부)를 `server/sqlstore/audit_store_test.go`에 둔다.
- [X] T003 감사 도우미와 읽기를 만든다(`server/sqlstore/audit_store.go`, research R1·R2·R9). `AuditLine` 형, `addAuditLines(tx, lines...)`(빈 목록이면 아무것도 안 함), `ListAuditLines(teamID, AuditFilter{Category, UserID}, before *AuditCursor, limit)`(사람 조건은 data-model.md `rr_audit_log.actor_id` 또는 `rr_audit_log.subject_id`, 최근 것부터). 테스트를 먼저 쓴다: 쓰고 읽기, 종류·사람 필터, 커서 이어 읽기, 다른 팀 줄 안 보임, 저장소 코드(`server/sqlstore/*.go`, 테스트 제외)에 `rr_audit_log`를 바꾸는 UPDATE·DELETE 문자열이 없음.
- [X] T004 017 장부를 넓힌다(`server/sqlstore/points_store.go`, research R5·R7). `PointKindAdjustment`, `pointRefAdjustment`, `addPointLine`에 memo 인자(data-model.md `rr_point_ledger.memo`, 기존 호출은 빈 값), `ListPointEntries`가 칭찬 공개 범위(`private`)와 memo를 함께 읽게 한다. 새 사례(memo가 저장·조회됨, 감사 메시지 줄에 `private`가 참)를 먼저 쓰고 017·018 테스트가 그대로 통과하는지 본다.
- [X] T005 저장소 인터페이스와 어댑터에 `ListAuditLines`, `AdjustPoints`(시그니처만, 구현은 T011), 넓어진 `ListPointEntries`를 더하고(`server/recognition_store.go`), 테스트용 메모리 저장소가 컴파일되며 감사 줄을 모아 두게 한다.
- [X] T006 [P] 조정 입력 검증과 오류 ID를 만든다(`server/points_admin.go`, `server/points_admin_test.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`). 금액·사유·요청 키 검증(data-model.md "조정 규칙"의 금액·사유 행, data-model.md `rr_audit_log.request_key`. 계약은 26~64자로 더 좁히고 어기면 기존 `rr.request.invalid`), 오류 ID `rr.adjust.amount_invalid`·`rr.adjust.reason_required`·`rr.adjust.reason_length`·`rr.adjust.self`·`rr.adjust.not_enough_redeemable`·`rr.points.person_not_found`와 문구([contracts/messages.md](contracts/messages.md)). 오류 키 개수 시험을 새 수로 맞추고, 표 테스트(0, 1, 100000, 100001, 공백 사유, 500·501자, 요청 키 없음·25·26·64·65자)를 먼저 쓴다.

**Checkpoint**: 스키마·감사 도우미·장부 확장·인터페이스·검증이 준비됐다.

---

## Phase 3: User Story 1 - 팀 관리자가 한 사람의 포인트 내역을 본다 (Priority: P1) 🎯 MVP

**Goal**: 팀 관리자가 포인트 관리 탭에서 구성원을 찾아 잔액·교환할 수 있는 포인트·내역을 본다. 감사 메시지 줄에는 보낸 사람이 없다.

**Independent Test**: 공개 칭찬·감사 메시지·교환·환불이 있는 사람을 찾아 잔액과 내역이 장부와 같고, 감사 메시지 줄의 `actor_id`·`recognition_id`·`permalink`가 응답에서 `null`인지 본다. 담당자·구성원은 403이다.

- [X] T007 [US1] `GET /points/people/{user_id}` 시험을 먼저 쓴다(`server/points_admin_api_test.go`, [contracts/api.md](contracts/api.md)). 팀 관리자·시스템 관리자 200, 리워드 담당자·구성원·게스트·다른 팀 사람 403, 봇·게스트·비활성·다른 팀 대상 404, 감사 메시지 줄 비공개(FR-004), 공개 칭찬 링크는 관리자가 볼 수 있을 때만, 교환·환불 줄의 항목 이름, 조정 줄의 `actor_id`·`reason`, 포인트 꺼진 팀에서도 200, 커서 이어 읽기.
- [X] T008 [US1] 핸들러를 만든다(`server/points_admin_api.go`, research R7·R8). 권한은 `recognitionAccessFor(...).admin`, 대상 검사는 활성 팀 멤버이고 봇·게스트 아님, 잔액·교환할 수 있는 포인트는 018 `RedeemablePoints`, 링크는 기존 `pointEntryLink`를 관리자 ID로 부르고 비공개 줄은 지운다. 라우트 등록 함수를 만들고 `server/api.go`에 등록 한 줄을 더한다. T007이 통과한다.
- [X] T009 [P] [US1] 웹앱 클라이언트와 타입을 더한다(`webapp/src/client/api.ts`, `webapp/src/types/recognition.ts`). `getPersonPoints`, `adjustPoints`, `getAuditLines`와 `PersonPoints`, `AuditLine`, `PointEntry`의 `private`·`reason`. 클라이언트 시험이 있는 파일이면 사례를 먼저 쓴다.
- [X] T010 [US1] 포인트 관리 탭의 "한 사람의 포인트" 묶음을 만든다(`webapp/src/components/recognition_admin/tabs.ts`, `index.tsx`, `admin_view.tsx`, `points_admin_tab.tsx`, [contracts/ui.md](contracts/ui.md) 1절). `adminTabs`가 `can_manage`일 때만 `points`를 붙이고 `readTab`이 읽는다. 사람 검색은 `people_field.ts`의 `usePeopleSearch`, 내역 줄 문구(공개·비공개 칭찬, 취소, 교환·환불, 조정), 더 보기, 읽기 실패와 [다시 시도], 사람 고르기 전 안내. 시험을 먼저 쓴다(`points_admin_tab.test.tsx`, `tabs.test.ts`): 탭 노출 조건(팀 관리자 있음, 담당자·구성원 없음, 포인트 꺼져도 있음), 감사 메시지 줄에 이름 없음, 더 보기. i18n `rr.admin.tab.points`, `rr.points_admin.*`.

**Checkpoint**: 팀 관리자가 한 사람의 내역을 본다.

---

## Phase 4: User Story 2 - 팀 관리자가 사유를 적어 잔액을 조정한다 (Priority: P1)

**Goal**: 팀 관리자가 사유를 적어 잔액을 늘리거나 줄이고, 장부·잔액·감사 줄이 함께 남으며 당사자에게 DM이 간다.

**Independent Test**: +10P, −5P 조정 뒤 잔액, 장부 조정 두 줄, 감사 두 줄, DM 두 통, 당사자 포인트 탭 줄을 본다. 15분 안 포인트를 넘는 줄이기와 자기 조정은 거부된다.

- [X] T011 [US2] 조정 저장을 만든다(`server/sqlstore/adjustment_store.go`, research R4). 시험을 먼저 쓴다(`server/sqlstore/adjustment_store_test.go`): 늘리기·줄이기의 장부 줄(data-model.md `rr_point_ledger.kind`·`rr_point_ledger.ref_type`·`rr_point_ledger.ref_id`·`rr_point_ledger.actor_id`·`rr_point_ledger.memo`·`rr_point_ledger.idempotency_key`), 잔액, 감사 줄 하나(data-model.md `rr_audit_log.category`=`adjustment`, `rr_audit_log.subject_id`, `rr_audit_log.detail`의 delta·reason·balance_after), 잔액 기록이 없는 사람 늘리기, 줄이기 한도(data-model.md "조정 규칙"의 줄이기 한도 행, 15분 안 포인트 제외, DB 시계), 같은 요청 키 두 번은 한 번(data-model.md `rr_audit_log.request_key`), 이번 달 지급 양과 리워드 1인당 한도 판정 그대로(FR-008).
- [X] T012 [US2] 동시 시험을 더한다(`server/sqlstore/adjustment_store_test.go`, `runTogether`·`requireLedgerMatchesBalances` 재사용). 같은 사람의 줄이기 조정과 교환 신청, 줄이기 조정과 15분 경계의 칭찬 취소, 같은 요청 키 동시 두 번. 음수 0, 중복 0, 멈춤 0, 장부 합계=잔액(SC-004). `PointMismatches`가 조정 뒤에도 빈 목록인지 확인한다(FR-020).
- [X] T013 [US2] `POST /points/adjustments`와 조정 DM을 만든다(`server/points_admin_api.go`, `server/points_admin_notify.go`, [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md)). 시험을 먼저 쓴다(`server/points_admin_api_test.go`): 성공 응답, 같은 키 재전송 200, 요청 키 없음·형식 오류 400 `rr.request.invalid`, 오류 ID와 `field`, 자기 조정 403, 봇·게스트·비활성·다른 팀 대상 404, 줄이기 한도 409(문구에 금액 없음), 리워드 담당자·구성원·게스트·다른 팀 사람 403(SC-005), 포인트 꺼진 팀에서도 됨, DM 내용(조정한 사람·양·사유·지금 포인트), 개인 알림을 끄거나 하루 알림 상한에 닿은 사람도 DM을 받음(FR-009), DM 실패해도 조정 유지·로그에 금액 없음.
- [ ] T014 [US2] 본인 포인트 탭에 조정 줄을 보인다. `/points/me` 내역의 `adjustment` 줄에 `actor_id`·`reason`(`server/points_api.go`, 시험 `server/points_api_test.go`)과 패널 줄 "관리자 조정 · {이름}"·"사유: …"(`webapp/src/components/recognition_panel/points_tab.tsx`, 시험 `points_tab.test.tsx`, [contracts/ui.md](contracts/ui.md) 3절). i18n `rr.points.entry.adjustment`.
- [ ] T015 [US2] 조정 대화상자를 만든다(`webapp/src/components/recognition_admin/adjust_dialog.tsx`, `points_admin_tab.tsx`, [contracts/ui.md](contracts/ui.md) 2절). 시험을 먼저 쓴다(`adjust_dialog.test.tsx`): 늘리기·줄이기와 조정 뒤 포인트, 줄이기 도움말, [조정] 활성 조건, "사유와 조정한 사람 이름은 … 보여요" 안내, 서버 `field` 오류의 칸 표시와 초점, 다시 시도에 같은 요청 키, 성공 뒤 닫기·내역 맨 위 줄·알림 문장, Esc·초점 복귀. i18n `rr.adjust.*`.

**Checkpoint**: 조정이 장부·잔액·감사 줄·DM과 함께 동작한다.

---

## Phase 5: User Story 3 - 팀 관리자가 감사 기록으로 무슨 일이 있었는지 찾는다 (Priority: P1)

**Goal**: FR-012의 모든 경로가 같은 트랜잭션에서 감사 줄을 쓰고, 포인트 관리 탭에서 종류·사람으로 걸러 본다.

**Independent Test**: 포인트 설정 변경, 담당자 추가·제외, 항목 가격 변경·숨기기·이미지, 신청·승인·반려, 15분 뒤 카드 삭제를 하고 각 줄이 바뀐 값과 함께 정확한 수만큼 남는지, 같은 값 저장과 이미 숨긴 칭찬은 0줄인지, 필터가 맞는지 본다.

- [ ] T016 [US3] 설정 저장 감사를 더한다(`server/sqlstore/org_store.go`, `server/sqlstore/recognition_store.go`, research R10). 같은 트랜잭션에서 이전 포인트 설정과 담당자 목록을 잠가 읽고, 바뀐 항목만 `points_settings_changed` 한 줄(data-model.md `rr_audit_log.detail`의 changes 키), 더하거나 뺀 담당자마다 한 줄(data-model.md `rr_audit_log.subject_id`)을 쓴다. 한 사람은 `settings.UpdatedBy`. 시험을 먼저 쓴다(`SaveTeamRecognitionSettingsWithLeaders` 사례는 `server/sqlstore/org_store_test.go`, `SaveTeamRecognitionSettings` 사례는 `server/sqlstore/recognition_store_test.go`): 한도만 바꿈 → 한 줄에 한 키, 같은 값 저장 → 0줄, 포인트·담당자를 요청에서 뺌 → 0줄, 담당자 둘 더하고 하나 뺌 → 세 줄, 원화 가치 NULL ↔ 값.
- [ ] T017 [US3] 리워드 항목 감사를 더한다(research R11). `CreateReward`, `UpdateReward`, `PutRewardImage`, `DeleteRewardImage`가 한 사람 ID를 받게 하고(`server/sqlstore/reward_store.go`, 인터페이스·어댑터 `server/reward_store.go`, 호출부 `server/rewards_api.go`, 메모리 저장소), 잠근 이전 행과 비교해 바뀐 항목만 쓴다(data-model.md `rr_audit_log.action`의 reward_* 동작과 `rr_audit_log.detail`의 changes 키). 시험을 먼저 쓴다(`server/sqlstore/reward_store_test.go`): 추가 한 줄, 가격만 바꿈 → changes에 price만, 숨기기만 → `reward_hidden`, 다시 보이기만 → `reward_shown`, 숨기기와 가격 함께 → `reward_updated` 한 줄에 active 포함, 같은 값 → 0줄, 이미지 올리기·지우기, 018 API 시험은 그대로 통과.
- [ ] T018 [US3] 교환 신청 감사를 더한다(`server/sqlstore/redemption_store.go`). `RequestRedemption`은 새 신청일 때만, `ChangeRedemption`은 전환마다 한 줄(data-model.md `rr_audit_log.action`의 redemption_* 동작, `rr_audit_log.subject_id`=신청자, `rr_audit_log.detail`의 reward_name·price·note·reason). 시험을 먼저 쓴다(`server/sqlstore/redemption_store_test.go`): 신청·승인·지급 완료 세 줄, 승인 뒤 반려에 승인 줄과 반려 줄이 모두 남음, 취소 줄, 같은 요청 키 재전송은 줄 없음, 이미 처리된 신청의 거부는 줄 없음.
- [ ] T019 [US3] 칭찬 숨김 감사를 더한다(`server/sqlstore/recognition_card_store.go`, research R6). `MarkRecognitionPostMissing`을 트랜잭션으로 바꿔 처음 숨길 때만 받는 사람마다 `recognition_hidden` 줄을 쓴다(data-model.md `rr_audit_log.actor_id`는 NULL, `rr_audit_log.subject_id`=받는 사람, `rr_audit_log.detail`은 빈 값). 시험을 먼저 쓴다(`server/sqlstore/recognition_card_store_test.go`, `server/recognition_card_hooks_test.go`): 받는 사람 둘 → 두 줄, 두 번 지움 → 추가 줄 없음, 없는 칭찬 → `ErrRecognitionNotFound`, 잠금 실패 경로(`hideRecognitionOfDeletedCard`)도 기록, 15분 안 삭제(취소·환불)는 감사 줄 없음, 감사 메시지 카드 삭제는 숨김도 줄도 없음.
- [ ] T020 [US3] `GET /audit`를 만든다(`server/audit_api.go`, [contracts/api.md](contracts/api.md)). 시험을 먼저 쓴다(`server/audit_api_test.go`): 팀 관리자·시스템 관리자 200, 담당자·구성원·게스트·다른 팀 403, 종류 필터, 잘못된 종류 400, 사람 필터(한 사람·대상 사람), 50줄 커서, 다른 팀 줄 안 보임.
- [ ] T021 [US3] 감사 기록 묶음을 만든다(`webapp/src/components/recognition_admin/audit_lines.ts`, `points_admin_tab.tsx`, [contracts/ui.md](contracts/ui.md) 1절). 시험을 먼저 쓴다: `audit_lines.test.ts`(data-model.md의 action마다 문장, 이전 → 새, 원화 가치 없음·재고 무제한 표기, 한 사람 없음 → "시스템"), `points_admin_tab.test.tsx`(종류 칩 단일 선택과 `aria-pressed`, 사람 필터와 지우기, 바꾸면 처음부터 다시 읽기, 더 보기, "019 이전 기록은 없어요", 빈 목록, 실패와 다시 시도, 조정 성공 뒤 다시 읽기). 이름은 `use_fetched_users`로 읽는다. i18n `rr.audit.*`.

**Checkpoint**: 모든 경로의 감사 줄과 감사 기록 화면이 동작한다.

---

## Phase 6: User Story 4 - 기존 동작은 바뀌지 않는다 (Priority: P2)

**Goal**: 감사 줄을 쓰지 못하면 변경도 일어나지 않고, 포인트를 켜지 않은 팀·018 교환·017 대조는 그대로다.

**Independent Test**: 감사 쓰기를 일부러 실패시킨 실제 DB 시험에서 경로마다 변경 0건이고, 기존 자동 시험이 모두 통과한다.

- [ ] T022 [US4] 원자성 시험을 쓴다(`server/sqlstore/audit_store_test.go`). 시험 안에서 감사 표 INSERT가 실패하게 만든 뒤(예: 시험 전용 트리거나 제약을 걸고 끝나면 지움) 설정 저장, 리워드 항목 수정, 교환 신청과 반려, 조정, 칭찬 숨김을 부르고 오류와 함께 대상 행·장부·잔액이 그대로인지 본다(SC-003, US4/AC1). 시험 데이터베이스 상태는 시험 끝에 되돌린다.
- [ ] T023 [US4] 바뀌지 않는 것을 확인한다. 017·018 시험을 고치지 않고 통과하는지(시그니처 호출부 변경만) 비교하고, 포인트를 켜지 않은 팀의 칭찬 보내기·패널 시험이 그대로인지, `/papi/v1`과 분석 코드에 조정·감사가 없는지(코드 검색) 확인해 verification.md에 적는다(FR-018, FR-020). 코드 변경은 없을 것으로 본다. 차이가 나오면 원인을 찾아 고친다.

**Checkpoint**: 기존 동작과 원자성이 확인됐다.

---

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T024 i18n을 검사한다(FR-021). 웹앱·서버 ko/en 키 집합이 같고, 새 키에 빠진 언어가 없으며 자리표시자가 맞는지 확인해 verification.md에 적는다.
- [ ] T025 품질 게이트를 돌린다(SC-006). `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB), `make dist`, `cd webapp && npx jest src/styles`. 기준선(T001) 대비 새 실패 0을 verification.md에 적는다.
- [ ] T026 독립 코드 리뷰(Opus 서브에이전트, requesting-code-review)를 받는다. plan.md의 Review Focus를 넘긴다. Critical·Important는 회귀 시험을 먼저 실패시킨 뒤 고치고(receiving-code-review), Minor는 판정과 함께 verification.md에 남긴다.
- [ ] T027 web-design-guidelines로 포인트 관리 탭, 조정 대화상자, 패널 포인트 탭 변경 파일과 관련 공통 컴포넌트를 검토하고 지적을 고치거나 판정을 적는다.
- [ ] T028 로컬 12.2 서버에서 [quickstart.md](quickstart.md) 4절 1~9단계를 실행한다(배포는 사용자 승인 뒤). SC-001·SC-002 시간을 재고, 기본·어두운 테마 화면을 확인한다. 시험 사용자·팀은 로컬 API로 지우고, `rr_` 행 SQL 정리는 사용자 승인 뒤 한다. 임시 비밀번호·토큰 파일은 지운다.
- [ ] T029 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-006별 결과를 verification.md에 적는다. 남은 일은 tasks.md에 덧붙인다.
- [ ] T030 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(4-3절 019 상태, 020~022로 넘기는 사항: 끈 팀의 잔액 화면, 감사 줄을 남길 새 경로, 비활성 사용자 찾기, 15분 뒤 숨김의 지운 사람 미상), `spec-docs/recognition/03-roadmap.md`(3단계를 019~022로 나눈 결정과 019 완료, 만료·보너스 미룸), `spec-docs/recognition/02-design.md` 5.5(조정 규칙 [결정])·7절(`rr_audit_log` 실제 열).
- [ ] T031 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree와 테스트 DB 컨테이너를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → Phase 3(US1) → Phase 4(US2) → Phase 5(US3) → Phase 6(US4) → Phase 7.
- T002 → T003 → T004 → T005. T006은 T005와 병렬로 할 수 있다(다른 파일).
- T007 → T008. T009는 T008과 병렬. T010은 T008·T009 뒤.
- T011 → T012 → T013 → T014 → T015.
- T016~T019는 서로 다른 저장소 파일이지만 메모리 저장소와 인터페이스(`server/recognition_store.go`, `server/reward_store.go`)를 함께 고치므로 순서대로 한다. T020은 T003 뒤 언제든, T021은 T020 뒤.
- T022는 T011·T016~T019 뒤. T023은 Phase 5 뒤.
- T024~T031은 순서대로 한다. 수렴(T029)은 문서 갱신(T030) 전에 한다.

## Parallel Example

```text
# Phase 2
T005 저장소 인터페이스 (server/recognition_store.go)
T006 조정 입력 검증·오류 ID (server/points_admin.go, server/recognition.go)

# US1
T008 핸들러 (server/points_admin_api.go)
T009 웹앱 클라이언트·타입 (webapp/src/client/api.ts, webapp/src/types/recognition.ts)
```

## Implementation Strategy

- **MVP**: Phase 1~3(US1). 팀 관리자가 문의를 받았을 때 한 사람의 잔액과 내역을 보고 답할 수 있다.
- **증분**: US2(조정)로 바로잡을 수단을 더하고, US3(감사 기록)로 장부만으로 답할 수 없는 문의를 다룬다. US4는 원자성과 무변경을 증명한다.
- 각 Checkpoint에서 해당 스토리의 시험과 기존 시험을 함께 돌린다.
