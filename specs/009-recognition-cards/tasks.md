---

description: "009 칭찬 카드 상호작용 실행 태스크"
---

# Tasks: 칭찬 카드 상호작용(카드, 함께 칭찬, 15분 안 수정·취소, 배지 붙이기)

**Input**: `specs/009-recognition-cards/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/command.md](contracts/command.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 저장소, 판정 규칙, 보내기 흐름, API, 다이얼로그, 훅, 웹앱 카드는 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 15분 경계는 시각을 주입해 자동 테스트로 확인한다. 실시간 갱신, 알림 수, "(수정됨)" 표시, 로캘 표시는 로컬 12.2 서버에서 확인하고 자동 테스트와 따로 기록한다.

**Organization**:
- 스키마·저장소, 보임·권한·15분 판정, 카드 형식과 게시물 기록, 상태 API·이벤트, 웹앱 카드 뼈대는 모든 스토리가 기대므로 Foundational에 둔다.
- US1(카드·함께 칭찬)과 US2(수정·취소)는 P1이다. US3(배지)와 US4(감사 카드)는 P2, US5(호스트 기본 수정·삭제)는 P3이다.
- US2의 취소는 US3이 만든 배지 보유와 구독 알림 기록도 지운다. 취소 로직은 `recognition_id`·기록 표 기준이라 US3 없이도 동작하고, US3 뒤에 취소 테스트에 배지 경우를 더한다(T026).

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정은 파일·커밋·verification.md에 쓰지 않는다
- 원본 소유 파일(`server/plugin.go`, `server/api.go`, `server/store.go`, `server/sqlstore/ownership_store.go`, `webapp/src/index.tsx`)에는 등록·위임·새 메서드만 더하고 기능 코드는 새 파일에 둔다. `notifyGrant`·`GrantBadge`는 바꾸지 않는다(FR-027)
- 서버 문구는 `server/i18n/{ko,en}.json`(`badges.server.rr.*`), 웹앱 문구는 `webapp/i18n/{ko,en}.json`(`rr.card.*`)에 함께 추가한다
- API 경로의 ID, 숨은 인자 `--edit`, 다이얼로그 `state`는 믿지 않고 요청마다 다시 검사한다
- 함께 칭찬·수정·취소·삭제 훅 처리는 칭찬별 클러스터 뮤텍스 안에서 한다(research R5)
- PR 생성과 `master` 반영은 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US5)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree를 준비하고 기준선을 잰 뒤 verification.md를 시작한다.
  - 메인 체크아웃을 `master`로 돌리고 `.worktrees/009-recognition-cards`에 `009-recognition-cards`를 체크아웃한다. `.specify/feature.json`을 다시 만든다.
  - `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, PostgreSQL 15 테스트 컨테이너를 띄운다.
  - 기준선: `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`의 종료 코드와 요약을 `specs/009-recognition-cards/verification.md`에 적는다.
  - 커밋: `docs(009): start verification record`.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 저장소, 판정 규칙, 카드 게시물, 상태 API, 웹앱 카드 뼈대

- [X] T002 마이그레이션 `000004`를 TDD로 만든다.
  - 먼저 `server/sqlstore/recognition_store_test.go`에 테스트를 쓴다: 마이그레이션 뒤 새 열·테이블이 있고, `rr_recognition_posts.kind`에 목록 밖 값을 넣으면 CHECK가 거부하고, 같은 동참을 두 번 넣으면 PK가 거부하고, 칭찬을 지우면 동참·게시물 행이 함께 지워지고, 기존 배지 보유 조회(`GetUserOwnership` 등)가 그대로 동작한다. RED를 본다.
  - `server/sqlstore/migrations/000004_recognition_cards.up.sql`·`.down.sql`을 쓴다. 열·제약·색인은 [data-model.md](data-model.md)의 `Recognition.badge_id`, `Recognition.post_missing_at`, `Cosign.recognition_id`·`Cosign.user_id`·`Cosign.created_at`, `RecognitionPost.post_id`·`RecognitionPost.recognition_id`·`RecognitionPost.kind`·`RecognitionPost.user_id`, `Badge ownership.recognition_id`를 따른다.
  - down을 적용한 뒤 다시 up이 되는지 확인한다. `000001`~`000003`은 건드리지 않는다.
  - 커밋: `feat(sqlstore): add recognition card tables`.
- [X] T003 칭찬 저장소 메서드를 TDD로 만든다.
  - 먼저 `server/sqlstore/recognition_store_test.go`에 테스트를 쓴다.
    - `CreateRecognition`이 `Recognition.badge_id`([data-model.md](data-model.md))를 저장하고 `GetRecognition`이 `badge_id`·`post_missing_at`을 읽는다.
    - 게시물 기록 추가·삭제·목록, 종류·사용자로 찾기.
    - 동참 추가 멱등, 삭제, 수, 보는 사람 여부, 가장 최근 동참자.
    - 수정: `message`와 가치를 바꾸고, 이미 붙은 사용 안 함 가치는 남기고, 새 사용 안 함·다른 팀 가치는 `ValueNotUsableError`로 거부하며 아무것도 바꾸지 않는다.
    - 취소 삭제: `Badge ownership.recognition_id`가 그 칭찬인 행과 칭찬 행을 한 트랜잭션으로 지우고, `recognition_id`가 없는 같은 배지 보유는 남긴다.
    - `post_missing_at` 채우기.
  - RED를 본 뒤 `server/sqlstore/recognition_store.go`에 메서드를 더한다([data-model.md 저장소 메서드](data-model.md#저장소-메서드새로-더함)).
  - `server/recognition_store.go`·`server/store.go`의 Store 인터페이스·어댑터에 메서드를 더한다.
  - 커밋: `feat(sqlstore): store cosigns, recognition posts and edits`.
- [X] T004 [P] 칭찬 배지 부여 저장소 메서드를 TDD로 만든다.
  - 먼저 `server/sqlstore/ownership_store_test.go`에 테스트를 쓴다: 중복 가능 배지는 매번 넣고 `Badge ownership.recognition_id`([data-model.md](data-model.md))를 채운다. 중복 불가 배지를 이미 가졌으면 넣지 않고 `false`. RED를 본다.
  - `server/sqlstore/ownership_store.go`에 새 메서드를 더하고(기존 `InsertOwnership`은 그대로) 어댑터를 더한다.
  - 커밋: `feat(sqlstore): grant badges for a recognition`.
- [X] T005 보임·권한·15분 판정과 상태 본문을 TDD로 만든다.
  - 먼저 `server/recognition_card_test.go`에 표 테스트를 쓴다. 시각은 주입한다.
    - 보임: 공개+게시물 있음, 게시물 없음, `post_missing_at` 있음, 감사 메시지([data-model.md](data-model.md) "보이는 칭찬").
    - 조회 권한: 채널 읽기 권한 있음·없음, 감사 메시지의 보낸 사람·받는 사람·제3자([contracts/api.md](contracts/api.md) 공통).
    - `can_cosign`: 팀 활성 멤버, 게스트, 봇, 보낸 사람, 받는 사람, 감사 메시지.
    - `editable_until`: 899999ms·900000ms 경계, 보낸 사람 아님.
    - 상태 본문: 가치(사용 안 함 포함), 배지 있음·지워짐, 원본 링크, 표시 이름.
  - RED를 본 뒤 `server/recognition_card.go`에 순수 함수와 상태 본문 조립을 만든다.
  - 커밋: `feat(server): decide who can see and act on a recognition`.
- [X] T006 보내기 흐름을 카드 형식과 게시물 기록으로 바꾼다(TDD).
  - 먼저 `server/recognition_send_test.go`에 테스트를 더한다: 공개 게시물 `Type`이 `custom_rr_recognition`이고 `props`가 그대로이며, 카드·답글·받는 사람 알림 DM이 각각 `card`·`reply`·`notice_dm`으로 기록된다([data-model.md](data-model.md) `RecognitionPost.kind`). 기록 실패는 칭찬을 되돌리지 않고 서버 기록에 남긴다. 008의 기존 테스트는 그대로 통과한다. RED를 본다.
  - `server/recognition_send.go`를 고친다. 답글 생성이 게시물 ID를 돌려주도록 `replyInSourceThread`를 바꾼다.
  - 커밋: `feat(server): post recognitions as cards and record their posts`.
- [X] T007 상태 API와 웹소켓 이벤트를 TDD로 만든다.
  - 먼저 `server/recognition_card_api_test.go`에 테스트를 쓴다: `GET /api/v1/recognitions/{id}`의 `200` 본문과 `404` 경우 전부([contracts/api.md](contracts/api.md)), 다른 사용자 헤더로 같은 ID를 읽으면 `viewer`가 달라짐. 이벤트 발행 함수가 공개는 채널 브로드캐스트, 감사는 사용자별로 `rr_recognition_changed`를 보내고 데이터에 `recognition_id`만 있음. RED를 본다.
  - `server/recognition_card_api.go`(핸들러), `server/recognition_card.go`(이벤트 발행), `server/api.go`(경로 등록 몇 줄)를 쓴다. 오류 키 `rr.recognitions.not_found`의 ko·en 문구를 더한다.
  - 커밋: `feat(server): serve recognition card state`.
- [X] T008 [P] 웹앱 클라이언트·형식·갱신 리듀서를 TDD로 만든다.
  - 먼저 테스트를 쓴다: `webapp/src/client/api.ts`의 `getRecognition`·`cosignRecognition`·`uncosignRecognition`·`cancelRecognition`이 경로·메서드를 맞게 부르고 오류를 `RecognitionApiError`로 던진다. 리듀서가 `custom_com.okrbest.badges_rr_recognition_changed` 처리 액션마다 그 칭찬의 갱신 번호를 올린다. RED를 본다.
  - `webapp/src/types/recognition.ts`에 카드 상태 형식, `webapp/src/client/api.ts`에 메서드, `webapp/src/reducers/`에 갱신 번호, `webapp/src/types/mattermost-webapp/index.d.ts`에 `registerWebSocketEventHandler`를 더한다.
  - 커밋: `feat(webapp): add recognition card client and refresh state`.

**Checkpoint**: 보낸 칭찬이 카드 형식으로 기록되고, 상태 API가 권한대로 답한다.

---

## Phase 3: User Story 1 - 구성원이 칭찬을 카드로 보고 함께 칭찬한다 (Priority: P1) 🎯 MVP

**Goal**: 공개 칭찬 카드, 함께 칭찬과 거두기, 받는 사람당 함께 칭찬 DM 하나, 실시간 갱신

**Independent Test**: 공개 칭찬에 두 명이 차례로 동참하고, 수 변화·DM 하나·"(수정됨)" 없음을 확인한다(spec US1).

- [X] T009 [US1] 함께 칭찬 DM 동기화를 TDD로 만든다.
  - 먼저 `server/recognition_card_test.go`에 테스트를 쓴다: 동참자 0→1이면 받는 사람마다 DM 생성과 `cosign_dm` 기록, 1→2이면 수정만, 2→0이면 삭제와 기록 삭제. 문구는 받는 사람의 언어로 [contracts/messages.md](contracts/messages.md)의 `cosign_one`·`cosign_many`이고 이름은 가장 최근 동참자. 비활성 받는 사람의 DM 실패는 기록하고 계속. RED를 본다.
  - `server/recognition_card.go`에 `syncCosignNotices`를, `server/recognition_send_messages.go`에 문구 조립을 더한다. ko·en 키를 더한다.
  - 커밋: `feat(server): keep one cosign notice per recipient`.
- [X] T010 [US1] 함께 칭찬·거두기 API를 TDD로 만든다.
  - 먼저 `server/recognition_card_api_test.go`에 테스트를 쓴다: `POST`·`DELETE /recognitions/{id}/cosign`의 `200` 본문, 이미 동참·동참 안 함의 멱등, `can_cosign` 거짓의 `403 rr.recognitions.cosign_not_allowed`, 보이지 않는 칭찬의 `404`, 칭찬별 뮤텍스 사용, 저장 뒤 DM 동기화와 이벤트 1회. 동참·거두기는 카드 게시물의 `UpdatePost`를 부르지 않는다(FR-008, SC-002). 공개 채널 비멤버인 팀 멤버는 동참할 수 있고 비공개 채널을 읽을 수 없는 사람은 `404`다(FR-006). 동참 사이 취소로 칭찬이 사라지면 `404`. RED를 본다.
  - `server/recognition_card_api.go`, `server/recognition_card.go`, `server/api.go`를 고친다. 오류 키 문구를 더한다.
  - 커밋: `feat(server): let members cosign recognitions`.
- [X] T011 [P] [US1] 카드 표시 컴포넌트를 TDD로 만든다.
  - 먼저 `webapp/src/components/recognition_card/card_view.test.tsx`에 테스트를 쓴다: 공개 머리줄, 메시지(줄바꿈 유지, 마크다운 해석 안 함), 칩 줄 유무, 원본 줄 유무, 시각, `article`과 `aria-label`([contracts/ui.md](contracts/ui.md)). RED를 본다.
  - `card_view.tsx`와 `recognition_card.scss`를 만든다. 값은 plan.md "화면 설계"의 토큰만 쓴다. 가치 이모지·배지 이미지는 `components/utils/emoji`·`badge_image`를 쓴다.
  - 커밋: `feat(webapp): render recognition cards`.
- [X] T012 [US1] 함께 칭찬 버튼을 TDD로 만든다.
  - 먼저 `webapp/src/components/recognition_card/cosign_button.test.tsx`에 테스트를 쓴다: `can_cosign` 참이면 `button`과 `aria-pressed`, 거짓이면 글(수 0이면 없음), 누르면 낙관적 갱신, 실패하면 되돌림과 오류 한 줄, 요청 중 두 번째 누름 무시. RED를 본다.
  - `cosign_button.tsx`를 만들고 ko·en `rr.card.cosign*` 키를 더한다.
  - 커밋: `feat(webapp): cosign from the card`.
- [X] T013 [US1] 카드 컨테이너와 등록을 TDD로 만든다.
  - 먼저 `webapp/src/components/recognition_card/recognition_card.test.tsx`에 테스트를 쓴다: 읽는 중과 읽기 실패에는 게시물 `message`, 성공하면 카드, 갱신 번호가 오르면 다시 읽고 그동안 지금 카드 유지. RED를 본다.
  - `recognition_card.tsx`를 만들고 `webapp/src/index.tsx`에 `registerPostTypeComponent('custom_rr_recognition', …)`와 `registerWebSocketEventHandler`를 몇 줄 더한다.
  - 커밋: `feat(webapp): show recognition posts as live cards`.

**Checkpoint**: 공개 칭찬이 카드로 보이고 함께 칭찬이 동작한다.

---

## Phase 4: User Story 2 - 보낸 사람이 15분 안에 칭찬을 고치거나 취소한다 (Priority: P1)

**Goal**: 15분 안 수정(메시지·가치)과 취소(흔적 0)

**Independent Test**: 배지를 붙인 공개 칭찬을 고치고, 다른 칭찬을 취소해 흔적이 없는지 본다(spec US2).

- [X] T014 [US2] 취소를 TDD로 만든다.
  - 먼저 `server/recognition_card_test.go`·`server/recognition_card_api_test.go`에 테스트를 쓴다: `DELETE /recognitions/{id}`가 보낸 사람이 아니면 `403 rr.recognitions.not_sender`, 15분이 지나면 `409 rr.recognitions.edit_window_closed`, 성공하면 `204`. 처리 순서는 [research.md R7](research.md)대로 저장소 삭제(배지 보유 포함) 뒤 기록된 모든 게시물 삭제이고, 일부 삭제 실패는 계속하며 기록한다. 조직 칭찬 채널 멤버십은 건드리지 않는다. RED를 본다.
  - `server/recognition_card.go`·`server/recognition_card_api.go`·`server/api.go`를 고친다. 오류 키 문구를 더한다.
  - 커밋: `feat(server): cancel recognitions within 15 minutes`.
- [X] T015 [US2] 수정 명령과 다이얼로그를 TDD로 만든다.
  - 먼저 `server/recognition_card_dialog_test.go`와 `server/recognition_send_command_test.go`에 테스트를 쓴다.
    - `/kudos --edit <id>`·`/칭찬 --edit <id>`: `--edit`는 첫 인자로만, ID 없음·형식 오류 안내, 보이지 않음·보낸 사람 아님·15분 지남 안내([contracts/command.md](contracts/command.md)).
    - 다이얼로그 정의: `rr_edit`, 메시지 기본값, 가치 선택지(사용 중 + 이미 붙은 것)와 기본값, 가치가 없으면 칸 없음, 안내의 기한 시각은 보낸 사람의 시간대.
    - 제출: 모든 검사 재실행, 메시지·가치 오류는 칸별, 이미 붙은 사용 안 함 가치 허용, 저장 뒤 카드 게시물 `message`를 다시 만들어 고치고(배지 줄 포함) 이벤트 1회, 알림 DM·답글은 고치지 않음.
  - RED를 본 뒤 `server/recognition_card_dialog.go`, `server/recognition_send_command.go`(분기), `server/api.go`(제출 경로)를 쓴다. ko·en 키를 더한다.
  - 커밋: `feat(server): edit recognitions within 15 minutes`.
- [X] T016 [US2] 카드의 수정·취소 버튼과 확인 줄을 TDD로 만든다.
  - 먼저 `webapp/src/components/recognition_card/cancel_confirm.test.tsx`와 `card_view.test.tsx`에 테스트를 쓴다: `editable_until` 전 보낸 사람에게만 "수정"·"취소", 타이머로 숨김, "수정"은 `runCommand('/kudos --edit <id>')`, 확인 줄의 포커스가 "그대로 두기", Esc 닫기, "칭찬 취소" 실패 시 이유 표시(`409` 문구 구분). RED를 본다.
  - `cancel_confirm.tsx`를 만들고 `card_view.tsx`를 고친다. ko·en `rr.card.edit`·`rr.card.cancel*` 키를 더한다.
  - 커밋: `feat(webapp): edit and cancel from the card`.

**Checkpoint**: 보낸 사람이 15분 안에 고치고 취소한다.

---

## Phase 5: User Story 3 - 구성원이 칭찬에 배지를 붙여 보낸다 (Priority: P2)

**Goal**: 다이얼로그 배지 칸, 받는 사람 모두에게 부여, 부여 DM 없음, 구독 알림 기록

**Independent Test**: 배지를 붙인 공개 칭찬 뒤 받는 사람의 배지 목록, 구독 알림, 부여 DM 없음을 본다(spec US3).

- [X] T017 [US3] 배지 칸과 검색을 TDD로 만든다.
  - 먼저 `server/recognition_send_dialog_test.go`에 테스트를 쓴다: 줄 수 있는 배지가 있으면 `badge` 칸이 공개 범위 다음에 있고, 없으면 칸이 없다. 검색은 `filterGrantBadges` 결과만 이름으로 걸러 이름순 20개를 돌려주고, 게스트·팀 비멤버에게 빈 목록을 준다([contracts/command.md](contracts/command.md)). RED를 본다.
  - `server/recognition_send_dialog.go`와 `server/api.go`(검색 경로)를 고친다. ko·en 키를 더한다.
  - 커밋: `feat(server): offer a badge in the recognition dialog`.
- [X] T018 [US3] 배지 제출 검사를 TDD로 만든다.
  - 먼저 테스트를 쓴다: 지워진 배지는 `badge_not_found`, 줄 수 없는 배지는 `badge_not_allowed`, 감사 메시지에 배지는 `badge_private`이고 모두 `badge` 칸 오류. 배지 없는 제출과 한 줄 명령은 008과 같다. RED를 본다.
  - `server/recognition_send_dialog.go`·`server/recognition_send.go`를 고친다(`sendRequest`에 배지).
  - 커밋: `feat(server): check the badge of a recognition`.
- [X] T019 [US3] 칭찬 배지 부여와 구독 알림을 TDD로 만든다.
  - 먼저 `server/recognition_send_test.go`·`server/recognition_badge_test.go`에 테스트를 쓴다: 공개 칭찬 게시·연결 뒤 받는 사람마다 T004 메서드로 부여하고, 중복 불가 보유자는 건너뛰며, 받는 사람 DM은 0건이다. 구독 채널마다 기존 채널 문구의 게시물을 만들고 `badge_notice`로 기록한다. 카드 `message`에 배지 줄이 있다([contracts/messages.md](contracts/messages.md)). 부여 실패는 기록하고 칭찬은 유지한다. 기존 `notifyGrant` 테스트는 그대로 통과한다. RED를 본다.
  - `server/recognition_badge.go`와 `server/recognition_send.go`·`server/recognition_send_messages.go`를 고친다. ko·en 키를 더한다.
  - 커밋: `feat(server): grant the recognition badge to every recipient`.

**Checkpoint**: 배지를 붙인 칭찬이 동작한다.

---

## Phase 6: User Story 4 - 감사 메시지도 카드로 주고받고 보낸 사람이 바로잡는다 (Priority: P2)

**Goal**: 감사 카드 DM과 보낸 사람 사본, 사본에서 수정·취소

**Independent Test**: 두 명에게 감사 메시지를 보내고 사본에서 고치고 다른 감사 메시지를 취소한다. 제3자는 상태를 읽지 못한다(spec US4).

- [ ] T020 [US4] 감사 카드와 사본을 TDD로 만든다.
  - 먼저 `server/recognition_send_test.go`에 테스트를 쓴다: 받는 사람마다 `custom_rr_recognition` DM(받는 사람의 언어, `private_card` 기록)과 보낸 사람 사본(보낸 사람의 언어, 받는 사람 표시 이름, `@` 없음, `sender_copy` 기록)이 생긴다. 008의 확인 임시 메시지는 그대로다. 채널 게시물·스레드 답글은 여전히 없다. RED를 본다.
  - `server/recognition_send.go`·`server/recognition_send_messages.go`를 고친다. ko·en `badges.server.rr.dm.private_copy` 키를 더한다.
  - 커밋: `feat(server): deliver thank-you messages as cards with a sender copy`.
- [ ] T021 [US4] 감사 메시지의 수정·취소·이벤트를 TDD로 확장한다.
  - 먼저 테스트를 더한다: 수정하면 받는 사람마다의 카드와 사본 `message`를 각자의 언어로 다시 만든다. 취소하면 세 카드가 모두 지워진다. 이벤트는 보낸 사람과 받는 사람마다 사용자 브로드캐스트로 간다. 제3자 `GET`은 `404`. 함께 칭찬 API는 `403`. RED를 본다.
  - `server/recognition_card.go`·`server/recognition_card_dialog.go`를 고친다.
  - 커밋: `feat(server): edit and cancel thank-you messages`.
- [ ] T022 [P] [US4] 감사 카드 표시를 TDD로 확장한다.
  - 먼저 `card_view.test.tsx`에 테스트를 더한다: 받은 감사 머리줄, 보낸 사람 사본 머리줄(보는 사람이 보낸 사람), 함께 칭찬 줄 없음. RED를 본다.
  - `card_view.tsx`를 고치고 ko·en `rr.card.headline_private_*` 키를 더한다.
  - 커밋: `feat(webapp): show thank-you cards`.

**Checkpoint**: 감사 메시지가 카드로 오가고 사본에서 바로잡는다.

---

## Phase 7: User Story 5 - 호스트 기본 수정·삭제에도 칭찬 기록이 맞는다 (Priority: P3)

**Goal**: 카드 기본 수정 거절, 공개 카드 기본 삭제의 취소·숨김

**Independent Test**: 카드 기본 수정 거절, 15분 안·뒤 기본 삭제 결과를 본다(spec US5).

- [ ] T023 [US5] 수정 허용 표와 `MessageWillBeUpdated`를 TDD로 만든다.
  - 먼저 `server/recognition_card_hooks_test.go`에 테스트를 쓴다: 카드 형식이 아닌 게시물은 통과, `message`·형식·`rr_recognition_id`가 같으면 통과(고정), 허용 표에 있는 `message`면 통과, 그 밖에는 거절(`badges.server.rr.post.edit_refused`, 서버 기본 언어). 플러그인의 카드 수정(T015·T021)이 표에 넣고 끝나면 빼는지도 확인한다([research.md R3](research.md)). RED를 본다.
  - `server/recognition_card_hooks.go`를 만들고 `server/plugin.go`에 훅 메서드를 위임하는 몇 줄을 더한다. 카드 수정 코드가 허용 표를 쓰도록 고친다. ko·en 키를 더한다.
  - 커밋: `feat(server): refuse host edits of recognition cards`.
- [ ] T024 [US5] `MessageHasBeenDeleted`를 TDD로 만든다.
  - 먼저 테스트를 쓴다: 공개 카드가 15분 안에 지워지면 그 카드를 건너뛰고 취소(T014)한다. 15분 뒤면 `Recognition.post_missing_at`([data-model.md](data-model.md))을 채우고 다른 게시물·배지는 남긴다. 칭찬이 이미 없으면 무동작이다(취소가 부른 삭제). 다른 연결 게시물(답글, DM, 감사 카드, 사본)이 지워지면 기록 행만 지운다. `rr_recognition_id`가 없는 게시물은 무시한다. 모두 칭찬별 뮤텍스 안에서 한다. RED를 본다.
  - `server/recognition_card_hooks.go`와 `server/plugin.go`를 고친다.
  - 커밋: `feat(server): follow host deletion of recognition cards`.

**Checkpoint**: 모든 스토리가 동작한다.

---

## Phase 8: Polish & Cross-Cutting Concerns

- [ ] T025 [P] 서버·웹앱 i18n 키 일치와 사용 검사를 확인한다. `server/i18n/{ko,en}.json`의 새 `badges.server.rr.*` 키와 `webapp/i18n/{ko,en}.json`의 `rr.card.*` 키가 짝을 이루는지 기존 키 일치 테스트로 확인하고, 빠진 키가 있으면 더한다. 커밋: `chore(i18n): check recognition card messages`.
- [ ] T026 취소 테스트에 배지 경우를 더한다(US2×US3). 배지를 붙인 칭찬을 취소하면 `recognition_id` 보유만 지워지고, 다른 경로로 받은 같은 배지와 그 사이 배지 화면에서 회수된 경우가 바르게 처리되며, `badge_notice` 게시물이 지워진다(`server/recognition_card_test.go`). 커밋: `test(server): cancel recognitions with badges`.
- [ ] T027 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`를 기준선과 비교한다(새 실패 0). quickstart 1~4절의 결과를 적는다.
- [ ] T028 독립 코드 리뷰를 받고 중요 지적을 해결한다. requesting-code-review로 리뷰 서브에이전트에 diff·spec·contracts·plan의 리뷰 중점을 준다. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [ ] T029 로컬 12.2 서버에서 quickstart 5절을 실행한다. 브라우저 두 계정으로 실시간 갱신(SC-003)·알림 수(SC-001)·"(수정됨)"(SC-002)·취소 흔적(SC-004)·감사 메시지 비공개(SC-006)·배지(SC-007)·훅(FR-023·024)·로캘(SC-008)·기존 배지 알림(SC-009)을 확인하고, 모바일(SC-010)은 확인 여부를 적는다. plan의 멈춤 조건에 걸리면 멈추고 사용자에게 알린다. 끝나면 시험 데이터를 지운다.
- [ ] T030 web-design-guidelines로 `webapp/src/components/recognition_card/`와 `components/utils/emoji`·`badge_image`를 검토하고 결과와 미검증 항목을 verification.md에 적는다. 중요한 지적은 테스트부터 고친다.
- [ ] T031 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 남은 일을 tasks.md에 돌린다. SC-001~SC-010별 결과를 verification.md에 대응시킨다.
- [ ] T032 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(009 상태, 010으로 넘기는 사항: 상태 API·카드 재사용, `post_missing_at` 숨김, `badge_ownership.recognition_id`의 원본 동기화 위험), `spec-docs/recognition/03-roadmap.md`. 커밋: `docs(009): record recognition cards`.
- [ ] T033 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고, 병합 뒤 시험 데이터 정리와 worktree 정리를 한다.

---

## Dependencies & Execution Order

- Setup(T001) → Foundational(T002→T003, T004는 T002 뒤 병렬, T005는 T003 뒤, T006은 T003 뒤, T007은 T005·T006 뒤, T008은 T001 뒤 병렬).
- US1: T009→T010(서버), T011→T012→T013(웹앱). T013은 T008·T010 뒤.
- US2: T014(T007 뒤), T015(T007 뒤), T016(T013·T014·T015 뒤).
- US3: T017→T018→T019. T019는 T004·T006 뒤.
- US4: T020(T006 뒤)→T021(T014·T015 뒤), T022(T011 뒤).
- US5: T023(T015·T021 뒤), T024(T014 뒤).
- Polish: T026은 T014·T019 뒤. T027~T033은 모든 구현 뒤 순서대로.

## Parallel Opportunities

- T004(배지 보유 저장소)는 T003과 다른 파일이라 병렬로 할 수 있다.
- T008(웹앱 클라이언트)은 서버 Foundational과 병렬로 할 수 있다.
- T011(카드 표시)은 서버 US1 태스크와 병렬로 할 수 있다.
- T022(감사 카드 표시)는 서버 US4 태스크와 병렬로 할 수 있다.
- plan의 실행 방식(executing-plans, 순차)대로 실제로는 순서대로 진행한다. 표시는 의존 관계를 보이기 위한 것이다.

## Implementation Strategy

- **MVP**: Setup + Foundational + US1(T001~T013). 공개 칭찬이 카드로 보이고 함께 칭찬이 된다.
- 그다음 US2(P1)로 수정·취소를 더하고, US3·US4(P2), US5(P3) 순서로 쌓는다.
- 스토리마다 Checkpoint에서 서버·웹앱 테스트를 모두 돌린다. 로컬 서버 확인은 T029에서 한 번에 한다.
