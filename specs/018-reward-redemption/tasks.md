---

description: "018 리워드 교환 실행 태스크"
---

# Tasks: 리워드 교환

**Input**: `specs/018-reward-redemption/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 저장소, 차감·환불·재고·한도, 15분 판정, 이미지 검사, 권한, API, DM, 웹앱은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 장부·잔액·재고·상태 전환은 실제 DB 테스트로 확인한다(`BADGES_TEST_REQUIRE_DB=true`). 로컬 서버 확인과 브라우저 확인은 자동 테스트와 따로 기록한다.

**Organization**:
- 마이그레이션, 장부 도우미 확장, 저장소 인터페이스, 기간·검증 순수 함수, 리워드 권한 판정은 여러 스토리가 기대므로 Foundational에 둔다.
- P1은 US4(카탈로그) → US1(신청) → US2(처리) → US6(장부 일치·017 변경) 순서다. 같은 우선순위 안에서 신청할 항목이 있어야 하므로 US4를 먼저 한다. P2는 US3(취소)·US5(담당자 지정), P3은 US7(꺼진 팀·바뀐 상황)이다.
- US5 전에는 팀 관리자가 담당자 권한을 가지므로 US4·US1·US2를 시험할 수 있다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/store.go`, `server/plugin.go`, `webapp/src/index.tsx`)은 바꾸지 않는다. `server/api.go`에는 `initializeRewardsAPI(apiRouter)` 등록 한 줄만 더한다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 배포한 `000001`~`000010`은 고치지 않는다. 장부(`rr_point_ledger`)는 UPDATE·DELETE하지 않는다
- 포인트가 꺼진 팀과 포인트 없는 칭찬의 기존 동작은 바뀌지 않는다(FR-030). 기존 테스트를 고쳐서 통과시키지 않는다
- 잔액·가격 값은 로그와 오류 문자열에 쓰지 않는다. 담당자 응답에 칭찬·잔액 정보를 넣지 않는다(FR-004)
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 추가한다
- 스타일을 고치면 `cd webapp && npx jest src/styles`를 돌린다
- 로컬 서버 DB에 SQL로 쓰는 일(시험 데이터 정리 포함)은 사용자 승인 뒤에 한다. push, PR 생성과 `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US7)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree(`.worktrees/018-reward-redemption`)를 준비하고 `.specify/feature.json`이 `specs/018-reward-redemption`을 가리키게 한다. 테스트 DB 컨테이너 `badges-test-pg-018`(postgres:15-alpine)을 띄우고 기준선(`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test` DB 있음, `make dist`, `cd webapp && npx jest src/styles`)을 잰 뒤 `specs/018-reward-redemption/verification.md`를 시작한다.

---

## Phase 2: Foundational

**Purpose**: 모든 스토리가 기대는 스키마·장부·인터페이스·권한

- [X] T002 마이그레이션 `server/sqlstore/migrations/000011_rewards.{up,down}.sql`을 만든다(research R13). [data-model.md](data-model.md)의 `RewardManager.team_id`·`RewardManager.user_id`(PK); `Reward.name`(활성 항목끼리 대소문자 무시 부분 유일 인덱스), `Reward.price`·`Reward.stock`·`Reward.limit_count`·`Reward.limit_period`(CHECK), `Reward.emoji`, `Reward.description`, `Reward.fulfill_note`, `Reward.active`, `Reward.image_updated_at`; `RewardImage.content_type`·`RewardImage.data`; `Redemption.status`(CHECK), `Redemption.request_key`(유일), `Redemption.price`, `Redemption.reward_name`, `Redemption.decision_note`, `Redemption.fulfill_memo`과 세 인덱스; `PointLedger.kind` CHECK를 네 종류로 다시 만든다. 실제 DB 왕복 테스트(up·down·up, 017 장부 줄 보존, 새 CHECK가 교환 종류를 받고 다른 값은 거부)를 `server/sqlstore/reward_store_test.go`에 둔다.
- [X] T003 017 장부 도우미를 넓힌다(`server/sqlstore/points_store.go`). `PointKindRedemption`·`PointKindRedemptionRefund` 상수, `addPointLine`이 참조 종류와 참조 ID를 받게 하고(data-model.md `PointLedger.ref_type`·`PointLedger.ref_id`) 키를 `<kind>:<ref_id>:<user_id>`로(data-model.md `PointLedger.kind`, research R1), DB 시계를 읽는 `dbNowMillis(tx)`(`clock_timestamp()`, research R2). 기존 017 호출부를 `recognition` 참조로 바꾸고 017 테스트가 그대로 통과하는지 본다. 새 사례(교환 참조 키, 같은 키 두 번은 한 줄)를 먼저 쓴다.
- [X] T004 저장소 인터페이스 `server/reward_store.go`(`RewardStore`, `RecognitionStore`에 포함)와 어댑터를 만들고 테스트용 메모리 저장소가 컴파일되게 맞춘다.
- [X] T005 [P] 순수 함수를 만든다(`server/rewards.go`, `server/rewards_test.go`). 기간 시작 `rewardPeriodStart(period, now, loc)`(팀 시간대 달력 월·분기·연, research R7), 항목 입력 검증(data-model.md `Reward.name`·`Reward.description`·`Reward.emoji`·`Reward.price`·`Reward.stock`·`Reward.limit_count`·`Reward.limit_period`·`Reward.fulfill_note`, 오류 ID는 [contracts/api.md](contracts/api.md)), 메모·사유 길이 검증(data-model.md `Redemption.decision_note`·`Redemption.fulfill_memo`). 표 테스트: 분기 경계(3월 31일 23:59 → 4월 1일 00:00), 시간대 차이, 이름 공백 제거, 한도 짝 맞춤.
- [X] T006 리워드 권한을 만든다. 저장소 `RewardManagerIDs(teamID)`(`server/sqlstore/reward_store.go`), `rewardAccessFor(userID, teamID)`(`member`·`admin`·`manage`, `server/reward_access.go`, research R8). 016 `celebrationAccessFor`처럼 해제·비활성·게스트 담당자는 권한이 없다. 테스트를 먼저 쓴다(`server/reward_access_test.go`).

**Checkpoint**: 스키마·장부 도우미·인터페이스·권한이 준비됐다.

---

## Phase 3: User Story 4 - 담당자가 카탈로그를 관리한다 (Priority: P1)

**Goal**: 담당자(지금은 팀 관리자)가 항목을 만들고 고치고 숨기고, 이미지를 올린다.

**Independent Test**: 이미지·재고 10개·월 1회 한도 항목을 만들어 구성원 목록에 보이고, 숨기면 사라지는지 본다.

- [X] T007 [US4] 항목 저장을 만든다(`server/sqlstore/reward_store.go`). `CreateReward`, `UpdateReward`(보낸 필드만, 활성 이름 충돌은 `ErrRewardNameTaken`), `GetReward`, `ListRewards(teamID, includeInactive)`(이미지 표를 읽지 않음, 정렬은 [contracts/api.md](contracts/api.md)). data-model.md `Reward.active`(지우지 않고 숨김), `Reward.name`(숨긴 항목과 같은 이름은 허용, 다시 보이게 할 때 충돌하면 거부). 실제 DB 테스트를 먼저 쓴다(US4 AC1·AC4·AC5·AC6).
- [X] T008 [P] [US4] 이미지 검사를 순수 함수로 만든다(`server/rewards.go`). 1,048,576바이트 상한, `http.DetectContentType`가 PNG·JPEG, `image.DecodeConfig` 성공, 가로·세로 4,096px 이하(research R10, data-model.md `RewardImage.content_type`·`RewardImage.data`). 테스트 자료(작은 PNG·JPEG, 확장자만 바꾼 텍스트, GIF, 큰 크기 헤더)를 코드로 만들어 쓴다.
- [X] T009 [US4] 이미지 저장을 만든다(`server/sqlstore/reward_store.go`). `PutRewardImage`(덮어쓰기와 data-model.md `Reward.image_updated_at` 갱신을 한 트랜잭션), `DeleteRewardImage`(행 삭제, `image_updated_at` NULL), `GetRewardImage`. 실제 DB 테스트를 먼저 쓴다.
- [X] T010 [US4] 카탈로그 API를 만든다(`server/rewards_api.go`, `server/api.go`에 등록 한 줄). `GET·POST /rewards`, `PATCH /rewards/{id}`. 권한(구성원 403, 다른 팀 ID 404, `include_inactive`는 담당자만), 포인트 꺼진 팀에서 구성원은 빈 목록, `krw_value`, 오류 문구([contracts/messages.md](contracts/messages.md)). plugintest 테스트를 먼저 쓴다(US4 AC1·AC4·AC7·AC8).
- [X] T011 [US4] 이미지 API를 만든다(`server/rewards_api.go`). `PUT·DELETE·GET /rewards/{id}/image`, multipart `image`, `MaxBytesReader`, 413·415, 전송 헤더(nosniff, CSP, 캐시, 저장한 Content-Type), 다른 팀 사람 403(research R10). 테스트를 먼저 쓴다(US4 AC2·AC3, SC-006).
- [X] T012 [P] [US4] 웹앱 클라이언트와 타입을 더한다(`webapp/src/client/api.ts`, `webapp/src/types/recognition.ts`). `Reward`, 카탈로그 읽기·만들기·고치기, 이미지 올리기(multipart, 호스트 CSRF 헤더)·지우기, 이미지 주소 만들기. 테스트를 먼저 쓴다.
- [X] T013 [US4] 관리 "리워드" 탭을 만든다(`webapp/src/components/recognition_admin/tabs.ts`, `index.tsx`, `admin_view.tsx`, `rewards_tab.tsx`, `reward_modal.tsx`). `can_manage_rewards`일 때만 탭, 목록·숨긴 항목 묶음·모달 필드 순서·가격 원화 미리보기(FR-008)·저장 뒤 이미지 칸·1MB 사전 차단·필드 오류 `aria-invalid`·포인트 꺼짐 안내([contracts/ui.md](contracts/ui.md) 3절). 설정 응답의 `can_manage_rewards`는 T029에서 서버가 주므로 여기서는 타입과 탭 판단만 더한다. jest를 먼저 쓴다.

**Checkpoint**: 카탈로그를 만들고 볼 수 있다.

---

## Phase 4: User Story 1 - 구성원이 리워드를 교환 신청한다 (Priority: P1) 🎯 MVP

**Goal**: 받은 지 15분이 지난 포인트로 신청하면 차감·재고·신청이 한 번에 기록되고 DM이 간다.

**Independent Test**: 잔액 120P인 사람이 50P 항목을 신청해 잔액 70P, 장부 한 줄, 재고 −1, 내 신청 대기, DM 두 종류를 확인한다.

- [X] T014 [US1] 신청 저장을 만든다(`server/sqlstore/redemption_store.go`). `RequestRedemption`: 같은 키 신청이 있으면 그대로 돌려줌 → 항목 행 잠금 → 신청자 잔액 행 잠금(`lockPointBalances`) → `dbNowMillis` → 교환할 수 있는 포인트(잔액 − 15분 안 칭찬 포인트) → 활성·재고·기간 한도(반려·취소 제외)·가격 확인 → 신청 삽입(data-model.md `Redemption.reward_name`·`Redemption.price`·`Redemption.status`·`Redemption.request_key`) → 재고 −1(data-model.md `Reward.stock`, 무제한 제외) → `addPointLine(redemption, −가격)`. 오류는 종류별 값(`ErrSoldOut` 등). `Redeemable(teamID, userID)`도 만든다(research R2·R3·R5·R6·R7). 실제 DB 테스트를 먼저 쓴다(US1 AC1~AC7).
- [X] T015 [US1] 처리할 사람 판정과 알림 대상을 만든다(`server/reward_access.go`). 지정 담당자(활성, 신청자 제외) → 없으면 팀 관리자(`GetTeamMembers` 페이지, `SchemeAdmin`, 활성, 신청자 제외) → 없으면 `no_handler`(research R9). 테스트를 먼저 쓴다(US1 AC8, US2 AC9).
- [X] T016 [US1] 신청 API를 만든다(`server/rewards_api.go`). `POST /redemptions`(요청 키 형식 검사, 포인트 꺼짐 409, 201·200, 응답 `redeemable`), `GET /redemptions?mine=1`(본인 것만, 20개 커서), `GET /rewards`의 `my_period_count`. 테스트를 먼저 쓴다([contracts/api.md](contracts/api.md)).
- [X] T017 [US1] 신청 DM을 만든다(`server/rewards_notify.go`, `server/i18n/{ko,en}.json`). 신청자 `requested`, 담당자 `new_request`(링크 `?tab=redemptions`), 받는 사람 언어, 알림 설정·하루 상한 무시, 실패는 신청 ID·종류만 로그(research R11, [contracts/messages.md](contracts/messages.md)). 테스트를 먼저 쓴다.
- [X] T018 [US1] `GET /points/me`를 넓힌다(`server/points_api.go`). `redeemable`, `pending_recent`, `open_redemptions`(꺼진 팀에서도), 교환·환불 줄의 `reward_name`(research R12). 테스트를 먼저 쓴다.
- [X] T019 [P] [US1] 웹앱 클라이언트와 타입을 더한다(`webapp/src/client/api.ts`, `webapp/src/types/recognition.ts`, `webapp/src/types/general.ts`). `Redemption`, 신청·내 신청 읽기, `MyPoints` 확장, `PanelTab` `'rewards'`. 테스트를 먼저 쓴다.
- [X] T020 [US1] 패널 "리워드" 탭과 확인 창을 만든다(`webapp/src/components/recognition_panel/panel_tabs.tsx`, `panel.tsx`, `rewards_tab.tsx`, `redeem_dialog.tsx`, `recognition_panel.scss`). 노출 조건, 요약과 15분 안내, 카탈로그 줄 상태(가능·부족·품절·한도)와 원화 보조 문구(FR-008, 팀에 원화 가치가 있을 때), 확인 창(창마다 요청 키, 요청 중 비활성, `price_changed` 다시 그리기, 포커스 복귀), 내 신청 목록([contracts/ui.md](contracts/ui.md) 1절). jest를 먼저 쓴다.
- [X] T021 [P] [US1] 포인트 탭 내역에 교환·환불 줄을 더한다(`webapp/src/components/recognition_panel/points_tab.tsx`, [contracts/ui.md](contracts/ui.md) 2절). jest를 먼저 쓴다.

**Checkpoint**: 신청이 끝까지 된다.

---

## Phase 5: User Story 2 - 담당자가 신청을 승인·반려·지급한다 (Priority: P1)

**Goal**: 담당자가 대기·승인됨 신청을 처리하고, 반려는 환불·재고를 되돌린다.

**Independent Test**: 하나는 승인 → 지급 완료, 하나는 반려. 상태·장부·재고·DM을 확인한다.

- [X] T022 [US2] 상태 전환 저장을 만든다(`server/sqlstore/redemption_store.go`). 신청 행 잠금 → 출발 상태 확인(`ErrRedemptionDecided`) → 승인·지급은 data-model.md `Redemption.decision_note`·`Redemption.fulfill_memo`와 처리자·시각만, 반려·취소는 항목 행 → 잔액 행 잠금 뒤 `addPointLine(redemption_refund, +가격)`과 재고 +1(research R3·R4, data-model.md 상태 전환표). `ListRedemptions(teamID, status, cursor)`(대기·승인됨 오래된 순, 끝남 최근 순, `fulfilled_count`). 실제 DB 테스트를 먼저 쓴다(US2 AC1~AC5·AC8).
- [X] T023 [US2] 처리 API를 만든다(`server/rewards_api.go`). `GET /redemptions?status=`(담당자만, 응답 항목은 [contracts/api.md](contracts/api.md)의 담당자용 필드만, 부서 이름은 조직 어댑터 `server/org.go`), `POST /redemptions/{id}/approve|reject|fulfill`(본인 신청 `own_request`, 반려 사유 필수, 메모 길이), DM `approved`·`rejected`·`fulfilled`. 테스트를 먼저 쓴다(US2 AC6·AC7·AC9, SC-005).
- [X] T024 [US2] 관리 "교환 신청" 탭을 만든다(`webapp/src/components/recognition_admin/redemptions_tab.tsx`, `tabs.ts`, `admin_view.tsx`, `webapp/src/client/api.ts`). 묶음 탭과 건수, `?tab=redemptions`, 줄 단추, `mine` 줄 문구, 메모·사유 확인 창, `already_decided` 처리, `aria-live`([contracts/ui.md](contracts/ui.md) 4절). jest를 먼저 쓴다.

**Checkpoint**: 신청이 처리된다.

---

## Phase 6: User Story 6 - 포인트와 장부가 항상 맞는다 (Priority: P1)

**Goal**: 동시에 겹쳐도 음수·재고 초과·중복 환불이 없고, 017 칭찬 취소의 15분 판정이 잔액 잠금 뒤에 이뤄진다.

**Independent Test**: 동시 시험 뒤 음수 0, 재고 초과 0, 중복 0, 장부 합계 = 잔액.

- [X] T025 [US6] 017 환불 경로를 고친다(`server/sqlstore/points_store.go`, `server/sqlstore/recognition_card_store.go`, `server/sqlstore/recognition_store.go`). `refundRecognitionPoints`가 15분 창을 받아 잔액 행 잠금 뒤 `dbNowMillis`로 다시 판정하고, 지났으면 `ErrEditWindowClosed`(아무것도 바꾸지 않음). 포인트 없는 칭찬은 지금 동작 그대로. `CancelRecognition`·`DeleteRecognition`이 창을 넘긴다(research R2, FR-025). 실제 DB 테스트를 먼저 쓴다(US6 AC3·AC4).
- [X] T026 [US6] 호출부를 맞춘다. 카드 API 취소가 `ErrEditWindowClosed`를 기존 409 `rr.recognitions.edit_window_closed`로 답하고(`server/recognition_card_api.go`), 삭제 훅이 이 오류를 받으면 15분 뒤 삭제 처리(`MarkRecognitionPostMissing`, 포인트 그대로)로 넘어간다(`server/recognition_card_hooks.go`). 15분 창 상수는 `withinEditWindow`와 같은 값을 쓴다. plugintest 테스트를 먼저 쓴다.
- [X] T027 [US6] 동시 시험을 실제 DB로 쓴다(`server/sqlstore/redemption_store_test.go`, 017 `runTogether`·`requireLedgerMatchesBalances` 재사용). 교환할 수 있는 포인트 100P에서 40P 신청 3개 동시 → 2개, 재고 1개에 5명 → 1명, 같은 신청 동시 반려 → 성공 1·환불 1줄, 취소와 승인 겹침 → 하나만, 15분 경계에서 신청과 칭찬 취소 반복 겹침 → 음수 0, 끝난 뒤 `PointMismatches` 빈 목록, 교착 없음(US6 AC1~AC5, SC-001·SC-002). 실패하면 T014·T022·T025를 고친다.

**Checkpoint**: 장부가 믿을 만하다.

---

## Phase 7: User Story 3 - 신청자가 승인 전에 취소한다 (Priority: P2)

**Goal**: 대기 신청을 신청자가 취소하면 환불·재고·DM이 된다.

**Independent Test**: 대기 신청 취소 뒤 잔액·환불 줄·재고·상태·DM을 확인한다.

- [X] T028 [US3] 취소 API와 화면을 만든다. `POST /redemptions/{id}/cancel`(본인 대기 신청만, 다른 사람 403, 승인된 신청 409), DM `cancelled`(`server/rewards_api.go`, `server/rewards_notify.go`), 내 신청 줄의 [취소]와 확인 문구(`webapp/src/components/recognition_panel/rewards_tab.tsx`). 저장소 전환은 T022를 쓴다. 테스트를 먼저 쓴다(US3 AC1~AC4).

---

## Phase 8: User Story 5 - 팀 관리자가 리워드 담당자를 지정한다 (Priority: P2)

**Goal**: 팀 관리자가 담당자를 고르고, 담당자는 리워드 탭 두 개를 더 본다.

**Independent Test**: 구성원 한 명을 지정하고, 그 사람이 두 탭을 쓰며 다른 설정은 바꾸지 못하는지 본다.

- [X] T029 [US5] 설정 API를 넓힌다(`server/recognition_api.go`, `server/reward_access.go`, `server/sqlstore/reward_store.go`). GET `can_manage_rewards`와 팀 관리자에게만 `reward_managers`, PUT `reward_managers`(빼면 유지, 최대 20, 중복 없음, 새 사람은 활성 팀 멤버·봇·게스트 아님, data-model.md `RewardManager.user_id`), 저장은 목록 통째 교체. 016 인사 담당자 테스트 방식으로 먼저 쓴다(US5 AC1~AC5).
- [X] T030 [US5] 설정 탭에 "리워드 담당자" 칸을 더한다(`webapp/src/components/recognition_admin/reward_manager_fields.tsx`, `settings_tab.tsx`). 016 사용자 선택 재사용, 팀 관리자만 보이고 바뀐 경우에만 전송([contracts/ui.md](contracts/ui.md) 5절). jest를 먼저 쓴다.

---

## Phase 9: User Story 7 - 포인트가 꺼졌거나 바뀐 상황에서도 신청이 끝까지 처리된다 (Priority: P3)

**Goal**: 설정이 바뀌어도 들어온 신청은 처리되고, 포인트를 켜지 않은 팀은 그대로다.

**Independent Test**: 대기 신청이 있는 상태에서 포인트를 끄고 취소·처리가 되는지 본다. 꺼진 팀의 기존 테스트가 모두 통과한다.

- [X] T031 [US7] 테스트로 확인하고 모자란 곳을 고친다(`server/*_test.go`, `webapp/src/components/recognition_panel/*.test.tsx`, `webapp/src/components/recognition_admin/*.test.tsx`). 꺼진 팀: 새 신청 409, 대기 신청 취소·처리 가능, 패널은 끝나지 않은 신청이 있을 때만 내 신청, 관리 탭은 그대로. 숨긴 항목·비활성 신청자의 신청 처리 가능. 포인트를 켜지 않은 팀의 칭찬·카드·패널·정기 알림 결과가 같고, 다른 플러그인용 API와 분석에 리워드가 없음(US7 AC1~AC5, FR-020·FR-029·FR-030).

---

## Phase 10: Polish & Cross-Cutting Concerns

- [X] T032 [P] 웹앱 i18n 키 일치(FR-028)와 서버 i18n 카탈로그 검사를 확인한다(`webapp/i18n/{ko,en}.json`, `server/i18n/{ko,en}.json`).
- [X] T033 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`, `cd webapp && npx jest src/styles`. 기준선 대비 새 실패 0(SC-007)
- [X] T034 독립 코드 리뷰(Opus)를 받고 중요 지적을 해결한다. Review Focus는 [plan.md](plan.md) "프로젝트 검토"의 목록이다. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [X] T035 web-design-guidelines로 패널 리워드 탭, 확인 창, 관리 리워드·교환 신청 탭, 모달, 담당자 칸의 변경 파일과 문구를 검토한다. 브라우저 확인과 동작 테스트 결과를 따로 적는다.
- [ ] T036 로컬 12.2 서버에서 [quickstart.md](quickstart.md) 5절을 실행하고 verification.md에 적는다(SC-003, SC-004). 시험 데이터는 API로 지울 수 있는 것은 API로 지우고, SQL이 필요한 정리는 사용자 승인 뒤 한다.
- [ ] T037 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-007별 결과를 verification.md에 적는다.
- [ ] T038 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(4-3절 018 상태, 019로 넘기는 사항: 승인 뒤 반려가 승인 기록을 덮어씀, 감사 기록 필요, 원화 부채 화면이 쓸 쿼리, 동결·정산과 대기 신청), `spec-docs/recognition/03-roadmap.md`(018 완료), `spec-docs/recognition/02-design.md` 5.5(15분 규칙, 이미지, 담당자 범위, 처리할 사람 없음)·6절(담당자 보는 정보 [결정]).
- [ ] T039 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree와 테스트 DB 컨테이너를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US4 → US1 → US2 → US6 → US3 → US5 → US7 → Polish
- T002 → T003·T006·T007·T009·T014·T022. T004 → T010·T016·T023·T029. T005 → T007·T010·T014
- T007 → T010 → T013. T008·T009 → T011. T012 → T013
- T003·T007 → T014 → T016 → T020. T015 → T016·T017. T018 → T020·T021. T019 → T020·T021
- T014 → T022 → T023 → T024. T022 → T028
- T003 → T025 → T026. T014·T022·T025 → T027
- T006 → T029 → T030. T013은 T029 전에 끝나도 된다(설정 응답의 필드만 기다린다)
- T031은 T030 뒤에 한다. T032~T039는 순서대로 한다. 수렴(T037)은 문서 갱신(T038) 전에 한다

## Parallel Opportunities

- T005(순수 함수)는 T002~T004와 동시에 할 수 있다. T008(이미지 검사)은 T007과 동시에 할 수 있다.
- 웹앱 클라이언트·타입(T012·T019)과 포인트 탭 줄(T021)은 서버 태스크와 동시에 할 수 있다.
- T003·T014·T022·T025는 장부·잔액 잠금을 함께 건드리므로 같은 실행자가 차례로 한다.
- 실행자는 executing-plans로 순서대로 직접 실행하므로 실제로는 순차다.

## Implementation Strategy

- MVP는 US4+US1+US2다. 항목을 만들고, 신청하고, 처리해야 교환이 끝난다. 그 전에는 팀 관리자가 담당자 역할을 한다.
- US6은 MVP를 배포하기 전에 끝낸다. 017 칭찬 취소와 겹칠 때 음수를 막는 변경이 여기에 있기 때문이다.
- 그다음 US3(신청자 취소), US5(담당자 지정), US7(바뀐 상황 확인)을 더한다.
- 배포는 US1~US7과 Polish가 끝난 뒤 한 번에 한다.
