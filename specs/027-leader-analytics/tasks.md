---

description: "027 리더 분석과 CSV 내보내기 실행 태스크"
---

# Tasks: 리더 분석과 CSV 내보내기

**Input**: `specs/027-leader-analytics/`의 설계 문서

**Tests**: 서버와 웹앱은 TDD로 만든다. 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다. 점검·게이트 태스크만 예외다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000018`은 바꾸지 않는다. 호스트 표는 읽기만 한다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소·클라이언트에 새 메서드를 더하거나 목록 길이를 세는 값만 맞춘다
- 사람 ID·이름, 칭찬 내용, 포인트를 응답·파일·로그에 넣지 않는다
- 문구는 ko·en을 함께 더한다
- 로컬 서버 배포와 로컬 DB SQL, push, PR, `master` 반영은 각각 사용자 승인 뒤에 한다

## Phase 1: Setup

- [X] T001 worktree와 테스트 DB 컨테이너를 준비하고 기준선을 `specs/027-leader-analytics/verification.md`에 적는다

## Phase 2: User Story 1 - 리더 보기 (P1)

- [X] T002 [US1] `server/analytics_api.go`의 요약 계산을 `analyticsSummary`로 빼고 응답에 `viewer`를 더한다. 관리자 동작이 그대로인지 026 시험으로 본다(research R4, TDD)
- [X] T003 [US1] `server/analytics.go`에 보는 사람 판정을 만들고 리더의 요청을 자기 범위로 처리한다: 범위 구성원, `Scoped`, `unit`, 빈 `units`, `org_unit_id` 거부, 리더 아님·직책 빠짐·부서 없음·조직 없음 거부, 3명 미만(research R1·R2, TDD)
- [X] T004 [US1] `GET /settings` 응답에 `can_view_analytics`를 더한다(research R3, TDD)

## Phase 3: User Story 2 - CSV 내보내기 (P2)

- [X] T005 [US2] `server/analytics_csv.go`에 CSV 쓰기를 만든다: 네 열, 줄 순서, 비율 소수 한 자리와 빈칸, 수식 막기, ko·en 이름([contracts/api.md](contracts/api.md), TDD)
- [X] T006 [US2] `GET /analytics/export.csv`를 만든다: 요약과 같은 권한·범위, 파일 이름, `rr.analytics.too_few`, JSON과 같은 수(TDD)

## Phase 4: 화면

- [X] T007 [US1] 웹앱 타입·`index.tsx`에 `can_view_analytics`와 `viewer`를 더하고, 리더에게 부서 고르기 대신 범위 글과 안내를 보인다([contracts/ui.md](contracts/ui.md), TDD)
- [X] T008 [US2] `client/api.ts`에 `getAnalyticsFile`을, 탭에 [CSV 내보내기]와 진행·실패 상태를 만든다(TDD)

## Phase 5: Polish

- [X] T009 문구 ko·en과 자리표시자를 대조하고, 보호 파일·기존 시험 변경을 점검한다
- [X] T010 게이트: `make check-style`, `make test`, `make dist`. 기준선 대비 새 실패 0(SC-006)
- [ ] T011 독립 코드 리뷰를 받고 web-design-guidelines로 변경 화면을 검토한다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T012 로컬 서버에서 [quickstart.md](quickstart.md) 3절을 실행한다(배포와 SQL은 각각 사용자 승인 뒤)
- [ ] T013 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [ ] T014 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`, `03-roadmap.md`, `02-design.md` 8.1절
- [ ] T015 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다

## Dependencies

- T002 → T003 → T004. T005 → T006(T002 뒤). T007은 T003·T004 뒤, T008은 T006 뒤. T009~T015는 순서대로 한다.
