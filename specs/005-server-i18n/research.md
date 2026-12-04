# Research: 서버 다국어

명세: [spec.md](spec.md). 설계: `docs/superpowers/specs/2026-12-04-server-i18n-design.md`(로컬 임시 문서, 확정 내용은 이 디렉터리로 옮겼다).

## R1. 번역 라이브러리와 메시지 파일 형식

- **Decision**: `github.com/nicksnyder/go-i18n/v2` v2.7.0과 `golang.org/x/text`(현재 go.mod의 v0.43.0, 간접 → 직접)를 쓴다. 메시지 파일은 다국어 작업 문서 B.7의 배열 형식 `[{"id": ..., "translation": ...}]`으로 쓴다.
- **Rationale**: 사용자가 고른 방식(설계 접근 1)이다. v2.7.0의 `i18n/message.go`는 `translation` 키를 v1 호환으로 읽어 `other` 문구로 넣고, `parse.go`는 최상위 배열을 받는다(모듈 소스 확인). v2.7.0의 요구 사항은 Go 1.26.0, x/text v0.43.0이라 현재 go.mod(Go 1.26.10, x/text v0.43.0)와 맞다.
- **Alternatives**: `pluginapi/i18n`(번들 경로의 `assets/i18n/active.*.json`을 실행 중 읽음, 영어 문구가 코드에 흩어짐) — 사용자가 고르지 않음. 직접 구현 — 언어 태그 매칭을 다시 짜야 함.
- **주의**: go-i18n v2는 문구에 `{{`가 있으면 Go 템플릿으로 해석한다. 서버 문구는 printf 형식만 쓰고 `{{`를 쓰지 않는다(카탈로그 테스트로 확인).

## R2. 패키지 위치

- **Decision**: `server/i18n/`(패키지 `i18n`). 메시지 파일은 `server/i18n/en.json`, `server/i18n/ko.json`이고 `//go:embed`로 넣는다.
- **Rationale**: Makefile의 `golangci-lint run ./server/...`, `go test ./server/...` 범위에 들어간다(constitution III). 다국어 작업 문서 B.2의 루트 `i18n/`와 다르며, 이 차이를 다국어 작업 문서 진행 기록에 남긴다.
- **Alternatives**: 루트 `i18n/` — 품질 게이트 밖이 되어 Makefile을 바꿔야 한다.

## R3. 번역 함수 모양

- **Decision**: 패키지는 `Translator`(두 파일을 읽은 번들)와 `Func func(id string, args ...any) string`를 제공한다. `Translator.For(locale string) Func`는 요청한 언어에서 문구를 찾고, 없으면 영어, 영어에도 없으면 키 자체를 돌려준다. 인자가 있으면 `fmt.Sprintf`로 채운다.
- **Rationale**: 다국어 작업 문서 B.3은 코드에 영어 기본 문구를 함께 적는 `T(id, defaultMessage, params...)` 모양이다. 영어를 `en.json`과 코드 두 곳에 두면 어긋날 수 있어, 영어 원본을 `en.json` 하나로 둔다. 키 누락은 테스트(R7)가 잡는다.
- **Alternatives**: B.3 그대로 — 영어 문구 이중 관리. go-i18n 템플릿 변수(`{{.Name}}`) — 다국어 작업 문서 B.7이 printf 형식을 정했다.

## R4. 언어 결정

- **Decision**:
  - 사용자 언어: `model.User.Locale`. 비었거나 사용자를 못 불러오면 서버 기본 언어.
  - 서버 기본 언어: `GetConfig().LocalizationSettings.DefaultServerLocale`. 비었으면 영어.
  - 언어 맞추기: `language.NewMatcher([en, ko])`로 `ko-KR` → `ko`, 지원하지 않는 언어 → `en`.
  - 명령 정보·자동완성·봇 프로필은 `OnActivate`에서 서버 기본 언어로 만든다.
- **Rationale**: 명세 FR-002~004. 호스트의 `App.EnsureBot`(OKR.BEST `server/channels/app/bot.go`)은 봇이 이미 있으면 표시 이름·설명을 패치하므로 활성화할 때마다 서버 기본 언어 문구로 바뀐다.
- **Alternatives**: 요청마다 서버 설정을 다시 읽지 않고 캐시 — 설정 변경을 놓친다. 채널 알림·권한 없음 안내 등은 보낼 때 읽는다(호출 수가 적다).

## R5. 사용자에게 보이던 오류 원문 다루기

- **Decision**:
  - 저장소 오류를 sentinel로 만든다: `server/sqlstore`에 `ErrBadgeNotFound`("badge not found"), `ErrTypeNotFound`("type not found")를 내보내고 기존 `errors.New` 자리를 바꾼다. `server/store.go`의 `errInvalidBadge`는 그대로, `errMissingBadgeType`("missing badge type")을 새로 만든다. 문구는 바꾸지 않는다.
  - 명령 인자 오류: pflag v1.0.5는 오류 종류를 주지 않는다. `fs.Parse` 오류를 `parseFlags` 도우미에서 형식(`unknown flag: --%s`, `unknown shorthand flag: %q in -%s`, `flag needs an argument: %s`, `bad flag syntax: %s`)으로 나눠 키와 인자로 바꾼다. 영어 문구는 pflag 원문과 같다. 모든 플래그가 문자열이라 `invalid argument` 오류는 생기지 않지만, 대조되지 않는 형식은 알 수 없는 오류로 처리한다.
  - 사용자 이름 조회 실패(명령 `--user`, 다이얼로그 허용·차단 목록 필드)는 `Error getting user %s.` 키로 보내고 원문은 로그에 남긴다(명세 FR-007).
  - 나머지 오류는 `p.mm.Log.Error`로 원문을 남기고 "알 수 없는 오류" 문구를 보낸다. 명령은 지금처럼 `isUserError=false`로 돌려 `ExecuteCommand`가 처리하고, 다이얼로그는 같은 문구를 `dialogError`로 보낸다.
- **Rationale**: 명세 FR-007·FR-008, clarify 결정. `errors.Is`는 `github.com/pkg/errors`의 Wrap도 풀어 낸다.
- **Alternatives**: 모든 원문을 알 수 없는 오류로 — 사용자가 고르지 않음. pflag 문구를 그대로 한국어 문구 안에 넣기 — SC-001 위반.

## R6. 번역 함수 전달 방식

- **Decision**: `ExecuteCommand`가 실행한 사용자의 `Func`를 한 번 만들고, 하위 명령 처리 함수의 시그니처에 `T i18n.Func`를 더한다. 다이얼로그 제출 처리 함수는 이미 가진 `userID`로 `Func`를 만든다. `getDialogSubmissionTextField`는 `T`를 받는다. 알림 함수는 받는 사람의 `*model.User`(이미 있다)로 만든다.
- **Rationale**: 같은 요청에서 사용자 조회를 여러 번 하지 않는다. 내부 함수라 API 계약이 바뀌지 않는다.
- **Alternatives**: 처리 함수마다 사용자 조회 — 중복 호출. 전역 상태 — 요청 사이에 섞인다.

## R7. 누락 검사 방법

- **Decision**: `server/i18n`의 테스트가 확인한다.
  1. `en.json`과 `ko.json`의 키 집합이 같다.
  2. 같은 키의 printf 동사가 같다. 명시 인덱스(`%[2]s`)를 풀어 (인자 위치, 동사) 목록으로 비교하므로 한국어에서 어순을 바꿀 수 있다.
  3. 빈 문구가 없고 `{{`가 없다.
  4. `server/` 아래 테스트가 아닌 `.go` 파일에서 `"badges\.server\.[a-z0-9_.]+"` 문자열 리터럴을 모아 `en.json` 키 집합과 양방향으로 같다(코드는 키를 리터럴로만 쓴다는 규칙을 함께 둔다).
- **Rationale**: 명세 FR-013, SC-005. 구글 캘린더 플러그인의 키·동사 비교 테스트와 같은 방식이다. 키 상수 묶음보다 파일이 적다.
- **Alternatives**: 키를 Go 상수로 모으기 — 키 200여 개를 두 번 적는다. AST 분석 — 정규식으로 충분하다(키 리터럴 규칙이 있으면).

## R8. 대표 흐름 테스트

- **Decision**: `server` 패키지에 `plugintest.API`로 `GetUser`·`GetConfig`·`SendEphemeralPost`·`CreatePost` 등을 흉내 내고, 저장소는 `Store` 인터페이스를 임베드한 테스트용 가짜(필요한 메서드만 구현)로 둔다. 확인 대상:
  - 한국어 사용자의 도움말·인자 누락 오류·알려진 오류·알 수 없는 오류 응답
  - 영어 사용자의 같은 응답이 기존 문구와 같음(SC-004 대표 문구)
  - 부여 DM은 받는 사람 언어, 채널 알림은 서버 기본 언어, 권한 없음 안내는 부여자 언어
  - 배지 수정 다이얼로그 제목(`OpenInteractiveDialog` 요청 확인)
  - pflag 오류 형식 분류
- **Rationale**: 서버 기능 테스트가 지금 없어(0-4는 저장소 계층만) 최소한의 흉내로 언어 선택을 확인한다.
- **Alternatives**: 실제 서버 통합 테스트 — 수동 확인(quickstart)으로 대신한다.

## R9. 웹앱 `'unknown'`

- **Decision**: `webapp/i18n/en.json`·`ko.json`에 `UserRow.unknownUser`("unknown" / "알 수 없음")를 더하고 `user_row.tsx`에서 `intl.formatMessage`로 쓴다. jest 테스트로 확인한다.
- **Rationale**: 기존 `UserRow.*` 키와 같은 이름 규칙이다. 시각 변경이 없는 문구 교체라 UI 스킬 검토 대상(새 화면·재설계)이 아니다. 운영 문서의 UI 작업 절차 중 web-design-guidelines 검토는 변경 파일 범위에서 한다.

## R10. 키 이름

- **Decision**: `badges.server.<영역>.<항목>`. 영역은 `command`(응답·도움말), `autocomplete`, `dialog.<다이얼로그>`, `dialog.common`, `error`(알려진 오류·알 수 없는 오류·감싸기), `notify`, `bot`.
- **Rationale**: 다국어 작업 문서 B.7의 `badges.` 접두사를 따르고, `server`로 웹앱 키와 구분한다. 키를 리터럴로 찾는 테스트(R7)에 맞는다.
- **주의**: 같은 영어 문구라도 맥락이 다르면 키를 나눈다. 예: `edit`의 인자 누락 안내는 지금 영어가 `Specify what you want to create.`(원본의 문구 실수)라서 영어는 그대로 두되(FR-005), 한국어는 "수정할 대상을 지정하세요"처럼 맥락에 맞게 쓴다. 영어 문구 수정은 이번 범위가 아니다.
