---

description: "026 관리자 분석 실행 태스크"
---

# Tasks: 관리자 분석

**Input**: `specs/026-admin-analytics/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: 저장소, API, 웹앱은 TDD로 만든다(constitution IV). 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다. 점검·게이트 태스크만 예외다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000018`은 바꾸지 않는다. 호스트 표는 읽기만 한다
- 분석은 어떤 표에도 쓰지 않는다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소·클라이언트에 새 메서드를 더하거나 목록 길이를 세는 값만 맞춘다
- 사람 ID·이름, 칭찬 내용, 포인트를 응답과 로그에 넣지 않는다(FR-017, FR-020, FR-024)
- 문구는 ko·en을 함께 더한다
- 로컬 서버 배포와 로컬 서버 DB에 SQL로 쓰는 일은 사용자 승인 뒤에 한다. push, PR 생성, `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [X] T001 worktree, 테스트 DB 컨테이너(`badges-test-pg-026`), 웹앱 검사 사본을 준비하고 기준선과 UI 스킬 검사 결과를 `specs/026-admin-analytics/verification.md`에 적는다

## Phase 2: Foundational

- [ ] T002 `server/sqlstore/analytics_store.go`에 `AnalyticsQuery`·`AnalyticsCounts`와 `AnalyticsCounts` 집계의 칭찬 수·참여자·받은 사람을 만든다([data-model.md](data-model.md), research R3·R4). 수상 카드·지워진 카드·기간 경계·다른 팀·함께 칭찬·떠난 사람·부서로 좁힘 시험(TDD)
- [ ] T003 `server/analytics_store.go`에 `AnalyticsStore` 인터페이스와 어댑터를 두고 `RecognitionStore`에 끼운다. 서버 시험용 가짜 저장소 메서드를 더한다

## Phase 3: User Story 1 - 참여와 도달 (P1)

- [ ] T004 [US1] `server/analytics.go`에 기간 계산(`days`, `from`·`to`, 팀 시간대, 직전 기간, 366일·미래·순서 검사)을 만든다(research R6, TDD)
- [ ] T005 [US1] `server/analytics_api.go`에 `GET /analytics/summary`를 만든다: 권한, 구성원 집합, 현재·직전 기간의 칭찬 수·참여자·받은 사람, `too_few`([contracts/api.md](contracts/api.md), research R2·R9). 오류 문구 `rr.analytics.range_invalid`(TDD)

## Phase 4: User Story 2 - 가치 분포 (P2)

- [ ] T006 [US2] 저장소 집계에 가치별 칭찬 수와 가치 없는 칭찬 수를 더하고 응답 `values`·`no_value`로 낸다(TDD)

## Phase 5: User Story 3 - 수평 문화와 부서 흐름 (P2)

- [ ] T007 [US3] 저장소 집계에 관계별 짝 수, 같은·다른·모르는 부서 짝 수, 부서 짝별 건수를 더한다(TDD)
- [ ] T008 [US3] `server/analytics.go`에 조직 정보 읽기, 부서 묶기(이름·소규모·없어진 부서), 흐름 상위 10개, 미참여 부서를 만들고 응답 `org_available`·`relations`·`units`(짝)·`flows`·`idle_units`로 낸다(research R5, TDD)

## Phase 6: User Story 4 - 부서로 좁히기 (P3)

- [ ] T009 [US4] `org_unit_id`로 구성원 집합과 세는 칭찬을 좁히고, 부서 목록 `units`와 고른 부서 `unit`을 응답에 넣는다. 오류 `rr.analytics.unit_invalid`(TDD)

## Phase 7: User Story 5 - 주별 추이 (P3)

- [ ] T010 [US5] 주 경계 계산과 저장소의 주별 칭찬 수를 만들고 응답 `weeks`로 낸다(research R6, TDD)

## Phase 8: 대조와 성능

- [ ] T011 무작위 자료를 넣고 Go에서 다른 방법으로 다시 계산한 값과 저장소·API 수치를 대조하는 시험을 만든다(SC-001). 구성원 1,000명·칭찬 5만 건의 집계 시간을 잰다(SC-006)

## Phase 9: 화면

- [ ] T012 `webapp/src/client/api.ts`·`types/recognition.ts`에 분석 응답과 호출을 더하고, `components/recognition_admin/analytics_format.ts`에 비율·변화·날짜·부서 이름 글을 만든다(TDD)
- [ ] T013 [US1] `tabs.ts`·`index.tsx`에 "분석" 탭을 더하고 `analytics_tab.tsx`에 읽기·기간 고르기·타일(칭찬 수, 참여율, 도달률)·상태(읽는 중, 실패, 구성원 적음)를 만든다([contracts/ui.md](contracts/ui.md), TDD)
- [ ] T014 [US2] [US5] `analytics_parts.tsx`에 가치 분포 막대 목록과 주별 막대(낭독용 표 포함)를 만든다(TDD)
- [ ] T015 [US3] [US4] 수평·부서 간 타일, 관계 목록, 흐름, 미참여 부서, 부서 고르기, 조직 정보 없음 안내를 만든다(TDD)

## Phase 10: Polish

- [ ] T016 문구 ko·en과 자리표시자를 대조하고, 초점·낭독(`aria-busy`, `role=status`, 변화 낭독 글)을 점검한다
- [ ] T017 무변경 점검: 보호 파일·마이그레이션 diff 없음, 기존 시험 변경이 규칙 안, 분석이 쓰는 SQL이 SELECT뿐, 응답·로그에 사람 ID 없음
- [ ] T018 게이트: `make check-style`, `make test`, `make dist`. 기준선 대비 새 실패 0(SC-007)
- [ ] T019 독립 코드 리뷰를 받고 web-design-guidelines로 변경 화면을 검토한다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T020 로컬 서버에서 [quickstart.md](quickstart.md) 3절을 실행한다(배포와 SQL은 각각 사용자 승인 뒤). 어두운 테마, 좁은 화면, 영어를 본다
- [ ] T021 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [ ] T022 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`, `spec-docs/recognition/03-roadmap.md`, `spec-docs/recognition/02-design.md` 8.1절
- [ ] T023 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다. 결과를 verification.md에 적는다

## Dependencies

- T002 → T003 → T004 → T005. T006·T007은 T005 뒤, T008은 T007 뒤, T009는 T008 뒤, T010은 T005 뒤.
- T011은 T002~T010 뒤. T012 → T013 → T014 → T015.
- T016~T023은 순서대로 한다.

## Implementation Strategy

US1(T002~T005, T012~T013)만으로 참여와 도달을 볼 수 있다. 그 위에 가치, 수평·부서, 부서 좁히기, 주별을 차례로 얹는다.
