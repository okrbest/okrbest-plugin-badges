---

description: "021 상호 지급 검토 목록 실행 태스크"
---

# Tasks: 상호 지급 검토 목록

**Input**: `specs/021-abuse-review/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: 저장소, API, 웹앱은 TDD로 만든다(constitution IV). 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다. 무변경 확인(T011)만 예외다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일과 `server/api.go`, 배포한 `000001`~`000013`은 바꾸지 않는다. 감사 표와 장부는 코드에서 UPDATE·DELETE하지 않는다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 클라이언트에 새 메서드를 더하거나 목록 길이를 세는 값만 맞춘다
- 두 사람의 ID를 로그와 오류 문자열에 쓰지 않는다(FR-014)
- 문구는 ko·en을 함께 더한다
- 로컬 서버 배포와 로컬 서버 DB에 SQL로 쓰는 일은 사용자 승인 뒤에 한다. push, PR 생성, `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [X] T001 worktree의 웹앱 의존성과 테스트 DB 컨테이너(`badges-test-pg-021`)를 준비하고 기준선(`make test`)을 `specs/021-abuse-review/verification.md`에 적는다

## Phase 2: Foundational

- [X] T002 마이그레이션 `server/sqlstore/migrations/000014_mutual_reviews.{up,down}.sql`을 만들고 `server/sqlstore/audit_store.go`에 종류 `review`와 동작 `mutual_reviewed`, 사람 거르기(research R5)를 더한다. 표는 data-model.md `MutualReview.team_id`, data-model.md `MutualReview.user_a`, data-model.md `MutualReview.user_b`, data-model.md `MutualReview.through_at`을 따른다. 시험을 먼저 쓴다(`server/sqlstore/mutual_review_store_test.go`): 왕복, 기존 18종 유지, 정렬 안 된 짝 거부, 둘째 사람으로 거르기, 다른 종류의 `entity_id`는 걸리지 않음

**Checkpoint**: 스키마와 감사 종류가 준비됐다.

## Phase 3: User Story 1 - 팀 관리자가 자주 주고받은 두 사람을 본다 (Priority: P1)

**Goal**: 포인트 관리 탭에서 기준을 넘는 짝과 근거를 본다.

**Independent Test**: 기준 안팎의 짝을 만들고 넘는 짝만 올바른 횟수·포인트로 보이는지 본다.

- [X] T003 [US1] 짝 목록과 근거 읽기를 만든다(`server/sqlstore/mutual_review_store.go`, research R1·R2·R6·R7). 시험을 먼저 쓴다(`server/sqlstore/mutual_review_store_test.go`): 3+2는 있고 5+1·2+2는 없음, 감사 메시지·0P·다른 팀 제외, 여러 받는 사람, 취소 제외와 숨김 포함, 30일 경계, 확인 시각 뒤만 세기, 순서와 커서, 근거의 `through_at`과 커서, 10,000건 2초(SC-004)
- [X] T004 [US1] `GET /points/reviews`와 `GET /points/reviews/recognitions`를 만든다(`server/mutual_review_api.go`, `server/mutual_review_store.go`, `server/recognition_store.go`, `server/points_admin_api.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`, [contracts/api.md](contracts/api.md)). 시험을 먼저 쓴다(`server/mutual_review_api_test.go`): 역할별 권한, 형식 오류, `can_review`, 쪽 나누기, 링크가 보이는 카드에만 있음, 본문 없음, 409 둘
- [X] T005 [P] [US1] 웹앱 타입과 클라이언트를 더한다(`webapp/src/types/recognition.ts`, `webapp/src/client/api.ts`, 시험 `webapp/src/client/api.test.ts`)
- [X] T006 [US1] 목록 구획을 만든다(`webapp/src/components/recognition_admin/mutual_review_section.tsx`, `points_admin_tab.tsx`, `recognition_admin.scss`, `webapp/i18n/{ko,en}.json`, [contracts/ui.md](contracts/ui.md)). 시험을 먼저 쓴다(`mutual_review_section.test.tsx`): 안내, 줄, 빈 목록, 실패와 다시 시도, 더 보기, 펼치기와 링크, 이름 불러오기

**Checkpoint**: 관리자가 목록과 근거를 본다.

## Phase 4: User Story 2 - 확인함으로 표시한다 (Priority: P1)

**Goal**: 확인한 짝이 목록에서 빠지고 감사 기록에 남는다.

**Independent Test**: 확인 뒤 빠지고, 새로 기준을 넘으면 다시 나오고, 감사 줄이 하나인지 본다.

- [X] T007 [US2] 확인 저장을 만든다(`server/sqlstore/mutual_review_store.go`, research R3·R4·R5). 시험을 먼저 쓴다: 빠짐과 다시 올라옴(4회·5회), 본 것까지만 확인, 미래 시각을 보내도 센 칭찬까지만 저장, 두 번째 확인 거부, 기준 아래 거부, 동시 확인은 한 줄, 감사 실패 때 되돌림(`failAuditWrites`), 감사 줄의 값
- [X] T008 [US2] `POST /points/reviews`를 만든다(`server/mutual_review_api.go`, `server/mutual_review_store.go`, `server/recognition.go`, `server/i18n/{ko,en}.json`). 시험을 먼저 쓴다(`server/mutual_review_api_test.go`): 권한, 형식, 메모 500자, 자기 줄 거부, 204와 감사 응답, 409 둘, `GET /audit?category=review`
- [X] T009 [US2] 확인 대화상자를 만든다(`webapp/src/components/recognition_admin/mutual_review_dialog.tsx`, `mutual_review_section.tsx`, `points_admin_tab.tsx`, `webapp/src/client/api.ts`, `webapp/i18n/{ko,en}.json`). 시험을 먼저 쓴다: 요청 값, 줄이 빠지고 알림·초점·감사 다시 읽기, 자기 줄에는 단추 없음, 오류, 409 뒤 닫으면 다시 읽기, 취소 초점
- [X] T010 [P] [US2] 감사 기록의 "검토" 칩과 문장을 더한다(`webapp/src/components/recognition_admin/audit_lines.ts`, `points_admin_tab.tsx`, `webapp/src/types/recognition.ts`, `webapp/i18n/{ko,en}.json`, 시험 `audit_lines.test.ts`, `points_admin_tab.test.tsx`). 둘째 사람의 이름도 불러온다

**Checkpoint**: P1이 끝났다.

## Phase 5: User Story 3 - 칭찬하는 사람의 경험은 바뀌지 않는다 (Priority: P2)

**Goal**: 보내기, 교환, 알림이 그대로다.

**Independent Test**: 기존 시험이 그대로 통과하고 검토 정보가 새 호출 밖으로 나가지 않는다.

- [X] T011 [US3] 무변경을 확인해 `specs/021-abuse-review/verification.md`에 적는다. 확인할 때 게시물·DM을 만들지 않는 시험을 `server/mutual_review_api_test.go`에 더하고, diff에서 보내기·교환·알림·`badgesmodel/`·원본 소유 파일이 그대로인지, 로그에 두 사람의 ID가 없는지 본다

## Phase 6: Polish & Cross-Cutting Concerns

- [ ] T012 i18n 키 집합과 자리표시자를 대조하고 품질 게이트([quickstart.md](quickstart.md) 5절)를 돌려 `specs/021-abuse-review/verification.md`에 적는다(FR-015, SC-006)
- [X] T013 독립 코드 리뷰를 받고 web-design-guidelines로 변경 화면(`webapp/src/components/recognition_admin/`)을 검토한다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T014 로컬 서버에서 [quickstart.md](quickstart.md) 4절을 실행한다(배포와 SQL은 각각 사용자 승인 뒤). SC-003을 재고 어두운 테마와 좁은 화면을 본다
- [ ] T015 speckit-converge로 구현을 대조하고 SC별 결과를 `specs/021-abuse-review/verification.md`에 적는다
- [ ] T016 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`, `spec-docs/recognition/03-roadmap.md`(020의 반영 상태 포함), `spec-docs/recognition/02-design.md` 5.5·6·7절
- [ ] T017 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다. 결과를 `specs/021-abuse-review/verification.md`에 적는다

## Dependencies & Execution Order

- T001 → T002 → T003 → T004 → T006. T005는 T003·T004와 병렬로 할 수 있고 T006보다 먼저 끝난다.
- T007 → T008 → T009. T010은 T007·T008과 병렬로 할 수 있다. T009와는 파일이 겹쳐 순서대로 한다.
- T011은 US1·US2 뒤다. T012~T017은 순서대로 한다.

## Parallel Example

```text
T003 저장소 (server/sqlstore/) + T005 웹앱 클라이언트 (webapp/src/client/)
T007 저장소 (server/sqlstore/) + T010 감사 문장 (webapp/src/components/recognition_admin/)
```

## Implementation Strategy

- MVP는 US1이다. 관리자가 보고 019의 조정으로 대응할 수 있다.
- 확인이 없으면 목록이 쌓이므로 US2까지 함께 배포한다.
