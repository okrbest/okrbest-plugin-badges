---

description: "015 리더 독려 실행 태스크"
---

# Tasks: 리더 독려

**Input**: `specs/015-leader-nudge/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/schedule.md](contracts/schedule.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 일정, 저장소, 목록 계산, 일, 관문, API, 웹앱은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 로컬 서버 확인과 브라우저 확인은 자동 테스트와 따로 기록한다.

**Organization**:
- 설정 저장, 팀원 조회, 격주 일정은 여러 스토리가 기대므로 Foundational에 둔다.
- US1(리더가 목록을 받음)·US2(하루 상한 예외)는 P1, US3(관리자 설정)은 P2, US4(기존 기능 그대로)는 P3이다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/api.go`, `server/store.go`, `server/plugin.go`, `webapp/src/index.tsx`)은 바꾸지 않는다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 배포한 `000001`~`000007`은 고치지 않는다. 칭찬 보내기·카드 경로(`recognition_send.go`, `recognition_card.go`, `utils.go`)는 바꾸지 않는다. 코어 표는 SELECT만 한다
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 추가한다
- 스타일을 고치면 `cd webapp && npx jest src/styles`를 돌린다
- push, PR 생성과 `master` 반영은 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US4)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [ ] T001 worktree(`.worktrees/015-leader-nudge`)를 준비하고 `.specify/feature.json`이 `specs/015-leader-nudge`를 가리키게 한다. 테스트 DB 컨테이너 `badges-test-pg-015`를 띄우고 기준선(`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test` DB 있음, `make dist`)을 잰 뒤 `specs/015-leader-nudge/verification.md`를 시작한다.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 설정 저장, 팀원 조회, 격주 일정

- [ ] T002 설정 저장을 TDD로 확장한다([data-model.md](data-model.md) TeamRecognitionSettings.Weekly.LeaderNudgeEnabled, research R3).
  - 마이그레이션 `server/sqlstore/migrations/000008_leader_nudge.{up,down}.sql`
  - `server/sqlstore/recognition_store.go`: `WeeklySettings.LeaderNudgeEnabled`, `DefaultWeeklySettings()`, 읽기·저장 SQL. `Weekly == nil` 저장은 이 열을 바꾸지 않는다. `server/sqlstore/org_store.go`의 함께 저장 경로도 같은 규칙인지 확인한다
  - 테스트 `server/sqlstore/recognition_store_test.go`(실제 DB): 행 없는 팀은 `true`, 끄고 저장·읽기, `nil` 저장이 값 유지, down→up 왕복
- [ ] T003 [P] 팀원 조회를 TDD로 만든다([data-model.md](data-model.md) NudgeMember.UserID·NudgeMember.Username·NudgeMember.JoinedAt, research R4).
  - `server/sqlstore/nudge_store.go`: `NudgeMembers(teamID)`(코어 표 SELECT만)
  - `server/weekly_store.go`: 저장소 인터페이스와 어댑터 위임
  - 테스트 `server/sqlstore/nudge_store_test.go`(실제 DB): 활성 멤버만, 팀을 나간 멤버·비활성 사용자·게스트·봇 제외, 다른 팀 제외, 합류 시각 그대로
- [ ] T004 [P] 격주 일정을 TDD로 만든다([contracts/schedule.md](contracts/schedule.md) "일정 `EvenWeeks`", research R1).
  - `server/notification_schedule.go`: `EvenWeeks{Schedule}`
  - 테스트 `server/notification_schedule_test.go`: 짝수 주 월요일 10:00·23:59는 때, 9:59·화요일 0시·홀수 주는 때가 아님, 회차 키는 ISO 주, 53주 해의 연말·연초 경계, `WhenEnabled`로 감싸 꺼지면 때가 아님

**Checkpoint**: 저장·조회·일정 테스트가 통과하고 기존 013·014 테스트가 그대로 통과한다.

---

## Phase 3: User Story 1 - 리더가 칭찬을 받지 못한 팀원을 알게 된다 (Priority: P1) 🎯 MVP

**Goal**: 짝수 주 월요일 10시~그날 안에 리더마다 자기 범위의 30일 미수신 팀원 목록 DM을 한 번 받는다.

**Independent Test**: 받은 사람·받지 않은 사람·여러 범위가 있는 팀에서 일을 돌려 DM 대상과 내용을 본다.

- [ ] T005 [US1] 리더별 목록 계산을 순수 함수로 TDD로 만든다(`server/leader_nudge.go`, research R6, FR-001~FR-004, SC-002).
  - 입력: 팀원(T003), 조직 정보(`orgSnapshot`), 30일 받은 사람 집합, 지금. 출력: 리더마다 정렬된 목록(부서 이름, 사용자 이름 순)
  - 테스트 `server/leader_nudge_test.go`의 표: 공개 칭찬·비공개 감사 메시지를 받은 사람 제외, 지워진 카드만 받은 사람 포함(받은 사람 집합에 없음), 본부 리더는 하위 부서 전체, 하위 리더·같은 부서 공동 리더 포함, 리더 본인 제외, 부서 없는 구성원 제외, 리더 직책 없는 팀·조직 정보 nil이면 리더 0, 모두 받았으면 빈 목록
- [ ] T006 [US1] 일 `leader_nudge`를 TDD로 만들고 `server/notification_kinds.go`의 `notificationJobs`에 등록한다([contracts/schedule.md](contracts/schedule.md) "일 `leader_nudge`", [contracts/messages.md](contracts/messages.md), research R5·R7·R8, FR-005~FR-007).
  - 일정 `WhenEnabled{EvenWeeks{Weekly{Monday, 10, 0, SameDay: true}}, LeaderNudgeEnabled}`
  - 팀마다 `NudgeMembers` → `readOrgSnapshot` → `WeeklySummaryRecipients(now-30×24h, now)` → T005 → 목록이 있는 리더마다 `sendPeriodicNotification`. `Build`에서 리더 언어로 문구
  - 합류 일수 `floor((지금-합류)/24h)`, 30일 미만이고 합류 시각이 있을 때만 `item_new`. 20명까지 보이고 넘으면 `more`, 첫 줄은 전체 인원
  - 서버 문구 `badges.server.rr.nudge.*`를 `server/i18n/{ko,en}.json`에 더한다
  - 테스트 `server/leader_nudge_test.go`: DM 문구(ko·en), 합류 12일 표시, 합류 시각 0이면 표시 없음, 21명이면 20줄과 "외 1명"·첫 줄 21명, 빈 목록 리더 발송 없음, 조직 정보 없으면 발송 없음, 끈 리더 `skipped_off`(SC-003)
- [ ] T007 [US1] 실행기 사이클로 회차마다 한 번만 도는지와 부분 실패를 TDD로 확인한다(`server/leader_nudge_test.go`, FR-006·FR-008, SC-001·SC-003): 같은 날 여러 사이클·겹친(동시) 사이클에서 리더당 DM 1건(US1-8), 홀수 주 0건, 꺼진 채 10시가 지난 뒤 그날 다시 켜면 다음 사이클에 발송(US3-3), 그날을 넘기면 0건, 한 리더 실패에도 다른 리더 발송, 다음 사이클에 실패한 리더만 재시도, 오류 문자열은 실패 수와 처음 몇 명의 ID만.

**Checkpoint**: US1 독립 검증 가능(quickstart 2절).

---

## Phase 4: User Story 2 - 여러 팀에 속한 리더도 독려를 받는다 (Priority: P1)

**Goal**: 리더 독려는 하루 상한에 막히지 않고 하루 건수에도 들어가지 않는다. 다른 종류의 상한은 그대로다.

**Independent Test**: 오늘 정기 알림 2건을 받은 리더에게 독려를 판정하고, 그 뒤 다른 종류가 여전히 상한에 막히는지 본다.

- [ ] T008 [US2] 상한 예외를 저장소에서 TDD로 만든다([data-model.md](data-model.md) NotificationClaim.Uncapped·NotificationClaim.UncountedKinds, research R2, FR-009·FR-010).
  - `server/sqlstore/notification_store.go`: `Uncapped`면 상한 판정을 건너뛰고, 하루 건수 쿼리는 `UncountedKinds`를 뺀다. 잠금·중복·끄기·기록 순서는 그대로
  - 테스트 `server/sqlstore/notification_store_test.go`(실제 DB): 오늘 `sent` 2건인 사람에게 예외 종류 판정은 `pending`, 오늘 예외 종류가 `sent`인 사람에게 다른 종류 2건은 `pending`·세 번째는 `skipped_cap`, 예외 종류도 같은 회차 중복은 막힘, 예외 종류도 끄기를 지킴
- [ ] T009 [US2] 관문이 예외 종류를 넘기게 TDD로 바꾼다(`server/notification_gate.go`, `server/notification_kinds.go`의 `uncappedNotificationKinds`, [contracts/schedule.md](contracts/schedule.md) "발송 관문 예외"). 테스트 `server/notification_gate_test.go`: `leader_nudge`만 `Uncapped`, 모든 판정에 `UncountedKinds`가 실림, 다른 종류는 지금처럼 상한(SC-004), 예외 종류를 끈 사람은 `skipped_off`(US2-3).
- [ ] T010 [P] [US2] 웹앱 개인 설정 칸에 `leader_nudge`를 TDD로 더한다(`webapp/src/notifications/kinds.ts`, [contracts/ui.md](contracts/ui.md) "설정 창", FR-014). 문구 `rr.notify.leader_nudge.*`를 `webapp/i18n/{ko,en}.json`에 더한다. 테스트 `webapp/src/notifications/register.test.ts`: 운영 목록으로 `notify_leader_nudge` 섹션 하나가 등록된다.
- [ ] T011 [US2] 013 계약과 설계 문서에 상한 예외를 적는다: `specs/013-notification-foundation/contracts/notification.md` 상한 절, `spec-docs/recognition/02-design.md` 5.9 "하루 최대 횟수".

**Checkpoint**: US2 독립 검증 가능(quickstart 3절).

---

## Phase 5: User Story 3 - 팀 관리자가 리더 독려를 켜고 끈다 (Priority: P2)

**Goal**: 설정 API와 칭찬 관리 설정 탭에서 리더 독려를 켜고 끈다.

**Independent Test**: 관리자로 끄고 저장·다시 읽기, 값 없이 저장하면 유지, 구성원 거부를 본다.

- [ ] T012 [US3] 설정 API를 TDD로 확장한다(`server/recognition_api.go`, [contracts/api.md](contracts/api.md), FR-011·FR-012).
  - GET에 `leader_nudge.enabled`, PUT의 선택 객체(빠지거나 null이면 유지), `enabled` 없으면 400 `rr.request.invalid`
  - 테스트 `server/recognition_api_test.go`: 기본값 `true`, 끄고 저장 뒤 GET, `leader_nudge`만 보내면 감사 타임·개인 요약 유지, `thanks_time`만 보내면 리더 독려 유지, 새 필드 없는 PUT이 값 유지, `enabled` 빠짐 400, 구성원 403
- [ ] T013 [US3] 설정 탭을 TDD로 확장한다([contracts/ui.md](contracts/ui.md) "칭찬 관리 > 설정 탭", research R9, FR-012~FR-014).
  - `webapp/src/types/recognition.ts`: `leader_nudge`(타입은 응답·요청 모두 선택 필드. 서버는 늘 넣지만 예전 서버 응답에 대비한다)
  - `webapp/src/components/recognition_admin/weekly_fields.tsx`·`settings_tab.tsx`: "리더 독려" `fieldset`, 체크박스와 도움말, 리더 직책이 비었거나 `org.available`이 거짓이면 안내(저장은 막지 않음), 구성원 읽기 전용 줄, 예전 서버 응답이면 묶음 없음·PUT에서 뺌
  - 문구 `rr.settings.nudge.*`를 `webapp/i18n/{ko,en}.json`에 더한다
  - 테스트 `webapp/src/components/recognition_admin/settings_tab.test.tsx`: 렌더, 끄고 저장한 요청 본문, 리더 직책 없음 안내, 조직 정보 없음 안내, 구성원 줄, 필드 없는 응답
  - 스타일을 더하면 `recognition_admin.scss`에서 `spec-docs/design.md` "쓰는 값"만 쓰고 `npx jest src/styles`

**Checkpoint**: US3 독립 검증 가능(quickstart 4절).

---

## Phase 6: User Story 4 - 기존 기능은 그대로다 (Priority: P3)

**Goal**: 기존 칭찬 흐름, 014 알림, 다른 종류의 상한이 바뀌지 않는다.

- [ ] T014 [US4] 기존 동작을 테스트로 확인한다(FR-015, SC-006): 기존 설정 탭 저장이 새 필드 없이 같은 결과, 개인 주간 요약은 여전히 상한에 막힘, 리더 독려 발송 실패 중에도 칭찬 보내기 성공, 013·014 관문·실행기 테스트 그대로 통과. 모자란 곳이 있으면 고친다.

---

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T015 [P] 웹앱 i18n 키 일치와 서버 i18n 카탈로그 검사를 확인한다(`webapp/i18n/{ko,en}.json`, `server/i18n/{ko,en}.json`).
- [ ] T016 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`, `cd webapp && npx jest src/styles`. 기준선 대비 새 실패 0
- [ ] T017 독립 코드 리뷰를 받고 중요 지적을 해결한다. Review Focus: 상한 예외가 다른 종류의 상한을 느슨하게 하지 않는지, 짝수 주·그날 기한 경계, 범위 계산(본부·공동 리더·리더 본인·부서 없음), 20명 자르기와 첫 줄 인원, 부분 실패 재시도, 설정 PUT의 값 유지. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [ ] T018 web-design-guidelines로 설정 탭 변경 파일과 문구, DM 문구를 검토한다. 브라우저 확인과 동작 테스트 결과를 따로 적는다.
- [ ] T019 로컬 12.2 서버에서 [quickstart.md](quickstart.md) 5절을 실행하고 verification.md에 적는다(SC-005, SC-007). 시험 데이터는 끝나면 지운다.
- [ ] T020 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-007별 결과를 verification.md에 적는다.
- [ ] T021 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(015 상태, 상한 예외, 다음 기능으로 넘기는 사항), `spec-docs/recognition/03-roadmap.md`(015 완료).
- [ ] T022 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree와 테스트 DB 컨테이너를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US1 → US2 → US3 → US4 → Polish
- T002 → T006·T012. T003 → T005·T006. T004 → T006. T005 → T006 → T007
- T008 → T009. T009는 T006 뒤에 해도 되고 앞서도 된다(관문 공통 경로). T011은 T009 뒤에 한다
- T010(웹앱 설정 칸)은 서버 태스크와 무관하다. T013은 T012의 계약을 따른다
- T014는 T013 뒤에 한다. T015~T022는 순서대로 한다

## Parallel Opportunities

- T003(팀원 조회)·T004(일정)는 T002와 다른 파일이다.
- T010(웹앱)은 서버 태스크와 동시에 할 수 있다.
- 실행자는 executing-plans로 순서대로 직접 실행하므로 실제로는 순차다.

## Implementation Strategy

- MVP는 US1이다. 기본값(켜짐)으로 리더 직책을 정한 팀의 리더에게 짝수 주 월요일에 간다.
- 그다음 US2로 상한 예외를 붙여 여러 팀 리더도 받게 하고, US3으로 팀이 끌 수 있게 한 뒤, US4로 기존 기능을 확인한다.
