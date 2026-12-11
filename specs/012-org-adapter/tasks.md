---

description: "012 조직 어댑터 실행 태스크"
---

# Tasks: 조직 어댑터(리더 직책·관계 기록·"우리 부서" 탭)

**Input**: `specs/012-org-adapter/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 저장소, 관계 분류, 부서 범위, 보내기 기록, 설정 API, 목록 탭, 웹앱 탭 판정·아래쪽 버튼·설정 칸은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 로컬 서버 확인(코어 조직 데이터, 탭 폭, 응답 시간, 설정 시간)은 자동 테스트와 따로 기록한다.

**Organization**:
- 마이그레이션, 코어 표 읽기, 조직 스냅숏·범위·분류 순수 함수는 모든 스토리가 기대므로 Foundational에 둔다.
- US1(관계 기록), US2("우리 부서" 탭), US3(리더 직책 설정)은 P1이고 US4(조직 정보 없음)는 P2다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/api.go`, `server/store.go`, `server/plugin.go`, `webapp/src/index.tsx`)에는 등록·위임·새 메서드만 더한다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 코어 조직 표에는 SELECT만 한다. 배포한 `000001`~`000004`는 고치지 않는다
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 추가한다([contracts/ui.md](contracts/ui.md))
- 스타일을 고치면 `cd webapp && npx jest src/styles`를 돌린다
- PR 생성과 `master` 반영은 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US4)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree(`.worktrees/012-org-adapter`)를 준비하고 기준선(`make check-style`, `make test` DB 있음, `make dist`)을 잰 뒤 `specs/012-org-adapter/verification.md`를 시작한다. 테스트 DB 컨테이너 이름은 `badges-test-pg-012`다.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 스키마, 코어 표 읽기, 분류의 바탕

- [X] T002 마이그레이션 `server/sqlstore/migrations/000005_org_adapter.{up,down}.sql`을 TDD로 만든다([data-model.md](data-model.md) "새 마이그레이션"). 테스트는 `server/sqlstore/org_store_test.go`에 둔다: 네 열의 기본값과 CHECK, `rr_leader_duties` PK, 색인 두 개, down→up 왕복. 기존 행은 `unknown`·NULL이다.
- [X] T003 코어 표 읽기를 `server/sqlstore/org_store.go`에 TDD로 만든다(research R1·R3·R7).
  - 테스트 도우미가 코어 표(`orgunits`, `positiondefinitions`, `userorgprofiles`)를 만들고 지운다.
  - 메서드: `OrgProfiles(teamID, userIDs)`, `OrgUnits(teamID)`, `OrgPositions(teamID)`
  - 표 없음·`kind` 열 없음은 `ErrOrgUnavailable`
  - 유효 기간이 지난 프로필은 빼고, 비활성·다른 팀 정의를 가리키는 ID는 빈 값으로 돌려준다
- [X] T004 리더 직책 저장소를 `server/sqlstore/org_store.go`에 TDD로 만든다: `LeaderDutyIDs(teamID)`, 설정 저장과 한 트랜잭션에서 바꾸는 `SaveTeamRecognitionSettingsWithLeaders(settings, dutyIDs *[]string)`(nil이면 리더 직책 유지). 팀 범위와 중복 제거를 시험한다.
- [ ] T005 [P] 조직 스냅숏·부서 범위·관계 분류 순수 함수를 `server/org.go`에 TDD로 만든다(research R4, spec FR-009·FR-010, SC-001). 테스트 `server/org_test.go`의 표:
  - 리더→팀원 `down`, 팀원→리더 `up`
  - 본부장→하위 부서원 `down`, 부서 리더→본부 다른 부서원은 리더 규칙 밖
  - 같은 부서 리더끼리는 직급 규칙
  - 직급 상·하·같음, rank가 모두 같은 팀은 `unknown`
  - 소속·직급 없음, 빈 스냅숏(조직 정보 없음)
  - `same_unit` 참·거짓·NULL
  - 부서 범위: 본부는 하위 전체, 부서는 자신만, 순환 부서에도 끝남
- [ ] T006 서버 조직 사용 가능 판정과 스냅숏 읽기를 `server/org.go`에 TDD로 만든다(research R2·R5): 환경 변수 `MM_FEATUREFLAGS_ENABLEORGROLEMANAGEMENT` 거짓 값이면 없음, `ErrOrgUnavailable`이면 없음, 읽기 최대 네 번. 저장소 인터페이스와 어댑터 메서드를 `server/recognition_store.go`에 더한다.

**Checkpoint**: 분류 표가 모두 통과하고 코어 표 없이도 스냅숏이 빈 값으로 나온다.

---

## Phase 3: User Story 1 - 칭찬을 보낼 때 그 순간의 관계와 부서가 남는다 (Priority: P1) 🎯 MVP

**Goal**: 모든 보내기 경로에서 받는 사람마다 관계·부서가 저장된다.

**Independent Test**: 조직 데이터가 있는 팀에서 경우마다 칭찬을 보내고 받는 사람 행을 확인한다. 조직을 바꾼 뒤에도 기록이 그대로다.

- [ ] T007 [US1] `CreateRecognition`이 `Recognition.RecipientOrg`를 받는 사람 행에 저장하도록 TDD로 바꾼다(`server/sqlstore/recognition_store.go`, [data-model.md](data-model.md) "메모리 형식"). 기록이 없으면 `unknown`·NULL. 칭찬 수정(`UpdateRecognitionContent`)이 기록을 바꾸지 않는 것도 시험한다(FR-011).
- [ ] T008 [US1] `server/recognition_send.go`의 `storeRecognition`에서 스냅숏을 읽어 받는 사람마다 기록을 채우도록 TDD로 만든다(FR-008·FR-012). 테스트(`server/recognition_send_test.go`):
  - 공개·감사 메시지 모두 기록
  - 받는 사람 여럿이면 각각 기록
  - 조직 읽기 오류에도 칭찬은 성공하고 `unknown`과 로그
  - 조직 정보 없음이면 `unknown`
- [ ] T009 [US1] 보내기 경로(다이얼로그, 한 줄 명령, 메시지 메뉴)가 모두 `storeRecognition`을 거치는지 서버 테스트로 확인한다(US1 AC8). 거치지 않는 경로가 있으면 그 경로에 기록을 더한다.

**Checkpoint**: US1 독립 검증 가능(quickstart 1·2절).

---

## Phase 4: User Story 2 - 구성원이 칭찬 패널에서 "우리 부서"의 칭찬을 모아 본다 (Priority: P1)

**Goal**: 소속이 있는 구성원에게 "우리 부서" 탭이 보이고 맞는 칭찬이 나온다. "칭찬하기"는 패널 아래쪽에 고정된다.

**Independent Test**: 서로 다른 부서·본부 사람 사이의 칭찬으로 각 사람의 탭 목록과 표시 여부를 확인한다.

- [ ] T010 [US2] 저장소 `ListRecognitionPage`에 `department` 탭을 TDD로 더한다(`server/sqlstore/recognition_page_store.go`, research R6). 필터에 `UnitIDs []string`을 더하고, 받은·보낸 쪽 부서 모두, 공개만, 빈 범위는 검사 오류로 본다.
- [ ] T011 [US2] `server/recognition_panel.go`·`server/recognition_panel_api.go`에 `department` 탭을 TDD로 더한다([contracts/api.md](contracts/api.md) "GET /recognitions"). 보는 사람 범위를 스냅숏으로 계산하고, 범위가 비면 빈 목록이다. 권한 표(SC-003)를 시험한다: 같은 부서, 하위 부서, 본부, 다른 부서, 부서 간, 감사 메시지, 읽을 수 없는 비공개 채널, 숨긴 칭찬, 부서를 옮긴 사람.
- [ ] T012 [US2] `GET /org/me`를 `server/org_api.go`에 TDD로 만들고 `server/api.go`에 경로 등록 한 줄을 더한다([contracts/api.md](contracts/api.md) "GET /org/me"). 잘못된 팀 ID, 비멤버, 조직 없음, 소속 없음, 비활성 부서를 시험한다.
- [ ] T013 [P] [US2] 웹앱 형식과 클라이언트를 더한다: `webapp/src/types/general.ts`(`PanelTab`에 `department`), `webapp/src/types/recognition.ts`(`OrgMe`), `webapp/src/client/api.ts`(`getOrgMe`). 클라이언트 테스트(`webapp/src/client/api.test.ts`)를 먼저 쓴다.
- [ ] T014 [US2] 패널 탭 표시 판정과 머리 줄·아래쪽 버튼을 TDD로 만든다([contracts/ui.md](contracts/ui.md) "칭찬 패널", plan "화면 설계").
  - `panel_tabs.tsx`: 보일 탭 목록을 받는다.
  - `panel.tsx`: 머리 줄은 탭만, 아래쪽 고정 칭찬하기
  - `index.tsx`: 플래그·`GET /org/me` 판정, 숨겨질 때 "전체"로
  - `recognition_list.tsx`: `department` 빈 화면 문구
  - `recognition_panel.scss`
  - 문구 `rr.panel.tab_department`, `rr.panel.empty_department_*`
  - 기존 테스트(`panel.test.tsx`, `panel_tabs.test.tsx`, `connected_panel.test.tsx`, `recognition_list.test.tsx`)를 새 계약에 맞춘다.

**Checkpoint**: US2 독립 검증 가능(quickstart 2·3절).

---

## Phase 5: User Story 3 - 칭찬 관리자가 리더 직책을 정한다 (Priority: P1)

**Goal**: 설정 탭에서 리더 직책을 고르고 저장하며, 관계 분류가 그 설정을 쓴다.

**Independent Test**: 직책 셋 중 둘을 저장하고 다시 열어 확인한 뒤, 리더→팀원 칭찬의 관계가 `down`인지 본다.

- [ ] T015 [US3] 설정 API에 리더 직책을 TDD로 더한다(`server/recognition_api.go`, [contracts/api.md](contracts/api.md) "GET/PUT /settings", research R9).
  - 응답의 `leader_duty_ids`(활성만), `org.available`, `org.duties`
  - PUT의 선택 필드: 빠지면 유지, 빈 배열은 해제
  - 검사: 다른 팀·비활성·직책 아닌 정의·조직 없음이면 400 `rr.leader_duty.invalid`
  - 구성원은 403(기존과 같음)
  - 서버 문구 `rr.leader_duty.invalid`를 `server/i18n/{ko,en}.json`에 더한다
- [ ] T016 [US3] 설정 탭의 리더 직책 칸을 TDD로 만든다(`webapp/src/components/recognition_admin/settings_tab.tsx`, [contracts/ui.md](contracts/ui.md) "리더 직책").
  - 관리자: 체크박스 목록 저장
  - 구성원: 읽기 글
  - 조직 없음·직책 없음: 안내
  - 오류 표시, 플래그 `"false"`면 숨김
  - 문구 `rr.settings.leader.*`, 형식·클라이언트(`webapp/src/types/recognition.ts`, `webapp/src/client/api.ts`)

**Checkpoint**: US3 독립 검증 가능.

---

## Phase 6: User Story 4 - 조직 정보가 없는 팀에서도 칭찬은 그대로 동작한다 (Priority: P2)

**Goal**: 조직 정보가 없거나 기능이 꺼져도 기존 기능이 그대로다.

**Independent Test**: 코어 표가 없는 DB와 환경 변수로 끈 상태에서 보내기·패널·설정을 확인한다.

- [ ] T017 [US4] 조직 정보 없음 경로를 서버 테스트로 묶어 확인한다(SC-004):
  - 코어 표 없는 저장소에서 보내기 성공과 `unknown`
  - 설정 GET·PUT(리더 직책 없이)
  - `GET /org/me`의 `available: false`
  - `department` 탭 빈 목록

  모자란 곳이 있으면 고친다.

---

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T018 [P] 웹앱 i18n 키 일치와 서버 i18n 카탈로그 검사를 확인한다(`webapp/i18n/{ko,en}.json`, `server/i18n/{ko,en}.json`).
- [ ] T019 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`. 기준선 대비 새 실패 0
- [ ] T020 독립 코드 리뷰를 받고 중요 지적을 해결한다. requesting-code-review로 리뷰 서브에이전트에 diff·spec·contracts·plan을 준다. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [ ] T021 web-design-guidelines로 바뀐 `webapp/src/components/recognition_panel/`와 `webapp/src/components/recognition_admin/settings_tab.tsx`를 검토한다. 결과와 미검증 항목을 적고, 중요한 지적은 테스트부터 고친다.
- [ ] T022 로컬 12.2 서버에서 `specs/012-org-adapter/quickstart.md` 5절을 실행하고 verification.md에 적는다(SC-001~SC-006). 끝나면 시험 팀·계정·조직 데이터를 지운다.
- [ ] T023 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-006별 결과를 verification.md에 적는다.
- [ ] T024 문서를 갱신한다.
  - `spec-docs/recognition/HANDOFF.md`: 2단계 진행 표, 012 상태, 013으로 넘기는 사항. 010·011 상태도 바로잡는다.
  - `spec-docs/recognition/03-roadmap.md`: 2단계 순서, 012 완료, 1단계 010 상태 정정
- [ ] T025 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US1·US2·US3 → US4 → Polish
- T002 → T003·T004 → T006. T005는 T002와 무관하게 할 수 있다.
- US1: T007 → T008 → T009
- US2: T010 → T011, T012. T013은 T014보다 먼저다.
- US3: T004 → T015 → T016
- T017은 US1~US3 뒤에 한다. T018~T025는 순서대로 한다.

## Parallel Opportunities

- T005(순수 함수)는 T003·T004와 동시에 할 수 있다.
- T013(웹앱 형식)은 서버 태스크와 동시에 할 수 있다.
- 실행자는 executing-plans로 순서대로 직접 실행하므로 실제로는 순차다.

## Implementation Strategy

- MVP는 US1(관계 기록)이다. 데이터는 늦게 시작하면 되살릴 수 없으므로 가장 먼저 끝낸다.
- 그다음 US2("우리 부서" 탭)와 US3(리더 직책 설정)를 마치고, US4로 조직 없는 경로를 묶어 확인한다.
