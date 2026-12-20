---

description: "022 떠난 사람의 포인트 정산 실행 태스크"
---

# Tasks: 떠난 사람의 포인트 정산

**Input**: `specs/022-departed-points/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: 저장소, API, 웹앱은 TDD로 만든다(constitution IV). 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다. 무변경 확인(T013)만 예외다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일과 `server/api.go`, 배포한 `000001`~`000014`는 바꾸지 않는다. 감사 표, 장부, `rr_departed_settlements`는 코드에서 UPDATE·DELETE하지 않는다. 호스트 표는 읽기만 한다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소·클라이언트에 새 메서드를 더하거나 목록 길이를 세는 값만 맞춘다
- 사람과 금액을 짝지어 로그와 오류 문자열에 쓰지 않는다(FR-016)
- 문구는 ko·en을 함께 더한다
- 로컬 서버 배포와 로컬 서버 DB에 SQL로 쓰는 일은 사용자 승인 뒤에 한다. push, PR 생성, `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [X] T001 worktree의 웹앱 의존성과 테스트 DB 컨테이너(`badges-test-pg-022`)를 준비하고 기준선을 `specs/022-departed-points/verification.md`에 적는다

## Phase 2: Foundational

- [X] T002 마이그레이션 `server/sqlstore/migrations/000015_departed_settlements.{up,down}.sql`을 만들고 `server/sqlstore/points_store.go`에 장부 종류, `server/sqlstore/audit_store.go`에 종류 `departure`와 동작 `departed_settled`를 더한다. 표는 data-model.md `DepartedSettlement.id`, `DepartedSettlement.team_id`, `DepartedSettlement.user_id`, `DepartedSettlement.outcome`, `DepartedSettlement.points`, `DepartedSettlement.krw_value`, `DepartedSettlement.actor_id`, `DepartedSettlement.created_at`의 규칙(모두 data-model.md)을 따른다. 시험을 먼저 쓴다(`server/sqlstore/departed_store_test.go`): 왕복과 잔액 되돌림, 기존 종류 유지, 표 규칙

**Checkpoint**: 스키마와 종류가 준비됐다.

## Phase 3: User Story 1 - 관리자가 떠난 사람의 남은 포인트를 본다 (Priority: P1)

**Goal**: 포인트 관리 탭에서 떠난 사람과 남은 포인트, 내역을 본다.

**Independent Test**: 잔액이 있는 구성원을 비활성화하면 나오고, 다시 활성화하면 빠진다.

- [X] T003 [US1] 목록 읽기와 떠난 상태 확인을 만든다(`server/sqlstore/departed_store.go`, research R1·R2·R5). 시험을 먼저 쓴다: 비활성, 팀 이탈, 둘 다, 행 없음, NULL, 활성, 복귀, 잔액 0, 다른 팀, 신청 건수(열린 것만), 순서와 커서, 1,000명 중 200명 2초(SC-006)
- [X] T004 [US1] `GET /points/departed`와 `GET /points/departed/{user_id}`를 만든다(`server/departed_api.go`, `server/departed_store.go`, `server/recognition_store.go`, `server/points_admin_api.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`, [contracts/api.md](contracts/api.md)). 시험을 먼저 쓴다(`server/departed_api_test.go`): 역할별 권한, 형식, 원화 값과 null, `can_settle`, 쪽 나누기, 감사 메시지의 보낸 사람 숨김, 409 `returned`
- [X] T005 [P] [US1] 웹앱 타입과 클라이언트를 더한다(`webapp/src/types/recognition.ts`, `webapp/src/client/api.ts`, 시험 `webapp/src/client/api.test.ts`)
- [X] T006 [US1] 내역 한 줄을 `webapp/src/components/recognition_admin/point_entry_row.tsx`로 빼고 목록 구획 `departed_section.tsx`를 만든다(`points_admin_tab.tsx`, `recognition_admin.scss`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md)). 시험을 먼저 쓴다(`departed_section.test.tsx`): 줄과 원화, 떠난 날 모름, 신청 건수, 빈 목록, 실패와 다시 시도 뒤 초점, 더 보기, 내역 펼치기, 단추의 설명

**Checkpoint**: 관리자가 남은 포인트를 본다.

## Phase 4: User Story 2 - 관리자가 남은 포인트를 정산한다 (Priority: P1)

**Goal**: 정산하면 잔액이 0이 되고 장부와 감사 기록에 남는다.

**Independent Test**: 한 사람을 정산하고 목록, 잔액, 내역, 감사 기록을 본다.

- [X] T007 [US2] 정산 저장을 만든다(`server/sqlstore/departed_store.go`, research R3·R4·R8). 시험을 먼저 쓴다: 두 결과의 행·장부·잔액·감사 값, 원화 값 저장과 없음, 장부에 메모 없음, 잔액 다름, 돌아온 사람, 15분 포인트, 동시 8건에 한 번, 환불 뒤 다시 나옴과 재정산, 감사 실패 때 되돌림(`failAuditWrites`), `PointMismatches` 0명(SC-002)
- [X] T008 [US2] `POST /points/departed/{user_id}`를 만든다(`server/departed_api.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`). 시험을 먼저 쓴다: 권한, 형식, 메모 500자, 자기 자신, 409 셋, 204, DM과 게시물 없음
- [X] T009 [US2] 본인 내역의 정산 줄을 만든다(`server/points_api.go`, `webapp/src/components/recognition_panel/points_tab.tsx`). 시험을 먼저 쓴다(`server/points_api_test.go`, `points_tab.test.tsx`): 처리한 사람과 메모가 응답에 없음, 문장
- [X] T010 [US2] 정산 대화상자를 만든다(`webapp/src/components/recognition_admin/departed_dialog.tsx`, `departed_section.tsx`, `points_admin_tab.tsx`, `webapp/src/client/api.ts`, `webapp/i18n/{ko,en}.json`). 시험을 먼저 쓴다: 미리 고르지 않음과 안내, 요청 값, 보내는 동안 닫히지 않음, 성공 뒤 줄·알림·초점·감사 다시 읽기, 자기 줄, 409 뒤 다시 읽기, `recent`는 다시 누를 수 있음
- [X] T011 [P] [US2] 감사 기록의 칩과 문장을 더한다(`webapp/src/components/recognition_admin/audit_lines.ts`, `points_admin_tab.tsx`, `webapp/src/types/recognition.ts`, 시험 `audit_lines.test.ts`)

**Checkpoint**: P1이 끝났다.

## Phase 5: User Story 3 - 정산 자료에 떠난 사람 몫이 구분된다 (Priority: P2)

**Goal**: 월 마감 자료에 지급한 정산이 들어가고 미교환 잔액에서 떠난 사람 몫이 보인다.

**Independent Test**: 지급함과 정산 없음을 하나씩 처리하고 합계, 줄, CSV를 본다.

- [ ] T012 [US3] 지급 줄에 정산을 합치고 떠난 사람 몫을 보인다(`server/sqlstore/settlement_store.go`, `server/settlement_api.go`, `server/i18n/{ko,en}.json`, `webapp/src/components/recognition_admin/settlement_tab.tsx`, `webapp/src/types/recognition.ts`, research R6). 시험을 먼저 쓴다(`departed_store_test.go`, `server/departed_api_test.go`, `settlement_tab.test.tsx`): 합계·첫 달·쪽 나누기·CSV 일치(SC-004), 정산 없음 제외, 원화 값 바꾼 뒤 그대로, 값 없음, 떠난 사람이 없으면 필드 없음

## Phase 6: Polish & Cross-Cutting

- [ ] T013 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션, 칭찬 보내기에 diff가 없고 기존 시험에서 바뀐 줄이 공통 규칙 안인지 확인해 `specs/022-departed-points/verification.md`에 적는다(FR-015, FR-016)
- [ ] T014 i18n 키 집합과 자리표시자를 대조하고 품질 게이트([quickstart.md](quickstart.md) 4절)를 돌려 verification.md에 적는다(FR-017, SC-007)
- [ ] T015 독립 코드 리뷰를 받고 web-design-guidelines로 변경 화면(`webapp/src/components/recognition_admin/`)을 검토한다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T016 로컬 서버에서 [quickstart.md](quickstart.md) 3절을 실행한다(배포와 SQL은 각각 사용자 승인 뒤). SC-003을 재고 어두운 테마와 좁은 화면을 본다
- [ ] T017 speckit-converge로 구현을 대조하고 SC별 결과를 verification.md에 적는다
- [ ] T018 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`, `spec-docs/recognition/03-roadmap.md`(021의 반영 상태 포함), `spec-docs/recognition/02-design.md` 5.5·6·7절
- [ ] T019 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다. 결과를 verification.md에 적는다

## Dependencies & Execution Order

- T002 → T003 → T004 → T006. T005는 T003·T004와 병렬로 할 수 있고 T006보다 먼저 끝난다.
- T003 → T007 → T008 → T010. T009는 T007 뒤다. T011은 T007·T008과 병렬로 할 수 있다. T010과는 파일이 겹쳐 순서대로 한다.
- T012는 T007 뒤다. T013~T019는 순서대로 한다.

## Parallel Example

```text
T003 저장소 (server/sqlstore/) + T005 웹앱 클라이언트 (webapp/src/client/)
T007 저장소 (server/sqlstore/) + T011 감사 문장 (webapp/src/components/recognition_admin/)
```

## Implementation Strategy

- US1만으로는 남은 포인트를 볼 뿐이고 마무리하지 못한다. US2까지가 쓸 수 있는 최소 범위다.
- US3 없이 배포하면 지급한 금액이 월 마감 자료에서 빠진다. 세 이야기를 함께 배포한다.
