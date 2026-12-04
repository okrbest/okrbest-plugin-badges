# Verification: 서버 다국어

## 분류와 실행 방식

- 분류: 전체 결합 흐름(새 i18n 구조, 사용자 문구 계약 변경). brainstorming → specify → clarify(1문항) → plan → tasks → analyze(MEDIUM 3건 반영) → implement
- 시작 커밋: `7e53db1`(`005-server-i18n`, `master` `2e9eedc` 위)
- 격리: `.worktrees/005-server-i18n`(git worktree, `.worktrees`는 무시 대상 확인). `.specify/feature.json`은 worktree에서 다시 만들었다
- 실행 스킬: using-git-worktrees, executing-plans(순차 실행, 같은 파일을 여러 태스크가 고침), test-driven-development. 리뷰·검증·converge·finishing은 해당 단계에서 기록한다
- 테스트 DB: 임시 `postgres:15` 컨테이너(15.19, 로컬 Mattermost가 5432를 써서 다른 포트). 일회용 테스트 계정만 쓰고 실제 서버 DSN은 쓰지 않았다

## T003 기준선(2026-12-04, 커밋 `7e53db1`, Go 1.26.10·Node 24.13.1·golangci-lint 2.15.0)

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `golangci-lint run ./server/...` | 0 | 0 issues |
| `go test -v -race ./server/...`(DB 필수) | 0 | PASS 10, SKIP 0 |
| `npm run lint`·`check-types` | 0 | 통과 |
| `npm test` | 0 | 1 suite, 1 test 통과 |
| `make dist` | 0 | 배포판 생성, 추적 파일 변경 없음 |
| `node .specify/scripts/check-workflow-wiring.mjs` | 0 | 통과 |

0-4 기준선과 같다.

## Phase 2 기록

- T004: `go get github.com/nicksnyder/go-i18n/v2@v2.7.0`. 이미 간접 의존성(v2.6.1, mattermost public 경유)이라 새 모듈은 0개다. `go mod tidy` 뒤 go-i18n v2.7.0·`golang.org/x/text` v0.43.0이 직접 의존성이 되었고 x/text 판은 그대로다. go.sum은 4줄 늘었다
- T005 RED: `go test ./server/i18n/...` → 빌드 실패(`undefined: Translator`, `newFromFS`, `New`). T006 뒤 GREEN(언어 맞추기 7종, 영어 대체, 키 반환, printf, 해석 실패·파일 없음 오류, 임베드 로드)
- T006: `spec-docs/i18n-task.md`에 실제 구조와 B.2·B.3 차이를 기록했다(analyze D1)
- T007 RED: 검사 함수를 빈 구현으로 두고 실행 → 틀린 테스트 데이터 5종(중복 키, 키 누락, 동사 불일치, 빈 문구·`{{`, 코드-카탈로그 양방향)이 모두 FAIL. 구현 뒤 9개 모두 PASS. 명시 인덱스(`%[2]s`)로 어순을 바꾼 한국어와 `%%`는 통과한다. 키 리터럴 수집은 gosec G304를 피하려고 `os.DirFS` + `fs.WalkDir`로 읽는다
- T008 RED: `go test ./server/` → 빌드 실패(`p.i18n`, `serverLocale`, `userLocale` 없음). T009 뒤 GREEN: 서버 기본 언어(ko, 빈 값, nil → en), 사용자 언어(ko, en, 빈 값 → 서버 기본, 조회 실패 → 서버 기본), `localeOf(nil)`
- T010 RED: `not_found_test.go` → 빌드 실패(`ErrBadgeNotFound`·`ErrTypeNotFound` 없음). GREEN: DB(PostgreSQL 15)에서 `GetBadge`·`UpdateBadge`·`GetType`·`UpdateType`의 없는 ID가 `errors.Is`로 구분되고 문구는 그대로. `errMissingBadgeType`은 `AddBadge`의 유형 조회 실패 자리에 넣었다(문구 그대로)
- T011 RED: 빌드 실패(`parseFlags`, `knownErrorText` 없음). T012 뒤 GREEN: pflag 5개 입력(`--nope`, `-x`, `--user`, `-u`, `---bad`)의 영어 결과가 pflag 원문과 같고 한국어는 번역됨, sentinel 4종(Wrap 포함), 그 밖의 오류와 `invalid argument`는 알려진 오류가 아님
- T013: `server/helpers_test.go`(가짜 저장소, 모의 API, 로그 기록). 확인용 테스트 `TestFlowEnvBuilds` 통과
- lint: 이 시점 `unused` 5건(`serverT`·`tForUser`·`userT`·`missingUsername`·`captureEphemeral`)은 US1~US3에서 쓰면서 사라진다. 번역 함수 매개변수 이름은 gocritic `captLocal` 때문에 `tr`로 한다

## Phase 3(US1) 기록

- T014 RED(`go test ./server/ -run 'Command|EditBadgeDialog'`): 영어 결과는 기존 문구와 같고, 한국어는 모두 영어로 나와 실패했다. 사용자 이름 조회 실패는 내부 원문 `__Error: not found__`, 저장소 임의 오류는 `__Error: pq: connection refused__`가 그대로 보였고 로그에 남지 않았다(명세 FR-007·FR-008이 고치려는 현상 재현)
  - 처음 실행에서는 영어도 빈 문자열로 나왔다. 원인은 테스트 쪽이었다: pluginapi `SendEphemeralPost`가 API 반환값으로 원래 Post를 덮어써서, 기록해 둔 포인터 내용이 지워졌다. 호출 시점에 `Post.Clone()`으로 복사하도록 도우미를 고쳤다(제품 코드 결함 아님)
- T016~T020 GREEN: 처리 함수에 `tr i18n.Func`를 넘기고(`commandHandler` 타입), 문구 76개를 키로 옮겼다. `commandError(err.Error())` 자리는 `commandErr(tr, err)`로 바꿔 알려진 오류만 사용자 오류로, 나머지는 `ExecuteCommand`가 로그를 남기고 알 수 없는 오류 문구를 보낸다. `--user` 조회 실패는 `userLookupError`가 원문을 Warn 로그로 남기고 `Error getting user %s.`를 보낸다. `fs.Parse`는 `parseFlags`로 바꿨다. 배지 수정 제목은 `Edit badge`/`뱃지 수정`
- `edit` 인자 누락 안내: 영어는 원본 그대로(`Specify what you want to create.`), 한국어는 "수정할 대상을 지정하세요"로 키를 나눴다. `subscription create` 성공 응답 영어 `Granted`(원본 문구)도 그대로 두고 한국어는 "구독을 추가했습니다"
- 자리 표시 `user-1, user-2, user-3`은 사용자 이름 형식의 예시라 한국어에서도 그대로 둔다(T023에서 SC-001 예외 여부를 다시 본다)
- T015 RED(`go test ./server/ -run 'Dialog|SelectType'`): 한국어 사용자의 빈 필드·허용 목록 조회 실패·알려진 오류·성공 메시지가 모두 영어로 나왔다. 허용 목록 필드 오류는 `Error getting user bob. Error: not found`로 내부 원문이 보였고, 저장소 임의 오류는 `Error: pq: connection refused`로 보이며 로그에 남지 않았다. 유형 선택 다이얼로그가 다시 여는 수정 다이얼로그 테스트는 T016~T020 뒤라 처음부터 통과했다(같은 사용자로 `/badges edit type --type ...`를 실행하는지와 그 결과가 한국어인지 확인하는 회귀 보호로 둔다)
- T021·T022 GREEN: 다이얼로그 처리 함수 10개가 `p.userT(userID)`로 번역 함수를 만든다. `dialogError(w, tr, text, errs)`가 `Error: %s` 감싸기를 키(`badges.server.dialog.common.error`)로 처리한다. `err.Error()`를 그대로 보이던 13곳은 `dialogStoreError`로 바꿔 알려진 오류만 번역해 보이고 나머지는 Error 로그 + 알 수 없는 오류 문구를 보낸다. 허용 목록 사용자 조회 실패 4곳은 `dialogUserLookupError`(Warn 로그 + `Error getting user %s.`). 성공 메시지 7종도 키로 옮겼다. 카탈로그 키 38개 추가. `writeAPIError`와 `ungrantBadge`(JSON API)는 그대로다(FR-014)
  - 사용자 ID가 없는 다이얼로그 요청의 `Not Authorized`는 누구인지 모르므로 서버 기본 언어(`serverT`)로 보낸다
  - 영어 원문 유지 예외: 원본은 뱃지 선택 실패에도 `Cannot get type`, 뱃지 수정 권한 없음에도 `you have no permissions to edit this type`을 썼다. 영어는 그대로 두고 한국어만 뱃지 문구로 키를 나눴다
  - 문구 변경: 회수 다이얼로그의 `invalid grant time: <파싱 오류>`는 `invalid grant time`으로 줄이고 파싱 오류는 Warn 로그로 보낸다. 내부 원문을 보이지 않는 FR-007·FR-008 방침과 같다(사용자가 고른 값이 아니라 다이얼로그가 넣은 값이라 정상 경로에서는 보이지 않는다)
  - 테스트 도우미는 Error 로그의 키·값까지 기록하도록 고쳤다(다이얼로그 쪽은 구조화된 키·값으로 원문을 남긴다)
- T023 남은 영어 리터럴 검토(`command.go`·`api.go`):
  - `writeAPIError`·`http.Error`의 메시지(`Not authorized.`, `Missing grant request on request body`, `user_id is required` 등): JSON·일반 API 응답이라 FR-014에 따라 그대로
  - `fs.StringVar` 설명(`Username to grant to` 등): pflag 사용법 문구로 사용자에게 보이지 않는다
  - `AutoCompleteDesc`·`NewAutocompleteData`·`DisplayName: "Badges Bot"`: US3(T026~T028)에서 서버 기본 언어로 옮긴다
  - 로그 메시지: 관리자용이라 번역 대상이 아니다
  - 자리 표시 `user-1, user-2, user-3`: 사용자 이름 형식의 예시라 그대로 둔다(SC-001의 예외로 기록)
  - `go test -race ./server/...` 통과, `go vet` 0, golangci-lint는 `unused` 1건(`tForUser`, US2에서 사용 예정)

## Phase 4(US2) 기록

- T024 RED(`go test ./server/ -run 'DM|NotifyHere'`): 영어 받는 사람·영어 부여자 조합은 기존 문구와 같아 통과했고, 한국어 받는 사람의 부여·회수 DM 제목·본문·사유 머리말과 한국어 부여자의 채널 권한 없음 안내는 영어로 나와 실패했다
  - 처음 실행은 멈췄다. 테스트의 `CreatePost` 모의가 받은 Post를 그대로 돌려줘 pluginapi `ShallowCopy`가 같은 Post를 자기 자신에게 복사하며 잠금을 두 번 잡았다. 새 Post를 돌려주도록 테스트를 고쳤다(제품 코드 결함 아님)
- T025 GREEN: 부여 DM은 `p.tForUser(granted)`, 회수 DM은 `p.tForUser(revokedUser)`, 채널 권한 없음 임시 안내는 `p.tForUser(granterUser)`로 만든다. 부여자 이름·뱃지 이름·이모지·사유는 인자로 그대로 들어간다. 사유 머리말은 `\nWhy? %s` 키 하나로 합쳐 영어 결과는 원래와 같다. 키 6개 추가. 채널 공지는 US3(T027)에서 서버 기본 언어로 옮긴다
  - `go test -race ./server/...` 통과(sqlstore는 테스트 DB 포함), `go vet` 0, golangci-lint 0건

## Phase 5(US3) 기록

- T026 RED: `getCommand(tr)`·`botProfile(tr)`가 없어 빌드가 실패했다. T028 뒤 등록·봇 테스트가 통과한 상태에서 채널 공지 테스트만 따로 실행하니, 서버 기본 언어가 한국어여도 구독 채널·현재 채널 공지가 영어로 나와 실패했다(부여자·받는 사람은 영어)
- T028 GREEN: `OnActivate`가 `p.serverT()`로 `botProfile`(사용자 이름 `badges` 유지)과 `getCommand`를 만든다. 자동완성 설명·텍스트 인자 설명 19개를 키로 옮겼다. 명령 경로·인자 이름과 하위 명령의 구문 힌트(`--user @username --badge id`, `badge | type` 등)는 입력 형식이라 그대로 두고, 자리 표시 단어인 최상위 힌트 `[command]`만 `[명령]`으로 옮긴다. 원본 최상위 설명 `Available commands: grant`는 영어 그대로, 한국어는 "사용 가능한 명령"
  - 호스트는 활성화할 때마다 기존 봇의 표시 이름·설명을 갱신하므로, 서버 기본 언어를 바꾸고 플러그인을 다시 활성화하면 반영된다. 이미 등록된 명령도 활성화 때 다시 등록된다
- T027 GREEN: 구독·현재 채널 공지(`basePost`)를 `p.serverT()`로 만든다. 사유 머리말은 US2의 `badges.server.notify.reason`을 같이 쓴다
  - `go test -race ./server/...` 통과, `go vet` 0, golangci-lint 0건

## Phase 6(US4) 기록

- T029: `node .specify/scripts/check-ui-skills.mjs` → frontend-design·web-design-guidelines·ui-ux-pro-max가 claude·codex·cursor 모두 missing(9건). 사용자에게 묻고 "프로젝트에 설치 후 진행"을 받아 `npx skills add ... -a <claude-code|codex|cursor> -y`(-g 없음)로 설치했다. 별도 커밋 `f614085`(`.claude/skills`, `.agents/skills`, `skills-lock.json`)
  - 다시 점검: claude·codex는 ok. cursor 3건은 여전히 missing으로 나온다. skills CLI가 cursor용을 프로젝트 `.agents/skills`에 설치하는데 점검 스크립트는 cursor에 대해 `.cursor/skills`·`~/.cursor/skills`·`~/.agents/skills`만 본다. 홈 디렉터리는 바꾸지 않았다
  - 설치한 스킬은 새 세션부터 읽힌다. 이번 세션에서는 web-design-guidelines의 `references/command.md`를 직접 읽고 같은 규칙으로 검토했다. frontend-design(새 화면·재설계 아님)과 ui-ux-pro-max(새 UX 근거 불필요)는 이 변경에 해당하지 않아 쓰지 않았다
- T030 RED(`npx jest src/components/rhs/user_row.test.tsx`): 영어 `Granted by: unknown`은 통과, 한국어는 `부여자: unknown`으로 실패. jest 설정이 i18n JSON 가져오기를 모의 파일로 바꾸므로 테스트는 실제 카탈로그를 `fs`로 읽는다
- T031 GREEN: `UserRow.unknownUser`("unknown"/"알 수 없음") 추가, `user_row.tsx`가 `intl.formatMessage`로 쓴다. jest 2 suites·3 tests 통과, `npm run lint`·`npm run check-types` 오류 0
- T032 web-design-guidelines 검토(범위: `webapp/src/components/rhs/user_row.tsx`):
  - 바뀐 줄(부여자 미확인 문구): 통과. 날짜는 원래 `intl.formatDate`를 쓴다
  - 기존 문제(이번 변경 범위 밖, 기록만): 사용자 이름·회수 링크가 `href` 없는 `<a onClick>`이라 키보드 조작·포커스가 안 된다. 회수는 확인 없이 바로 실행되는 파괴적 동작이다
  - 브라우저 확인: 아직 안 했다(미검증). T039 수동 확인에서 RHS 뱃지 상세의 한국어 표시를 본다

## Phase 7(Polish) 기록

- T033 한국어 문구 검토(`server/i18n/ko.json` 152개, 합니다체·짧게). 웹앱 용어와 대조해 20개를 고쳤다
  - 용어 대조표: 뱃지(badge) · 유형(type) · 부여(grant, 웹앱 `BadgeList.grantBadge` "뱃지 부여") · 회수(ungrant/remove, 웹앱 `UserRow.remove` "회수") · 구독 추가/제거(웹앱 `Menu.addSubscription`·`removeSubscription`) · 사유(reason) · 부여 기록(grant 하나)
  - 고친 것: "수여" → "부여"(자동완성·다이얼로그·알림 11개), 구독 "만들기/삭제" → "추가/제거"(9개), "회수할 수여의" → "회수할 부여 기록의"
  - 예외: 명령어·옵션 이름(`badge`, `type`, `create`, `remove`, `--user` 등)은 입력해야 하는 값이라 영어 그대로. 자리 표시 `user-1, user-2, user-3`은 사용자 이름 형식 예시라 그대로
- T034 영어 불변 확인(SC-004): `master`의 `server/command.go`·`api.go`·`utils.go`·`plugin.go`·`store.go`·`sqlstore/badge_store.go`·`type_store.go`의 문자열 리터럴(따옴표·백틱)을 모아 `server/i18n/en.json` 152개 문구와 대조했다. 142개는 리터럴과 정확히 같다. 나머지 10개:
  - master가 이어 붙여 만들던 문구 3개, 결과가 같음: `Error: %s`(`"Error: " + text`), `Grant badge to @%s`(`"Grant badge to @" + username`), `\nWhy? %s`(`"\nWhy? " + reason`)
  - pflag가 실행 중에 만드는 문구 4개: `flag_*`. 결과가 pflag 원문과 같은지 `TestParseFlagsKeepsPflagTextInEnglish`가 5개 입력으로 확인한다
  - 계약 예외: `Edit badge`(원래 `Create badge`), `Error getting user %s.`(원래 내부 원문 포함). "알 수 없는 오류" 문구는 master에도 있는 리터럴이라 위 142개에 들어 있다
  - 구현 중 추가한 예외 1개: `invalid grant time`(원래 `invalid grant time: <해석 오류>`). 계약 문서에 네 번째 예외로 적었다
- T035 카탈로그 검사 확인(quickstart 1절, 임시 변경 뒤 되돌림): `ko.json`에서 키 하나 삭제 → `TestCatalogsHaveSameKeys` FAIL, `ko.json` 문구의 `%s` 삭제 → `TestCatalogsHaveSameVerbs` FAIL, `utils.go`의 키를 없는 키로 변경 → `TestCodeKeysMatchCatalog` FAIL. 세 파일을 되돌린 뒤 `go test ./server/i18n/...` 통과
- T036: `spec-docs/i18n-task.md` 6.1 서버 체크리스트·6.3 테스트 항목을 실제 한 일로 갱신했다. `spec-docs/recognition/HANDOFF.md`의 0-5를 완료로 바꾸고 예외(매니페스트 문구)와 서버 기본 언어 변경 시 재활성화를 적었다
- T037 품질 게이트(2026-12-04):

| 명령 | 종료 코드 | 결과 | 기준선 대비 |
|---|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 | 같음 |
| `golangci-lint run ./server/...` | 0 | 0 issues | 같음 |
| `go test -count=1 -v -race ./server/...`(DB 필수) | 0 | PASS 57, SKIP 0, FAIL 0 | 테스트 47개 추가, 새 실패 0 |
| `npm run lint`·`check-types` | 0 | 통과 | 같음 |
| `npx jest` | 0 | 2 suites, 3 tests 통과 | 테스트 2개 추가 |
| `make dist` | 0 | 배포판 생성, 추적 파일 변경 없음 | 같음 |
| `node .specify/scripts/check-workflow-wiring.mjs` | 0 | 통과 | 같음 |
- T038 독립 리뷰: requesting-code-review로 opus 서브에이전트에 `2e9eedc..4145358`(스킬 설치 커밋 제외), spec·plan·contracts·verification을 주었다. 판정 "With fixes", Critical 0, Important 1, Minor 5
  - 고침(Important): 하위 명령에 `--help`/`-h`를 주면 pflag `ErrHelp`가 분류되지 않아 "알 수 없는 오류" 문구와 Error 로그가 나왔다. `parseFlags`가 `ErrHelp`를 `badges.server.error.flag_help`로 분류한다. 영어는 원래처럼 `__Error: pflag: help requested__`, 한국어는 "도움말 옵션은 지원하지 않습니다. /badges로 사용 가능한 명령을 확인하세요." `TestCommandHelpFlagIsAUserError`·`TestParseFlagsKeepsPflagTextInEnglish`(`--help`, `-h` 추가) RED→GREEN
  - 고침(리뷰는 Minor, 영향으로 다시 매겨 Important): 부여 다이얼로그에서 `GrantBadge` 저장소 오류가 `writeAPIError`(HTTP 500, 원문)로 나가 원인이 로그에 남지 않고 사용자는 번역되지 않은 호스트 오류를 봤다. 다이얼로그 제출 경로이므로 FR-014 대상이 아니다. `dialogStoreError`로 바꿨다(로그 + 알 수 없는 오류 문구). `TestDialogGrantStoreFailureIsLoggedAndTranslated` RED→GREEN
  - 보류한 Minor: (1) 명령·다이얼로그 요청마다 언어 결정을 위한 사용자 조회가 한 번 늘어난다(plan 성능 목표에 적은 대로 허용). (2) 카탈로그 테스트가 호출부의 인자 개수까지는 보지 않는다(현재 호출부는 리뷰어가 모두 확인). (3) 짧은 옵션의 "값 필요" 오류는 한국어 안에 `'u' in -u`가 남는다(현재 짧은 옵션을 정의한 명령이 없어 발생하지 않음). (4) `invalid_argument`·`invalid_field`의 한국어가 같다(필드 오류가 달라 허용)
  - 리뷰어가 범위 밖으로 둔 것에 대한 판단: 구독 추가·제거 다이얼로그가 저장소 실패 뒤 `return` 없이 성공 메시지도 보내는 문제는 기존 결함이라 0-5에서 고치지 않고 후속 과제로 남긴다. 나머지(서버 기본 언어 변경 시 재활성화 필요, 활성화 때 봇 표시 이름 갱신, 로그 형식, pflag 사용법 stderr 출력, JSON API·매니페스트 영어)는 계약·명세대로다
  - 다시 실행: `go vet` 0, `go test -count=1 -race ./server/...` 통과(DB 포함), golangci-lint 0, `make dist` 0
- T039 수동 확인(진행 중): 로컬 서버가 로컬 모드(유닉스 소켓)를 켜 두어 계정 없이 `mmctl --local plugin add --force`로 `47aaa52`의 `make dist` 번들(0.2.2)을 올리고 끄고 켰다. 서버 기본 언어는 `ko`
  - 확인: 활성화 뒤 봇 `badges`의 표시 이름이 "뱃지 봇"으로 바뀌었다(`mmctl --local user search badges`)
  - 미확인: 명령 응답·다이얼로그·제출 오류(5절 1), DM(2), 자동완성·구독 채널 알림(3), 영어 사용자 비교(4). 로컬 모드 API는 자동완성 조회를 제공하지 않아 브라우저에서 확인해야 한다
  - 사용자 확인(한국어 사용자, 스크린샷): `/badges` → 봇 "뱃지 봇"의 임시 메시지 "사용 가능한 명령:" 통과. `/badges create badge`(유형 없음) → "오류: 뱃지를 만들 수 있는 유형이 없습니다." 통과
  - 관찰(기존 동작, 후속 과제): 도움말은 master에서도 `Available Commands:` 머리글만 있고 명령 목록이 없다. 번역 문제는 아니며 0-5 범위 밖이다
  - 사용자 확인(스크린샷 2): 유형 만들기 다이얼로그 제출 → "`ㅇㅇ` 유형을 만들었습니다." 통과, 뱃지 만들기 다이얼로그 제출 → "`?` 뱃지를 만들었습니다." 통과(이름 값 그대로)
  - 사용자 확인(스크린샷 3): 부여 다이얼로그 제출 → "@어드민님에게 `?` 뱃지를 부여했습니다." 통과(한국어 어순, 사용자 이름·뱃지 이름 그대로), 구독 추가 다이얼로그 제출 → "구독을 추가했습니다" 통과, `/badges grant --nope` → "오류: 알 수 없는 옵션입니다: --nope" 통과
  - 자동 확인(사용자 요청으로 직접 실행): 로컬 모드로 격리된 팀·채널 2개와 일회용 사용자 3명(한국어 관리자, 한국어 일반, 영어 일반)을 만들고, 사용자 API·웹소켓으로 명령 실행·다이얼로그 열기/제출·임시 메시지·DM·채널 글을 받아 대조했다(스크립트는 작업 폴더 밖 임시 위치, 비밀번호는 실행 중에만 사용하고 삭제). 서버 기본 언어 `ko`. 결과 63/64 통과
    - 5절 1(한국어 사용자): 도움말, `create` 안내, `--nope`·`--help`, `ungrant` 옵션 누락, 유형·뱃지 만들기·부여·구독 추가/제거·뱃지/유형 수정 다이얼로그의 제목·필드 이름·도움말(영어 단어 없음), 빈 필드 제출 오류, 허용 목록에 없는 사용자 필드 오류(`사용자를 찾을 수 없습니다: …`), 성공 메시지, 관리자가 아닌 사용자의 `test-clean`·유형 만들기 권한 없음 → 통과
    - 5절 2: 한국어 받는 사람의 부여 DM(제목·본문·사유), 회수 DM, 한국어 부여자 → 영어 받는 사람 DM은 영어 → 통과
    - 5절 3: 자동완성 하위 명령 설명 5개 한국어, 명령 설명 "사용 가능한 명령:"·힌트 "[명령]", 봇 표시 이름 "뱃지 봇", 구독 채널·현재 채널 공지가 서버 기본 언어(한국어, 부여자·받는 사람 언어와 무관) → 통과
    - 5절 4(영어 사용자): 도움말 `Available Commands:`, `--nope`, `create` 안내, 유형 만들기 권한 없음, 부여 다이얼로그 제목, 빈 필드 제출 오류가 기능 전 문구와 같음 → 통과
    - 실패 1건은 테스트 스크립트 잘못: 없는 뱃지 ID(`1`)로 없는 사용자에게 부여하면 서버는 뱃지를 먼저 조회하므로 "뱃지를 찾을 수 없습니다"가 맞다. 없는 사용자 경로는 `TestCommandUserLookupFailureHidesRawError`가 확인한다
    - 정리: QA 뱃지·유형·구독은 수정 다이얼로그의 삭제로 지웠고, 테스트 사용자 3명은 비활성화, 팀은 보관 처리했다
  - 미확인: 회수 다이얼로그(같은 뱃지를 여러 번 받은 사용자에게만 열린다), 웹앱 RHS의 "알 수 없음" 표시(jest로만 확인)

## T040 완료 전 검증과 수렴

- verification-before-completion(커밋 `0b380c3`에서 새로 실행): `go vet` 0, golangci-lint 0 issues, `go test -count=1 -v -race ./server/...`(DB 필수) PASS 59·SKIP 0·FAIL 0, `npm run lint`·`check-types` 0, jest 3/3, `make dist` 0, 워크플로 구성 검사 0, 추적 파일 변경 0
- SC 대조:
  - SC-001·SC-002·SC-003: 흐름 테스트와 로컬 12.2 서버 자동 확인(T039, 63/64, 실패 1건은 스크립트 잘못)으로 통과. 회수 다이얼로그 화면은 미확인(단위 테스트로만 확인)
  - SC-004: T034 대조(152개 중 142개 리터럴 일치, 나머지 설명됨)와 영어 사용자 자동 확인으로 통과
  - SC-005: 카탈로그 테스트와 T035 임시 변경 3종으로 통과
  - SC-006: 로컬 게이트 통과. CI는 푸시 뒤 T041에서 확인한다(아직 미확인)
  - SC-007: jest로 통과. 브라우저 화면은 미확인
- speckit-converge: 발견 1건(F1, contradicts, LOW, FR-005). 회수 다이얼로그의 부여 시각 해석 실패가 `invalid grant time`이라는 새 영어 문구를 보여 FR-005 예외 밖이었다(T021·T022 기록의 판단을 바꾼다). Phase 8에 T042로 추가했다. T001~T003은 수행 기록은 있었으나 체크 표시가 빠져 있어 함께 표시했다
- T042 RED(`TestDialogUngrantBadGrantTimeIsLoggedAndUnknown`): 영어 `Error: invalid grant time`, 한국어 "오류: 부여 시각이 올바르지 않습니다"가 나오고 Error 로그가 없었다. GREEN: `dialogStoreError`로 보내 원문(값 포함)은 Error 로그, 화면은 알 수 없는 오류 안내. 키 `badges.server.dialog.ungrant.invalid_grant_time`을 지우고 계약의 네 번째 예외를 없앴다. `go test -race ./server/...` 통과, lint 0, `make dist` 0

## T041 마무리

- 사용자 선택: 2번(푸시 후 PR). UI 스킬 커밋 `f614085`는 이 브랜치에 그대로 둔다
- `origin/master`(`2e9eedc`) 위에 선형으로 있는 것을 확인하고 `005-server-i18n`을 푸시, PR #5(https://github.com/okrbest/okrbest-plugin-badges/pull/5)를 만들었다. 병합은 GitHub에서 rebase merge로 한다(사용자 결정)
- CI(커밋 `8228b86`): `checks` 통과(4분 41초), `Workflow wiring` 통과. 로그에서 `server`·`server/sqlstore` 패키지 ok, SKIP 0 → SC-006 충족
- 테스트 DB 컨테이너 `badges-test-pg-005`를 멈췄다
