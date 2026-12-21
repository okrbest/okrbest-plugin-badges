---

description: "023 시상 프로그램 실행 태스크"
---

# Tasks: 시상 프로그램(추천과 위원 선정)

**Input**: `specs/023-award-programs/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: 저장소, API, 웹앱은 TDD로 만든다(constitution IV). 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다. 무변경 확인(T016)만 예외다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000015`는 바꾸지 않는다. 호스트 표는 읽기만 한다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소·클라이언트에 새 메서드를 더하거나 목록 길이를 세는 값만 맞춘다
- 추천 사유와 추천 관계를 로그와 오류 문자열에 쓰지 않는다(FR-019)
- 추천과 위원 동작의 권한은 `activeCelebrationMember`로 본다(research R12)
- 문구는 ko·en을 함께 더한다
- 로컬 서버 배포와 로컬 서버 DB에 SQL로 쓰는 일은 사용자 승인 뒤에 한다. push, PR 생성, `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [X] T001 worktree의 웹앱 의존성과 테스트 DB 컨테이너(`badges-test-pg-023`)를 준비하고 기준선을 `specs/023-award-programs/verification.md`에 적는다

## Phase 2: Foundational

- [X] T002 마이그레이션 `server/sqlstore/migrations/000016_awards.{up,down}.sql`을 만든다. 표와 제약은 data-model.md를 따른다: `AwardProgram.id`, `AwardProgram.team_id`, `AwardProgram.name`, `AwardProgram.description`, `AwardProgram.cadence`, `AwardProgram.start_on`, `AwardProgram.end_on`, `AwardProgram.opened`, `AwardProgram.scope_unit_id`, `AwardProgram.badge_id`, `AwardProgram.active`, `AwardProgram.created_by`, `AwardProgram.created_at`, `AwardProgram.updated_by`, `AwardProgram.updated_at`, `AwardCommittee.program_id`, `AwardCommittee.user_id`, `AwardCycle.id`, `AwardCycle.program_id`, `AwardCycle.starts_on`, `AwardCycle.ends_on`, `AwardCycle.nominate_until`, `AwardCycle.status`, `AwardCycle.announced_at`, `AwardCycle.reminded_at`, `AwardCycle.notified_at`, `AwardCycle.decided_by`, `AwardCycle.decided_at`, `AwardCycle.created_at`, `Nomination.cycle_id`, `Nomination.nominator_id`, `Nomination.nominee_id`, `Nomination.reason`, `Nomination.created_at`, `Nomination.updated_at`, `AwardWinner.cycle_id`, `AwardWinner.user_id`, `AwardWinner.recognition_id`, `AwardWinner.posted_at`(모두 data-model.md). 시험을 먼저 쓴다(`server/sqlstore/award_store_test.go`): 왕복, 표 규칙
- [X] T003 [P] 회차 날짜를 만든다(`server/award_schedule.go`, research R1). 시험을 먼저 쓴다(`server/award_schedule_test.go`): 31일·윤년, 분기, 한 번, 지난 기간 건너뛰기, 기간 검증, 시간대의 마감 시각, 12개월 시뮬레이션(SC-004)

**Checkpoint**: 스키마와 날짜 계산이 준비됐다.

## Phase 3: User Story 1 - 관리자가 시상 프로그램을 만든다 (Priority: P1)

**Goal**: 프로그램을 만들면 회차가 열리고 채널에 안내와 독려가 올라간다.

**Independent Test**: 오늘 시작하는 프로그램을 만들고 회차와 안내 게시물을 본다.

- [X] T004 [US1] 프로그램·위원·회차 저장을 만든다(`server/sqlstore/award_store.go`, `server/award_store.go`, `server/recognition_store.go`, research R2·R3·R4). 시험을 먼저 쓴다: 저장·수정·끝내기, 동시에 열기 8건에 한 번, 회차 복사 값, 시각 칸 차지와 되돌리기, 다른 팀
- [X] T005 [US1] 매일 9시 작업을 만든다(`server/award_job.go`, `server/notification_kinds.go`, `server/i18n/{ko,en}.json`, research R5). 시험을 먼저 쓴다(`server/award_job_test.go`): 열기, 안내·독려 한 번(SC-003), 이틀 이하 독려 없음, 채널 없음과 복구, 게시 실패 뒤 다시, 끝낸 프로그램, 프로그램이 없는 팀
- [X] T006 [US1] 관리자 API를 만든다(`server/award_programs_api.go`, `server/award_access.go`, `server/celebration_api.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`, [contracts/api.md](contracts/api.md)). 시험을 먼저 쓴다(`server/award_programs_api_test.go`): 권한, 값 검증과 필드, 배지 권한, 바꾸지 않은 값, 저장할 때 바로 열기, 다음 회차, 끝내기
- [X] T007 [P] [US1] 웹앱 타입과 클라이언트를 더한다(`webapp/src/types/recognition.ts`, `webapp/src/client/api.ts`, 시험 `webapp/src/client/api.test.ts`)
- [X] T008 [US1] 칭찬 설정의 시상 탭과 대화상자를 만든다(`webapp/src/components/recognition_admin/{awards_tab,award_modal,tabs,admin_view,index}.tsx`, `recognition_admin.scss`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md) 1·2절). 시험을 먼저 쓴다: 줄과 상태, 채널·위원 안내, 만들기·수정·끝내기, 오류 필드 초점, 배지 없음

**Checkpoint**: 관리자가 시상을 열 수 있다.

## Phase 4: User Story 2 - 구성원이 동료를 추천한다 (Priority: P1)

**Goal**: 대상 구성원이 한 명을 추천하고 바꾸고 거둔다.

**Independent Test**: 두 사람이 추천하고, 고치고, 거둔 뒤 저장된 값을 본다.

- [X] T009 [US2] 추천 저장과 구성원 API를 만든다(`server/sqlstore/award_store.go`, `server/awards_api.go`, `server/award_access.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`, research R11·R12). 시험을 먼저 쓴다(`award_store_test.go`, `server/awards_api_test.go`): 넣기·바꾸기·거두기, 마감 경계, 자기 자신·게스트·봇·비활성, 부서와 하위 조직, 조직 정보 없음, 팀을 떠난 시스템 관리자, 다른 사람 추천이 응답에 없음(SC-006)
- [X] T010 [US2] 추천 대화상자와 안내 카드를 만든다(`webapp/src/components/awards/`, `webapp/src/components/recognition_card/register.tsx`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md) 3·4절). 시험을 먼저 쓴다: 카드의 상태별 모습, 값 채우기, 글자 수, 공개 안내, 바꾸기·거두기, 실패 때 글 유지

**Checkpoint**: 구성원이 추천할 수 있다.

## Phase 5: User Story 3 - 위원이 수상자를 정하고 발표한다 (Priority: P1)

**Goal**: 위원이 확정하면 수상 카드와 배지가 나간다.

**Independent Test**: 추천 두 건이 있는 회차를 마감하고 한 명을 확정해 카드와 배지를 본다.

- [X] T011 [US3] 선정 저장, 추천 목록·확정 API, 마감 작업을 만든다(`server/sqlstore/award_store.go`, `server/awards_api.go`, `server/award_job.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`, research R6·R13). 시험을 먼저 쓴다: 순서, 위원 아님, 추천 기간, 동시 확정 한 번, 자기 자신, 떠난 사람, 1~5명, 수상 없음, 거둔 추천, 추천 0건, DM 한 번, 1,000건 2초(SC-007)
- [X] T012 [US3] 수상 카드를 올린다(`server/award_publish.go`, `server/awards_api.go`, `server/award_job.go`, research R7·R8·R14). 시험을 먼저 쓴다(`server/award_publish_test.go`): 카드 글·사유 10건·배지, 단계마다 실패한 뒤 이어 가기, 중복 없음(SC-003), 지운 배지, 채널 밖 수상자 DM, 로그에 사유 없음
- [X] T013 [US3] 수상 카드 제목과 통계를 맞춘다(`server/recognition_card.go`, `server/weekly_summary.go`, `server/sqlstore/weekly_store.go`, `webapp/src/components/recognition_card/card_view.tsx`, `webapp/src/types/recognition.ts`, `webapp/i18n/{ko,en}.json`, research R9·R10). 시험을 먼저 쓴다: `award` 값, 보통 카드 무변경, 통계에서 빠짐(FR-017), 요약의 시상 이름, 웹앱 제목
- [X] T014 [US3] 추천 보기·수상자 정하기 대화상자를 만든다(`webapp/src/components/awards/`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md) 6절). 시험을 먼저 쓴다: 목록, 고를 수 없는 사람, 5명 제한, 확인 단계, 수상 없음, 보내는 동안 닫히지 않음, 409

**Checkpoint**: P1이 끝났다.

## Phase 6: User Story 4 - 구성원이 진행 중인 시상과 지난 수상을 본다 (Priority: P2)

**Goal**: 칭찬 패널에서 시상을 다시 찾는다.

**Independent Test**: 추천 중, 선정 중, 발표한 회차가 있는 팀에서 탭을 연다.

- [X] T015 [US4] 목록 API와 패널 탭을 만든다(`server/sqlstore/award_store.go`, `server/awards_api.go`, `webapp/src/components/recognition_panel/{awards_tab,panel_tabs,panel,index}.tsx`, `webapp/src/types/general.ts`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md) 5절). 시험을 먼저 쓴다: 순서, 20회, 수상 없음은 관리자와 위원만, 지운 카드, 탭 숨김, 위원 단추, 사라진 탭

## Phase 7: Polish & Cross-Cutting

- [X] T016 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션에 diff가 없고 기존 시험에서 바뀐 줄이 공통 규칙 안인지 확인해 `specs/023-award-programs/verification.md`에 적는다(FR-018, FR-019)
- [X] T017 i18n 키 집합과 자리표시자를 대조하고 품질 게이트([quickstart.md](quickstart.md) 4절)를 돌려 verification.md에 적는다(FR-020, SC-008)
- [ ] T018 독립 코드 리뷰를 받고 web-design-guidelines로 변경 화면(`webapp/src/components/`)을 검토한다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T019 로컬 서버에서 [quickstart.md](quickstart.md) 3절을 실행한다(배포와 SQL은 각각 사용자 승인 뒤). SC-001·SC-002를 재고 어두운 테마와 좁은 화면을 본다
- [ ] T020 speckit-converge로 구현을 대조하고 SC별 결과를 verification.md에 적는다
- [ ] T021 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`, `spec-docs/recognition/03-roadmap.md`, `spec-docs/recognition/02-design.md` 5.6·6·7절
- [ ] T022 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다. 결과를 verification.md에 적는다

## Dependencies & Execution Order

- T002 → T004 → T005 → T006 → T008. T003은 T002와 병렬이고 T005보다 먼저 끝난다. T007은 T006과 병렬이고 T008보다 먼저 끝난다.
- T004 → T009 → T010. T009 → T011 → T012 → T013. T014는 T011 뒤, T015는 T010·T014 뒤다.
- T016~T022는 순서대로 한다.

## Parallel Example

```text
T002 마이그레이션 (server/sqlstore/) + T003 날짜 계산 (server/award_schedule.go)
T006 관리자 API (server/) + T007 웹앱 클라이언트 (webapp/src/client/)
```

## Implementation Strategy

- US1~US3을 모두 마쳐야 시상 한 회차를 운영할 수 있다. 세 이야기가 최소 범위다.
- US4가 없으면 추천할 곳이 안내 게시물뿐이고, 위원이 수상자를 정할 화면도 없다. 네 이야기를 함께 배포한다.
