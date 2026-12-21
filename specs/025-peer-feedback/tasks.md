---

description: "025 동료 피드백 실행 태스크"
---

# Tasks: 동료 피드백

**Input**: `specs/025-peer-feedback/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: 저장소, API, 웹앱은 TDD로 만든다(constitution IV). 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다. 무변경 확인(T020)만 예외다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000017`은 바꾸지 않는다. 호스트 표는 읽기만 한다
- 감사 표, 장부, `rr_departed_settlements`는 코드에서 UPDATE·DELETE하지 않는다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소·클라이언트에 새 메서드를 더하거나 목록 길이를 세는 값만 맞춘다
- 피드백 내용과 누가 누구에게 주거나 요청했는지를 로그와 오류 문자열에 쓰지 않는다(FR-021)
- 구성원 권한은 `canTakePart`(활성, 게스트·봇 아님, 팀 구성원)로 본다
- 문구는 ko·en을 함께 더한다
- 로컬 서버 배포와 로컬 서버 DB에 SQL로 쓰는 일은 사용자 승인 뒤에 한다. push, PR 생성, `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [X] T001 worktree의 웹앱 의존성과 테스트 DB 컨테이너(`badges-test-pg-025`)를 준비하고 기준선과 UI 스킬 검사 결과를 `specs/025-peer-feedback/verification.md`에 적는다

## Phase 2: Foundational

- [X] T002 마이그레이션 `server/sqlstore/migrations/000018_feedback.{up,down}.sql`로 [data-model.md](data-model.md)의 세 표(`FeedbackRequest.status`, `Feedback.receiver_id`, `Feedback.publish_state`의 CHECK와 부분 유일 색인 포함)를 만들고 오르내림 시험을 더한다
- [X] T003 `server/sqlstore/feedback_store.go`에 요청 만들기(열린 요청 10개 제한, research R4), 요청·대상·피드백 읽기, 응답(research R2·R3), 먼저 주기, 탭 목록(research R11)을 TDD로 만든다. 길이 규칙은 앱이 보지만 저장소는 [data-model.md](data-model.md)의 `FeedbackRequest.due_until`과 `FeedbackAsk.user_id` 규칙을 지킨다
- [X] T004 `server/feedback_store.go`에 `FeedbackStore` 인터페이스와 어댑터를 두고 `server/recognition_store.go`의 `RecognitionStore`에 끼운다. 서버 시험용 메모리 가짜 저장소(`server/feedback_fake_test.go`)를 같은 의미로 만든다
- [X] T005 [P] 웹앱 기반: `webapp/src/types/recognition.ts`·`types/general.ts`에 피드백 형과 탭 `feedback`, `webapp/src/client/api.ts`에 피드백 API, redux에 `pendingFeedback`과 `openFeedback` 동작(research R12), `webapp/src/components/recognition_panel/panel_tabs.tsx`에 피드백 탭(늘 보임)을 TDD로 더한다

## Phase 3: User Story 1 - 요청하고 응답을 받는다 (P1)

**Goal**: 요청 → DM → 응답 → 요청자 DM과 탭.

**Independent Test**: 세 명에게 요청하고 두 명이 응답한 뒤 요청자 탭을 본다.

- [X] T006 [US1] `server/feedback_api.go`에 `POST /feedback/requests`와 요청 대상 DM(`server/feedback_notify.go`, `custom_rr_feedback_request`)을 TDD로 만든다. 주제는 [data-model.md](data-model.md)의 `FeedbackRequest.topic`, 마감일은 `FeedbackRequest.due_on`, 대상은 `FeedbackAsk.user_id` 규칙을 따른다. 원본은 `checkSourcePost`(research R16). 라우트는 `initializeCelebrationAPI` 사슬에서 등록한다
- [X] T007 [US1] `GET /feedback/requests/{id}`와 `POST /feedback/requests/{id}/answer`, 요청자 응답 DM을 TDD로 만든다. 좋았던 점은 `Feedback.strengths`, 더 좋아질 점은 `Feedback.suggestions` 규칙(data-model.md)을 따른다. 요청 대상에게 다른 대상이 보이지 않는다(FR-012)
- [X] T008 [US1] `GET /feedback`(탭 목록, `due` 기본·범위, `can_publish`)을 TDD로 만든다. 내용은 받은 사람과 준 사람에게만 간다(FR-011, research R13)
- [X] T009 [US1] 웹앱 `webapp/src/components/feedback/`에 피드백 탭(목록 넷, 빈 화면, 두 칸 위계), 요청 대화상자, 응답 대화상자를 TDD로 만들고 패널에 탭을 연결한다([contracts/ui.md](contracts/ui.md) §2·§3)
- [X] T010 [US1] 요청 DM 카드(`custom_rr_feedback_request`)와 메시지 메뉴 "피드백 요청"을 `webapp/src/components/recognition_card/register.tsx`·`recognition_send/register.tsx`에서 등록하고, 둘 다 `openFeedback`으로 패널을 연다(TDD)

## Phase 4: User Story 2 - 마감 알림과 닫기 (P1)

**Goal**: 마감일 9시 알림 한 번, 마감 다음 날 닫기와 결과 DM.

**Independent Test**: 마감일과 다음 날 9시 작업을 돌린다.

- [X] T011 [US2] 저장소에 알림 차지(`FeedbackRequest.reminded_at`)와 닫기 차지(`FeedbackRequest.status`·`closed_at`)와 미응답 대상 조회를 TDD로 더한다(research R5)
- [X] T012 [US2] `server/feedback_job.go`의 작업 `feedback`(Daily 9시)을 `notificationJobs`에 더하고 알림·결과 DM을 TDD로 만든다. 당일 요청에는 알리지 않고 떠난 사람은 건너뛴다(FR-009, FR-010, research R6)

## Phase 5: User Story 3 - 먼저 주기 (P2)

- [X] T013 [US3] `POST /feedback`과 받은 사람 DM을 TDD로 만든다. 주제는 `Feedback.topic` 규칙(data-model.md)
- [X] T014 [US3] 웹앱 피드백 주기 대화상자를 TDD로 만든다

## Phase 6: User Story 4 - 공개 칭찬 (P2)

- [X] T015 [US4] 저장소에 공개 상태 전이(`Feedback.publish_state`, research R8)와 `recognition_id` 기록, 취소된 칭찬의 `withdrawn` 표시(research R10)를 TDD로 더한다. 동시 동의 시험을 포함한다
- [X] T016 [US4] `POST /feedback/{id}/publish_request`, `GET /feedback/{id}`, `POST /feedback/{id}/publish`와 동의 DM, `sendPublicRecognition` 연결(`server/feedback_publish.go`, research R9)을 TDD로 만든다. 포인트 0, 더 좋아질 점 비공개, 실패하면 `asked`로 되돌린다
- [X] T017 [US4] 웹앱 공개 요청 확인 대화상자, 공개 상태 글, 동의 DM 카드(`custom_rr_feedback_publish`)를 TDD로 만든다

## Phase 7: User Story 5 - 주간 요약 (P3)

- [X] T018 [US5] `server/sqlstore/weekly_store.go`의 받는 사람과 요약에 지난주 받은 피드백 수를 더하고 `server/weekly_summary.go`에 줄을 더한다(TDD, research R14)

## Phase 8: Polish & Cross-Cutting

- [X] T019 화면 문구와 오류의 ko·en, 날짜 표시, 접근성 속성을 점검한다(`webapp/src/components/feedback/`)
- [X] T020 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션에 diff가 없고 기존 시험에서 바뀐 줄이 공통 규칙 안인지 확인한다. 피드백 내용·사람 짝이 로그와 오류에 없는지 검색한다(FR-020, FR-021)
- [ ] T021 i18n 키 집합과 자리표시자를 대조하고 품질 게이트([quickstart.md](quickstart.md) 1절)를 돌려 verification.md에 적는다(FR-022, SC-008)
- [ ] T022 독립 코드 리뷰를 받고 web-design-guidelines로 변경 화면을 검토한다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T023 로컬 서버에서 [quickstart.md](quickstart.md) 3절을 실행한다(배포와 SQL은 각각 사용자 승인 뒤). SC-001을 재고 어두운 테마, 좁은 화면, 영어를 본다
- [ ] T024 speckit-converge로 구현을 대조하고 SC별 결과를 verification.md에 적는다
- [ ] T025 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`(024 반영 완료 표기 포함), `spec-docs/recognition/03-roadmap.md`, `spec-docs/recognition/02-design.md` 5.7·7절
- [ ] T026 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다. 결과를 verification.md에 적는다

## Dependencies & Execution Order

- T002 → T003 → T004. T005는 T002~T004와 병렬이다.
- T004 → T006 → T007 → T008. T005·T008 → T009 → T010.
- T007 → T011 → T012. T008 → T013 → T014. T008 → T015 → T016 → T017. T004 → T018.
- T019~T026은 순서대로 한다.

## Parallel Example

- T005(웹앱 기반)는 서버 저장소 작업(T002~T004)과 파일이 겹치지 않아 함께 할 수 있다. 이번 실행은 순차다.

## Implementation Strategy

P1 두 이야기(T006~T012)가 요청 한 건을 처음부터 닫힐 때까지 돌린다(MVP). 먼저 주기, 공개 칭찬, 주간 요약을 차례로 더한다. 실행은 executing-plans 순차, TDD.
