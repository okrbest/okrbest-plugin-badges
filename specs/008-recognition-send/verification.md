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

## 판정(Ruling)

1. T002: 000003이 `rr_values`를 참조하므로 000002 down 테스트가 실패했다. morph는 역순으로 내리므로 테스트에서 000003 down을 먼저 실행하게 고쳤다. 배포한 000002는 고치지 않는다(constitution II). 틀렸을 때 비용: 테스트 수정 한 줄.
2. T003: tasks는 `server/store.go`의 Store 인터페이스를 고치라고 했지만, 칭찬 저장소 인터페이스는 007에서 포크 소유 파일 `server/recognition_store.go`(`RecognitionStore`)에 있다. 그곳에 메서드를 더해 원본 파일을 건드리지 않았다. 틀렸을 때 비용: 없음(Store가 RecognitionStore를 포함한다).
3. T003: `ErrValueNotUsable`은 어느 가치인지 담는 `*ValueNotUsableError`로 돌려주고 `errors.Is(err, ErrValueNotUsable)`로도 맞는다. 다른 팀·사용 안 함·없는 가치를 모두 이 오류로 다룬다.
4. T004: contracts에 없는 키 `badges.server.rr.send.sender_not_allowed`를 더했다. 보낸 사람이 팀 비멤버·비활성·봇일 때(FR-006)의 안내가 필요했다. 가치 목록 조회 같은 저장소 실패는 `post_failed`("보내지 못했어요. 다시 시도하세요")로 알린다. 틀렸을 때 비용: 문구 하나.
5. T004: 다른 팀·없는 가치는 이름 대신 `?`로 보인다. 정상 다이얼로그로는 생기지 않고(조작된 요청), 다른 팀 가치 이름을 드러내지 않기 위해서다.
6. T005: `OnActivate`의 등록 한 줄을 `registerCommands()`(`server/recognition_send_command.go`)로 바꿨다. 등록을 테스트할 수 있게 하고 원본 파일 변경을 한 줄로 줄였다. 명령 처리기는 이 태스크에서 보낸 사람 검사(게스트·비멤버 안내)까지만 한다.
7. T008: 보낸 사람을 조직 칭찬 채널에 넣지 못했을 때의 안내 키 `badges.server.rr.send.join_failed`를 더했다(research R7의 "이유를 알린다"). `channel_not_writable` 문구는 "이 채널에 쓸 수 없다"여서 맞지 않았다.
8. T008: 보낸 사람 확인은 `sendRecognition` 안에서 `hereChannelID`(시작한 채널)로 보낸다. 실패 안내는 호출한 쪽(다이얼로그·명령)이 보여 준다. 감사 메시지 경로는 T012 전까지 `post_failed`를 돌려주는 자리만 있다.
