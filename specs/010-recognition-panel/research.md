# Research: 칭찬 패널

근거: [spec.md](spec.md), 호스트 코드(okrbest `server/channels/app/authorization.go`), 플러그인 코드(`server/recognition_card*.go`, `webapp/src/index.tsx`, `webapp/src/components/rhs/`, `webapp/src/components/user_popover/badge_list.tsx`), okrbest `DESIGN.md`.

## R1. 공개 채널 보기 판정 — 호스트의 채널 읽기 규칙을 따른다

- **Decision**: 공개 칭찬의 `canReadChannel` 판정을 다음 순서로 바꾼다. 호스트 `App.HasPermissionToReadChannel`과 같은 규칙이다.
  1. `HasPermissionToChannel(user, channel, read_channel)`이 참이면 읽을 수 있다(채널 멤버, 시스템 관리자 등).
  2. 아니면 채널을 읽어 `Type == "O"`(공개)이고 `ComplianceSettings.Enable`이 거짓이면 `HasPermissionToTeam(user, channel.TeamId, read_public_channel)`을 본다.
  3. 그 밖에는 읽을 수 없다.
- 이 판정은 `canReadRecognitionChannel(userID, channelID)` 하나에 모은다. 상태 API(`loadCardViewer`), 함께 칭찬, 목록이 같은 함수를 쓴다(FR-003). 목록은 한 요청 안에서 채널별 결과를 기억한다(R4).
- 게스트는 팀 역할에 `read_public_channel`이 없으므로 2단계에서 떨어지고, 자기가 들어간 채널만 1단계로 통과한다(spec Edge Cases).
- 공개 채널이 비공개로 바뀌면 2단계를 지나지 않으므로 비공개 채널 판정을 따른다.
- 보관한 채널은 호스트와 같이 따로 다루지 않는다. 호스트 `HasPermissionToReadChannel`도 보관 여부를 보지 않는다(spec Edge Cases의 "plan에서 확인").
- **Rationale**: 009 spec은 공개 채널을 팀 멤버가 링크로 볼 수 있다고 정했고, 호스트도 그 경우 게시물을 보여 준다. 플러그인 API의 `read_channel`은 팀 역할에 없어 채널 멤버만 통과했다(009 결함). 컴플라이언스 모드에서 호스트가 비멤버 읽기를 막는 것까지 맞춰야 카드와 호스트가 어긋나지 않는다.
- **Alternatives considered**:
  - 공개 채널이면 팀 멤버 여부만 보기: 게스트와 컴플라이언스 모드를 놓치고 역할 설정을 무시한다.
  - 호스트 `ChannelMembers`를 직접 조회: 플러그인이 호스트 스키마에 묶인다.

## R2. 009 검증 기록 바로잡기

- **Decision**: `specs/009-recognition-cards/verification.md`의 T029 A10("팀 멤버이고 채널 비멤버인 사람의 상태 API: 404")에 정정 주석을 단다. 010에서 판정을 고쳤고, 기대는 `200`과 동참 가능이라고 적는다. 원래 행은 지우지 않고, 고친 커밋과 010 verification 위치를 링크한다. 009 서버 테스트 중 비멤버 404를 기대한 것이 있으면 010 회귀 테스트와 함께 기대를 바꾼다(SC-011).
- **Rationale**: 검증 기록은 증거다(원칙 IV). 지우면 무엇이 잘못이었는지 사라진다.

## R3. 목록 API — 한 경로, 탭은 질의 인자

- **Decision**: `GET /recognitions?team_id=…&tab=all|received|sent&cursor=…`. 응답은 `{"items": [...], "next_cursor": "..."}`이다. 항목은 009 상태 응답과 같은 모양에 `channel`·`post_link`를 더한다([contracts/api.md](contracts/api.md)).
- 요청한 사람은 그 팀의 활성 멤버여야 한다. 아니면 `403 rr.forbidden`이다. 게스트도 팀 멤버면 쓸 수 있다(받은·보낸 탭은 비고, 전체 탭은 들어간 채널만 보인다).
- 한 묶음은 20개다. 크기는 서버가 정하고 인자로 받지 않는다(남용 방지, FR-011).
- **Rationale**: 탭마다 경로를 나누면 커서·거르기·응답이 세 번 반복된다. 상태 응답 모양을 다시 쓰면 패널 항목이 `CardView`와 `CosignButton`을 그대로 쓴다.
- **Alternatives considered**: 웹앱이 ID 목록을 받아 항목마다 상태 API 부르기: 요청 21번과 화면 깜박임.

## R4. 커서와 권한 거르기 — 서버에서 후보를 읽고 걸러 묶음을 채운다

- **Decision**:
  - 순서 키는 `(created_at DESC, id DESC)`다. 커서는 마지막으로 **살펴본** 후보의 `created_at`과 `id`를 `"<created_at>_<id>"`로 이은 문자열이다. 웹앱은 내용을 해석하지 않는다. 형식이 틀리면 `400 rr.request.invalid`다.
  - 저장소는 탭 조건과 숨김 규칙으로 후보를 최신순으로 50개씩 읽는다(`ListRecognitionPage`, [data-model.md](data-model.md)).
  - 서버는 후보마다 R1 판정(`canSeeRecognition`)을 하고, 채널별 결과는 요청 안에서 기억한다. 받은·보낸 탭의 감사 메시지는 질의 조건이 이미 보낸 사람·받는 사람으로 좁혔으므로 판정이 곧 참이다.
  - 20개를 채우거나, 후보가 끝나거나, 한 요청에서 살펴본 후보가 200개에 닿으면 멈춘다. 멈춘 자리 뒤에 후보가 남았을 수 있으면 `next_cursor`를 주고, 끝났으면 빈 문자열이다(FR-012).
  - 커서가 "살펴본 자리"이므로, 걸러진 후보 때문에 묶음이 20개보다 적어도 다음 요청이 그 뒤부터 잇는다. 새 칭찬은 커서보다 앞(더 최신)이라 이어지는 묶음에 끼지 않고, 지워진 칭찬은 커서 비교에 영향이 없다(FR-011, SC-004).
- **Rationale**: 공개 칭찬은 보통 조직 칭찬 채널 하나에 모여 채널 판정이 요청당 몇 번이다. 상한 200은 한 요청의 DB 읽기를 4번, 권한 확인을 채널 수만큼으로 묶는다. 읽을 수 없는 채널이 대부분인 팀도 응답이 늦어지지 않는다.
- **Alternatives considered**:
  - offset 페이지: 새 칭찬이 생기면 중복이 생긴다.
  - 커서를 "마지막으로 돌려준 항목"으로: 걸러진 후보를 매번 다시 읽는다.
  - SQL에서 호스트 `ChannelMembers`와 조인: brainstorming에서 기각(호스트 스키마 결합, 공개 채널 규칙 재구현).

## R5. 저장소 질의와 색인 — 새 마이그레이션 없음

- **Decision**: `000005`를 만들지 않는다. 기존 색인으로 충분하다.
  - 전체: `idx_rr_recognitions_team_created (team_id, created_at DESC)`.
  - 보낸 칭찬: `idx_rr_recognitions_sender (sender_id, created_at DESC)` + `team_id` 조건.
  - 받은 칭찬: `idx_rr_recognition_recipients_user (user_id)`로 조인한 뒤 `team_id`·시각 조건.
  - 같은 시각의 순서는 `id`로 고정한다. 행 비교 `(created_at, id) < ($t, $id)`를 쓴다.
  - 항목의 받는 사람·가치는 묶음마다 `recognition_id = ANY($1)`로 한 번에 읽는다.
- **Rationale**: 고객사 하나에 하루 칭찬 수십~수백 건이다. 색인 첫 열로 팀·사용자를 좁히면 같은 시각의 `id` 정렬은 작은 범위에서만 일어난다. 스키마를 더하지 않으면 배포·되돌리기 위험이 없다. SC-005(200개에서 2초)는 로컬 서버에서 잰다. 멈춤 조건에 걸리면 `000005`로 색인을 더한다.

## R6. 항목 상태 만들기 — 요청 안에서 캐시

- **Decision**: 목록 응답은 항목마다 009 `recognitionState`를 부른다. 한 요청 안에서 사용자(`stateUser`), 팀 가치 목록(`ListCompanyValues`), 채널, 팀 이름(퍼머링크)을 기억해 같은 것을 다시 읽지 않는다. 함께 칭찬 수와 내 동참 여부는 항목마다 읽는다(20개 × 2 질의).
- 항목의 `channel`은 공개 칭찬이면 `{id, name, display_name}`, 감사 메시지면 `null`이다. 채널을 읽지 못하면 `name`·`display_name`을 빈 문자열로 둔다(패널 전체가 실패하지 않음, spec Edge Cases).
- `post_link`: 공개 칭찬은 카드 게시물의 퍼머링크다. 감사 메시지는 보는 사람 쪽 게시물이다. 받는 사람이면 `private_card`(그 사람), 보낸 사람이면 `sender_copy` 기록이다(FR-015). 기록이 없으면 빈 문자열이고, 웹앱은 링크 없이 표시만 둔다.
- **Rationale**: 같은 보낸 사람·받는 사람과 같은 팀 가치가 목록에 반복된다. 캐시가 없으면 사용자 조회가 묶음당 수십 번이다.

## R7. 취소·숨김에도 변경 이벤트를 보낸다

- **Decision**: 009의 `rr_recognition_changed`를 취소(`takeBackRecognition`)와 "게시물 없음" 표시(`MarkRecognitionPostMissing`의 두 경로) 뒤에도 보낸다. 받는 사람의 범위(공개는 카드 채널, 감사 메시지는 보낸 사람·받는 사람)는 그대로다. 데이터도 `recognition_id`뿐이다.
- 이벤트를 받은 패널 항목은 상태를 다시 읽고, `404`면 목록에서 뺀다(FR-019). 같은 이벤트를 받은 009 카드는 다시 읽다가 `404`를 받아 게시물 글로 돌아간다. 그 게시물은 호스트가 곧 지우므로 사용자에게 달라지는 것이 없다.
- **Rationale**: 009는 호스트의 게시물 삭제 이벤트가 카드를 없애므로 취소 이벤트가 필요 없었다. 패널 항목은 게시물이 아니어서 그 이벤트로는 빠지지 않는다(US5 AC3). 호스트 `post_deleted` 이벤트를 웹앱이 따로 들으면 게시물 ID로 칭찬을 찾아야 하고, 숨김(15분 뒤 삭제)과 취소를 구분하지 못한다.
- **Alternatives considered**: 이벤트 없이 다시 열 때만 반영: US5 AC3·SC-007을 지키지 못한다.

## R8. 패널 탭 상태 — 배지 화면의 보기 상태를 따라간다

- **Decision**: 플러그인 리듀서에 `panelTab`(`all | received | sent | badges`, 처음 `all`)을 더한다.
  - `RECEIVED_RHS_VIEW`(기존 `setRHSView`)가 오면 `badges`가 된다. 팝오버의 "모두 보기"·배지 누르기, 배지 화면 안의 이동은 모두 `setRHSView`를 부르므로, 원본 코드를 고치지 않고 패널이 "배지" 탭으로 열린다(FR-025).
  - 새 `PANEL_TAB_SELECTED`가 오면 그 탭이 된다.
  - 앱바 아이콘·채널 헤더 버튼(`toggleRHS`)은 `setRHSView(RHS_STATE_ALL)` 대신 `selectPanelTab('all')`을 보내고 `toggleRHSPlugin`을 보낸다(FR-006, US4 AC4).
  - "배지" 탭을 누르면 `setRHSView(RHS_STATE_ALL)`을 보낸다. 리듀서가 탭을 `badges`로 바꾸고 배지 화면은 목록 전체를 보인다(FR-024).
- 팝오버가 쓰는 저장된 `showRHS`는 지금처럼 등록한 RHS(이제 칭찬 패널)를 연다. 등록은 하나만 유지한다.
- **Rationale**: 팝오버(`user_popover/badge_list.tsx`)와 배지 화면(`rhs/*`)은 원본 소유다. 그들이 이미 보내는 동작을 패널이 따라가면 원본을 한 줄도 바꾸지 않는다.
- **Alternatives considered**: 팝오버의 `openRHS`를 감싸 탭을 바꾸기: 팝오버 등록부(`index.tsx`의 `registerPopoverUserAttributesComponent`)를 감싸는 컴포넌트를 새로 둬야 하고, 배지 화면 안의 이동은 따로 처리해야 한다.

## R9. 웹앱 목록 동작

- **Decision**:
  - 패널 본문 컴포넌트가 마운트될 때(RHS가 열릴 때), 탭이 바뀔 때, `getCurrentTeamId`가 바뀔 때 첫 묶음을 다시 읽는다. 늦게 온 이전 요청의 응답은 버린다(요청 번호).
  - 목록 끝에 "더 보기" 버튼을 둔다. 버튼이 화면에 들어오면(IntersectionObserver) 스스로 다음 묶음을 읽고, 키보드·보조기기 사용자는 버튼을 눌러 읽는다. 다음 묶음이 실패하면 그 자리에 이유와 "다시 시도"를 둔다(FR-022). IntersectionObserver가 없으면 버튼만 동작한다.
  - 항목 수가 0이고 `next_cursor`가 있으면 빈 화면 대신 다음 묶음을 자동으로 읽는다(R4의 거르기로 빈 묶음이 올 수 있음). 아무것도 가져오지 못한 자동 읽기는 연속 3번에서 멈추고 "더 보기"를 둔다. 누르면 다시 이어 읽는다(T023 리뷰: 읽을 수 없는 칭찬이 많은 팀에서 요청이 끝없이 이어지지 않게).
  - 항목은 `getRecognitionRefresh(id)`가 바뀌면 `getRecognition`을 다시 부른다. 성공하면 `channel`·`post_link`를 유지한 채 상태를 바꾸고, `404`면 항목을 뺀다. 다른 오류는 이전 상태를 유지한다(FR-019).
  - 함께 칭찬은 009 `CosignButton`을 그대로 쓴다. 원래 카드는 이벤트로 다시 읽으므로 따로 맞추지 않는다(SC-006).
  - "칭찬하기"는 008의 `runCommand('/kudos')`를 지금 채널에서 부른다. 빈 다이얼로그가 열린다(FR-020).
- **Rationale**: 스크롤만으로 이어 읽으면 키보드·화면 읽기 사용자가 다음 묶음에 갈 수 없다. 버튼을 감지 대상으로 쓰면 하나의 컨트롤로 두 방식을 다 지원한다.

## R10. 진입점 이름과 아이콘

- **Decision**: 앱바 아이콘 그림은 지금의 `public/app-bar-icon.png`(배지 리본)를, 채널 헤더 버튼은 지금의 `ChannelHeaderButton`을 그대로 쓴다. 이름·설명·RHS 제목은 새 키 `rr.panel.title`("칭찬"/"Recognition")과 `rr.panel.open`("칭찬 패널 열기"/"Open recognition")으로 바꾼다. 기존 키(`SidebarRight.title`, `Plugin.channelHeader.*`, `Plugin.appBar.tooltip`)는 원본 동기화를 위해 지우지 않는다.
- **Rationale**: 리본은 인정·수여를 뜻해 칭찬 패널에도 맞고, 패널 안의 "배지" 탭으로도 이어진다. 새 PNG를 만들면 테마별 대비 검증이 따로 필요하다. 패널 안의 별 아이콘은 008·009와 같은 compass 별을 쓴다.
- **Alternatives considered**: 별 모양 새 앱바 아이콘: 이미지 자산 제작과 대비 검증이 늘고, 사용자가 익숙한 위치의 아이콘이 바뀐다.

## R11. 패널 시각 설계

[plan.md](plan.md) "화면 설계"에 적는다. 요지는 다음과 같다.

- 항목은 카드를 겹쳐 쌓지 않는다. `CardView`에 `variant="item"`을 더해 테두리·모서리를 빼고 구분선 1px로 나눈다.
- 머리줄 위에 맥락 줄(채널 링크 또는 "감사 메시지", 날짜와 시각)을 둔다.
- 탭은 `DESIGN.md` 6.2 알약 문법을 따른다.

`CardView`는 009에서 만든 플러그인 소유 컴포넌트이므로 선택 속성을 더해도 원본 규칙에 걸리지 않는다. 채널 카드의 모양은 바뀌지 않는다(기본값 `card`).
