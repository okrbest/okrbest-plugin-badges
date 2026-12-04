# Implementation Plan: 서버 다국어(슬래시 명령·다이얼로그·봇 알림의 한국어·영어 메시지)

**Branch**: `005-server-i18n` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/005-server-i18n/spec.md`

**설계 근거**: 승인한 설계(`docs/superpowers/specs/2026-12-04-server-i18n-design.md`, 추적하지 않는 임시 문서). 확정 내용은 이 계획과 [research.md](research.md)에 옮겼다.

## Summary

서버가 사용자에게 보내는 문구를 메시지 키로 옮기고 영어·한국어 카탈로그를 만든다. 받는 사람이 정해진 문구는 그 사람의 언어로, 여러 사람이 보는 문구와 활성화 때 등록하는 문구는 서버 기본 언어로 보낸다.

1. **i18n 패키지**: `server/i18n/`에 go-i18n v2와 `go:embed`로 카탈로그를 읽는 `Translator`, 언어별 `Func`, 언어 맞추기를 만든다([research.md R1~R4](research.md#r1-번역-라이브러리와-메시지-파일-형식)). 카탈로그 검사 테스트를 먼저 만든다(R7).
2. **플러그인 연결**: `OnActivate`에서 번역기를 만들고, 사용자·서버 기본 언어의 `Func`를 얻는 도우미를 둔다. 봇 프로필과 명령 등록·자동완성을 서버 기본 언어로 만든다.
3. **알려진 오류**: `server/sqlstore`의 `ErrBadgeNotFound`·`ErrTypeNotFound`, `server/store.go`의 `errMissingBadgeType` sentinel, pflag 오류 분류, 오류 → 사용자 문구 변환 도우미를 만든다(R5).
4. **명령**: `command.go`의 응답·오류·도움말·다이얼로그 정의를 키로 바꾸고, 배지 수정 제목을 바로잡는다. 처리 함수에 `T`를 넘긴다(R6).
5. **다이얼로그 제출**: `api.go`의 다이얼로그 제출 오류를 키로 바꾸고(다이얼로그 정의는 모두 `command.go`에 있고, 선택 다이얼로그는 명령을 실행해 다음 다이얼로그를 연다), 사용자 조회 실패에서 원문을 빼고 로그로 보낸다.
6. **알림**: `utils.go`의 DM은 받는 사람, 채널 알림은 서버 기본, 권한 없음 안내는 부여자 언어로 보낸다.
7. **웹앱**: `user_row.tsx`의 `'unknown'`을 `UserRow.unknownUser`로 바꾼다(R9).
8. **문서**: 다국어 작업 문서의 진행 상황과 B.2 위치 차이, HANDOFF 0-5 상태를 갱신한다.

## Technical Context

**Language/Version**: Go 1.26.10(`go.mod`), Node 24.13.1(`.nvmrc`), TypeScript 5.6(웹앱)

**Primary Dependencies**: 새 직접 의존성 `github.com/nicksnyder/go-i18n/v2` v2.7.0, `golang.org/x/text` v0.43.0(간접 → 직접, 판 변화 없음). 기존 `github.com/mattermost/mattermost/server/public` v0.6.0(`pluginapi`, `plugin/plugintest`), `github.com/spf13/pflag` v1.0.5, testify, react-intl(웹앱, 변경 없음)

**Storage**: 해당 없음. 스키마·KV·`badgesmodel/`을 바꾸지 않는다. 메시지 카탈로그는 바이너리에 포함한다

**Testing**: `go test -v -race ./server/...`(`server/i18n` 카탈로그·언어 테스트, `server` 흐름 테스트), 웹앱 jest(`user_row`), `golangci-lint run ./server/...`, `go vet`

**Target Platform**: OKR.BEST(Mattermost 12.2) 서버에 설치하는 플러그인, 개발자 Linux/WSL, CI `ubuntu-24.04`

**Project Type**: 서버 플러그인(Go 백엔드 + React 웹앱 번들)

**Performance Goals**: 명령·알림 응답 체감 지연 변화 없음. 언어 결정을 위해 명령·다이얼로그 요청마다 실행한 사용자 조회가 한 번 늘 수 있다(플러그인 API 호출 1회). 알림은 이미 조회한 사용자를 재사용한다. 서버 설정은 필요할 때 읽는다

**Constraints**: 명령·인자·다이얼로그 값·API 계약 불변(FR-009), 영어 문구 불변(FR-005 예외 3건), 생성 파일(`server/manifest.go`) 직접 수정 금지, 서버 주소·계정 기록 금지, 원격 푸시는 사용자 승인 뒤

**Scale/Scope**: 메시지 키 약 200~250개(명령 ~150, 다이얼로그 제출 ~60, 알림·봇 ~10). 고칠 파일 `server/command.go`, `server/api.go`, `server/utils.go`, `server/plugin.go`, `server/store.go`, `server/sqlstore/badge_store.go`, `server/sqlstore/type_store.go`, `go.mod`/`go.sum`, 웹앱 3개, 문서 2개. 새 파일 `server/i18n/{i18n.go,en.json,ko.json,i18n_test.go,catalog_test.go}`, `server/errors.go`(오류 변환), 서버 흐름 테스트 파일들

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `005-server-i18n`에서 작업하고 `--ff-only`로 반영한다 |
| II. 기존 아키텍처·규칙 | 통과 | 새 패키지는 `server/` 안에 둔다. `server/manifest.go`·`plugin.json`은 바꾸지 않는다. `badgesmodel`·HTTP API·마이그레이션 불변. 저장소 계층은 오류 값만 sentinel로 바꾸고 문구·동작은 그대로다 |
| III. 도구·검사 통일 | 통과 | 패키지를 `server/i18n`에 두어 Makefile 게이트 범위에 넣는다(R2). 구현 시작 때 0-4 기준선(lint 0건, 서버·웹앱 테스트 통과, `make dist` 통과)을 다시 재고 새 실패 0개를 지킨다 |
| IV. 증거 | 통과 | 카탈로그 테스트·흐름 테스트는 RED를 먼저 본다. 카탈로그 검사가 누락을 잡는지 임시 변경으로 확인한다(quickstart 1). 수동 확인은 화면별로 통과·미확인을 적는다 |
| V. spec-kit·Superpowers 역할 | 통과 | tasks.md를 입력으로 구현 규율을 따른다. implement 뒤 converge를 실행한다 |
| VI. 경로 이식성 | 통과 | 저장소 상대 경로만 쓴다 |
| VII. 한국어 | 통과 | 산출물은 한국어로 쓴다. 코드 주석·로그는 기존처럼 영어다 |
| VIII. 다국어 | 통과(이 기능의 목적) | 서버 문구를 키로 옮기고 영어·한국어를 함께 둔다. 다국어 작업 문서와 다른 점(위치 `server/i18n`, 기본 문구를 코드에 두지 않음)은 그 문서에 기록한다 |
| IX. 디자인 시스템 | 해당 없음(시각 변경 없음) | 웹앱 변경은 표시 문구 하나다. UI 스킬 검사(`check-ui-skills.mjs`)는 웹앱 단계 시작 때 실행하고, web-design-guidelines 검토는 `user_row.tsx` 범위로 한다 |

설계 후 재확인(Phase 1 이후): 판정 변화 없음. 명세 FR-007을 plan 조사 중에 한 번 다듬었다(명령의 `--user` 조회 실패도 다이얼로그와 같은 문구로, FR-005 예외로 명시). clarify 결정의 같은 원칙을 명령 경로에 적용한 것이다.

## Project Structure

### Documentation (this feature)

```text
specs/005-server-i18n/
├── plan.md              # 이 문서
├── research.md          # R1~R10 결정
├── data-model.md        # 카탈로그·키·언어 결정·알려진 오류
├── quickstart.md        # 검증 절차
├── contracts/
│   └── user-visible-messages.md   # 바뀌는 문구·바뀌지 않는 계약
├── checklists/requirements.md
├── tasks.md             # /speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── i18n/
│   ├── i18n.go            # Translator, Func, 언어 맞추기 (새 파일)
│   ├── en.json            # 영어 카탈로그 (새 파일)
│   ├── ko.json            # 한국어 카탈로그 (새 파일)
│   ├── i18n_test.go       # 언어 맞추기·대체 순서 테스트 (새 파일)
│   └── catalog_test.go    # 키·동사·빈 문구·코드 대조 테스트 (새 파일)
├── errors.go              # 알려진 오류 → 사용자 문구, pflag 분류 (새 파일)
├── errors_test.go         # (새 파일)
├── i18n_helpers.go        # userT, serverT, tForUser (새 파일)
├── command.go             # 처리 함수에 T, 문구 키, 수정 제목
├── command_i18n_test.go   # 명령 흐름 테스트 (새 파일)
├── api.go                 # 다이얼로그 제출 오류 키
├── api_i18n_test.go       # 다이얼로그 제출 테스트 (새 파일)
├── utils.go               # 알림 언어
├── notify_test.go         # 알림 테스트 (새 파일)
├── plugin.go              # 번역기 생성, 봇 프로필
├── store.go               # errMissingBadgeType
└── sqlstore/
    ├── badge_store.go     # ErrBadgeNotFound
    └── type_store.go      # ErrTypeNotFound
webapp/
├── i18n/en.json, ko.json  # UserRow.unknownUser
└── src/components/rhs/user_row.tsx (+ 테스트)
spec-docs/i18n-task.md, spec-docs/recognition/HANDOFF.md
```

**Structure Decision**: 기존 단일 Go 모듈의 `server/` 패키지와 `webapp/`을 그대로 쓴다. 새 패키지는 `server/i18n` 하나다. 테스트 파일 이름은 구현 때 기존 규칙에 맞게 바꿀 수 있다(tasks.md에 실제 경로를 적는다).

## Complexity Tracking

해당 없음(헌법 위반 없음).

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `005-server-i18n`, `master`의 `2e9eedc` 위. 명세·계획은 이 브랜치에 커밋한다.
- 관련 프로젝트 지침과 필요한 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, `.specify/implementation-discipline.md`, `spec-docs/i18n-task.md`. 구현에 using-git-worktrees, executing-plans, test-driven-development, systematic-debugging, requesting-code-review·receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch를 쓴다. 웹앱 단계에서 UI 스킬 검사와 web-design-guidelines 검토를 한다.
- 영역별 변경을 나눌 방법: 커밋을 ① i18n 패키지·카탈로그 검사(빈 카탈로그로 시작) ② 플러그인 연결·봇·명령 등록 ③ 알려진 오류(sqlstore·store·pflag·변환 도우미) ④ 명령 문구(하위 명령별로 나눌 수 있음) ⑤ 다이얼로그 제출 ⑥ 알림 ⑦ 웹앱 ⑧ 문서·검증 기록으로 나눈다. 각 커밋에서 카탈로그 테스트가 통과한다(키를 쓰는 커밋이 카탈로그도 함께 늘린다).
- worktree 준비·재사용 방법과 전달할 명세 커밋: 명세·계획을 커밋한 뒤 메인 체크아웃을 `master`로 돌리고 `.worktrees/005-server-i18n`에 이 브랜치를 체크아웃한다. `.specify/feature.json`은 worktree에서 다시 만든다. worktree에서 `npm ci`를 새로 실행한다.
- Superpowers 실행 방식: 같은 파일(`command.go`, 카탈로그)을 여러 태스크가 고쳐 동시 편집을 피하려고 executing-plans로 직접 순서대로 실행한다. 태스크 ID는 tasks.md의 T### 그대로 쓴다.
- 리뷰 방법: 전체 구현 뒤 requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 주고 명세 준수(FR-005 영어 불변, FR-009 값 불변, FR-007/008 오류 처리)와 한국어 용어 일관성(FR-011), 테스트가 실제 누락을 잡는지를 검토한다.
- 멈춤 조건: 명령 이름·값·API를 바꿔야만 번역할 수 있는 문구가 나오면 멈추고 재분류한다. go-i18n이 배열 형식을 읽지 못하면 v2 기본 형식으로 바꾸고 다국어 작업 문서에 기록한다(설계가 빌더에게 맡긴 범위).
- 원본 충돌 가능성: `command.go`·`api.go`·`utils.go`는 원본이 바꿀 수 있는 파일이고 이번 변경이 넓다. 원본 동기화에서 충돌하면 `speckit-sync`에서 adapt하고, 원본의 새 문구는 키로 옮긴다.
- 기준선·품질 게이트·종단 검증: 구현 시작 때 worktree에서 기준선(`go vet`, golangci-lint, `go test -race`(DB 있음), 웹앱 3종, `make dist`)을 다시 잰다. 종단 검증은 [quickstart.md](quickstart.md)를 따른다. 수동 확인은 로컬 12.2 서버에서 하고 주소·계정은 기록하지 않는다. CI 확인은 사용자가 푸시를 승인한 뒤에 한다.
- 다른 체크아웃에서 재현할 방법: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, golangci-lint v2.15.0, PostgreSQL 15 컨테이너(004 quickstart의 준비). 개인 경로를 쓰지 않는다.
