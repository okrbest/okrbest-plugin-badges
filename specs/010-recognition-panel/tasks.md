---

description: "010 칭찬 패널 실행 태스크"
---

# Tasks: 칭찬 패널(전체·받은 칭찬·보낸 칭찬·배지 탭)

**Input**: `specs/010-recognition-panel/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 판정 수정, 저장소 목록, 목록 조립·API, 이벤트, 웹앱 탭 상태·목록·항목은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 009 결함은 회귀 테스트의 RED를 가장 먼저 본다(research R2).
- 실시간 갱신, 응답 시간, 배지 경로, 로캘, 키보드·포커스, 테마 대비는 로컬 12.2 서버에서 확인하고 자동 테스트와 따로 기록한다.

**Organization**:
- 판정 수정, 저장소 목록 질의, 목록 조립과 API, 웹앱 탭 상태·클라이언트·`CardView` 변형·패널 뼈대는 모든 스토리가 기대므로 Foundational에 둔다.
- US1(전체 탭)과 US2(받은·보낸 탭)는 P1이다. US3(빈 화면·오류·칭찬하기)과 US4(배지 탭)는 P2, US5(열린 패널 갱신)는 P3이다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/api.go`, `server/store.go`, `webapp/src/index.tsx`)에는 등록·위임·새 메서드만 더한다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`(`rr.panel.*`)에 함께 추가한다([contracts/ui.md](contracts/ui.md) "문구 키")
- 목록 API의 `team_id`·`tab`·`cursor`는 믿지 않고 요청마다 검사한다
- 새 마이그레이션은 만들지 않는다(research R5). 멈춤 조건에 걸리면 멈추고 사용자에게 알린다
- PR 생성과 `master` 반영은 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US5)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree를 준비하고 기준선을 잰 뒤 verification.md를 시작한다.
  - 메인 체크아웃을 `master`로 돌리고 `.worktrees/010-recognition-panel`에 `010-recognition-panel`을 체크아웃한다. `.specify/feature.json`을 다시 만든다.
  - `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, PostgreSQL 15 테스트 컨테이너 `badges-test-pg-010`을 띄운다.
  - 기준선: `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`의 종료 코드와 요약을 `specs/010-recognition-panel/verification.md`에 적는다.
  - 커밋: `docs(010): start verification record`.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 009 판정 수정, 목록 저장소·조립·API, 웹앱 탭 상태·클라이언트·카드 변형·패널 뼈대

- [X] T002 009 공개 채널 보기 판정의 회귀 테스트를 쓰고 RED를 본다([contracts/api.md](contracts/api.md) "보기 판정 변경", research R1).
  - `server/recognition_card_test.go`에 판정 표 테스트를 더한다: 채널 멤버(`read_channel` 참) 통과, 공개 채널 비멤버 팀 멤버(`read_channel` 거짓, `read_public_channel` 참) 통과, 게스트 비멤버(둘 다 거짓) 거부, 컴플라이언스 모드의 공개 채널 비멤버 거부, 비공개 채널 비멤버 거부, 채널 조회 실패 거부.
  - `server/recognition_card_api_test.go`에 공개 채널 비멤버 팀 멤버의 `GET /recognitions/{id}` `200`과 `POST /recognitions/{id}/cosign` `200`을 더한다.
  - 기존 헬퍼(`recognition_card_api_test.go`의 읽기 권한 설정, `recognition_card_test.go`의 `rrOutsider` 설정)가 `GetChannel`·`HasPermissionToTeam`·`GetConfig`를 함께 흉내 내게 한다.
  - `go test -race -run 'Recognition' ./server/` 결과의 실패 목록을 verification.md에 적는다. 이 태스크는 커밋하지 않고 T003과 함께 커밋한다.
- [X] T003 `server/recognition_card.go`에 `canReadRecognitionChannel(userID, channelID)`를 만들어 T002를 통과시킨다.
  - `server/recognition_card.go`: `read_channel` → (공개 채널이고 `ComplianceSettings.Enable`이 거짓이면) 채널 팀의 `read_public_channel` 순서로 판정한다. `loadCardViewer`가 이 함수를 쓴다. 채널·설정을 읽지 못하면 거짓이다.
  - 009 테스트 중 공개 채널 비멤버를 `404`로 기대한 것은 새 기대로 바꾸고 무엇을 바꿨는지 verification.md에 적는다(SC-011).
  - `go test -race ./server/...` 통과. 커밋: `fix(server): let team members read recognitions of public channels they have not joined`.
- [X] T004 [P] 009 검증 기록을 정정한다(research R2). `specs/009-recognition-cards/verification.md`의 T029 A10 행에 정정 주석을 단다: 기대가 009 spec(엣지 케이스, FR-005·FR-006)과 어긋났고, T003 커밋에서 고쳤으며, 새 결과는 `specs/010-recognition-panel/verification.md`에 있다. 원래 행은 지우지 않는다. 커밋: `docs(009): correct the expected result for public channel outsiders`.
- [X] T005 저장소 `ListRecognitionPage`를 TDD로 만든다([data-model.md](data-model.md) "목록 조회").
  - 먼저 `server/sqlstore/recognition_page_store_test.go`에 실제 PostgreSQL 테스트를 쓴다.
    - `RecognitionPageFilter.Tab`의 세 값별 대상, 다른 값은 오류다.
    - `RecognitionPageFilter.UserID`가 `received`·`sent`에서 비면 오류다.
    - `RecognitionPageFilter.Limit` 범위 밖은 오류다.
    - 숨김 규칙: `post_missing_at` 있음, 공개인데 `post_id` 없음은 빠지고 감사 메시지는 남는다.
    - 팀 범위: 다른 팀 칭찬이 섞이지 않는다.
    - 순서와 `RecognitionPageFilter.Before`(`RecognitionCursor.CreatedAt`·`RecognitionCursor.ID`): 같은 `created_at` 세 개가 경계에 걸려도 중복·빠짐이 없고, 커서보다 최신인 칭찬을 더 넣어도 다음 묶음이 같다.
    - `RecipientIDs`·`ValueIDs`가 `GetRecognition`과 같은 순서로 채워진다.
  - RED를 본 뒤 `server/sqlstore/recognition_page_store.go`에 구현한다. 받는 사람·가치는 `recognition_id = ANY($1)`로 묶음마다 한 번 읽는다.
  - `server/store.go`(인터페이스)와 `server/recognition_store.go`(어댑터)에 메서드를 더한다.
  - 커밋: `feat(sqlstore): list recognitions by team and tab`.
- [X] T006 `server/recognition_panel.go`의 목록 조립을 TDD로 만든다(research R4·R6).
  - 먼저 `server/recognition_panel_test.go`에 테스트를 쓴다. 저장소 읽기와 판정을 주입한 단위 테스트다.
    - 20개를 채우면 멈추고 마지막으로 살펴본 후보로 `next_cursor`를 만든다.
    - 후보가 끝나면 `next_cursor`가 빈 문자열이다.
    - 읽을 수 없는 후보 250개 뒤에 읽을 수 있는 후보가 있으면 첫 결과는 항목 0개와 `next_cursor`이고, 그 커서로 이어 읽으면 항목이 나온다(상한 200).
    - 채널 판정은 요청 안에서 채널마다 한 번이다.
    - 커서 형식([data-model.md](data-model.md) "커서"): 만든 커서를 다시 해석할 수 있고, 형식·ID가 틀리면 오류다.
  - 항목 조립: 009 `recognitionState`에 패널 항목의 `channel`과 `post_link`([data-model.md](data-model.md) "패널 항목")를 더한다. 공개 칭찬의 `channel`(채널 조회 실패면 빈 이름)과 카드 퍼머링크를 넣는다. 사용자·팀 가치·채널·팀 이름은 요청 안에서 캐시한다.
  - RED를 본 뒤 `server/recognition_panel.go`에 구현한다.
  - 커밋: `feat(server): assemble pages of recognitions for the panel`.
- [X] T007 목록 API `GET /recognitions`를 TDD로 만든다([contracts/api.md](contracts/api.md) "GET `/recognitions`").
  - 먼저 `server/recognition_panel_api_test.go`에 테스트를 쓴다: `team_id`·`tab`·`cursor` 검사(`400 rr.request.invalid`), 팀 비멤버 `403 rr.forbidden`, 응답 모양(`items`, `next_cursor`), 항목의 상태 부분이 `GET /recognitions/{id}`와 같다.
  - `server/recognition_panel_api.go`에 `initializeRecognitionPanelAPI`를 두고, `server/api.go`에 등록 한 줄을 더한다.
  - 커밋: `feat(server): add the recognition panel API`.
- [X] T008 [P] 웹앱 탭 상태를 TDD로 만든다(research R8, [data-model.md](data-model.md) "웹앱 상태").
  - 먼저 `webapp/src/reducers/index.test.ts`에 테스트를 쓴다: `panelTab`은 처음 `'all'`, `PANEL_TAB_SELECTED`를 따르고, `RECEIVED_RHS_VIEW`에 `'badges'`가 된다. `recognitionRefresh`는 그대로다.
  - `webapp/src/action_types/index.ts`(`PANEL_TAB_SELECTED`), `webapp/src/actions/actions.ts`(`selectPanelTab`), `webapp/src/reducers/index.ts`(`panelTab`), `webapp/src/selectors/index.ts`(`getPanelTab`), `webapp/src/constants.ts`·`webapp/src/types/general.ts`(탭 상수·`PluginState.panelTab`, `initialState`)를 바꾼다.
  - 커밋: `feat(webapp): keep the recognition panel tab`.
- [X] T009 [P] 웹앱 클라이언트와 형식을 더한다([contracts/api.md](contracts/api.md) "웹앱 클라이언트"). `webapp/src/types/recognition.ts`에 `RecognitionPanelItem`·`RecognitionPage`, `webapp/src/client/api.ts`에 `listRecognitions(teamId, tab, cursor?)`를 더한다. 질의 문자열 조립과 오류 변환을 테스트한다(기존 클라이언트 테스트가 있으면 같은 파일, 없으면 `webapp/src/client/api.test.ts`). 커밋: `feat(webapp): list recognitions from the client`.
- [X] T010 [P] `CardView`에 `variant`와 `context` 속성을 TDD로 더한다([contracts/ui.md](contracts/ui.md) "항목", plan "화면 설계").
  - 먼저 `webapp/src/components/recognition_card/card_view.test.tsx`에 테스트를 쓴다: 기본값은 지금과 같은 마크업이다(채널 카드 회귀 없음). `variant="item"`이면 `RecognitionCard--item` 클래스가 붙고 아래줄 시각이 없다. `context`는 머리줄 위에 그려진다.
  - `webapp/src/components/recognition_card/card_view.tsx`와 `recognition_card.scss`를 바꾼다(테두리·모서리 없음, 안쪽 `16px 20px`).
  - 커밋: `feat(webapp): draw recognition cards as panel items`.
- [ ] T011 패널 뼈대와 등록을 TDD로 만든다([contracts/ui.md](contracts/ui.md) "등록"·"탭"·"머리줄"·"접근성").
  - 먼저 `webapp/src/components/recognition_panel/panel.test.tsx`·`panel_tabs.test.tsx`에 테스트를 쓴다: 탭 네 개의 순서와 이름, `aria-selected`, 고른 탭만 `tabIndex=0`, 왼쪽·오른쪽 화살표와 Home·End, 탭을 누르면 `selectPanelTab`(배지는 `setRHSView(RHS_STATE_ALL)`), 고른 탭을 다시 눌러도 아무것도 보내지 않음, 머리줄의 "칭찬하기".
  - `webapp/src/components/recognition_panel/panel.tsx`, `panel_tabs.tsx`, `index.tsx`(redux 연결, `IntlProviderWrapper`), `recognition_panel.scss`(plan "화면 설계"의 탭 알약·머리줄)를 만든다. 목록 탭 내용은 T012 전까지 빈 자리다.
  - `webapp/src/index.tsx`: RHS 등록 대상을 패널로, 제목을 `rr.panel.title`로, `toggleRHS`를 `selectPanelTab('all')` + `toggleRHSPlugin`으로, 채널 헤더 버튼·앱바 문구를 `rr.panel.title`·`rr.panel.open`으로 바꾼다. 토글이 `setRHSView`를 부르지 않는 것을 `webapp/src/components/recognition_panel/register.test.tsx`(또는 기존 등록 테스트 방식)로 확인한다.
  - `webapp/i18n/{ko,en}.json`에 이 태스크가 쓰는 `rr.panel.*` 키를 더한다.
  - 커밋: `feat(webapp): open the recognition panel from the app bar and channel header`.

**Checkpoint**: 공개 채널 비멤버가 카드를 보고 함께 칭찬할 수 있다. 목록 API가 동작하고 패널이 탭과 함께 열린다.

---

## Phase 3: User Story 1 - 구성원이 팀의 칭찬을 패널에서 훑어보고 함께 칭찬한다 (Priority: P1) 🎯 MVP

**Goal**: "전체" 탭에서 볼 수 있는 공개 칭찬을 최신순으로 이어 보고, 항목에서 함께 칭찬하고, 원래 게시물로 간다.

**Independent Test**: 두 공개 채널과 한 비공개 채널에 칭찬을 보낸 뒤 다른 구성원이 패널을 연다. 읽을 수 있는 채널의 칭찬만 최신순으로 보이는지, 항목에서 함께 칭찬한 결과가 원래 카드에도 있는지, 채널 이름으로 원래 게시물로 가는지 본다.

- [ ] T012 [US1] "전체" 탭의 권한 표를 서버 테스트로 확인한다(FR-007, SC-002). `server/recognition_panel_api_test.go`에 `tab=all`의 공개 채널 멤버·공개 채널 비멤버·비공개 채널 비멤버·게스트·다른 팀 경우와 감사 메시지가 나오지 않음을 더한다. 실패하면 T006·T007 코드를 고친다. 커밋: `test(server): check who sees what in the all tab`.
- [ ] T013 [US1] 목록 컴포넌트를 TDD로 만든다([contracts/ui.md](contracts/ui.md) "목록").
  - 먼저 `webapp/src/components/recognition_panel/recognition_list.test.tsx`에 테스트를 쓴다(클라이언트 주입): 마운트 때 첫 묶음, 처음 읽는 중의 자리 표시와 `aria-busy`, "더 보기"를 누르면 `next_cursor`로 이어 읽고 새 첫 항목으로 포커스, 화면에 들어오면 스스로 읽기(IntersectionObserver 흉내), `next_cursor`가 없으면 "더 보기" 없음, 탭·팀이 바뀌면 다시 읽고 이전 요청의 늦은 응답은 버림.
  - `webapp/src/components/recognition_panel/recognition_list.tsx`를 만들고 패널의 목록 탭에 연결한다. 팀은 `getCurrentTeamId`로 받는다.
  - 커밋: `feat(webapp): list recognitions in the panel`.
- [ ] T014 [US1] 패널 항목을 TDD로 만든다([contracts/ui.md](contracts/ui.md) "항목").
  - 먼저 `webapp/src/components/recognition_panel/panel_item.test.tsx`에 테스트를 쓴다: 공개 칭찬의 맥락 줄(채널 링크 `~display_name`, 이름이 비면 `rr.panel.unknown_channel`, 날짜·시각 `<time>`; 올해와 다른 해의 형식), 링크를 누르면 `post_link`의 사이트 경로로 `navigateTo`, 함께 칭찬 버튼(009 `CosignButton`)과 실패 시 `role="alert"`, 수정·취소 없음(보낸 사람 본인, 15분 안이어도).
  - `webapp/src/components/recognition_panel/panel_item.tsx`를 만들고 목록에 쓴다. 맥락 줄 스타일은 `recognition_panel.scss`(plan "화면 설계")에 둔다.
  - `webapp/i18n/{ko,en}.json`에 이 스토리의 키를 더한다.
  - 커밋: `feat(webapp): show recognitions as panel items`.

**Checkpoint**: US1이 혼자 동작한다. 서버·웹앱 테스트 전부 통과.

---

## Phase 4: User Story 2 - 구성원이 자기가 받은 칭찬과 보낸 칭찬을 다시 본다 (Priority: P1)

**Goal**: "받은 칭찬"·"보낸 칭찬" 탭에서 공개 칭찬과 감사 메시지를 함께 보고, 감사 메시지는 당사자에게만 보인다.

**Independent Test**: A가 B에게 공개 칭찬과 감사 메시지를 하나씩 보낸다. B의 받은 칭찬, A의 보낸 칭찬에 둘 다 보이는지, 감사 메시지에 표시가 있고 함께 칭찬이 없는지, 제3자 C의 어느 탭에도 감사 메시지가 없는지 본다.

- [ ] T015 [US2] 받은·보낸 탭과 감사 메시지 `post_link`를 `server/recognition_panel.go`에서 TDD로 마무리한다(FR-008·FR-009·FR-015, research R6).
  - 먼저 `server/recognition_panel_test.go`·`server/recognition_panel_api_test.go`에 테스트를 쓴다: `received`·`sent`가 공개 칭찬과 감사 메시지를 함께 돌려준다. 나간 비공개 채널의 칭찬은 빠진다. 감사 메시지의 제3자는 어느 탭에서도 받지 못한다. 감사 메시지의 `channel`은 `null`이다. `post_link`는 받는 사람이면 그 사람의 `private_card`, 보낸 사람이면 `sender_copy` 기록의 퍼머링크이고 기록이 없으면 빈 문자열이다.
  - RED를 본 뒤 `server/recognition_panel.go`를 고친다.
  - 커밋: `feat(server): list received and sent recognitions with thank-you messages`.
- [ ] T016 [US2] 감사 메시지 항목과 탭 전환을 `webapp/src/components/recognition_panel/`에서 TDD로 마무리한다.
  - 먼저 테스트를 쓴다: `panel_item.test.tsx`에는 감사 메시지의 "감사 메시지" 표시(`post_link`가 있으면 링크, 없으면 글)와 함께 칭찬 없음을, `recognition_list.test.tsx`에는 받은·보낸 탭이 각각 `tab=received`·`tab=sent`로 읽는 것을 더한다.
  - `panel_item.tsx`, `recognition_list.tsx`, `webapp/i18n/{ko,en}.json`을 고친다.
  - 커밋: `feat(webapp): show received and sent recognitions`.

**Checkpoint**: US1·US2가 함께 동작한다.

---

## Phase 5: User Story 3 - 패널이 비었거나 불러오지 못할 때 다음 할 일을 안내한다 (Priority: P2)

**Goal**: 빈 화면과 오류가 다음 행동을 안내하고, "칭찬하기"가 빈 다이얼로그를 연다.

**Independent Test**: 칭찬이 없는 팀에서 탭별 빈 화면과 "칭찬하기"를 확인하고, 응답을 실패시켜 오류 문구와 "다시 시도"를 확인한다.

- [ ] T017 [US3] 빈 화면·오류·칭찬하기를 TDD로 만든다([contracts/ui.md](contracts/ui.md) "목록"의 빈 화면·오류, "머리줄").
  - 먼저 `recognition_list.test.tsx`·`panel.test.tsx`에 테스트를 쓴다: 탭별 빈 화면 제목·설명·버튼(받은 칭찬은 버튼 없음), `items` 0개이면서 `next_cursor`가 있으면 빈 화면 대신 이어 읽기, 처음 읽기 실패의 이유·`role="alert"`·"다시 시도", 다음 묶음 실패 때 기존 항목 유지와 끝의 "다시 시도", 머리줄·빈 화면의 "칭찬하기"가 지금 채널에서 `/kudos`를 실행(`runCommand` 주입).
  - `recognition_list.tsx`, `panel.tsx`, `recognition_panel.scss`(빈 화면·자리 표시·더 보기, plan "화면 설계"), `webapp/i18n/{ko,en}.json`을 고친다.
  - 커밋: `feat(webapp): guide empty and failed recognition lists`.

**Checkpoint**: 빈 팀과 오류에서도 패널이 다음 행동을 안내한다.

---

## Phase 6: User Story 4 - 기존 배지 화면을 칭찬 패널의 "배지" 탭에서 그대로 쓴다 (Priority: P2)

**Goal**: "배지" 탭과 팝오버의 배지 경로가 기존 배지 화면을 그대로 보인다.

**Independent Test**: 패널의 "배지" 탭에서 목록 → 상세 → 내 배지로 이동하고, 팝오버의 "모두 보기"·배지 누르기로 패널이 "배지" 탭으로 열리는지 본다.

- [ ] T018 [US4] `webapp/src/components/recognition_panel/panel.tsx`에 "배지" 탭을 TDD로 만든다(FR-024·FR-025, research R8).
  - 먼저 `panel.test.tsx`에 테스트를 쓴다: `panelTab`이 `badges`면 기존 `components/rhs`의 `RHS`를 그린다. 팝오버처럼 `setRHSView(RHS_STATE_DETAIL)`을 보낸 뒤 패널을 그리면 "배지" 탭이 골라져 있다. 그 뒤 토글(`selectPanelTab('all')`)로 다시 열면 "전체"다.
  - `panel.tsx`와 `recognition_panel.scss`(탭 내용 칸 `flex: 1; min-height: 0`)를 고친다. `components/rhs/`와 `components/user_popover/`는 바꾸지 않는다(`git diff --stat`으로 확인해 verification.md에 적는다).
  - 커밋: `feat(webapp): keep the badge screens in the panel's badges tab`.

**Checkpoint**: 배지로 가는 모든 길이 살아 있다.

---

## Phase 7: User Story 5 - 열린 패널의 항목이 다른 사람의 동작을 따라간다 (Priority: P3)

**Goal**: 열린 패널의 항목이 함께 칭찬·수정에 바뀌고 취소·숨김에 빠진다.

**Independent Test**: 두 브라우저로 같은 채널 멤버 두 명이 패널을 연다. 한 명이 동참하고 보낸 사람이 다른 칭찬을 고치고 또 다른 칭찬을 취소한다. 다른 사람의 패널에서 수와 내용이 바뀌고 취소한 항목이 빠지는지 본다.

- [ ] T019 [US5] 취소와 "게시물 없음" 뒤 변경 이벤트를 TDD로 보낸다([contracts/api.md](contracts/api.md) "웹소켓 이벤트", research R7).
  - 먼저 `server/recognition_card_api_test.go`·`server/recognition_card_hooks_test.go`에 테스트를 쓴다: 카드 "취소", 15분 안 기본 삭제, 15분 뒤 기본 삭제(잠금 얻음·못 얻음 두 경로) 뒤에 `rr_recognition_changed`가 009와 같은 범위(공개는 카드 채널, 감사 메시지는 보낸 사람·받는 사람)로 한 번 간다. 감사 메시지 사본 등 다른 게시물 삭제는 이벤트를 보내지 않는다.
  - RED를 본 뒤 `server/recognition_card_api.go`(`takeBackRecognition`)와 `server/recognition_card_hooks.go`(두 숨김 경로)를 고친다.
  - 커밋: `feat(server): tell open views when a recognition is canceled or hidden`.
- [ ] T020 [US5] 항목이 변경 이벤트를 따라가게 TDD로 만든다([contracts/ui.md](contracts/ui.md) "항목", research R9).
  - 먼저 `panel_item.test.tsx`·`recognition_list.test.tsx`에 테스트를 쓴다: `refresh`가 바뀌면 `getRecognition`을 다시 부르고 `channel`·`post_link`를 유지한 채 바꾼다. `404`면 목록에서 빠진다. 다른 오류는 그대로 둔다. 다시 읽는 사이 동참으로 생긴 상태를 늦은 응답이 덮지 않는다.
  - `panel_item.tsx`(`getRecognitionRefresh` 연결)와 `recognition_list.tsx`(항목 빼기)를 고친다.
  - 커밋: `feat(webapp): keep open panel items current`.

**Checkpoint**: 모든 스토리가 동작한다.

---

## Phase 8: Polish & Cross-Cutting Concerns

- [ ] T021 [P] 웹앱 i18n 키 일치를 확인한다. `webapp/i18n/{ko,en}.json`의 `rr.panel.*` 키가 [contracts/ui.md](contracts/ui.md) "문구 키"와 같고 짝을 이루는지 기존 키 일치 테스트로 확인한다. 쓰지 않게 된 기존 키(`SidebarRight.title` 등)는 원본 동기화를 위해 남긴다(research R10). 커밋이 필요하면: `chore(i18n): check recognition panel messages`.
- [ ] T022 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`를 기준선과 비교한다(새 실패 0). quickstart 1~4절의 결과를 적는다.
- [ ] T023 독립 코드 리뷰를 받고 중요 지적을 해결한다. requesting-code-review로 리뷰 서브에이전트에 diff·spec·contracts·plan의 리뷰 중점을 준다. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [ ] T024 web-design-guidelines로 `webapp/src/components/recognition_panel/`, 바뀐 `webapp/src/components/recognition_card/card_view.tsx`·`recognition_card.scss`, 관련 공통 컴포넌트(`components/utils/emoji`, `components/utils/badge_image`)를 검토한다. 결과와 미검증 항목을 verification.md에 적고, 중요한 지적은 테스트부터 고친다.
- [ ] T025 로컬 12.2 서버에서 `specs/010-recognition-panel/quickstart.md` 5절을 실행하고 `specs/010-recognition-panel/verification.md`에 기록한다. 두 브라우저로 SC-001~SC-010을 확인하고 응답 시간(SC-005)과 갱신 시간(SC-007)을 잰다. 모바일은 확인 여부를 적는다. plan의 멈춤 조건에 걸리면 멈추고 사용자에게 알린다. 끝나면 시험 팀·계정·데이터를 지운다.
- [ ] T026 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 남은 일을 tasks.md에 돌린다. SC-001~SC-011별 결과를 verification.md에 대응시킨다.
- [ ] T027 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(010 상태, 1단계 마무리, 다음 단계로 넘기는 사항: `index.tsx` RHS 등록 교체의 원본 동기화 위험, 이벤트 범위, 팝오버 칭찬 수 미구현), `spec-docs/recognition/03-roadmap.md`. 커밋: `docs(010): record the recognition panel`.
- [ ] T028 finishing-a-development-branch로 `010-recognition-panel` 브랜치를 마무리하고 결과를 `specs/010-recognition-panel/verification.md`에 적는다. 사용자 승인 뒤 push·PR(rebase merge)을 하고, 병합 뒤 테스트 컨테이너와 worktree를 정리한다.

---

## Dependencies & Execution Order

- Setup(T001) → Foundational.
  - 서버: T002 → T003 → T005 → T006 → T007. T004는 T003 뒤 병렬.
  - 웹앱: T008·T009·T010은 T001 뒤 병렬. T011은 T008 뒤.
- US1: T012(T007 뒤), T013(T009·T011 뒤) → T014(T010·T013 뒤).
- US2: T015(T007 뒤), T016(T014 뒤).
- US3: T017(T013 뒤).
- US4: T018(T011 뒤).
- US5: T019(T003 뒤), T020(T014 뒤).
- Polish: T021은 모든 웹앱 태스크 뒤. T022~T028은 모든 구현 뒤 순서대로.

## Parallel Opportunities

- T004(009 기록 정정)는 서버 저장소 작업과 병렬로 할 수 있다.
- 웹앱 Foundational(T008 탭 상태, T009 클라이언트, T010 카드 변형)은 서버 Foundational과 서로 병렬로 할 수 있다.
- T019(서버 이벤트)는 웹앱 US1~US4와 병렬로 할 수 있다.
- plan의 실행 방식(executing-plans, 순차)대로 실제로는 순서대로 진행한다. 표시는 의존 관계를 보이기 위한 것이다.

## Implementation Strategy

- **MVP**: Setup + Foundational + US1(T001~T014). 009 결함이 고쳐지고, "전체" 탭에서 팀의 칭찬을 이어 보고 함께 칭찬한다.
- 그다음 US2(P1)로 받은·보낸 탭을 더하고, US3·US4(P2), US5(P3) 순서로 쌓는다.
- 스토리마다 Checkpoint에서 서버·웹앱 테스트를 모두 돌린다. 로컬 서버 확인은 T025에서 한 번에 한다.
