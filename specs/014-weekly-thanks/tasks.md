---

description: "014 주간 감사 타임과 개인 주간 요약 실행 태스크"
---

# Tasks: 주간 감사 타임과 개인 주간 요약

**Input**: `specs/014-weekly-thanks/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/schedule.md](contracts/schedule.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 일정, 저장소, 일, API, 웹앱은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 로컬 서버 확인과 브라우저 확인은 자동 테스트와 따로 기록한다.

**Organization**:
- 일정 계약 변경, 설정 저장, 통계 조회는 모든 스토리가 기대므로 Foundational에 둔다.
- US1(감사 타임)·US2(개인 요약)는 P1, US3(관리자 설정 화면·API)은 P2, US4(기존 기능 그대로)는 P3이다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/api.go`, `server/store.go`, `server/plugin.go`, `webapp/src/index.tsx`)은 바꾸지 않는다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 배포한 `000001`~`000006`은 고치지 않는다. 기존 사건 알림 경로(`recognition_send.go`, `recognition_card.go`, `utils.go`)는 바꾸지 않는다
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 추가한다
- 스타일을 고치면 `cd webapp && npx jest src/styles`를 돌린다
- PR 생성과 `master` 반영은 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US4)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [ ] T001 worktree(`.worktrees/014-weekly-thanks`)를 준비하고 `.specify/feature.json`이 `specs/014-weekly-thanks`를 가리키게 한다. 기준선(`make check-style`, `make test` DB 있음, `make dist`)을 잰 뒤 `specs/014-weekly-thanks/verification.md`를 시작한다. 테스트 DB 컨테이너 이름은 `badges-test-pg-014`다.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 일정 계약, 설정 저장, 통계 조회

- [ ] T002 일정 계약을 TDD로 바꾼다([contracts/schedule.md](contracts/schedule.md), research R1).
  - `server/notification_schedule.go`: `Due(team *sqlstore.TeamRecognitionSettings, localNow)`, `Weekly.SameDay`, `WhenEnabled`
  - `server/notification_runner.go`: 일·팀마다 팀 설정을 한 번 읽어 시간대와 함께 `Due`에 넘긴다. 시간대 오류는 지금처럼 그 팀을 건너뛰고 로그
  - 테스트 `server/notification_schedule_test.go`·`server/notification_runner_test.go`: 기존 표를 새 형태로 옮기고 `SameDay`(그날 안·다음 날 0시), `WhenEnabled`(꺼짐이면 완료 표시 없음, 그날 다시 켜면 실행)를 더한다
  - `specs/013-notification-foundation/contracts/notification.md` "일정"을 같은 내용으로 고친다
- [ ] T003 설정 저장을 TDD로 확장한다([data-model.md](data-model.md) TeamRecognitionSettings.ThanksTimeEnabled·TeamRecognitionSettings.ThanksTimeWeekday·TeamRecognitionSettings.ThanksTimeStartMinute·TeamRecognitionSettings.ThanksTimeEndMinute·TeamRecognitionSettings.WeeklySummaryEnabled, research R5).
  - 마이그레이션 `server/sqlstore/migrations/000007_weekly_thanks.{up,down}.sql`(기본값·CHECK, down은 열 삭제)
  - `server/sqlstore/recognition_store.go`: `WeeklySettings`, 읽기 때 늘 채움(행 없음은 기본값), 저장 때 `Weekly == nil`이면 새 열을 바꾸지 않음. `org_store.go`의 함께 저장 경로도 같은 규칙
  - 테스트(실제 DB): 기본값, 저장·읽기, `nil` 저장이 값을 유지, CHECK 거부(요일·시각 범위, 마감 ≤ 시작), down→up 왕복
- [ ] T004 통계 조회를 TDD로 만든다(research R4, [data-model.md](data-model.md) ThanksTimeStats·WeeklySummary).
  - `server/sqlstore/weekly_store.go`: `ThanksTimeStats(teamID, from, to)`, `WeeklySummaryRecipients(teamID, from, to)`, `WeeklySummaryFor(teamID, userID, from, to, limit)`
  - `server/weekly_store.go`: 저장소 인터페이스와 어댑터 위임(`RecognitionStore`에 넣음)
  - 테스트 `server/sqlstore/weekly_store_test.go`(실제 DB): 공개·비공개, 지워진 카드 제외, 여러 받는 사람이 1건, 함께 칭찬 시각이 범위 안일 때만 참여, 보낸 사람과 함께 칭찬한 사람 겹침 1명, 다른 팀 제외, 범위 시작 포함·끝 제외, 가치 동률 순서, 비활성 가치도 집계, 최근 5건 순서와 함께 칭찬 수

**Checkpoint**: 일정·저장·조회 테스트가 통과하고 기존 013 테스트가 그대로 통과한다.

---

## Phase 3: User Story 1 - 팀이 매주 감사 타임에 함께 칭찬한다 (Priority: P1) 🎯 MVP

**Goal**: 정한 요일에 칭찬 채널에 시작·중간·마감 게시물이 한 번씩 올라간다.

**Independent Test**: 시험 시각으로 사이클을 여러 번 돌려 단계마다 게시가 한 번이고 수치가 맞는지 본다.

- [ ] T005 [US1] 감사 타임 단계 일정을 TDD로 만든다(`server/weekly_thanks.go`, [data-model.md](data-model.md) ThanksTimeStage, research R3). 테스트 `server/weekly_thanks_test.go`의 표: 단계별 구간 경계(시작 시각 정각·마감 1분 전·마감 정각·23:59·다음 날 0시), 다른 요일, 중간 생략(`start+120 >= end`), 감사 타임 꺼짐, 칭찬 채널 없음.
- [ ] T006 [US1] 감사 타임 일 세 개를 TDD로 만들고 `server/notification_kinds.go`의 `notificationJobs`에 등록한다([contracts/messages.md](contracts/messages.md) "감사 타임 게시물", research R7·R8, FR-001~FR-006).
  - 범위 계산(중간: 그날 시작~지금, 마감: 그 주 월요일 0시~마감, 팀 시각), 통계 조회, 봇 게시(서버 기본 언어, `from_plugin`)
  - 칭찬 채널을 쓸 수 없으면 로그 뒤 `nil`. 조회·게시 실패는 오류
  - 서버 문구 `badges.server.rr.thanks.*`를 `server/i18n/{ko,en}.json`에 더한다
  - 테스트: 게시 문구·수치, 가치 없음이면 가치 줄 없음, 0건 게시, 채널 쓸 수 없음, 게시 실패 오류
- [ ] T007 [US1] 실행기 사이클로 단계가 한 번씩만 도는지 TDD로 확인한다(`server/weekly_thanks_test.go`, FR-005, SC-002): 같은 날 여러 사이클·겹친 사이클에서 단계마다 게시 1건, 그날을 넘긴 뒤에는 0건, 시작 게시 뒤 시각을 바꾸면 남은 단계만 새 시각, 팀 시간대를 바꾸면 그 뒤 판정은 새 시간대.

**Checkpoint**: US1 독립 검증 가능(quickstart 2·3절).

---

## Phase 4: User Story 2 - 구성원이 지난주 받은 칭찬을 월요일에 다시 본다 (Priority: P1)

**Goal**: 지난주 칭찬을 받은 사람만 월요일 9시~그날 안에 관문을 거쳐 요약 DM을 받는다.

**Independent Test**: 받은 사람·받지 않은 사람·끈 사람이 있는 팀에서 일을 돌려 DM 대상과 내용을 본다.

- [ ] T008 [US2] 개인 요약 일을 TDD로 만들고 `notificationJobs`에 `weekly_summary`로 등록한다(`server/weekly_summary.go`, [contracts/messages.md](contracts/messages.md) "개인 주간 요약 DM", research R7·R8, FR-007~FR-011).
  - 일정 `WhenEnabled{Weekly{Monday, 9, 0, SameDay: true}, 개인 요약 켜짐}`
  - 지난주 범위(팀 시각), 받은 사람마다 `sendPeriodicNotification`, `Build`에서 받는 사람 언어로 문구
  - 한 사람 실패는 모아서 끝에 오류. 이미 판정한 사람은 관문이 건너뜀
  - 서버 문구 `badges.server.rr.summary.*`를 `server/i18n/{ko,en}.json`에 더한다
  - 테스트 `server/weekly_summary_test.go`: 받은 사람만 DM(SC-004), 끈 사람 `skipped_off`, 5건 초과 시 `more`, 5건 이하 `all`, 함께 칭찬 "외 N명", 비공개 감사 메시지 포함, 첫 줄 80자 자르기, 지워진 보낸 사람, 가치 없음, 한 사람 실패에도 다른 사람 발송, 팀에서 꺼짐이면 대상 0
- [ ] T009 [P] [US2] 웹앱 개인 설정 칸에 `weekly_summary`를 TDD로 더한다(`webapp/src/notifications/kinds.ts`, [contracts/ui.md](contracts/ui.md) "설정 창"). 문구 `rr.notify.weekly_summary.*`를 `webapp/i18n/{ko,en}.json`에 더한다. 테스트 `webapp/src/notifications/register.test.ts`: 운영 목록으로 `notify_weekly_summary` 섹션 하나가 등록된다.

**Checkpoint**: US2 독립 검증 가능.

---

## Phase 5: User Story 3 - 팀 관리자가 감사 타임과 개인 요약을 정한다 (Priority: P2)

**Goal**: 설정 API와 칭찬 관리 설정 탭에서 감사 타임·개인 요약을 바꾸고 저장한다.

**Independent Test**: 관리자로 저장·다시 읽기, 검사 오류, 구성원 거부를 본다.

- [ ] T010 [US3] 설정 API를 TDD로 확장한다(`server/recognition_api.go`, `server/recognition.go`, [contracts/api.md](contracts/api.md), research R6, FR-012~FR-014).
  - GET에 `thanks_time`·`weekly_summary`, PUT의 선택 객체(빠지면 유지), 검사(범위·순서), 오류 ID와 문구 키 `badges.server.rr.thanks_time_invalid`·`badges.server.rr.thanks_time_order`
  - 테스트 `server/recognition_api_test.go`: 기본값, 저장 뒤 GET, 한 객체만 보내면 다른 쪽 유지, 새 필드 없는 PUT이 값 유지, 범위 밖 400, 마감 ≤ 시작 400, 빠진 필드 400, 구성원 403
- [ ] T011 [US3] 설정 탭을 TDD로 확장한다([contracts/ui.md](contracts/ui.md) "칭찬 관리 > 설정 탭", research R9, FR-012~FR-015).
  - `webapp/src/types/recognition.ts`: 두 객체(응답 필수, 요청 선택)
  - `webapp/src/components/recognition_admin/settings_tab.tsx`(필요하면 `weekly_fields.tsx`): 두 `fieldset`, 요일·시각 `select`(30분 단위, 저장 값 포함), 꺼짐이면 비활성, 칭찬 채널 없음 도움말, 저장 전 순서 검사, 서버 `field: thanks_time` 오류 표시와 포커스, 구성원 읽기 전용 줄, 예전 서버 응답이면 숨김
  - 문구 `rr.settings.thanks.*`·`rr.settings.summary.*`를 `webapp/i18n/{ko,en}.json`에 더한다
  - 테스트 `webapp/src/components/recognition_admin/settings_tab.test.tsx`: 렌더, 바꾼 값으로 저장 요청 본문, 순서 오류, 서버 오류 표시, 구성원 화면, 필드 없는 응답
  - 스타일을 더하면 `recognition_admin.scss`에서 `spec-docs/design.md` "쓰는 값"만 쓰고 `npx jest src/styles`

**Checkpoint**: US3 독립 검증 가능(quickstart 4절).

---

## Phase 6: User Story 4 - 기존 기능은 그대로다 (Priority: P3)

**Goal**: 기존 칭찬 흐름과 설정 저장이 바뀌지 않는다.

- [ ] T012 [US4] 기존 동작을 테스트로 확인한다(FR-019): 기존 설정 탭 저장(채널·시간대·리더)이 새 필드 없이도 같은 결과, 감사 타임 게시 실패 중에도 칭찬 보내기 성공, 013 관문·실행기 테스트 그대로 통과. 모자란 곳이 있으면 고친다.

---

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T013 [P] 웹앱 i18n 키 일치와 서버 i18n 카탈로그 검사를 확인한다(`webapp/i18n/{ko,en}.json`, `server/i18n/{ko,en}.json`).
- [ ] T014 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`, `cd webapp && npx jest src/styles`. 기준선 대비 새 실패 0
- [ ] T015 독립 코드 리뷰를 받고 중요 지적을 해결한다. Review Focus: 단계 구간 경계와 그날 기한, 함께 칭찬 시각, 설정 PUT의 값 유지, 개인 요약의 부분 실패, 일정 계약 변경이 013 동작을 바꾸지 않는지. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [ ] T016 web-design-guidelines로 설정 탭 변경 파일과 문구, 게시물·DM 문구를 검토한다. 브라우저 확인과 동작 테스트 결과를 따로 적는다.
- [ ] T017 로컬 12.2 서버에서 [quickstart.md](quickstart.md) 5절을 실행하고 verification.md에 적는다(SC-001, SC-005, SC-007). 시험 데이터는 끝나면 지운다.
- [ ] T018 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-007별 결과를 verification.md에 적는다.
- [ ] T019 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(014 상태, 013 넘김 사항의 일정 형식 갱신, 015로 넘기는 사항), `spec-docs/recognition/03-roadmap.md`(014 완료).
- [ ] T020 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US1 → US2 → US3 → US4 → Polish
- T002 → T005 → T006 → T007. T003 → T006·T008·T010. T004 → T006·T008
- T009(웹앱 설정 칸)는 서버 태스크와 무관하다. T011은 T010의 계약을 따른다(API 응답 형식)
- T012는 T011 뒤에 한다. T013~T020은 순서대로 한다

## Parallel Opportunities

- T003(저장)·T004(조회)는 T002와 다른 파일이다.
- T009(웹앱)는 서버 태스크와 동시에 할 수 있다.
- 실행자는 executing-plans로 순서대로 직접 실행하므로 실제로는 순차다.

## Implementation Strategy

- MVP는 US1(감사 타임)이다. 기본값(금요일 15:00~18:00)으로 칭찬 채널이 있는 팀에서 바로 동작한다.
- 그다음 US2(개인 요약)로 013 관문의 첫 종류를 붙이고, US3으로 팀이 시각을 바꾸게 한 뒤, US4로 기존 기능을 확인한다.
