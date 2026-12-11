---

description: "013 알림 기반 실행 태스크"
---

# Tasks: 알림 기반(정기 알림 관문·정기 실행기·개인 알림 설정)

**Input**: `specs/013-notification-foundation/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/notification.md](contracts/notification.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 저장소, 일정, 종류 등록 검사, 관문, 실행기, 웹앱 설정 등록은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 시험용 알림 종류는 테스트 코드에만 둔다. 운영 종류 목록은 비어 있다(research R10).
- 로컬 서버 확인은 자동 테스트와 따로 기록한다.

**Organization**:
- 마이그레이션·저장소, 일정, 종류·일 형식은 모든 스토리가 기대므로 Foundational에 둔다.
- 관문은 US1(끄기)에서 뼈대를 만들고 US2(상한)·US3(중복·실행기)에서 판정을 더한다.
- US1~US3은 P1, US4(기존 기능 그대로)는 P2다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/api.go`, `server/store.go`, `server/plugin.go`, `webapp/src/index.tsx`)에는 등록·위임·새 메서드만 더한다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 배포한 `000001`~`000005`는 고치지 않는다. 기존 사건 알림 DM 경로(`recognition_send.go`, `recognition_card.go`, `utils.go`)는 바꾸지 않는다
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 추가한다
- PR 생성과 `master` 반영은 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US4)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree(`.worktrees/013-notification-foundation`)를 준비하고 기준선(`make check-style`, `make test` DB 있음, `make dist`)을 잰 뒤 `specs/013-notification-foundation/verification.md`를 시작한다. 테스트 DB 컨테이너 이름은 `badges-test-pg-013`이다.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 스키마, 기록 저장, 일정, 종류 형식

- [X] T002 마이그레이션 `server/sqlstore/migrations/000006_notifications.{up,down}.sql`을 TDD로 만든다([data-model.md](data-model.md) NotificationLog.status·NotificationLog 기본 키·NotificationRun 기본 키, 색인 3개). 테스트는 `server/sqlstore/notification_store_test.go`에 둔다: 상태 CHECK, 기본 키 중복 거부, down→up 왕복.
- [X] T003 기록 저장소를 `server/sqlstore/notification_store.go`에 TDD로 만든다(research R1·R2·R9, [data-model.md](data-model.md) NotificationLog·NotificationRun).
  - `ClaimNotification(key, dayStart, dayEnd, off bool, cap int, now)`: 받는 사람 단위 `pg_advisory_xact_lock` 안에서 같은 키 행 확인 → `duplicate`, `off`면 `skipped_off` 기록, 오늘 건수(`sent`·`pending`, 모든 팀, `created_at` 범위) ≥ cap이면 `skipped_cap` 기록, 아니면 `pending` 기록
  - `MarkNotificationSent(key, now)`, `DeleteNotificationClaim(key)`(`pending`만 지움)
  - `NotificationRunFinished(kind, teamID, periodKey)`, `FinishNotificationRun(kind, teamID, periodKey, now)`
  - `DeleteNotificationRecordsBefore(cutoff)`: 두 표 정리
  - 테스트: 다른 팀 행 포함, `skipped_*` 제외, 범위 밖 제외, 동시 호출 10개에서 `pending` 최대 2개, 같은 키 동시 호출에서 한 행
- [X] T004 [P] 일정을 `server/notification_schedule.go`에 TDD로 만든다([contracts/notification.md](contracts/notification.md) "일정", research R5). 테스트 `server/notification_schedule_test.go`의 표: `Weekly` 정한 시각 전·후, 주 마지막 날, ISO 주 연말(`2026-W53`·`2027-W01` 경계), 같은 순간 서로 다른 시간대.
- [X] T005 [P] 종류·일 형식과 등록 검사를 `server/notification_kinds.go`에 TDD로 만든다([data-model.md](data-model.md) NotificationKind.ID, [contracts/notification.md](contracts/notification.md) "알림 종류 더하기"). 운영 목록은 비어 있다. `validateNotificationJobs(jobs)`는 ID 형식 오류·겹침·일정·일 없음을 오류로 돌려준다. 저장소 인터페이스와 어댑터 메서드를 `server/notification_store.go`에 더한다.

**Checkpoint**: 저장소·일정·등록 검사 테스트가 통과한다.

---

## Phase 3: User Story 1 - 구성원이 원하지 않는 정기 알림을 끈다 (Priority: P1) 🎯 MVP

**Goal**: 관문이 개인 설정을 읽어 끈 종류를 보내지 않고, 보낸 DM 끝에 끄는 방법을 안내한다. 종류가 있으면 계정 설정에 칸이 생긴다.

**Independent Test**: 시험용 종류로 끈 사람·값 없는 사람·다시 켠 사람에게 관문을 불러 DM 수와 기록을 본다. jest에서 시험용 종류로 설정 칸 등록 인자를 본다.

- [X] T006 [US1] 관문 뼈대를 `server/notification_gate.go`에 TDD로 만든다([contracts/notification.md](contracts/notification.md) "발송 관문"·"개인 설정 읽기"·"DM 끝 안내", research R3·R8). DM 발송과 시각은 테스트에서 바꿀 수 있게 주입한다. 테스트 `server/notification_gate_test.go`(실제 DB + plugintest mock):
  - 비활성·봇·게스트·팀 멤버 아님 → `ineligible`, 기록 없음(FR-002)
  - `off` → `skipped_off`, DM 0건(SC-001). 값 없음·알 수 없는 값 → 보냄. 다시 켠 뒤 다음 회차 → 보냄
  - 설정 읽기 실패 → 오류, 기록 없음(FR-003)
  - 보낸 DM 끝에 받는 사람 언어의 `badges.server.rr.notify.footer`(FR-008)
  - `Build` 오류·DM 실패 → 기록 없음, 오류(FR-006)
  - 서버 문구 `badges.server.rr.notify.footer`를 `server/i18n/{ko,en}.json`에 더한다
- [X] T007 [P] [US1] 웹앱 설정 칸 등록을 TDD로 만든다([contracts/ui.md](contracts/ui.md)).
  - `webapp/src/notifications/kinds.ts`(빈 목록과 형식), `webapp/src/notifications/register.ts`, 테스트 `webapp/src/notifications/register.test.ts`
  - 빈 목록이면 부르지 않음(FR-015), 호스트 함수 없으면 부르지 않음, 시험용 종류의 등록 인자(이름 `notify_<kind>`, 기본 `on`, 선택지 둘, 아이콘)
  - `webapp/src/types/mattermost-webapp/index.d.ts`에 선택 메서드 `registerUserSettings` 형식
  - `webapp/src/index.tsx`에 등록 호출 한 줄
  - 문구 `rr.notify.settings.*`를 `webapp/i18n/{ko,en}.json`에 더한다(FR-016)

**Checkpoint**: US1 독립 검증 가능(quickstart 2·3절).

---

## Phase 4: User Story 2 - 하루에 받는 정기 알림 수가 제한된다 (Priority: P1)

**Goal**: 관문이 팀 시각 하루 2건 상한을 모든 팀에 걸쳐 지킨다.

**Independent Test**: 시험용 종류 세 개를 같은 날 같은 사람에게 보내 2건만 나가고 세 번째가 `skipped_cap`인지, 다음 날 다시 나가는지 본다.

- [X] T008 [US2] 관문에 상한 판정을 TDD로 더한다(`server/notification_gate.go`, FR-004·FR-007, research R2). 테스트(`server/notification_gate_test.go`):
  - 같은 날 세 종류 → 2건, 세 번째 `skipped_cap`(SC-002)
  - 두 팀 합산, 팀 시간대가 서로 다를 때 보내는 팀 기준 날짜
  - `skipped_off`·`duplicate`는 세지 않음
  - 팀 시각 다음 날 다시 보냄
  - 팀 시간대 없음 → `Asia/Seoul`, 틀린 시간대 이름 → 오류

**Checkpoint**: US2 독립 검증 가능.

---

## Phase 5: User Story 3 - 정기 알림은 정해진 때에 한 번만 간다 (Priority: P1)

**Goal**: 정기 실행기가 한 서버에서 5분마다 돌며 때가 된 팀·회차의 일을 한 번 실행하고, 관문이 중복을 막는다.

**Independent Test**: 시험용 일을 등록하고 사이클을 여러 번·겹쳐 돌려 사람마다 DM이 한 번인지, 시간대가 다른 팀이 각자 시각에 도는지 본다.

- [X] T009 [US3] 관문 중복 판정을 TDD로 확인한다(`server/notification_gate_test.go`, FR-005, SC-003): 같은 키 다시 → `duplicate`, 동시에 여러 번 → DM 한 번, DM 실패 뒤 다시 → 보냄.
- [X] T010 [US3] 실행기 사이클을 `server/notification_runner.go`에 TDD로 만든다([contracts/notification.md](contracts/notification.md) "일", research R4·R9, FR-009~FR-013). 사이클은 일 목록과 시각을 인자로 받는다. 테스트 `server/notification_runner_test.go`:
  - 때가 된 팀만 실행, 시간대가 다른 두 팀(SC-004)
  - 완료 표시 뒤 같은 회차 건너뜀, 일 오류면 완료 표시 없음
  - 한 팀·한 일의 오류·panic에도 다른 팀·일 실행, 로그
  - 틀린 시간대 팀 건너뜀
  - 사이클 끝에 120일 지난 행 정리
- [X] T011 [US3] 실행기 시작·정지를 TDD로 만든다. `cluster.Schedule`(키 `rr_notification_runner`, `MakeWaitForRoundedInterval(5분)`), `server/plugin.go`의 `OnActivate` 끝에서 시작(실패는 로그만), 새 `OnDeactivate`에서 정지. 활성화 때 `validateNotificationJobs`가 오류면 활성화 실패.

**Checkpoint**: US3 독립 검증 가능(quickstart 2절).

---

## Phase 6: User Story 4 - 기존 칭찬 알림과 기능은 그대로다 (Priority: P2)

**Goal**: 기존 사건 알림은 설정·상한과 무관하고, 정기 장치 오류가 다른 기능을 막지 않는다.

**Independent Test**: 오늘 상한을 채운 사람에게 칭찬을 보내 기존 DM이 가고 기록이 늘지 않는지 본다.

- [X] T012 [US4] 기존 사건 알림이 관문을 거치지 않는지 서버 테스트로 확인한다(FR-017, SC-005): 상한을 채우고 `off`로 둔 사람에게 칭찬 보내기 → 받은 칭찬 DM이 가고 `rr_notification_log` 행 수가 그대로. 실행기 시작 실패에도 활성화가 끝나는지도 확인한다(FR-018). 모자란 곳이 있으면 고친다.

---

## Phase 7: Polish & Cross-Cutting Concerns

- [X] T013 [P] 웹앱 i18n 키 일치와 서버 i18n 카탈로그 검사를 확인한다(`webapp/i18n/{ko,en}.json`, `server/i18n/{ko,en}.json`).
- [X] T014 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`. 기준선 대비 새 실패 0
- [X] T015 독립 코드 리뷰를 받고 중요 지적을 해결한다. Review Focus: 잠금과 동시성, 팀 시간대 날짜 경계, 설정 읽기 실패, `pending` 잔류, 실행기 오류 격리. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [X] T016 web-design-guidelines로 `webapp/src/notifications/`와 문구를 검토한다. 실제 칸의 브라우저 확인은 014로 넘긴다고 적는다.
- [X] T017 로컬 12.2 서버에서 [quickstart.md](quickstart.md) 5절을 실행하고 verification.md에 적는다. 시험 데이터는 끝나면 지운다.
- [X] T018 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-006별 결과를 verification.md에 적는다(SC-006은 014로 넘김).
- [ ] T019 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(013 상태, 014로 넘기는 사항: 종류 더하기 계약), `spec-docs/recognition/03-roadmap.md`(013 완료).
- [ ] T020 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US1 → US2 → US3 → US4 → Polish
- T002 → T003 → T006. T004·T005는 T002와 무관하다.
- US1: T006(관문 뼈대)이 T008·T009보다 먼저다. T007(웹앱)은 서버 태스크와 무관하다.
- US3: T004·T005·T006 → T010 → T011
- T012는 T011 뒤에 한다. T013~T020은 순서대로 한다.

## Parallel Opportunities

- T004(일정)·T005(종류 형식)는 T002·T003과 동시에 할 수 있다.
- T007(웹앱)은 서버 태스크와 동시에 할 수 있다.
- 실행자는 executing-plans로 순서대로 직접 실행하므로 실제로는 순차다.

## Implementation Strategy

- MVP는 US1(관문 뼈대와 개인 끄기)이다. 014의 첫 종류가 바로 쓸 수 있는 최소 단위다.
- 그다음 US2(상한)와 US3(중복·실행기)로 관문과 실행을 완성하고, US4로 기존 기능을 확인한다.

## Phase 8: Convergence

- [X] T021 `specs/013-notification-foundation/plan.md` Summary와 `research.md` R1의 관문 판정 순서를 `contracts/notification.md` 표(0 사전 중복 확인 → 대상 → 잠금 안 중복 → 끔 → 상한 → 발송)에 맞춘다 per plan: Summary 판정 순서·research R1 (contradicts)
