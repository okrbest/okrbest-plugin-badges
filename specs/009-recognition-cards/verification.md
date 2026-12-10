# Verification: 칭찬 카드 상호작용

로컬 서버 주소·소켓·계정·DSN은 기록하지 않는다. 명령은 worktree `.worktrees/009-recognition-cards`의 저장소 루트에서 실행했다.

## 실행 방식

- 분류: 전체 결합 흐름(새 데이터·API·훅·카드 화면).
- 격리: using-git-worktrees. 메인 체크아웃은 `master`, 구현은 `.worktrees/009-recognition-cards`(브랜치 `009-recognition-cards`). 기존 브랜치를 체크아웃해야 해서 `git worktree add`로 만들었다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다(plan 결정). 서브에이전트 구현 위임은 쓰지 않는다. executing-plans의 ledger 보조 스크립트는 `### Task N:` 형식을 전제하므로 쓰지 않고, 진행은 tasks.md 체크와 이 문서로 기록한다(구현 규율).
- TDD: test-driven-development. 태스크별 RED 결과를 아래에 적는다.
- 리뷰: 마지막에 requesting-code-review로 독립 리뷰 서브에이전트를 쓴다(T028).
- UI 스킬: frontend-design은 plan의 화면 설계에 썼다. web-design-guidelines는 T030에서 쓴다. Cursor용 UI 스킬은 사용자 결정으로 설치하지 않았다.

## T001 기준선 (2026-12-10, 커밋 `52d766d`)

테스트 DB: PostgreSQL 15 임시 컨테이너. DSN은 실행 시점 환경 변수로만 넘겼다.

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 출력 없음 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint v2.15.0 0 issues. golangci-lint는 Go bin 경로를 `PATH`에 더해 실행 |
| `make test` (DB 연결, `BADGES_TEST_REQUIRE_DB=true`) | 0 | Go `--- PASS` 220(하위 테스트 포함), `--- SKIP` 0, `--- FAIL` 0. jest 12 suites, 64 tests 통과 |
| `make dist` | 0 | 배포판 생성 |

## T002 마이그레이션 `000004`

- RED: `go test ./server/sqlstore/ -run RecognitionCardMigration` → 새 열이 없고(`Not equal`), `000004` 파일이 없다는 오류로 2건 실패.
- GREEN: `000004_recognition_cards.{up,down}.sql` 추가 뒤 `go test ./server/sqlstore/` 통과.
- 기존 `000002`·`000003` 내리기 테스트가 `000004` 객체의 의존 때문에 실패했다. 실제 내리기는 역순이므로 마이그레이션은 그대로 두고, 테스트가 나중 단계의 down을 먼저 적용하도록 `rollBackLater` 도우미를 더했다.
- Ruling: 009 저장소 테스트는 `recognition_store_test.go`(이미 450줄) 대신 새 파일 `server/sqlstore/recognition_card_store_test.go`에 둔다 — 파일 크기와 기능 구분 — 틀려도 비용은 파일 위치뿐이다.

## T003 칭찬 저장소 메서드

- RED: 새 테스트 5개(`TestRecognitionStoresBadgeAndMissingPost`, `TestRecognitionPosts`, `TestCosigns`, `TestUpdateRecognitionContent`, `TestCancelRecognitionTakesBackItsBadgesOnly`)가 `BadgeID`·`MarkRecognitionPostMissing` 등 미정의로 컴파일 실패.
- GREEN: `Recognition`에 `BadgeID`·`PostMissingAt`, 새 파일 `server/sqlstore/recognition_card_store.go`에 기록·동참·수정·취소 메서드. `go test ./server/...` 통과.
- REFACTOR: `CreateRecognition`과 `UpdateRecognitionContent`가 가치 검사(`checkUsableValue`, `FOR SHARE`)를 함께 쓴다.
- 동참 추가는 칭찬이 없으면 `ErrRecognitionNotFound`다(취소와 겹친 동참, spec Edge Cases).

## T004 칭찬 배지 부여 저장소 메서드

- RED: `TestGrantRecognitionBadge`가 `GrantRecognitionBadge` 미정의로 컴파일 실패.
- GREEN: `server/sqlstore/ownership_store.go`에 새 메서드(기존 `InsertOwnership`·어댑터 `GrantBadge`는 그대로). 첫 실행에서 테스트 도우미가 NULL을 `*string` 목록으로 읽지 못해 실패했고, 도우미를 `sql.NullString`으로 고친 뒤 통과.

## T005 보임·권한·15분 판정과 상태 본문

- RED: `server/recognition_card_test.go`의 표 테스트가 `recognitionVisible` 등 미정의로 컴파일 실패(`go vet ./server/`).
- GREEN: `server/recognition_card.go`에 순수 함수(`recognitionVisible`, `withinEditWindow`, `canSeeRecognition`, `canCosignRecognition`, `editableUntil`)와 `loadCardViewer`·`recognitionState` 조립. `go vet ./server/...`·`go test ./server/...` 통과.
- REFACTOR: 메서드 `recognitionState`와 이름이 겹치지 않게 응답 형식을 `recognitionStateResponse`로 바꿨다.

## T006 카드 형식과 게시물 기록

- RED: `TestSendPublicRecognitionPostsACard`가 `recognitionPostType` 미정의로 컴파일 실패. 상수만 둔 뒤에는 `Type` 불일치(`""`)와 기록 실패 로그 없음으로 실패.
- GREEN: 공개 게시물 `Type`을 `custom_rr_recognition`으로 하고 카드·답글·받는 사람 알림 DM을 `card`·`reply`·`notice_dm`으로 기록한다. `replyInSourceThread`는 답글 ID를 돌려준다. 기록 실패는 서버 기록만 남기고 칭찬을 지우지 않는다. 008 테스트 포함 `go test ./server/...` 통과.
- 테스트 도우미: `setupFlow`가 기록·동참을 갖춘 `memCardStore`를 쓰고, 로그 목은 키·값 4쌍까지 받는다.

## T007 상태 API와 웹소켓 이벤트

- RED: `server/recognition_card_api_test.go`가 `recognitionChangedEvent` 미정의로 컴파일 실패. 이벤트 함수만 둔 뒤 `GET /recognitions/{id}`가 경로 없음(`404`, 빈 본문)으로 실패.
- GREEN: `server/recognition_card_api.go`(`loadVisibleRecognition`이 모든 숨김 사유를 같은 `404 rr.recognitions.not_found`로 답함), `publishRecognitionChanged`(공개는 채널, 감사는 보낸 사람·받는 사람마다), `server/api.go` 경로 등록, ko·en 문구. `go vet ./server/...`·`go test ./server/...` 통과.
- 오류 키 개수 검사(`TestRecognitionErrorIDsAllTranslate`)를 13에서 14로 올렸다.

## T008 웹앱 클라이언트·형식·갱신 리듀서

- RED: `webapp/src/client/api.test.ts`·`webapp/src/reducers/index.test.ts` 8건이 메서드·액션 미정의(`is not a function`)로 실패.
- GREEN: 카드 상태 형식(`RecognitionCardState`)과 오류 ID 4개, 클라이언트 `getRecognition`·`cosignRecognition`·`uncosignRecognition`·`cancelRecognition`(`204`는 본문 없이 끝남, ID는 이스케이프), 액션 `recognitionChanged`, 리듀서 `recognitionRefresh`(칭찬별 갱신 번호), 레지스트리 형식 `registerWebSocketEventHandler`. jest 8건 통과, `tsc --noEmit`·eslint 통과.

## T009 함께 칭찬 DM 동기화

- RED: `TestSyncCosignNotices`·`TestSyncCosignNoticesKeepsGoingWhenADMFails`가 `syncCosignNotices` 미정의로 컴파일 실패.
- GREEN: `syncCosignNotices`(받는 사람마다 `cosign_dm` 하나를 만들고, 고치고, 동참자가 0이면 지움; 고칠 게시물이 사라졌으면 새로 만들어 기록을 바꿈), `cosignNotice` 문구, ko·en `badges.server.rr.dm.cosign_one`·`cosign_many`. `go test ./server/...` 통과.
- 디버깅: 첫 실행이 멈췄다. 테스트 목의 `UpdatePost`가 받은 포인터를 그대로 돌려줘 pluginapi의 `ShallowCopy`가 같은 게시물의 잠금을 두 번 잡았다. 목이 복사본을 돌려주도록 고쳤다(제품 코드 문제 아님).

## T010 함께 칭찬·거두기 API

- RED: `TestCosignRecognition`·`TestCosignFromOutsideTheChannel`·`TestCosignRefused`·`TestCosignAfterCancel`이 경로 없음(`404`)으로 실패.
- GREEN: `POST`·`DELETE /recognitions/{id}/cosign`. 칭찬별 `cluster.Mutex`(`rr_recognition_<id>`, 최대 15초 대기) 안에서 보임·권한을 다시 읽고 저장한다. 바뀌었을 때만 DM 동기화와 이벤트 1회. 카드 게시물은 고치지 않는다. 동참 저장이 `ErrRecognitionNotFound`면 `404`. 오류 키 `rr.recognitions.cosign_not_allowed`와 ko·en 문구(키 개수 검사 15). `go test ./server/...` 통과.

## T011 카드 표시 컴포넌트

- RED: `webapp/src/components/recognition_card/card_view.test.tsx`가 `./card_view` 없음으로 실패.
- GREEN: `card_view.tsx`(`article` + 머리줄 `aria-label`, 메시지는 글 그대로 `pre-wrap`, 칩 줄은 가치·배지가 있을 때만, 원본 링크, `time`), `recognition_card.scss`(plan.md "화면 설계" 토큰만, 그림자 없음). ko·en `rr.card.*` 6개. jest 6건, 웹앱 전체 70건 통과. `tsc --noEmit`·eslint 통과.
- 계약 보강: 받는 사람 이름 뒤 호칭을 언어별로 붙이려고 `rr.card.name`을 더했고 `contracts/ui.md` 키 목록에 적었다.
- 원본 링크는 서버가 준 퍼머링크의 일반 링크다. 같은 창 이동 동작은 quickstart 5절 브라우저 확인에서 본다.

## T012 함께 칭찬 버튼

- RED: `cosign_button.test.tsx`가 `./cosign_button` 없음으로 실패.
- GREEN: `cosign_button.tsx`. 동참할 수 있으면 `button`+`aria-pressed`(눌리면 채운 별), 아니면 글(수 0이면 없음), 감사 메시지면 없음. 누르면 바로 바꾸고 답으로 덮으며, 실패하면 되돌리고 `onError`로 한 줄을 넘긴다. 요청 중 두 번째 누름은 무시한다. 알약 28px·r14, 눌림은 틴트+링크색+채운 아이콘, 배경 전환 80ms(`prefers-reduced-motion`에서 끔). ko·en `rr.card.cosign`·`cosign_count`·`cosign_error`. jest 11건 통과, `tsc`·eslint 통과.

## T013 카드 컨테이너와 등록

- RED: `recognition_card.test.tsx`가 `./recognition_card` 없음으로 실패.
- GREEN: `recognition_card.tsx`(상태 없으면 게시물 글을 호스트 `PostUtils`로, 없으면 글 그대로; 성공하면 카드; 갱신 번호가 오르면 다시 읽고 그동안 카드 유지; 늦게 온 옛 응답은 버림; 함께 칭찬 오류는 카드 아래 한 줄), `register.tsx`(`registerPostTypeComponent('custom_rr_recognition')`, `registerWebSocketEventHandler`가 `recognitionChanged`를 보냄), 선택자 `getRecognitionRefresh`, `PluginState.recognitionRefresh`. `webapp/src/index.tsx`는 import 1줄과 등록 1줄. 웹앱 jest 87건 통과, `tsc --noEmit`·`eslint --quiet` 통과(경고는 기존 `getPluginState`의 `any` 1건).

## T014 취소

- RED: `TestCancelRecognition*` 4개가 경로 없음(`404`)으로 실패.
- GREEN: `DELETE /recognitions/{id}`. 뮤텍스 안에서 보임 → 보낸 사람(`403 rr.recognitions.not_sender`) → 15분(`409 rr.recognitions.edit_window_closed`) 순으로 검사하고, 기록된 게시물 목록(기록 없는 008 카드 게시물 포함)을 읽은 뒤 저장소 취소(배지 보유·칭찬, T003)를 먼저 하고 게시물을 하나씩 지운다. 실패한 삭제는 기록하고 계속한다. 이벤트는 보내지 않는다. 채널 멤버십 API는 부르지 않는다(목에 없어 부르면 실패). 오류 키 2개와 ko·en 문구(키 개수 검사 17). `go test ./server/...` 통과.

## T015 수정 명령과 다이얼로그

- RED: `server/recognition_card_dialog_test.go`가 `recognitionEditState` 등 미정의로 컴파일 실패.
- GREEN: `server/recognition_card_dialog.go`. `/kudos --edit <id>`(첫 인자일 때만, `recognition_send_command.go`에 분기 4줄)는 ID 없음·형식 오류에 `edit.usage`, 보이지 않음·보낸 사람 아님·15분 지남에 각 안내. 다이얼로그 `rr_edit`는 메시지 기본값, 가치 선택지(사용 중 + 이미 붙은 사용 안 함), 안내의 기한은 보낸 사람 시간대(`15:04`). 제출은 뮤텍스 안에서 모두 다시 검사하고 저장 뒤 카드 게시물 `message`를 다시 만들어(배지 줄 `badges.server.rr.post.badge` 포함) 고치고 이벤트 1회. 알림 DM·답글은 고치지 않는다. 제출 경로는 `server/api.go`에 1줄. ko·en 키 8개. `go test ./server/...` 통과.
- 테스트 바로잡기: "`--edit`가 첫 인자가 아님" 사례는 긴 ID를 메시지로 읽어 실제로 보내 버려 목에 없는 호출이 났다. 짧은 인자로 바꿔 입력 오류 경로를 확인한다.

## T016 카드의 수정·취소 버튼과 확인 줄

- RED: `cancel_confirm.test.tsx`가 `./cancel_confirm` 없음으로 실패하고, `card_view.test.tsx`의 보낸 사람 조작 2건과 `recognition_card.test.tsx`의 연결 1건이 실패.
- GREEN: `cancel_confirm.tsx`(포커스는 "그대로 두기", Esc는 닫기, 요청 중 두 번째 누름 무시, `409`는 "15분이 지나…", 그 밖은 일반 오류 문구). `card_view.tsx`는 보낸 사람이고 `editable_until` 전일 때만 "수정"·"취소"를 보이고 기한에 타이머로 숨기며, 확인 줄이 아래줄을 대신하고 닫으면 포커스가 "취소"로 돌아간다. 컨테이너의 "수정"은 카드 채널에서 `/kudos --edit <id>`를 실행하고 "취소"는 `cancelRecognition`을 부른다. 위험 동작은 글자로 말하고 색은 보조다. ko·en `rr.card.edit`·`cancel*` 7개. 웹앱 jest 95건, `tsc --noEmit`·`eslint --quiet` 통과.

## T017 배지 칸과 검색

- RED: 새 테스트 3개가 `dialogPathRecognitionBadges` 미정의로 컴파일 실패.
- GREEN: 보낸 사람이 줄 수 있는 배지(`filterGrantBadges`)가 있을 때만 공개 범위 다음에 `badge` 칸(동적 select, 선택, 하나). 검색 `/dialog/recognition/badges`는 이름에 질의가 들어간 배지를 이름순 20개까지 `:emoji: 이름`으로 돌려주고, 게스트·팀 비멤버에게는 빈 목록. 경로는 `server/api.go`에 1줄. ko·en 키 3개. `go test ./server/...` 통과.
- 테스트 도우미: `newSendEnv`의 가짜 저장소가 기본으로 배지·종류 0개를 돌려준다(008 다이얼로그 테스트는 그대로 통과).

## T018 배지 제출 검사

- RED: `TestRecognitionDialogSubmitChecksBadge`가 오류 없음(`nil`)으로 실패.
- GREEN: `checkRecognitionBadge`(감사 메시지 → `badge_private`, 없음·지워짐 → `badge_not_found`, 줄 수 없음 → `badge_not_allowed`, 모두 `badge` 칸). 다른 칸 오류와 함께 모아 보인다. 통과하면 `sendRequest.badge`로 넘겨 `rr_recognitions.badge_id`에 저장한다. 배지 없는 제출과 한 줄 명령은 그대로다(008 테스트 통과). ko·en 키 3개. `go test ./server/...` 통과.

## T019 칭찬 배지 부여와 구독 알림

- RED: `TestSendRecognitionWithBadge`·`...SkipsOwners`·`TestSendRecognitionKeepsItWhenTheBadgeFails`가 카드에 배지 줄 없음·부여 0건으로 실패.
- GREEN: `server/recognition_badge.go`. 카드 게시·연결·기록 뒤 받는 사람마다 `GrantRecognitionBadge`(T004)로 주고, 중복 불가 보유자는 건너뛴다. 준 사람마다 구독 채널에 기존 `badges.server.notify.channel.*` 첨부 게시물을 만들고 `badge_notice`로 기록한다. 받는 사람 배지 DM은 없다. 부여 실패는 기록하고 칭찬·확인 메시지는 그대로다. 카드 `message` 끝에 `🏅 배지: …` 줄. `notifyGrant`·`GrantBadge`는 바꾸지 않았다(기존 테스트 통과). `go test ./server/...` 통과.
- 테스트 도우미: `giveBadges`가 구독 0개를 기본으로 둔다(T018 테스트가 부여 경로까지 가게 되어 필요).

## T020 감사 카드와 사본

- RED: `TestSendPrivateRecognitionAsCards`가 카드 형식·사본 없음으로 실패. 008 `TestSendPrivateRecognition`의 "DM 2개뿐" 단언도 실패.
- GREEN: 받는 사람 DM을 `custom_rr_recognition` 카드(받는 사람 언어, `private_card` 기록)로 보내고, 보낸 사람 봇 DM에 사본(보낸 사람 언어, 받는 사람 표시 이름에 `님`, `@` 없음, `sender_copy` 기록)을 보낸다. 008 확인 임시 메시지는 그대로이고 채널 게시물·답글은 없다. ko·en `badges.server.rr.dm.private_copy`·`badges.server.rr.name`. `go test ./server/...` 통과.
- 008 테스트 조정(명세 변경 반영): `TestSendPrivateRecognition`의 게시물 수 2 → 3(사본, FR-021). `TestSendPrivateRecognitionPartialNotify`는 DM 채널 목을 받는 사람별로 다시 두므로 보낸 사람 DM 채널을 더했다. 단언 내용은 그대로다.

## T021 감사 메시지의 수정·취소·이벤트

- RED: `TestEditThankYouMessage`가 고친 게시물 없음으로 실패. 취소(`TestCancelThankYouMessage`)와 숨김·권한(`TestThankYouMessageIsHiddenFromOthers`)은 T007·T010·T014 구현으로 이미 통과했다(기록된 게시물을 모두 지우는 취소, 사용자별 이벤트, 보임 판정).
- GREEN: `refreshRecognitionPosts`가 공개 칭찬은 카드 게시물을, 감사 메시지는 받는 사람 카드마다(그 사람 언어)와 보낸 사람 사본(보낸 사람 언어)을 다시 만든다. 가치·원본 링크 조립을 `recognitionValues`·`sourceLink`로 묶었다. 이벤트는 3건(보낸 사람·받는 사람마다). `go test ./server/...` 통과.

## T022 감사 카드 표시

- 실행 순서 기록: 받은 감사·보낸 사람 사본 머리줄과 `rr.card.headline_private_*` 키는 T011에서, 감사 카드의 함께 칭찬 숨김은 T012에서 이미 테스트와 함께 만들었다. 그래서 이 태스크의 새 테스트는 처음부터 통과했고 RED를 보지 못했다.
- 대신 변이 검사로 테스트가 회귀를 잡는지 확인했다: `cosign_button.tsx`의 감사 메시지 분기를 지우면 새 테스트(`thank-you cards › have no cosign…`)가 실패한다. 처음 쓴 테스트는 동참 수 0이라 이 분기 없이도 통과했으므로 동참 수를 2로 바꿔 분기를 직접 겨누게 했다. 원복 뒤 웹앱 카드 테스트 24건 통과.
- 코드 변경 없음(테스트만).

## T023 수정 허용 표와 `MessageWillBeUpdated`

- RED: `server/recognition_card_hooks_test.go`가 `MessageWillBeUpdated` 미정의로 컴파일 실패.
- GREEN: `server/recognition_card_hooks.go`의 수정 허용 표(게시물 ID → 바꿀 글, 프로세스 메모리)와 `recognitionMessageWillBeUpdated`. 카드 형식이 아닌 게시물, 글·형식·`rr_recognition_id`가 그대로인 수정(고정 등), 허용 표의 글과 같은 수정만 통과하고 나머지는 서버 기본 언어 `badges.server.rr.post.edit_refused`로 거절한다. `editPostMessage`가 `UpdatePost` 직전에 표에 넣고 끝나면 뺀다(T015·T021의 카드 수정, T009의 DM 수정이 모두 이 길). `server/plugin.go`에는 위임 메서드와 import 1줄. `go test ./server/...` 통과.
- 문서 정합: research.md R3의 "거절 이유는 수정한 사람의 언어"를 contracts/command.md·tasks.md와 같은 "서버 기본 언어"로 고쳤다(훅이 수정한 사람을 알 수 없음).

## T024 `MessageHasBeenDeleted`

- RED: 새 테스트 4개가 `MessageHasBeenDeleted` 미정의로 컴파일 실패.
- GREEN: `recognitionMessageHasBeenDeleted`. `rr_recognition_id`가 없으면 무시하고, 있으면 칭찬별 뮤텍스 안에서 처리한다. 칭찬이 이미 없으면 무동작(취소가 부른 삭제). 공개 칭찬의 카드(`post_id`와 같음)가 15분 안에 지워지면 취소하되 지워진 카드는 건너뛰고, 15분 뒤면 `post_missing_at`을 채우고 기록 행만 지운다(다른 게시물·배지는 남김). 그 밖의 연결 게시물은 기록 행만 지운다. 취소 핵심은 `takeBackRecognition(r, goneID)`로 묶어 API와 훅이 함께 쓴다. `server/plugin.go`에는 위임 메서드. `go test ./server/...` 통과.

## T025 i18n 키 일치와 사용 검사

- 기존 키 일치 테스트: `go test ./server/i18n/`(카탈로그 ko·en 일치) 통과, 웹앱 `recognition_admin/i18n.test.ts` 통과.
- 추가 점검(일회성 스크립트, 저장소에 두지 않음): 서버 ko·en 차이 0, 웹앱 ko·en 차이 0, 서버 코드가 쓰는 `badges.server.*` 키 중 카탈로그에 없는 것 0, 웹앱 코드가 쓰는 `rr.*` 메시지 키 중 없는 것 0(`rr.internal`은 오류 ID라 해당 없음), `contracts/ui.md`의 `rr.card.*` 키가 모두 있고 쓰이지 않는 `rr.card.*` 키 0.
- 빠진 키가 없어 코드 변경 없음.

## T026 배지를 붙인 칭찬의 취소

- 실행 순서 기록: 취소 로직(T014·T024의 `takeBackRecognition`, 저장소 `CancelRecognition`)은 처음부터 `recognition_id`와 기록 표 기준이라 배지 경우를 이미 처리했다. 그래서 새 테스트는 처음부터 통과했고 RED를 보지 못했다(T022와 같은 경우).
- 새 테스트:
  - `server/recognition_card_test.go`의 `TestCancelRecognitionWithBadge`: 배지 칭찬을 보낸 뒤 취소하면 구독 알림 2건(`badge_notice`)과 카드가 지워지고, 다른 경로로 받은 같은 배지 보유는 남는다. 메모리 저장소의 `CancelRecognition`도 SQL처럼 이 칭찬의 배지 지급만 지우게 맞췄다.
  - `server/sqlstore/recognition_card_store_test.go`의 `TestCancelRecognitionAfterItsBadgeWasTakenBack`: 배지 화면에서 먼저 회수된 칭찬도 취소가 성공한다.
  - 다른 경로로 받은 배지가 남는 저장소 경우는 기존 `TestCancelRecognitionTakesBackItsBadgesOnly`가 맡는다.
- 변이 검사:
  - `takeBackRecognition`이 `badge_notice`를 건너뛰게 바꾸면 `TestCancelRecognitionWithBadge`가 실패한다.
  - 지운 보유가 0건일 때 `CancelRecognition`이 오류를 내게 바꾸면 `TestCancelRecognitionAfterItsBadgeWasTakenBack`이 실패한다.
  - 원복 뒤 `go test ./server/...`(DB 포함) 전체 통과.
- 제품 코드 변경 없음(테스트만).

## T027 품질 게이트 (2026-12-10)

테스트 DB는 T001과 같은 임시 PostgreSQL 15 컨테이너. DSN은 실행 시점 환경 변수로만 넘겼다.

| 명령 | 종료 코드 | 결과 | 기준선(T001) 대비 |
|---|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 출력 없음 | 같음 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues | 같음(아래 수정 뒤) |
| `make test` (DB 연결, `BADGES_TEST_REQUIRE_DB=true`) | 0 | Go `--- PASS` 292, `--- SKIP` 0, `--- FAIL` 0. jest 18 suites, 96 tests 통과 | PASS 220→292, jest 64→96, 새 실패 0 |
| `make dist` | 0 | 배포판 생성 | 같음 |

- 첫 `make check-style`은 golangci-lint misspell 6건(주석·로그의 영국식 `cancelled`·`cancelling`)으로 실패했다. 테스트 주석 2건을 포함해 Go 코드의 철자를 `canceled`·`canceling`으로 고친 뒤 전부 통과(커밋 `style(server): use US spelling of canceled`). 사용자에게 보이는 영어 문구(i18n·웹앱)는 lint 대상이 아니고 문구 변경이라 그대로 두었다.
- quickstart 1절: `go test -race -run 'Recognition|Cosign|Ownership' ./server/sqlstore/...` 통과. 항목별 확인은 T002~T004·T014·T026의 저장소 테스트.
- quickstart 2절: `go test -race ./server/...` 통과. 항목별 확인은 T005~T026 기록.
- quickstart 3절: `make check-style`의 웹앱 lint·타입과 `make test`의 jest로 확인. i18n 일치는 T025.
- quickstart 4절: 위 표.
- quickstart 5절(로컬 서버 종단 확인)은 T029에서 한다.

## T028 독립 코드 리뷰

- 방법: requesting-code-review로 독립 리뷰 서브에이전트(general-purpose)에 `93dde16..59b93fe` diff, spec·plan(리뷰 중점)·research·data-model·contracts를 주었다. 리뷰어는 이 세션 기록을 받지 않았다. 판정은 "With fixes"(Critical 0, Important 2, Minor 9).
- 리뷰가 확인한 점: SC-006(감사 메시지 내용이 상태 API·이벤트로 제3자에게 가지 않음), 취소 순서(R7)와 다른 경로 배지 보존, 삭제 훅이 호스트에서 비동기라 교착이 없음, 수정 허용 표의 범위, ID 재검사, FR-027·원본 소유 파일·배포된 마이그레이션 규칙 준수.
- receiving-code-review로 지적마다 코드를 확인한 뒤 처리했다.

| 지적 | 판단 | 처리 |
|---|---|---|
| I1 보내기가 칭찬 뮤텍스 밖에서 돌아, 보내는 중 취소·삭제 훅이 배지·게시물을 남길 수 있음(SC-004) | 맞음. 카드가 보인 뒤에도 배지·알림·DM을 잠금 없이 만든다 | 저장 직후 잠그고 마지막 게시물까지 쥔다. 잠금 실패 시 되돌리고 `post_failed`. RED: `TestSendRecognitionHoldsItsLock`(첫 줄이 게시물), `TestSendRecognitionWhenItCannotLock`(issue nil) |
| I2 삭제 훅이 뮤텍스를 기다린 뒤 시각으로 15분을 판정하고, 잠금 실패 시 아무것도 하지 않음 | 맞음 | 잠그기 전 시각으로 판정. 잠금 실패 시 공개 카드면 `post_missing_at`을 채우고 오류 기록. RED: `TestHostDeletesCardJustBeforeTheWindowCloses`(칭찬이 남음), `TestHostDeletesCardWhenItCannotLock`(`post_missing_at` nil) |
| M1 `--edit`이 지금 보는 팀으로 보낸 사람 검사를 먼저 함 | 맞음. 봇 DM의 사본에서 다른 팀을 보고 있으면 수정을 못 연다 | `--edit` 분기를 팀 검사 앞으로 옮김(수정 가능 여부는 칭찬 기준 `checkEditable`). RED: `TestEditCommandFromAnotherTeam` |
| M2 보낸 직후 카드가 상태를 못 읽으면 다시 읽지 않음 | 맞음(게시물 생성과 `post_id` 연결 사이) | 보내기 끝에 `rr_recognition_changed` 발행. I1 테스트가 이벤트를 확인 |
| M5 경로 ID를 검사하지 않고 뮤텍스 키를 만듦 | 맞음 | `lockRecognition`이 잘못된 ID를 숨김(404)으로 돌려줌. RED: `TestRecognitionRoutesRefuseMalformedIDs`(잠금 키 생성) |
| M3 알림·함께 칭찬·배지 알림 DM에 `rr_recognition_id` 없음 | 맞음. 영향 작음 | 고치지 않고 research R4에 알려진 한계로 기록 |
| M4 수정 훅이 `props` 추가를 막지 않음 | 맞음. 주인만 가능, 글 불변 | 고치지 않고 research R3에 알려진 한계로 기록 |
| M6 취소 성공 뒤 카드 게시물이 남으면 확인 줄이 멈춤 | 맞음. 게시물 삭제 실패(FR-014)에서만 | 고치지 않음. 칭찬은 취소되었고 게시물은 기록된 오류로 남는다 |
| M7 손님이 된 동참자가 거두지 못함 | 맞음. 드문 경우 | 고치지 않음. 기존 동참 권한 규칙(FR-006)을 그대로 따름 |
| M8 카드에 날짜 없이 시각만 | FR-001은 "보낸 시각" | 고치지 않음. 호스트 게시물 머리줄에 날짜 구분선이 있다. T029 브라우저 확인에서 다시 본다 |
| M9 테스트 공백 | I1·I2 테스트로 메움 | 웹앱 취소 성공 뒤 게시물 잔존 테스트는 M6과 함께 미처리 |

- "Declined to judge" 목록(FR-024 관리자 삭제 취소, FR-023 시스템 관리자 수정 불가, 008 칭찬의 부분 정리, 중복 가능 배지 규칙, 퍼머링크 비멤버의 실시간 갱신, 멈춤 조건과 SC 종단 확인, T030 시각 검토)은 spec·기존 결정과 같아 그대로 둔다. 멈춤 조건과 SC 종단 확인은 T029, 시각·접근성 검토는 T030에서 한다.
- 수정 커밋: `fix(server): lock recognitions while sending and judge card deletions by their time`.
- 테스트 보조 변경: `setupFlow`가 잠금·게시물·이벤트 순서를 `trace`에 기록하고, 잠금 실패를 흉내 내려고 `recognitionLockWait`를 상수에서 변수로 바꿨다. 기존 `TestPublishRecognitionChanged`는 기본 이벤트 모의를 지우고 자기 모의를 쓰게 고쳤다.
- 확인: `go test -race ./server/...`(DB 포함) 통과, golangci-lint 0 issues.

## T030 web-design-guidelines 검토

- 스킬: web-design-guidelines(프로젝트 사본 `.claude/skills/web-design-guidelines`, 고정 판 규칙). 대상: `webapp/src/components/recognition_card/`(card_view·cosign_button·cancel_confirm·recognition_card·register·scss), `webapp/src/components/utils/emoji.tsx`, `utils/badge_image.tsx`.
- 고친 것(테스트부터):
  - 카드 오류 줄(함께 칭찬 실패, 취소 실패)이 화면 낭독기에 알려지지 않았다. `role='alert'`를 붙였다. RED: `announces a failed cosign`, `says why it could not cancel`가 `[role="alert"]`를 찾지 못해 실패.
  - 함께 칭찬·수정·취소·유지 버튼과 원본 링크에 키보드 포커스 표시가 없었다. 관리 화면과 같은 `:focus-visible` 외곽선(DESIGN.md §8)을 더했다. CSS라 jest로 확인할 수 없어 T029 브라우저에서 확인한다.
  - 커밋: `fix(webapp): announce card errors and show keyboard focus on card controls`. jest 97 tests, tsc, eslint 통과.
- 통과: 동작은 모두 `<button>`, 아이콘 `aria-hidden`, 함께 칭찬 `aria-pressed`, 취소는 확인 줄과 Esc, `prefers-reduced-motion` 준수와 `transition: all` 없음, 시각은 `Intl`(`formatTime`), 메시지 `overflow-wrap`, 원본은 `<a href>`.
- 기록만 한 것:
  - 취소 요청 중 진행 표시가 없다(중복 요청은 막음).
  - 값 칩은 높이가 고정이라 아주 긴 이름이 넘칠 수 있다(가치 이름은 길이 제한이 있음).
  - `badge_image.tsx`의 `<img>`에 `alt`가 없다. 원본 소유 파일의 기존 문제이고, 카드에서는 화면 낭독기용 "배지" 라벨과 배지 이름이 함께 읽힌다.
- 미검증: 실제 화면의 포커스 표시, 밝은·어두운 테마 대비, 좁은 화면 줄바꿈은 T029 브라우저 확인에서 본다.

## T029 로컬 12.2 서버 확인 (quickstart 5)

- 빌드: 커밋 `1766b00`(T028·T030 수정 포함)의 `make dist` 번들을 로컬 모드 소켓으로 올려 `com.okrbest.badges` 0.3.0 활성 확인. 아래 머리줄 아이콘 수정 뒤 `7921f41` 상당 번들로 다시 올려 L1과 좁은 화면을 다시 확인했다. 서버 기본 언어 `ko`, 축소 스레드 `always_on`.
- 시험 데이터: 새 초대 전용 팀 `rr9*`, 계정 10개(관리자·보낸 사람·받는 사람 둘(한 명 영어, 한 명 칭찬 채널 비멤버)·동참자 다섯·채널 비멤버), 회사 가치 2개, 조직 칭찬 채널, 구독 채널, 배지 유형(모두 부여 가능)·중복 불가 배지·구독. 비밀번호는 실행 중 무작위로 만들고 저장소 밖 임시 파일에만 두었다가 지웠다.
- 방법: 서버 쪽은 호스트 API(실제 사용자 세션, 다이얼로그 제출 포함)로, 화면 쪽은 브라우저 자동 확인(Playwright, 헤드리스 Chromium, 1280×900·380×800)으로 했다. 스크립트는 저장소 밖 일회용이다.

| 확인 | 결과 | SC·FR |
|---|---|---|
| 공개 칭찬이 `custom_rr_recognition` 카드로 올라가고 멘션·가치·배지 줄이 있다. 채널 멤버 받는 사람의 멘션 수가 는다(R2 멈춤 조건 해당 없음) | 통과 | FR-001, R2 |
| 비멤버 받는 사람 알림 DM 1건(영어 계정은 영어), 멤버 받는 사람 DM 0, 배지 부여 DM 0 | 통과 | FR-011, SC-007, SC-008 |
| 두 받는 사람이 배지를 갖고, 구독 채널에 받는 사람마다 알림 1건, 원본 스레드 답글 1건 | 통과 | SC-007, FR-013 |
| 상태 API: 받는 사람 200, 채널 비멤버 404, 받는 사람은 동참 불가 | 통과 | FR-005, FR-006 |
| **정정(2026-12-10, 010)**: 위 행의 "채널 비멤버 404"는 잘못된 기대였다. 시험한 비멤버는 같은 팀 멤버였고, 이 spec의 엣지 케이스와 FR-005·FR-006은 공개 채널을 팀 멤버가 들어가지 않아도 보고 함께 칭찬할 수 있다고 정했다. 판정이 `read_channel`만 보아 채널 멤버만 통과한 결함이다. 010 커밋 `fix(server): let team members read recognitions of public channels they have not joined`에서 고쳤고, 결과는 `specs/010-recognition-panel/verification.md`에 있다 | 기대 오류 | FR-005, FR-006 |
| 다섯 명 동참 뒤 받는 사람마다 함께 칭찬 DM 1건(수정됨, 마지막 동참자 이름), 봇 DM 안 읽은 메시지 1, 카드 `edit_at` 0, 전원 거두면 DM 삭제 | 통과 | SC-001, SC-002 |
| 한 브라우저의 동참이 다른 브라우저 카드에 반영: 147~193ms | 통과 | SC-003 |
| 동참 뒤 카드에 "수정됨" 표시 없음, 눌린 버튼 `aria-pressed=true` | 통과 | SC-002 |
| 수정 다이얼로그 제출 → 카드 글 변경·`edit_at` 있음, 상태 API 반영. 다른 사람 수정 거절 | 통과 | FR-012, FR-009 |
| 보낸 사람의 카드 기본 수정 거절(400), 받는 사람의 고정은 동작 | 통과 | FR-023, R3 |
| 받는 사람 취소 403, 보낸 사람 취소 204 → 카드·원본 답글·알림 DM·구독 알림·배지 모두 사라지고 상태 API 404, 원본 메시지는 남음 | 통과 | SC-004, FR-010 |
| 감사 메시지: 받는 사람마다 카드, 보낸 사람 사본, 영어 계정 카드 영어, 채널 게시물 0, 제3자 상태 API 404, 동참 불가, 수정이 모든 카드에 반영, 취소로 카드·사본 삭제 | 통과 | SC-006, US4 |
| 15분 안 카드 기본 삭제(관리자) → 취소 | 통과 | FR-024 |
| 15분 뒤: 보낸 사람 화면에 수정·취소 없음, 취소 API 409, 카드 기본 삭제 → 숨김(상태 API 404) | 통과 | FR-009, FR-024 |
| 기존 `/badges` 부여: 받은 사람 DM 1, 구독 채널 알림 1, 배지 보유 | 통과 | SC-009 |
| 영어 계정 카드 문구("Cosign") | 통과 | SC-008 |
| 키보드 포커스 표시(`:focus-visible` 2px 외곽선), 취소 확인 줄의 첫 포커스 "그대로 두기", Esc로 유지하고 포커스가 "취소"로 돌아옴 | 통과 | T030 |
| 수정 다이얼로그에 메시지와 가치 두 개가 미리 채워짐(멈춤 조건 해당 없음) | 통과 | R10 |
| 380px 너비에서 카드가 넘치지 않음 | 통과 | T030 |

- 결과: API 41/41, 브라우저 12/12, 15분 뒤 3/3 통과.
- 실행 중 스크립트 문제(로컬 모드에 DM·게시물·사용자 수정 API가 없음, 로그인 쿠키에 `X-Requested-With` 필요, 착륙 페이지, 호스트가 Tab 포커스를 게시물 사이로 옮김, 다중 선택 칩 선택자)는 제품 결함이 아니라 스크립트를 고쳐 다시 실행했다. 첫 설정 실행은 배지 이름이 20바이트를 넘어 중간에 멈췄고, 그때 만든 데이터도 정리에 포함했다.
- 찾은 결함 1건: 좁은 화면에서 머리줄이 두 줄이 되면 별 아이콘이 세로 가운데에 놓였다. 첫 줄에 맞추도록 고쳤다(`fix(webapp): keep the card star on the first line of a wrapped headline`). CSS라 jest로 확인할 수 없고, 다시 올린 번들의 스크린숏으로 확인했다.
- 관찰(호스트 동작): 수정 다이얼로그의 가치 칩은 `:fire: 주도성`처럼 이모지 이름이 글자로 보인다(호스트 다이얼로그가 이모지를 그리지 않음. 008 보내기 다이얼로그와 같다). 플러그인이 만든 게시물의 `from_plugin`은 호스트가 문자열 `"true"`로 저장한다.
- 미검증: SC-010(모바일 앱, 기기 없음), 어두운 테마 대비, 사람 손으로 잰 시간, 실제 데스크톱·푸시 알림 표시, 게스트 시나리오(로컬 서버 게스트 라이선스 없음, 단위 테스트로만 확인).
- 정리: 시험 팀 2개(첫 실행 포함)·계정 20개를 영구 삭제하고, 시험 배지·배지 유형 2개·구독을 지웠다. 팀 삭제는 플러그인 표의 그 팀 행(회사 가치·칭찬 설정·15분 뒤 숨긴 칭찬 1건)을 지우지 않는다. 운영 데이터와 섞이지 않는 로컬 시험 행이며 남겨 둔다.

## T031 수렴 검사(speckit-converge)

- 범위: spec FR-001~027, SC-001~010, 사용자 이야기 US1~US5의 수용 시나리오, plan 결정(R1~R12, 원본 소유 파일 규칙, 멈춤 조건), constitution 원칙을 코드·테스트·T029 기록과 대조했다. 확장 훅 `before_converge`·`after_converge`는 등록되지 않았다.
- 결과: 남은 일 0건(missing 0, partial 0, contradicts 0). tasks.md에 Convergence 단계를 더하지 않았다.
- 계획에 없던 추가 2건은 T028 리뷰로 생긴 것이고 research R5·R4에 반영했다: 보내기 중 칭찬 뮤텍스(SC-004 보호), 보내기 끝의 `rr_recognition_changed` 발행(FR-003·FR-004 보호).
- 알려진 한계(고치지 않기로 한 리뷰 Minor)는 T028 절과 research R3·R4에 있다.

| SC | 결과 | 근거 |
|---|---|---|
| SC-001 다섯 명 동참에 알림 1건 | 충족 | 서버 테스트(T009·T010 `syncCosignNotices`), T029 B1~B3 |
| SC-002 동참·거두기에 "(수정됨)" 없음 | 충족 | T010 테스트(카드 미수정), T029 B4·B7·W6 |
| SC-003 다른 화면 3초 안 갱신 | 충족 | T029 W3(147~193ms) |
| SC-004 취소 뒤 흔적 0 | 충족 | T014·T024·T026 테스트, T028 보내기 잠금, T029 D1~D7·E7·F1 |
| SC-005 권한 시험 | 충족 | `recognition_card_test.go` 권한 표(게스트·보낸 사람·받는 사람·채널 못 읽는 사람·게시물 없음·숨김), T015·T021 수정 거절, T029 A10·A11·C6·D0·L2 |
| SC-006 감사 메시지 내용 비노출 | 충족 | 상태 API·이벤트 테스트(T007·T009), T028 리뷰 확인, T029 E4·E5 |
| SC-007 배지 지급·부여 DM 0 | 충족 | T018·T019 테스트, T029 A5·A6·A7 |
| SC-008 언어 | 충족 | T025 키 일치, T029 A4·E2·W5(영어), 한국어 화면 |
| SC-009 기존 배지·008 회귀 | 충족 | T027 `make test` 전체 통과(008 테스트 포함), T029 G1 |
| SC-010 모바일 | 미검증으로 기록 | 기기 없음(T029). 게시물 글은 008 형식에 배지 줄을 더한 것으로 서버 테스트가 확인 |
