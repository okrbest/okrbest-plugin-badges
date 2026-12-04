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
