---

description: "024 시상 투표와 보너스 포인트 실행 태스크"
---

# Tasks: 시상 투표와 보너스 포인트

**Input**: `specs/024-award-voting/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: 저장소, API, 웹앱은 TDD로 만든다(constitution IV). 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다. 무변경 확인(T016)만 예외다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000016`은 바꾸지 않는다. 호스트 표는 읽기만 한다
- 감사 표, 장부, `rr_departed_settlements`는 코드에서 UPDATE·DELETE하지 않는다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소·클라이언트에 새 메서드를 더하거나 목록 길이를 세는 값만 맞춘다
- 표, 추천 관계, 사람과 금액의 짝을 로그와 오류 문자열에 쓰지 않는다(FR-021)
- 투표와 위원 동작의 권한은 `activeCelebrationMember`로 본다(023 research R12)
- 문구는 ko·en을 함께 더한다
- 로컬 서버 배포와 로컬 서버 DB에 SQL로 쓰는 일은 사용자 승인 뒤에 한다. push, PR 생성, `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [X] T001 worktree의 웹앱 의존성과 테스트 DB 컨테이너(`badges-test-pg-024`)를 준비하고 기준선과 UI 스킬 검사 결과를 `specs/024-award-voting/verification.md`에 적는다

## Phase 2: Foundational

- [X] T002 마이그레이션 `server/sqlstore/migrations/000017_award_votes.{up,down}.sql`을 만든다. 열과 제약은 data-model.md를 따른다: `AwardProgram.selection`, `AwardProgram.vote_days`, `AwardProgram.bonus_points`, `AwardCycle.selection`, `AwardCycle.bonus_points`, `AwardCycle.vote_until`, `AwardCycle.vote_announced_at`, `AwardVote.cycle_id`, `AwardVote.voter_id`, `AwardVote.nominee_id`, `AwardVote.created_at`, `AwardVote.updated_at`, `rr_award_winners.bonus_points`, 장부 종류·감사 종류·동작 CHECK(모두 data-model.md). 시험을 먼저 쓴다(`server/sqlstore/award_store_test.go`): 기존 행의 기본값, 표 규칙, 새 CHECK 값
- [X] T003 [P] 투표 마감과 기간 검사를 더한다(`server/award_schedule.go`, research R1·R13). 시험을 먼저 쓴다(`server/award_schedule_test.go`): 투표 마감 시각(시간대), 투표 기간이 다음 회차와 겹침, 분기·한 번, 위원 선정은 023과 같음

**Checkpoint**: 스키마와 날짜 계산이 준비됐다.

## Phase 3: User Story 1 - 관리자가 선정 방식과 보너스를 정한다 (Priority: P1)

**Goal**: 프로그램에 선정 방식·투표 기간·보너스를 저장하고 회차가 그 값을 복사한다.

**Independent Test**: 투표 방식에 보너스 50P인 프로그램을 저장하고 목록과 회차 값을 본다.

- [X] T004 [US1] 프로그램·회차 저장에 새 값을 더한다(`server/sqlstore/award_store.go`, `server/award_store.go`, research R1). 시험을 먼저 쓴다: 저장·수정 왕복, 회차를 열 때 복사(`vote_until` 포함), 진행 중 회차는 그대로
- [X] T005 [US1] 관리자 API에 새 값을 더한다(`server/award_programs_api.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`, [contracts/api.md](contracts/api.md) 관리자, research R12·R13). 시험을 먼저 쓴다(`server/award_programs_api_test.go`): 기본값, 값 검증과 필드, 포인트 끈 팀의 보너스, 투표 기간 겹침, 끝낸 프로그램의 위원 바꾸기, `points_enabled`, `voters`
- [X] T006 [P] [US1] 웹앱 타입과 클라이언트를 더한다(`webapp/src/types/recognition.ts`, `webapp/src/client/api.ts`, 시험 `webapp/src/client/api.test.ts`)
- [X] T007 [US1] 시상 탭 요약과 대화상자를 넓힌다(`webapp/src/components/recognition_admin/{awards_tab,award_modal}.tsx`, `recognition_admin.scss`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md) 1·2절). 시험을 먼저 쓴다: 선정 방식 라디오와 투표 기간 칸, 보너스 칸(포인트 끈 팀에서 없음), 요약 문구, 오류 필드 초점

**Checkpoint**: 관리자가 투표 시상을 만들 수 있다.

## Phase 4: User Story 2 - 구성원이 후보에게 투표한다 (Priority: P1)

**Goal**: 투표 기간에 대상 구성원이 한 표를 던지고 바꾸고 거둔다.

**Independent Test**: 후보 세 명인 회차에서 두 사람이 투표하고, 바꾸고, 거둔 뒤 저장된 값을 본다.

- [X] T008 [US2] 표 저장을 만든다(`server/sqlstore/vote_store.go`, `server/award_store.go`, research R4·R6). 시험을 먼저 쓴다(`server/sqlstore/vote_store_test.go`): 넣기·바꾸기·거두기, 투표 기간 경계(데이터베이스 시각), 추천받지 않은 후보, 자기 자신, 동시 투표 한 표(SC-003), 득표수와 투표자 수
- [X] T009 [US2] 투표 작업과 상태를 더한다(`server/awards_api.go`의 `awardStatus`, `server/award_job.go`, `server/sqlstore/award_store.go`의 단계, `server/i18n/{ko,en}.json`, research R2·R3·R14). 시험을 먼저 쓴다(`server/award_job_test.go`): `voting` 상태, 투표 안내 한 번(SC-002), 추천 0건은 투표 없음, 위원 DM은 투표 뒤, 채널 없음과 복구, 지난 투표 기간 건너뛰기, 위원 선정 회차 무변경
- [X] T010 [US2] 후보·투표 API를 만든다(`server/awards_api.go`, `server/celebration_api.go` 또는 `initializeAwardAPI`, `server/recognition.go`, `server/i18n/{ko,en}.json`, [contracts/api.md](contracts/api.md) 구성원). 시험을 먼저 쓴다(`server/awards_api_test.go`): 권한, 기간, 자기 자신, 떠난 후보, 후보 응답에 사유·득표수 없음, 회차 항목의 `can_vote`·`my_vote`·`voters`, 다른 사람의 표가 응답에 없음(SC-004). 관리자 목록 `cycles[]`의 `vote_ends_on`·`voters`도 여기서 더한다
- [ ] T011 [US2] 투표 대화상자와 안내 카드를 만든다(`webapp/src/components/awards/`, `webapp/src/components/recognition_card/register.tsx`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md) 3·4·5절). 시험을 먼저 쓴다: 카드의 상태별 모습, 후보 라디오, 바꾸기·거두기, 실패 때 고른 값 유지, 닫은 뒤 초점, 투표 회차의 추천 공개 안내

**Checkpoint**: 구성원이 투표할 수 있다.

## Phase 5: User Story 3 - 위원이 득표수를 보고 확정한다 (Priority: P1)

**Goal**: 위원이 득표수를 보고 확정하면 카드·배지와 함께 보너스가 나간다.

**Independent Test**: 득표가 2·2·1인 회차에서 위원이 두 명을 확정하고 카드와 잔액을 본다.

- [ ] T012 [US3] 확정에 결정 시각과 보너스를 더한다(`server/sqlstore/nomination_store.go`, `server/sqlstore/points_store.go`, `server/sqlstore/audit_store.go`, `server/awards_api.go`, research R2·R7·R9·R11). 시험을 먼저 쓴다: 투표 기간 확정 409, 보너스 장부·잔액·감사 한 줄씩, 포인트 꺼짐은 지급 없음, 동시 확정에서 보너스 한 번(SC-003), 감사 쓰기 실패 때 확정도 되돌림, 장부 합계 = 잔액(SC-005), 위원 선정 회차의 보너스
- [ ] T013 [US3] 위원 목록에 득표수를 더한다(`server/awards_api.go`, `server/sqlstore/vote_store.go`, [contracts/api.md](contracts/api.md) 위원). 시험을 먼저 쓴다: 투표 뒤에만 숫자, 득표순, 0표, 누가 투표했는지 없음, 1,000표 2초(SC-007)
- [ ] T014 [US3] 카드·DM·내역·감사에 보너스를 보인다(`server/award_publish.go`, `server/recognition_card.go`, `server/sqlstore/recognition_card_store.go`, `server/points_api.go`, `server/points_admin_api.go`, `server/audit_api.go`, `server/i18n/{ko,en}.json`, research R8·R10). 시험을 먼저 쓴다: `award.bonus_points`(포인트·카드 표시 꺼짐은 0), 대체 글과 DM 문구, 내역의 `award_bonus`·`award_name`, 감사 줄, 15분 카드 취소 뒤 보너스 남음(FR-019), 보너스가 월 사용량·교환 가능 포인트·남용 검토에 섞이지 않음
- [ ] T015 [US3] 선정 대화상자와 카드·내역 화면을 넓힌다(`webapp/src/components/awards/select_dialog.tsx`, `webapp/src/components/recognition_card/card_view.tsx`, `webapp/src/components/recognition_panel/points_tab.tsx`, `webapp/src/components/recognition_admin/{point_entry_row,audit_lines,points_admin_tab}.tsx`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md) 7·8절). 시험을 먼저 쓴다: 득표수와 순서, 안내 문구, 확인 단계의 보너스·포인트 꺼짐 문구, +NP 칩, 내역 줄, 감사 문장과 거르기

**Checkpoint**: P1이 끝났다.

## Phase 6: User Story 4 - 구성원이 투표 상태와 보너스를 본다 (Priority: P2)

- [ ] T016 [US4] 패널 시상 탭에 투표 상태를 더한다(`webapp/src/components/recognition_panel/awards_tab.tsx`, `recognition_panel.scss`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md) 6절). 시험을 먼저 쓴다: 투표 중 회차, 내 표, 투표 단추, 보너스 요약, 관리자·위원의 투표자 수, 득표수 없음

## Phase 7: Polish & Cross-Cutting

- [ ] T017 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션에 diff가 없고 기존 시험에서 바뀐 줄이 공통 규칙 안인지 확인한다. 표·금액이 로그와 오류에 없는지 검색한다(FR-020, FR-021)
- [ ] T018 i18n 키 집합과 자리표시자를 대조하고 품질 게이트([quickstart.md](quickstart.md) 4절)를 돌려 verification.md에 적는다(FR-022, SC-008)
- [ ] T019 독립 코드 리뷰를 받고 web-design-guidelines로 변경 화면(`webapp/src/components/`)을 검토한다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T020 로컬 서버에서 [quickstart.md](quickstart.md) 3절을 실행한다(배포와 SQL은 각각 사용자 승인 뒤). SC-001을 재고 어두운 테마, 좁은 화면, 영어를 본다
- [ ] T021 speckit-converge로 구현을 대조하고 SC별 결과를 verification.md에 적는다
- [ ] T022 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`(023 반영 완료 표기 포함), `spec-docs/recognition/03-roadmap.md`, `spec-docs/recognition/02-design.md` 5.6·7절
- [ ] T023 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다. 결과를 verification.md에 적는다

## Dependencies & Execution Order

- T002 → T004 → T005 → T007. T003은 T002와 병렬이고 T005보다 먼저 끝난다. T006은 T005와 병렬이고 T007보다 먼저 끝난다.
- T004 → T008 → T009 → T010 → T011. T010 → T012 → T013 → T014 → T015. T016은 T011·T015 뒤다.
- T017~T023은 순서대로 한다.

## Implementation Strategy

P1 세 이야기(T002~T015)가 투표 시상 한 회차를 처음부터 끝까지 돌린다. T016은 다시 찾는 자리다. 실행은 executing-plans 순차, TDD.
