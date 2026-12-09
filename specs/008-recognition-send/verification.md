# Verification: 칭찬 보내기

로컬 서버 주소·소켓·계정·DSN은 기록하지 않는다. 명령은 worktree `.worktrees/008-recognition-send`의 저장소 루트에서 실행했다.

## 실행 방식

- 분류: 전체 결합 흐름(새 데이터·명령·다이얼로그·웹앱 진입점).
- 격리: using-git-worktrees. 메인 체크아웃은 `master`, 구현은 `.worktrees/008-recognition-send`(브랜치 `008-recognition-send`).
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다(plan 결정). 서브에이전트 구현 위임은 쓰지 않는다.
- TDD: test-driven-development. 태스크별 RED 결과를 아래에 적는다.
- 리뷰: 마지막에 requesting-code-review로 독립 리뷰 서브에이전트를 쓴다(T021).
- UI 스킬: 새 화면이 없어 frontend-design은 쓰지 않는다(plan). web-design-guidelines는 T020에서 쓴다. Cursor용 UI 스킬은 사용자 결정으로 설치하지 않았다.

## T001 기준선 (2026-12-09, 커밋 `be35732`)

환경: Go 1.26.10 toolchain, Node 24.11.1, golangci-lint 2.15.0, PostgreSQL 15 컨테이너(`BADGES_TEST_REQUIRE_DB=true`).

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues. golangci-lint는 Go bin 경로를 `PATH`에 더해 실행 |
| `make test` | 0 | Go `--- PASS` 94, `--- SKIP` 0. jest 9 suites, 56 tests 통과 |
| `make dist` | 0 | 배포판 생성 |

## T019 품질 게이트 (2026-12-09, 커밋 `ec5f9ee`)

| 명령 | 종료 코드 | 결과 (기준선 대비) |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test` (DB 연결) | 0 | Go `--- PASS` 215(하위 테스트 포함, 기준선 94), `--- SKIP` 0, `--- FAIL` 0. jest 12 suites, 64 tests 통과(기준선 9·56) |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` 생성. 경고는 기존 Sass `legacy-js-api` 사용 중단 경고뿐 |

새 실패 0 (SC-007).

## T020 UI 검토 (web-design-guidelines, 프로젝트 사본 `references/command.md` 고정판)

범위: `webapp/src/components/recognition_send/`(`profile_button.tsx`, `post_menu.ts`, `commands.ts`, `register.tsx`).

| 파일 | 결과 |
|---|---|
| `profile_button.tsx` | 통과. `<button type="button">`, 아이콘 `aria-hidden="true"`, 접근 이름 "{name}님 칭찬하기"가 보이는 글자 "칭찬하기"를 포함(label-in-name). 포커스·호버는 호스트 `btn` 클래스가 맡고 자체 CSS 없음 |
| `post_menu.ts`·`commands.ts`·`register.tsx` | 해당 없음(마크업 없음, 메뉴 항목은 호스트가 그림) |

지적 0건. 범위 밖 관찰: 서버 다이얼로그 자리표시 문구("이름으로 찾기" 등)는 지침의 "자리표시는 `…`로 끝냄"과 다르지만 호스트 다이얼로그 문구이고 contracts에 정한 문구라 그대로 둔다. 브라우저 확인은 T022에서 한다(이 검토로는 미검증).

## T021 독립 코드 리뷰 (서브에이전트, 범위 `ea5ef21..5b01a99`)

결과: Critical 0, Important 2, Minor 9. 판정 1~16에는 모두 동의. 판정 "With fixes".

| 지적 | 처리 |
|---|---|
| I1 원본 채널에 쓸 권한(`create_post`)을 보지 않고 보낸 사람 명의 답글을 단다 | 고침. `TestRecognizeMessageSkipsReplyWhereSenderCannotPost` RED→GREEN |
| I2 같은 채널·DM·그룹에서 답글이 받는 사람에게 알림을 한 번 더 만든다(SC-002) | 고침(판정 17). `TestRecognizeMessageInItsOwnChannelHasNoThreadReply`, `TestRecognizeDirectMessageHasNoThreadReply` RED→GREEN |
| M3 `/Kudos`처럼 대소문자가 다르면 `/badges` 처리기로 넘어가 `/Kudos grant`가 배지 지급으로 실행됨 | 고침(실제 오동작이라 이번에 처리). `TestRecognitionTriggerIgnoresCase` RED→GREEN |
| M4 `--posted …`가 원본 플래그로 읽힘 | 고침. `TestRecognizeMessageFlagMustBeItsOwnWord` RED→GREEN |
| M6 영어 감사 DM "(only you can see it)"이 여러 명일 때 틀림 | 고침: "(only its recipients can see it)" |
| M5 가치 목록 조회 실패가 "쓸 수 없는 가치"로 보임 | 미룸(드묾, 저장소 오류 로그는 남음) |
| M7 스레드(RHS)에서 시작해도 확인 메시지가 가운데 채널에 보임 | 미룸 |
| M8 웹앱 명령 실행 실패가 콘솔에만 남음 | 미룸(T022에서 미리보기 채널 동작 확인) |
| M9 다른 팀 검색 결과·가입 안 한 공개 채널 미리보기에서 메뉴가 보이지만 서버가 거절함 | 미룸(서버가 이유를 알림) |
| M10 웹훅 게시물은 웹훅 만든 사람이 받는 사람으로 채워짐 | 미룸 |
| M11 저장 뒤 게시 전에 서버가 죽으면 `post_id` 없는 공개 칭찬이 남음 | 미룸. 009·010은 `post_id` 없는 공개 칭찬을 무시해야 함(HANDOFF에 넘김) |

고친 뒤 `go test ./...`(DB) 통과, golangci-lint 0 issues (커밋 `6eea99f`).

## T022 로컬 12.2 서버 확인 (quickstart 5, 커밋 `3f92269` 빌드)

`make dist` 번들을 로컬 모드 소켓으로 로컬 서버에 올려 `active`(0.3.0) 확인. 서버 기본 언어 `ko`, 축소 스레드 `always_on`. 새 비공개 시험 팀 `rr8test*`(다른 팀 `rr8other*`)과 계정 `rr8*`(관리자·보낸 사람·받는 사람 둘·셋째·영어·다른 팀)을 만들고 회사 가치 4개(하나는 이름에 공백), 조직 칭찬 채널을 두었다. 서버 쪽은 호스트 API(명령 실행·다이얼로그 제출, 실제 사용자 세션)로, 화면 쪽은 브라우저 자동 확인(Playwright, 헤드리스 Chromium, 1280×900)으로 했다. 스크립트는 저장소 밖 일회용이다.

| 단계 | 결과 |
|---|---|
| 1 자동완성 | `/칭`→`칭찬`, `/ku`→`kudos`, `/bad`→`badges` |
| 2 메시지 메뉴 | 호스트 12.2에서 플러그인 메시지 메뉴는 "메시지 작업" 메뉴(`actions_menu`)에 "칭찬하기"로 보인다(점 세 개 메뉴가 아님). 다이얼로그에 작성자가 받는 사람으로, 안내에 원본 인용. 자동화 기준 메뉴 클릭→다이얼로그 855ms, 보내기 완료 968ms(SC-001 10초 이내, 입력은 자동화). 사람이 직접 잰 시간은 없다 |
| 3 공개 칭찬 | 조직 칭찬 채널에 보낸 사람 명의 게시물(멘션·가치·원본 링크), 원본 스레드 답글 1개(`@` 없음, 칭찬 게시물 링크), 보낸 사람 확인 임시 메시지 |
| 4 알림 | 채널 멤버 받는 사람 DM 0, 비멤버 받는 사람 DM 1(SC-002). 원본 작성자(받는 사람)는 축소 스레드에서 원본 스레드를 팔로우하고 답글로 안 읽은 답글 1·안 읽은 멘션 0이 된다. 데스크톱·모바일 알림이 실제로 뜨는지는 사용자의 스레드 답글 알림 설정에 따르며 확인하지 않았다(아래 남은 질문) |
| 5 조직 칭찬 채널 없음 | 비공개 채널에서 보낸 칭찬이 그 채널에 올라가고, 비멤버 받는 사람 DM에 "그 채널에 들어가야 게시물을 볼 수 있어요" |
| 6 보낸 사람 비멤버 | 보낼 때 조직 칭찬 채널에 들어가고 게시물이 올라감 |
| 7 감사 메시지 | 받는 사람마다 DM 1, 다른 받는 사람 이름 없음, 채널 게시물 0, 셋째 계정 검색 결과 0(SC-003) |
| 8 한 줄 명령 | 받는 사람·가치(공백 포함)·메시지 → 바로 게시. 받는 사람만 → 다이얼로그에 받는 사람과 가치 "고객 중심"이 미리 채워짐(멈춤 조건 해당 없음). 잘못된 입력 → 이유 두 줄과 예시 한 줄의 임시 메시지, 저장 0. 다른 팀 사용자 → 저장 0 |
| 9 프로필 팝오버 | 동료 팝오버에 "칭찬하기"(접근 이름 "애나님 칭찬하기"), 누르면 팝오버가 닫히고 그 사람이 채워진 다이얼로그. 자신의 팝오버에는 없음. 자기 메시지의 메뉴에는 보임 |
| 10 칸 오류 | 받는 사람 0·메시지 9자·가치 4개 → 칸별 이유, 11명 → 받는 사람 칸 이유 |
| 11 언어 | 영어 계정: 다이얼로그 오류 영어, 감사 DM 영어, 메뉴 "Recognize". 채널 게시물·스레드 답글은 서버 언어(한국어) |
| 12 DM에서 실행 | 조직 칭찬 채널이 없을 때 DM에 게시 |
| 13 기존 배지 | `/badges` 응답, 팝오버의 뱃지 영역·"뱃지 부여" 그대로 |

- 결과: API 27/27, 브라우저 13/13 통과. 스크립트 문제(시스템 메시지·`since`의 수정 시각 포함, 착륙 페이지, 팝오버를 다이얼로그로 오인)는 제품 결함이 아니라 스크립트를 고쳐 다시 실행했다.
- 미검증: 게스트 시나리오(로컬 서버에 게스트 계정 라이선스가 없어 강등 API가 501. 잠깐 켠 게스트 설정은 원래 값(꺼짐)으로 되돌림. 게스트 거부는 단위 테스트로만 확인), 사람 손 SC-001 시간, 실제 푸시·데스크톱 알림 수.
- 관찰(호스트 동작): 미리 채운 받는 사람은 다이얼로그에서 표시 이름이 아니라 username으로 보인다(동적 선택 칸의 기본값 표시). "올릴 곳" 칸에 필수 표시(*)가 붙는다.
- 로컬 서버에 시험 팀 `rr8test*`·`rr8other*`와 계정 `rr8*`이 남아 있다(설정 중 실패한 두 번의 실행에서 만든 계정 포함). 정리 여부는 T026에서 사용자에게 묻는다.

### 사용자 결정 (2026-12-10)

- 조직 칭찬 채널에 올라갈 때의 원본 스레드 답글은 그대로 단다(FR-013 유지). 축소 스레드에서 원본 작성자에게 안 읽은 답글이 생기는 것을 받아들인다.

## T026 완료 확인과 수렴 검사

- `speckit-converge`(반영 전): FR-001~023, SC-001~008, plan 결정, constitution 원칙을 코드·테스트·T022 기록과 대조했다. 찾은 차이는 1건(contradicts, LOW): 다이얼로그 게시 위치 칸이 필수로 표시돼 contracts/command.md("필수 아니오")와 달랐다. `tasks.md` Phase 9에 T027로 더하고 고쳤다(`TestRecognitionDialogDestination` RED→GREEN, `go test ./...`(DB) 통과, golangci-lint 0 issues). 그 밖의 남은 일 없음. SC-008(모바일)은 미검증 기록으로 충족.
- 미룬 Minor(리뷰 M5·M7·M8·M9·M10·M11)는 T021 절의 표대로 남는다.
- 반영과 정리는 사용자 승인(2026-12-10)에 따라 PR #11 rebase merge 뒤 worktree·로컬 브랜치·시험 DB 컨테이너 `badges-test-pg-008`, 로컬 서버 시험 데이터(`rr8*`, 007의 `rrtest*`·`rr*`)를 지운다.

## T023 모바일 (quickstart 6, SC-008)

미검증. 이 작업 환경에 모바일 앱이나 기기가 없다. 웹앱 진입점(메시지 메뉴·프로필 버튼)은 모바일에 그려지지 않으므로 모바일 경로는 `/칭찬`·`/kudos` 명령과 한 줄 명령이다. 다이얼로그 받는 사람 칸(동적 선택)이 모바일에서 동작하는지, `/칭` 자동완성이 나오는지는 실제 기기에서 확인해야 한다. 동작하지 않으면 한 줄 명령을 모바일 경로로 안내한다.

## 태스크별 TDD 기록

| 태스크 | RED(구현 전) | GREEN |
|---|---|---|
| T002 | `go test ./server/sqlstore/ -run TestRecognitionSendMigration`: `relation "rr_recognitions" does not exist`, `000003_recognitions.down.sql: file does not exist` | 2개 통과. 전체 sqlstore에서 `TestRecognitionMigrationDownAndUp`(000002)이 `cannot drop table rr_values because other objects depend on it`로 실패 → 판정 1 뒤 `go test ./server/sqlstore/` 통과 |
| T003 | `go test ./server/sqlstore/ -run Recognition`: 컴파일 실패(`Recognition`, `RecognitionPublic`, `CreateRecognition` 등 없음) | 5개 테스트(사용 불가 가치 3종 하위 테스트 포함) 통과, `go test -race ./server/...` 통과 |
| T004 | `go test ./server/ -run 'TestCheck\|TestSendIssues'`: 컴파일 실패(`checkSender`, `checkRecipients`, `maxRecipients` 등 없음) | 7개 테스트(하위 테스트 18개) 통과, 카탈로그 테스트 통과, `go test -race ./server/...`·golangci-lint 0 issues |
| T005 | `go test ./server/ -run 'TestRegisterCommands\|TestRecognitionCommand\|TestBadgesCommandIsUnchanged'`: 컴파일 실패(`registerCommands` 없음) | 4개 통과, `go test -race ./server/...`·golangci-lint 0 issues |
| T006 | `go test ./server/ -run Destination`: 컴파일 실패(`chooseDestination`, `destinationOrg` 없음) | 5개 테스트(하위 8개) 통과 |
| T007 | `go test ./server/ -run 'TestPublicPostMessage\|TestPublicRecipientDM\|TestSendConfirmation\|TestPermalink'`: 컴파일 실패(`publicConfirmation`, `permalink`, `displayName` 없음) | 4개 통과, 카탈로그 테스트 통과 |
| T008 | `go test ./server/ -run TestSendPublic`: 컴파일 실패(`sendRecognition` 없음) | 9개 통과(합류·합류 실패·게시 실패·연결 실패·되돌림 실패 로그·일부 DM 실패·가치 사용 안 함·쓸 수 없는 채널), `go test -race ./server/...`·golangci-lint 0 issues |
| T009 | `go test ./server/ -run TestRecognitionDialog`: 컴파일 실패(`recognitionDialog`, `dialogPrefill` 없음) | 5개 통과(호스트 `OpenDialogRequest.IsValid` 포함) |
| T010 | `go test ./server/ -run TestRecipientLookup`: 컴파일 실패(`maxLookupResults` 없음) | 4개 테스트(하위 5개) 통과 |
| T011 | `go test ./server/ -run 'TestRecognitionCommandOpensDialog\|TestRecognitionDialogSubmit\|TestRecognitionDialogCancel'`: 다이얼로그가 열리지 않음, 제출 경로 404 | 8개 통과, `go test -race ./server/...`·golangci-lint 0 issues |
| T012 | `go test ./server/ -run Private`: 컴파일 실패(`privateRecipientDM`, `privateConfirmation` 없음). 흐름은 자리표시가 `post_failed`를 돌려주던 상태 | 5개 통과, `go test -race ./server/...`·golangci-lint 0 issues |
| T015 | `go test ./server/ -run TestParseOneLine`: 컴파일 실패(`parseOneLine` 없음) | 표 기반 `TestParseOneLine` 통과, golangci-lint 0 issues (커밋 `87ce9a4`) |
| T013 | `go test ./server/ -run TestRecognizeMessage`: 6개 테스트가 `SourcePostID` 없음·원본 검사 없음으로 실패(패닉) | 6개 통과(작성자 채우기·자신과 봇은 비움·읽을 수 없는 원본·공개 제출의 스레드 답글·감사 메시지는 답글 없음·제출 때 재검사), `go test ./...`·golangci-lint 0 issues (커밋 `ab83e37`) |
| T016 | `go test ./server/ -run TestOneLine`: 5개 실패(한 줄을 입력해도 빈 다이얼로그가 열림) | 5개 통과(바로 보내기·받는 사람만이면 다이얼로그·이유 전부와 예시·받을 수 없는 사람·보내기 실패는 예시 없이), `go test ./...`·golangci-lint 0 issues (커밋 `e94730a`) |
| T014 | `npx jest src/components/recognition_send`: `Cannot find module './post_menu'` | 4개 통과 (커밋 `fb3dde2`) |
| T017 | 같은 실행: `Cannot find module './profile_button'` | 3개 통과(그리지 않는 경우·버튼 클래스와 접근 이름·`hide` 뒤 명령 실행) (커밋 `bbace68`) |
| T018 | `npx jest src/components/recognition_send/register`: `Cannot find module './register'` | 1개 통과. 전체 jest 64개 통과, `tsc --noEmit` 0, eslint 0 errors (커밋 `bae938d`) |

## 판정(Ruling)

1. T002: 000003이 `rr_values`를 참조하므로 000002 down 테스트가 실패했다. morph는 역순으로 내리므로 테스트에서 000003 down을 먼저 실행하게 고쳤다. 배포한 000002는 고치지 않는다(constitution II). 틀렸을 때 비용: 테스트 수정 한 줄.
2. T003: tasks는 `server/store.go`의 Store 인터페이스를 고치라고 했지만, 칭찬 저장소 인터페이스는 007에서 포크 소유 파일 `server/recognition_store.go`(`RecognitionStore`)에 있다. 그곳에 메서드를 더해 원본 파일을 건드리지 않았다. 틀렸을 때 비용: 없음(Store가 RecognitionStore를 포함한다).
3. T003: `ErrValueNotUsable`은 어느 가치인지 담는 `*ValueNotUsableError`로 돌려주고 `errors.Is(err, ErrValueNotUsable)`로도 맞는다. 다른 팀·사용 안 함·없는 가치를 모두 이 오류로 다룬다.
4. T004: contracts에 없는 키 `badges.server.rr.send.sender_not_allowed`를 더했다. 보낸 사람이 팀 비멤버·비활성·봇일 때(FR-006)의 안내가 필요했다. 가치 목록 조회 같은 저장소 실패는 `post_failed`("보내지 못했어요. 다시 시도하세요")로 알린다. 틀렸을 때 비용: 문구 하나.
5. T004: 다른 팀·없는 가치는 이름 대신 `?`로 보인다. 정상 다이얼로그로는 생기지 않고(조작된 요청), 다른 팀 가치 이름을 드러내지 않기 위해서다.
6. T005: `OnActivate`의 등록 한 줄을 `registerCommands()`(`server/recognition_send_command.go`)로 바꿨다. 등록을 테스트할 수 있게 하고 원본 파일 변경을 한 줄로 줄였다. 명령 처리기는 이 태스크에서 보낸 사람 검사(게스트·비멤버 안내)까지만 한다.
7. T008: 보낸 사람을 조직 칭찬 채널에 넣지 못했을 때의 안내 키 `badges.server.rr.send.join_failed`를 더했다(research R7의 "이유를 알린다"). `channel_not_writable` 문구는 "이 채널에 쓸 수 없다"여서 맞지 않았다.
8. T008: 보낸 사람 확인은 `sendRecognition` 안에서 `hereChannelID`(시작한 채널)로 보낸다. 실패 안내는 호출한 쪽(다이얼로그·명령)이 보여 준다. 감사 메시지 경로는 T012 전까지 `post_failed`를 돌려주는 자리만 있다.
9. T010: 검색어가 비면 `SearchUsers` 대신 `GetUsersInTeam`으로 팀 멤버를 보여 준다. 빈 검색어에 대한 호스트 `SearchUsers` 동작에 기대지 않기 위해서다. 검색 결과 라벨은 서버의 이름 표시 설정과 관계없이 "별명 또는 이름 (@username)"이다. 아이디가 항상 함께 보이기 때문이다.
10. T011: 다중 선택 값은 웹앱이 문자열 목록으로, 다른 클라이언트가 쉼표로 이은 문자열로 보낼 수 있어 둘 다 받는다. 칸 밖 오류(`error`)는 기존 배지 다이얼로그의 "오류: …" 꾸밈 없이 문구만 보낸다(contracts/command.md 제출 응답). 호스트 필드 `Cancelled`에는 misspell 린트 예외를 달았다.
11. T013: 원본 메시지는 다이얼로그 상태의 채널을 믿지 않고 제출 때 원본을 다시 읽어 그 채널을 "지금 채널"로 쓴다. 다이얼로그 안내 키 `badges.server.rr.dialog.source_intro`와 읽을 수 없음 키 `badges.server.rr.send.source_not_readable`, 답글 키 `badges.server.rr.post.thread_reply`를 더했다. `/kudos --post`(아이디 없음)도 `source_not_readable`이다. 틀렸을 때 비용: 문구 몇 개.
12. T013: 테스트 픽스처 `channelAccess`가 같은 사용자·채널의 `read_channel` 기대까지 지워 원본 검사가 깨졌다. `create_post` 기대만 지우도록 좁혔다. 테스트에서는 이름 표시 설정이 없어 답글에 username이 보인다(실서버는 표시 이름).
13. T016: 한 줄 명령에서 모르는 가치(`#없는가치`)는 `value_not_usable`(이름 포함) 이유로 알린다. 메시지도 모르는 가치도 없으면 읽은 받는 사람·가치로 다이얼로그를 연다(`#가치`만 쓴 경우 포함). 이유는 줄마다 하나씩, 마지막 줄에 `badges.server.rr.send.usage` 예시를 둔다. 입력은 맞았지만 보내기가 실패한 경우(`channel_not_writable`·`post_failed` 등)는 예시 없이 그 이유만 보인다. 틀렸을 때 비용: 안내 문구 형식.
14. T014·T017·T018: 명령 실행은 원본 `actions.ts`의 `clientExecuteCommand`를 고치지 않고 포크 소유 `webapp/src/components/recognition_send/commands.ts`의 `runCommand`(채널 지정 가능)로 따로 뒀다. 등록은 `register.tsx`에 모으고 `index.tsx`에는 import와 호출 한 줄만 더했다. 문구 검사 테스트(`recognition_admin/i18n.test.ts`)가 `recognition_send` 폴더도 읽게 했다. 웹앱 문구 세 키는 T014 커밋에 함께 넣었다.
15. T014: "임시 게시물"은 `failed`이거나 `pending_post_id`가 자기 `id`와 같은 게시물로 정했다. 임시 메시지(`system_ephemeral`)는 시스템 메시지 규칙으로 빠진다.
16. T017: compass 아이콘에 `hand-heart` 계열이 없어 계약의 대안인 `icon-star-outline`을 썼다. 버튼 클래스는 호스트 공용 `Button`의 규칙(`btn btn-{emphasis} btn-{size}`)에 맞춰, 호스트 주 동작("메시지", primary)보다 낮은 `btn btn-tertiary btn-sm`으로 했다. 접근 이름의 이름은 별명 → 성명 → username 순이다. 틀렸을 때 비용: 클래스 하나.
17. T021: FR-013(공개 칭찬이면 원본 스레드에 답글)과 SC-002(받는 사람 알림 최대 1건)가 충돌했다. 같은 채널·DM·그룹에서는 답글이 받는 사람(대개 원본 작성자)에게 알림을 더 만들기 때문이다. SC-002를 따라 그 경우와 보낸 사람이 쓸 수 없는 채널에서는 답글을 달지 않기로 하고 spec FR-013·research R10·quickstart를 고쳤다. 칭찬 게시물의 원본 링크는 그대로다. 틀렸을 때 비용: 그 경우 원본 스레드에서 칭찬으로 가는 길이 하나 줄어듦.
