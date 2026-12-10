---

description: "011 디자인 정렬 실행 태스크"
---

# Tasks: OKR.BEST 디자인 정렬

**Input**: `specs/011-design-alignment/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [contracts/style-rules.md](contracts/style-rules.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 규칙 함수는 TDD로 만든다. 규칙마다 위반 예 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다.
- 스캔 테스트는 지금 저장소에서 위반을 보고하며 실패(RED)하는 것을 보고, 칭찬 화면을 고쳐 통과(GREEN)시킨다.
- 덮어쓰기 층의 계산값은 jsdom이 SCSS를 그리지 않으므로 로컬 12.2 서버 브라우저에서 확인한다(T014).

**Organization**:
- 규칙 함수와 스캔 테스트는 모든 스토리의 판정 기준이므로 Foundational에 둔다.
- US3(칭찬 화면 정리)을 US1·US2보다 먼저 한다. 스캔 테스트를 통과시켜야 뒤 태스크의 테스트 묶음이 초록이기 때문이다(우선순위는 spec 그대로).
- US4의 장치(검사)는 Foundational에서 만들고, 문서는 US4 단계에서 쓴다.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup

- [ ] T001 using-git-worktrees로 `.worktrees/011-design-alignment`에 `011-design-alignment`를 체크아웃한다. 그 안에서 `.specify/feature.json`을 다시 만들고 `npm ci --ignore-scripts --legacy-peer-deps`(webapp)를 실행한다. 기준선(`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`, `make dist`)을 실행해 `specs/011-design-alignment/verification.md`에 종료 코드와 결과를 적는다.

---

## Phase 2: Foundational (규칙 검사)

- [ ] T002 `webapp/src/styles/design_rules.test.ts`에 [contracts/style-rules.md](contracts/style-rules.md)의 규칙마다 위반 예 하나 이상과 통과 예를 쓴다. 다음도 함께 확인한다.
  - 여러 줄 `box-shadow`
  - 선택자 `#id`(hex 아님)
  - 표시(`// icon`, `// pill`, `// grid-exception`)
  - 블록 주석 무시
  - 위반의 줄 번호
  - `design_rules.ts`가 없어서 실패하는 RED를 본다.
- [ ] T003 `webapp/src/styles/design_rules.ts`에 `checkScss(source, file)`를 구현해 T002를 통과시킨다(GREEN). eslint와 tsc를 통과시킨다. 커밋: `test(webapp): check styles against the design rules`.
- [ ] T004 `webapp/src/styles/design_scan.test.ts`에 `webapp/src` 아래 모든 `.scss`를 읽어 위반 0을 기대하는 테스트를 쓴다.
  - 제외 목록 7개 파일(research R4)이 모두 있는지 확인한다.
  - 실패 메시지는 `파일:줄 규칙 선언` 목록이다.
  - 지금 칭찬 화면 위반으로 실패하는 RED를 보고, 위반 목록을 verification.md에 적는다.

---

## Phase 3: User Story 3 - 칭찬 화면 정리 (Priority: P2)

**Goal**: 칭찬 카드·패널·관리가 규칙 검사를 통과하고, 관리 화면의 떠 있는 목록이 기준 마감을 쓴다.

**Independent Test**: T004의 스캔 테스트 통과. 카드·패널 계산값 불변(T014에서 확인).

- [ ] T005 [P] [US3] `webapp/src/components/recognition_card/recognition_card.scss`와 `webapp/src/components/recognition_panel/recognition_panel.scss`에서 스캔이 보고한 허용 값에 쓰임새 표시(`// icon`, `// pill`, `// grid-exception`)를 단다. 값은 바꾸지 않는다. 표시로 설명할 수 없는 위반이 나오면 멈추고 그 값을 기준 값으로 고친 뒤 research에 적는다.
- [ ] T006 [US3] `webapp/src/components/recognition_admin/recognition_admin.scss`를 고친다.
  - 채널 고르기 목록: 테두리 → 중형 마감(contracts/ui.md "칭찬 관리").
  - 목록 행 글자 14 → 15/22.
  - 남은 허용 값에 표시를 단다.
  - T004 스캔 테스트가 통과(GREEN)한다. 커밋: `style(webapp): align the recognition screens with the design rules`.

**Checkpoint**: `npx jest`(webapp) 전체 통과.

---

## Phase 4: User Story 1 - 배지 화면 (Priority: P1)

**Goal**: 배지 목록·상세·사람별 배지가 기준 글자·여백·행 마감을 쓴다. 원본 파일은 그대로다.

**Independent Test**: T014에서 계산값 확인. 원본 diff 0.

- [ ] T007 [US1] `webapp/src/styles/okrbest_overrides.scss`에 contracts/ui.md "배지 화면" 값을 research R1의 특이도 규칙으로 쓴다.
  - 원본 오타 선택자 대신 실제 클래스 `.badge-description`, `.user-badge-description`에 적용한다.
  - `webapp/src/components/recognition_panel/register.tsx`에서 이 파일을 불러온다.
  - 스캔 테스트가 이 파일도 통과한다.
  - `git diff --stat master -- webapp/src/components/rhs webapp/src/components/user_popover`가 비어 있다.
  - 커밋: `style(webapp): align the badge screens with the OKR.BEST design`.

---

## Phase 5: User Story 2 - 팝오버 배지 목록 (Priority: P1)

**Goal**: 팝오버의 "더 보기" 호버가 동작하고 두 버튼과 제목이 기준 값을 쓴다.

**Independent Test**: T014에서 호버 전후 배경과 줄 높이 확인.

- [ ] T008 [US2] `webapp/src/styles/okrbest_overrides.scss`에 contracts/ui.md "팝오버 배지 목록" 값을 ID 겹쳐 쓰기로 더한다. 스캔 테스트 통과, 원본 diff 0. 커밋: `style(webapp): align the popover badge list with the OKR.BEST design`.

---

## Phase 6: User Story 4 - 다음 작업이 기준을 지킨다 (Priority: P1)

**Goal**: 작업자가 참조 문서와 검사를 찾고 쓴다.

**Independent Test**: 운영 문서 UI 절과 에이전트 지침에서 참조 문서로 바로 간다. 위반을 넣으면 `make test`가 실패한다(T011에서 확인).

- [ ] T009 [US4] `spec-docs/design.md`를 쓴다(research R9).
  - 고정한 판(저장소 링크와 커밋)
  - 플러그인 화면별로 쓰는 값·공식 요약과 DESIGN 절
  - 덮어쓰기 층 규칙과 원본 선택자 목록(동기화 때 확인)
  - 검사 규칙 요약과 표시법, 실행 명령(`npx jest src/styles`)
  - 판 올리기 절차
  - 미검증(다크 대비)
- [ ] T010 [US4] `spec-docs/workflow.md` "UI 작업"에 참조 문서와 검사를 더한다. `CLAUDE.md`·`AGENTS.md` "UI 작업"에도 같은 한 줄을 더한다. `node .specify/scripts/check-workflow-wiring.mjs`를 통과시킨다. 커밋: `docs(011): keep UI work on the OKR.BEST design`.

---

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T011 품질 게이트를 실행하고 verification.md에 적는다.
  - `go vet`, `make check-style`, `make test`(DB 있음), `make dist`를 기준선과 비교한다(새 실패 0).
  - quickstart 2절의 일부러 실패시키기(실패 확인 뒤 되돌림)와 3절 원본 diff를 적는다.
- [ ] T012 독립 코드 리뷰를 받는다. requesting-code-review로 리뷰 서브에이전트에 diff·spec·contracts·plan 리뷰 중점을 준다. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [ ] T013 web-design-guidelines로 `webapp/src/styles/okrbest_overrides.scss`와 바뀐 스타일 파일, 관련 원본 배지 컴포넌트를 검토한다. 결과와 미검증 항목을 적고, 중요한 지적은 테스트부터 고친다.
- [ ] T014 로컬 12.2 서버에서 quickstart 5절을 실행하고 verification.md에 적는다(SC-002, SC-004, 카드·패널 계산값 불변, 칭찬 관리 목록). 끝나면 시험 계정·팀·배지를 지운다.
- [ ] T015 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-006별 결과를 verification.md에 적는다.
- [ ] T016 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree를 정리한다.

---

## Dependencies & Execution Order

- T001 → T002 → T003 → T004.
- T005·T006은 T004 뒤에 한다. T005와 T006은 서로 다른 파일이라 병렬로 할 수 있다.
- T007은 T006 뒤에 한다(초록 묶음 위에서 진행). T008은 T007 뒤에 한다(같은 파일).
- T009·T010은 T008 뒤에 한다(문서가 최종 규칙·선택자를 적음).
- T011~T016은 순서대로 한다.

## Parallel Opportunities

- T005와 T006은 서로 다른 파일이다.
- plan의 실행 방식(executing-plans)대로 실제로는 순서대로 진행한다.

## Implementation Strategy

- **MVP**: T001~T006. 규칙 검사가 돌고 칭찬 화면이 통과한다. 이것만으로도 "앞으로도"의 강제 장치가 생긴다.
- 그다음 배지 화면(US1)과 팝오버(US2)를 맞추고, 문서(US4)로 작업자가 기준을 찾게 한다.
