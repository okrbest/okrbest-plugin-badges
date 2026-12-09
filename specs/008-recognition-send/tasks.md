---

description: "008 칭찬 보내기 실행 태스크"
---

# Tasks: 칭찬 보내기(명령·한 줄 명령·메시지 메뉴·프로필 버튼, 공개 칭찬과 감사 메시지)

**Input**: `specs/008-recognition-send/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/command.md](contracts/command.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 저장소, 파서, 검사·결정 규칙, 보내기 흐름, 다이얼로그, 웹앱 진입점은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 알림 수, 자동완성, 다이얼로그 미리 채우기, 시간 측정, 로캘 표시는 로컬 12.2 서버에서 확인하고 자동 테스트와 따로 기록한다.

**Organization**:
- 스키마·저장소, 자격 검사, 명령 등록은 모든 스토리가 기대므로 Foundational에 둔다.
- US1(다이얼로그 공개 칭찬)이 다이얼로그·검색·보내기 흐름을 만든다. US2~US5는 그 위에 경로를 더한다.
- US5(프로필 버튼)는 US4의 한 줄 명령 규칙(받는 사람만 있으면 다이얼로그를 미리 채워 연다)을 쓴다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정은 파일·커밋·verification.md에 쓰지 않는다
- 원본 소유 파일(`server/plugin.go`, `server/command.go`, `server/api.go`, `server/store.go`, `webapp/src/index.tsx`)에는 등록·분기 몇 줄만 더하고 기능 코드는 새 파일에 둔다
- 서버 문구는 `server/i18n/{ko,en}.json`(`badges.server.rr.*`), 웹앱 문구는 `webapp/i18n/{ko,en}.json`(`rr.send.*`)에 함께 추가한다
- 다이얼로그 `state`와 숨은 인자 `--post`는 믿지 않고 제출·실행 때 다시 검사한다
- PR 생성과 `master` 반영은 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US5)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree를 준비하고 기준선을 잰 뒤 verification.md를 시작한다.
  - 메인 체크아웃을 `master`로 돌리고 `.worktrees/008-recognition-send`에 `008-recognition-send`를 체크아웃한다. `.specify/feature.json`을 다시 만든다.
  - `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, PostgreSQL 15 테스트 컨테이너를 띄운다.
  - 기준선: `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`의 종료 코드와 요약을 `specs/008-recognition-send/verification.md`에 적는다.
  - 커밋: `docs(008): start verification record`.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 칭찬 저장, 자격 검사, 명령 등록

- [X] T002 마이그레이션 `000003`을 TDD로 만든다.
  - 먼저 `server/sqlstore/recognition_store_test.go`에 테스트를 쓴다: 마이그레이션 뒤 세 테이블이 있고, `visibility`에 다른 값을 넣으면 CHECK가 거부하고, 같은 받는 사람·가치를 두 번 넣으면 PK가 거부하고, 칭찬을 지우면 받는 사람·가치 행이 함께 지워진다. RED를 본다.
  - `server/sqlstore/migrations/000003_recognitions.up.sql`·`.down.sql`을 쓴다. 열·제약·인덱스는 [data-model.md](data-model.md)의 `rr_recognitions.id`·`rr_recognitions.team_id`·`rr_recognitions.sender_id`·`rr_recognitions.message`·`rr_recognitions.visibility`·`rr_recognitions.channel_id`·`rr_recognitions.post_id`·`rr_recognitions.source_post_id`·`rr_recognitions.created_at`, `rr_recognition_recipients.recognition_id`·`rr_recognition_recipients.user_id`, `rr_recognition_values.recognition_id`·`rr_recognition_values.value_id`와 인덱스 `idx_rr_recognitions_team_created`·`idx_rr_recognitions_sender`·`idx_rr_recognitions_post`·`idx_rr_recognition_recipients_user`를 따른다.
  - down을 적용한 뒤 다시 up이 되는지 확인한다. `000001`·`000002`는 건드리지 않는다.
  - 커밋: `feat(sqlstore): add recognition tables`.
- [X] T003 칭찬 저장소 메서드를 TDD로 만든다.
  - 먼저 `server/sqlstore/recognition_store_test.go`에 테스트를 쓴다: `CreateRecognition`이 칭찬·받는 사람·가치를 한 번에 저장하고 `GetRecognition`으로 읽힌다. 다른 팀 가치나 사용 안 함 가치가 섞이면 `ErrValueNotUsable`(어느 가치인지 포함)과 함께 아무 행도 남지 않는다. `SetRecognitionPost`가 `channel_id`·`post_id`를 채운다. `DeleteRecognition`이 연결 행까지 지운다. RED를 본다.
  - `server/sqlstore/recognition_store.go`에 메서드를 더한다([data-model.md 저장소 메서드](data-model.md#저장소-메서드serversqlstorerecognition_storego에-추가)). 가치 확인은 같은 트랜잭션에서 `FOR SHARE`로 한다(research R8).
  - `server/store.go`의 Store 인터페이스·어댑터에 메서드를 더한다.
  - 커밋: `feat(sqlstore): store recognitions with recipients and values`.
- [X] T004 [P] 보낸 사람·받는 사람·메시지·가치 검사를 TDD로 만든다.
  - 먼저 `server/recognition_send_test.go`에 테스트를 쓴다(plugintest mock): 보낸 사람이 게스트·팀 비멤버·비활성이면 거부. 받는 사람 0명·중복 제거 뒤 11명·자기 자신·봇·게스트·다른 팀·비활성·없는 사용자 각각 해당 오류 키. 메시지 9자·1001자(앞뒤 공백 제외, 글자 수 기준). 가치 4개. 오류 키는 [contracts/command.md 칸 오류 키](contracts/command.md#제출-응답) 표를 따른다. RED를 본다.
  - `server/recognition_send.go`에 검사 함수를 둔다. 사용자 판정은 research R9, 가치 사용 가능 여부는 저장소의 사용 중 가치 목록으로 한다.
  - 오류 키의 ko·en 문구를 `server/i18n/{ko,en}.json`에 추가하고 `server/i18n/catalog_test.go`가 통과하는지 본다.
  - 커밋: `feat(server): validate recognition senders, recipients and content`.
- [X] T005 `/칭찬`·`/kudos` 명령을 등록하고 분기한다.
  - 먼저 `server/command_i18n_test.go` 또는 새 `server/recognition_send_command_test.go`에 테스트를 쓴다: `OnActivate`가 `badges`·`칭찬`·`kudos`를 등록한다. `ExecuteCommand`가 `칭찬`·`kudos` 트리거를 칭찬 처리기로 보내고 `/badges`는 기존대로다. 게스트가 실행하면 `badges.server.rr.send.guest` 임시 메시지만 보인다. RED를 본다.
  - `server/plugin.go`에 등록 두 줄, `server/command.go`의 `ExecuteCommand` 앞부분에 트리거 분기를 더한다(research R4). 칭찬 처리기 본체는 `server/recognition_send_command.go`에 둔다. 이 태스크에서는 분기와 게스트 거부만 만들고, 다이얼로그 열기(T011)·한 줄 보내기(T016)는 해당 태스크에서 채운다.
  - 자동완성 설명·힌트(`badges.server.rr.command.*`)를 ko·en으로 추가한다.
  - 커밋: `feat(server): register the 칭찬 and kudos commands`.

**Checkpoint**: 칭찬을 저장할 수 있고, 명령이 등록되고, 모든 검사 규칙이 테스트로 고정되었다.

---

## Phase 3: User Story 1 - 명령으로 다이얼로그를 열어 공개 칭찬을 보낸다 (Priority: P1) 🎯 MVP

**Goal**: `/칭찬`으로 다이얼로그를 열어 공개 칭찬을 보내면 게시 위치에 보낸 사람 명의 게시물이 올라가고, 알림이 한 사람당 한 번 간다.

**Independent Test**: quickstart 5의 1·3·4·5·6·10단계.

- [X] T006 [P] [US1] 게시 위치 결정을 TDD로 만든다.
  - 먼저 `server/recognition_send_test.go`에 테스트를 쓴다: `here` 선택 → 지금 채널. 유효한 조직 칭찬 채널 → 그 채널. 조직 채널이 없거나 보관·비공개·다른 팀·삭제 → 지금 채널. 지금 채널에 `create_post` 권한이 없거나 보관됨 → `channel_not_writable`. 보낸 사람이 조직 채널 비멤버 → 채널에 추가할 대상으로 표시, 추가 실패 → 보내지 않음. RED를 본다.
  - `server/recognition_send.go`에 둔다. 조직 채널 판정은 `describeRecognitionChannel`(007)을 쓴다(research R7).
  - 커밋: `feat(server): choose where a public recognition is posted`.
- [X] T007 [P] [US1] 공개 칭찬 문구 조립을 TDD로 만든다.
  - 먼저 `server/recognition_send_messages_test.go`에 테스트를 쓴다: 게시물 대체 문구(받는 사람 `@username`, 메시지 인용, 가치 줄은 있을 때만, 원본 줄은 있을 때만), 비멤버 DM(게시물 링크, 비공개·DM·그룹 채널이면 덧붙임 줄), 보낸 사람 확인. 서버 기본 언어와 사용자 언어가 다를 때 각각 맞는 언어인지. RED를 본다.
  - `server/recognition_send_messages.go`에 순수 함수로 둔다. 문구는 [contracts/messages.md](contracts/messages.md)의 키를 따르고 ko·en을 추가한다.
  - 커밋: `feat(server): compose public recognition posts and notices`.
- [X] T008 [US1] 공개 칭찬 보내기 흐름을 TDD로 만든다.
  - 먼저 `server/recognition_send_test.go`에 plugintest 테스트를 쓴다: 저장 → 보낸 사람 명의 게시물(`from_plugin`, `rr_recognition_id`) → `SetRecognitionPost` → 게시 채널 비멤버 받는 사람에게만 봇 DM → 보낸 사람 확인 임시 메시지. 멤버인 받는 사람에게 DM이 가지 않는다. 게시물 생성 실패 → `DeleteRecognition`, `post_failed`. 게시물은 만들었지만 `SetRecognitionPost` 실패 → 게시물을 지우고 `DeleteRecognition`, `post_failed`(지우기 실패는 칭찬·게시물 ID 로그). 조직 채널에 추가된 보낸 사람은 게시가 실패해도 멤버로 남는다. DM 일부 실패 → 칭찬 유지, 로그, 확인 메시지에 `partial_notify`. 조직 채널 비멤버 보낸 사람은 게시 전에 채널에 추가된다. RED를 본다.
  - `server/recognition_send.go`에 `sendRecognition`을 둔다(research R6·R8).
  - 커밋: `feat(server): post public recognitions and notify recipients`.
- [X] T009 [P] [US1] 다이얼로그 정의를 TDD로 만든다.
  - 먼저 `server/recognition_send_dialog_test.go`에 테스트를 쓴다: 칸 이름·형식·필수 여부가 [contracts/command.md 다이얼로그](contracts/command.md#다이얼로그)와 같다. 사용 중 가치가 없으면 `values` 칸이 없다. 가치 옵션이 관리 화면 순서대로 나온다(FR-005). 미리 채운 가치 ID가 `values`의 쉼표 기본값이 된다. `destination` 칸은 FR-008 조건에서만 있고, 지금 채널이 비공개·DM·그룹이면 `here` 도움말이 붙는다. 미리 채운 받는 사람이 쉼표로 이어진 기본값이 된다. `state`에 팀·채널·원본이 들어간다. 호스트 `OpenDialogRequest.IsValid`를 통과한다. 문구가 사용자 언어다. RED를 본다.
  - `server/recognition_send_dialog.go`에 둔다(research R1).
  - 커밋: `feat(server): build the recognition dialog`.
- [X] T010 [P] [US1] 받는 사람 검색을 TDD로 만든다.
  - 먼저 `server/recognition_send_dialog_test.go`에 테스트를 쓴다: `state.team_id` 팀의 활성 멤버 요청이면 검색 결과를 `{"items":[{"text","value"}]}`로 돌려주고 봇·게스트·비활성·요청 사용자 자신을 뺀다. 팀 비멤버·게스트 요청이나 깨진 `state`는 빈 목록. 최대 20개. RED를 본다.
  - `server/recognition_send_dialog.go`에 처리기를 두고 `server/api.go`의 dialog 라우터에 `/recognition/recipients` 경로를 한 줄 더한다(research R2).
  - 커밋: `feat(server): search recognition recipients for the dialog`.
- [X] T011 [US1] 다이얼로그 열기와 제출을 연결한다.
  - 먼저 테스트를 쓴다: 인자 없는 `/칭찬`·`/kudos`가 T009의 다이얼로그를 연다. 제출이 `state`를 다시 검사하고(팀 멤버십), T004 검사 실패는 `errors` 칸별로, 칸 밖 오류는 `error`로 돌려주며 다이얼로그를 닫지 않는다. 성공하면 T008 흐름을 탄다. 다이얼로그를 연 뒤 가치가 사용 안 함이 되었으면 `value_not_usable`. RED를 본다.
  - `server/recognition_send_command.go`와 `server/recognition_send_dialog.go`에 둔다. `server/api.go`의 dialog 라우터에 `/recognition/send`를 한 줄 더한다.
  - 커밋: `feat(server): open and submit the recognition dialog`.

**Checkpoint**: `/칭찬`으로 공개 칭찬을 끝까지 보낼 수 있다(MVP).

---

## Phase 4: User Story 2 - 받는 사람에게만 감사 메시지를 보낸다 (Priority: P1)

**Goal**: "받는 사람에게만"을 고르면 채널·스레드에는 아무것도 남지 않고 받는 사람마다 DM 하나로 전해진다.

**Independent Test**: quickstart 5의 7단계.

- [X] T012 [US2] 감사 메시지 흐름과 문구를 TDD로 만든다.
  - 먼저 테스트를 쓴다: `visibility=private` 제출이 게시물·스레드 답글을 만들지 않고, 받는 사람마다 봇 DM 하나를 보내며, DM에 다른 받는 사람 이름이 없다. `channel_id`·`post_id`가 NULL로 저장된다. 일부 DM 실패 시 칭찬 유지·로그·`partial_notify`. 보낸 사람 확인은 `done_private`(인원 수). 다이얼로그의 `private` 도움말이 [contracts/messages.md](contracts/messages.md)와 설계 5.3절의 "관리자 화면과 분석에는 내용이 보이지 않아요" 범위를 넘지 않는다. RED를 본다.
  - `server/recognition_send.go`, `server/recognition_send_messages.go`에 더한다. ko·en 문구를 추가한다.
  - 커밋: `feat(server): send private thank-you messages`.

**Checkpoint**: 공개·감사 두 공개 범위가 모두 동작한다.

---

## Phase 5: User Story 3 - 메시지 메뉴에서 그 메시지를 칭찬한다 (Priority: P2)

**Goal**: 메시지 메뉴 "칭찬하기"로 작성자와 원본이 채워진 다이얼로그가 열리고, 공개 칭찬이면 원본 스레드에 멘션 없는 답글이 달린다.

**Independent Test**: quickstart 5의 2·3·4단계(시간 측정 포함).

- [X] T013 [US3] 원본 메시지 처리를 TDD로 만든다.
  - 먼저 테스트를 쓴다: `/kudos --post <id>`가 원본을 읽어 작성자를 받는 사람으로 채우고(작성자가 자신·봇이면 비움), 다이얼로그 안내에 원본 앞 80자를 인용한다. 원본이 없거나 읽을 수 없거나 다른 팀이면 `source_not_readable`. 제출 때 원본을 다시 검사한다. 공개 칭찬이면 원본 스레드에 보낸 사람 명의 답글 하나(받는 사람 표시 이름, `@` 없음, 메시지 내용 없음, 칭찬 게시물 링크), 감사 메시지면 답글 없음. 게시 위치 "지금 채널"은 원본의 채널이다. RED를 본다.
  - `server/recognition_send_command.go`, `server/recognition_send.go`, `server/recognition_send_messages.go`에 더한다(research R10).
  - 커밋: `feat(server): recognize a message from its menu`.
- [X] T014 [P] [US3] 웹앱 메시지 메뉴 항목을 TDD로 만든다.
  - 먼저 `webapp/src/components/recognition_send/post_menu.test.ts`를 쓴다: `filter`가 시스템 메시지·임시 게시물·게스트 사용자에게 거짓, 일반 게시물(자기 메시지 포함)에 참. `action`이 `/kudos --post <postId>`를 원본 채널에서 실행한다. RED를 본다.
  - `webapp/src/components/recognition_send/post_menu.ts`를 쓰고 `rr.send.post_menu` 문구를 ko·en으로 추가한다([contracts/ui.md](contracts/ui.md)).
  - 커밋: `feat(webapp): add a recognize item to the message menu`.

---

## Phase 6: User Story 4 - 한 줄 명령으로 바로 칭찬한다 (Priority: P2)

**Goal**: `/칭찬 @a @b #가치 메시지`가 다이얼로그 없이 공개 칭찬을 보내고, 잘못된 입력은 안내한다.

**Independent Test**: quickstart 5의 8단계.

- [X] T015 [P] [US4] 한 줄 명령 파서를 TDD로 만든다.
  - 먼저 `server/recognition_send_parse_test.go`를 쓴다: `--post <id>` 분리, 앞쪽 `@username` 모음, `#` 뒤 가장 긴 가치 이름 맞춤(대소문자·앞뒤 공백 무시, `#고객 중심`), 같은 가치 두 번은 한 번, 모르는 가치, 나머지가 메시지, 빈 입력, 받는 사람만 있는 입력, `#`가 메시지 중간에 나오면 메시지의 일부. RED를 본다.
  - `server/recognition_send_parse.go`에 순수 함수로 둔다(research R5).
  - 커밋: `feat(server): parse one-line recognitions`.
- [X] T016 [US4] 한 줄 명령 실행을 TDD로 만든다.
  - 먼저 테스트를 쓴다: 받는 사람 + 메시지 → 다이얼로그 없이 공개 칭찬(T008 흐름, 게시 위치는 조직 채널 또는 지금 채널). 받는 사람만 → 그 받는 사람·가치를 채운 다이얼로그. 가치·메시지만(`@` 없음) → 받는 사람 없음 오류. 오류는 칭찬을 저장하지 않고 이유 전부와 `badges.server.rr.send.usage` 예시를 담은 임시 메시지 하나로 보인다. RED를 본다.
  - `server/recognition_send_command.go`에 둔다. ko·en 문구를 추가한다.
  - 커밋: `feat(server): send recognitions from one line`.

---

## Phase 7: User Story 5 - 프로필에서 그 사람을 칭찬한다 (Priority: P3)

**Goal**: 동료의 프로필 팝오버 "칭찬하기"로 그 사람이 채워진 다이얼로그가 열린다.

**Independent Test**: quickstart 5의 9단계.

- [X] T017 [P] [US5] 프로필 팝오버 버튼을 TDD로 만든다.
  - 먼저 `webapp/src/components/recognition_send/profile_button.test.tsx`를 쓴다: 대상이 자신·봇·게스트이거나 현재 사용자가 게스트면 아무것도 그리지 않는다. 그 밖에는 `<button>`과 접근 이름 "{name}님 칭찬하기"를 그린다. 누르면 `hide()` 뒤 `/kudos @<username>`을 실행한다. RED를 본다.
  - `webapp/src/components/recognition_send/profile_button.tsx`를 쓴다. 버튼 클래스는 호스트 `profile_popover`의 동작 버튼 클래스를 읽어 맞추고, compass 아이콘을 쓴다([contracts/ui.md](contracts/ui.md)). `rr.send.profile_button`·`rr.send.profile_button_label`을 ko·en으로 추가한다.
  - 커밋: `feat(webapp): add a recognize button to profile popovers`.
- [X] T018 [US3] [US5] 웹앱 진입점을 등록한다. 두 진입점 등록이 `webapp/src/index.tsx` 한 곳에 모이므로 스토리 표시를 둘 단다.
  - `webapp/src/index.tsx`에 `registerPostDropdownMenuAction`(T014)과 `registerPopoverUserActionsComponent`(T017) 등록을 몇 줄 더한다. `webapp/src/types/mattermost-webapp/index.d.ts`에 두 함수 형식을 더한다.
  - 기존 `index.test.tsx` 방식으로 두 등록이 호출되는지 테스트를 먼저 쓰고 RED를 본다.
  - 커밋: `feat(webapp): register recognition entry points`.

---

## Phase 8: Polish & Cross-Cutting Concerns

- [X] T019 전체 품질 게이트를 실행한다(quickstart 4, SC-007).
  - `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`. 기준선 대비 새 실패 0을 verification.md에 적는다.
  - 커밋: `docs(008): record quality gates`.
- [X] T020 [P] web-design-guidelines로 `webapp/src/components/recognition_send/`를 검토한다(quickstart 7). 지적 사항을 고치거나 이유를 적고 verification.md에 남긴다.
- [X] T021 독립 코드 리뷰를 받는다(requesting-code-review·receiving-code-review).
  - 리뷰 서브에이전트에 diff·spec·contracts·plan의 리뷰 중점을 준다. Critical·Important를 모두 고치고 검사를 다시 돌린다. 결과를 verification.md에 적는다.
- [X] T022 로컬 12.2 서버에서 quickstart 5를 수행한다(SC-001·002·003·005·006).
  - 비공개 시험 팀과 계정을 새로 만들고, 시간·알림 수·DM·문구를 `specs/008-recognition-send/verification.md`에 기록한다. 감사 메시지 내용이 다른 계정의 채널·스레드·검색에 나오지 않는지도 기록한다(SC-003).
  - 멈춤 조건(plan)에 걸리면 멈추고 사용자에게 알린다. 한 줄 명령에서 읽은 가치가 다이얼로그 `values` 칸에 미리 채워지지 않는 경우도 멈춤 조건으로 다룬다.
- [X] T023 모바일 확인 결과를 `specs/008-recognition-send/verification.md`에 기록한다(quickstart 6, SC-008). 환경이 없으면 미검증으로 적는다.
- [X] T024 문서를 갱신한다.
  - `spec-docs/recognition/HANDOFF.md` 4절의 008 상태와 009로 넘길 사항, `spec-docs/recognition/03-roadmap.md` 1단계의 칭찬 보내기 항목.
  - 커밋: `docs(008): record recognition sending`.
- [X] T025 PR을 만들고 CI를 확인한 뒤 rebase merge로 반영한다. PR 생성과 반영은 각각 사용자 승인 뒤에 한다.
- [X] T026 verification-before-completion과 speckit-converge로 SC-001~008을 대조해 `specs/008-recognition-send/verification.md`에 적는다. 남은 일은 `specs/008-recognition-send/tasks.md`에 추가한다. 끝나면 finishing-a-development-branch로 worktree, 브랜치, 테스트 DB 컨테이너, 로컬 시험 데이터를 정리한다(시험 데이터 정리는 사용자 확인 뒤).

---

## Dependencies & Execution Order

- Setup(T001) → Foundational(T002 → T003; T004·T005는 T003과 병렬 가능하나 T005는 T004의 게스트 판정을 쓴다)
- US1: T006·T007·T009·T010은 Foundational 뒤 병렬 가능. T008은 T006·T007 뒤. T011은 T008·T009·T010 뒤
- US2(T012)는 T011 뒤
- US3: T013은 T011 뒤. T014는 Foundational 뒤 언제든
- US4: T015는 언제든. T016은 T011·T015 뒤
- US5: T017은 언제든. T018은 T014·T017 뒤이고, 서버 쪽은 T016(받는 사람만 있는 한 줄 → 다이얼로그)이 있어야 동작한다
- Polish: T019~T023은 T001~T018 뒤, T024는 T022 뒤, T025는 T019~T024 뒤, T026은 마지막

## Parallel Opportunities

- Foundational 뒤: T006, T007, T009, T010, T014, T015, T017은 서로 다른 파일이라 함께 진행할 수 있다(같은 테스트 파일을 쓰는 태스크는 순서대로: `server/recognition_send_test.go`의 T004·T006·T008·T012, `server/recognition_send_dialog_test.go`의 T009·T010, `server/sqlstore/recognition_store_test.go`의 T002·T003)
- 실행 방식은 executing-plans 순차 실행이다(plan). 병렬 표시는 순서를 바꿀 수 있는 범위를 알려 준다

## Implementation Strategy

- **MVP**: Phase 1~3(T001~T011). `/칭찬` 다이얼로그로 공개 칭찬을 보낼 수 있다
- **증분**: US2(감사 메시지) → US3(메시지 메뉴, G1의 핵심 경로) → US4(한 줄 명령, 모바일 대체) → US5(프로필)
- 각 체크포인트에서 `go test -race ./server/...`와 웹앱 `npm test`를 통과시키고 다음 단계로 간다

## Phase 9: Convergence

- [X] T027 다이얼로그의 게시 위치(`destination`) 칸을 선택 칸(`Optional`)으로 둔다 per contracts/command.md 다이얼로그 표 (contradicts)
