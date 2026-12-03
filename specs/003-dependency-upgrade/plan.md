# Implementation Plan: 서버 기준·의존성 갱신(OKR.BEST 12.2)

**Branch**: `003-dependency-upgrade` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/003-dependency-upgrade/spec.md`

**설계 근거**: 승인한 설계(`docs/superpowers/specs/2026-12-03-dependency-upgrade-design.md`, 추적하지 않는 임시 문서). 확정 내용은 이 계획과 [research.md](research.md)에 옮겼다.

## Summary

플러그인 기반을 OKR.BEST 12.2와 starter-template 수준으로 올린다. 작업은 네 단계로 나누고, 단계마다 검사를 통과한 커밋을 남긴다(FR-010, SC-006).

1. **서버 기준**: `min_server_version` 12.2.0과 `make apply`. `server/public` v0.6.0(go 1.26.10)과 `go mod tidy`. 바뀐 API는 하나다. `model.SlackAttachment`·`ParseSlackAttachment`를 `MessageAttachment`·`ParseMessageAttachment`로 바꾼다(`server/utils.go`). 사전 시험에서 build·vet·test가 통과했다.
2. **웹앱 빌드 도구**: TypeScript 5.6, Babel 7.29, webpack-cli 6, 로더, eslint 8.57 + `@mattermost/eslint-plugin`, jest 30 + jsdom으로 올린다. 설정 파일(`tsconfig.json`, `babel.config.js`, `.eslintrc.json`, jest 설정)은 템플릿을 따른다. 쓰지 않는 enzyme·emotion·`babel-eslint`를 뺀다.
3. **Mattermost 웹앱 라이브러리**: `mattermost-redux`·`@mattermost/types`·`@mattermost/client` 11.9.0. `mattermost-redux` 11.9가 `redux ^5`에 직접 의존하므로 redux 5.0.1·react-redux 9.3.1도 이 단계에서 올린다. 타입 import는 `@mattermost/types/*`로, `Client4` 클래스 import는 `@mattermost/client`로 옮긴다([research.md](research.md#r3-mattermost-redux-11-경로)).
4. **React 계열(호스트 기준)**: React·react-dom 19.3.1, react-intl 7.1.14를 개발용으로 맞춘다. 웹팩 externals에 `react-dom`·`react-intl`·JSX 런타임을 더한다([contracts/host-libraries.md](contracts/host-libraries.md)). `emoji.tsx`의 `defaultProps`를 기본 매개변수로 옮긴다.

화면은 바꾸지 않는다. 끝으로 새 clone 검사와 사용자가 제공하는 12.2 서버의 화면 확인을 거친다([quickstart.md](quickstart.md)).

## Technical Context

**Language/Version**: Go 1.26.10(`GOTOOLCHAIN=auto`로 로컬 1.24.6이 자동으로 받음), TypeScript 5.6.3, React 19.3.1(호스트 제공), Node 24.13.1(`.nvmrc`)

**Primary Dependencies**: `github.com/mattermost/mattermost/server/public` v0.6.0, `mattermost-redux`·`@mattermost/types`·`@mattermost/client` 11.9.0, react-intl 7.1.14, redux 5.0.1, react-redux 9.3.1, react-custom-scrollbars 4.2.1(유지), webpack 5 + webpack-cli 6, Babel 7.29, eslint 8.57.1, jest 30.5.2

**Storage**: PostgreSQL(`server/sqlstore/`). 스키마는 바뀌지 않는다(FR-011)

**Testing**: `go vet ./...`, `go test -race ./server/... ./badgesmodel/...`, 웹앱 `npm run lint`·`npm run check-types`·`npm test`·`npm run build`, `make dist`. 새 컴포넌트 테스트는 0-4 범위다

**Target Platform**: OKR.BEST 12.2 서버 플러그인. 서버 바이너리 linux/darwin/windows amd64, 웹앱은 호스트 웹앱 안에서 실행

**Project Type**: 서버 플러그인(Go 백엔드 + React 웹앱 번들)

**Performance Goals**: 해당 없음. 번들 크기(`webapp/dist/main.js`)는 전후 값을 기록만 한다. 호스트 제공 라이브러리는 빠지지만, 번들에 들어가는 `mattermost-redux` 11.9의 새 의존성(lodash, moment-timezone 등) 때문에 커질 수 있다

**Constraints**: 생성 파일은 `make apply`로만 만든다(원칙 II). 플러그인 ID·이름·판 번호·Go 모듈 경로·`build/`·Makefile·CI는 바꾸지 않는다(FR-011). 화면을 바꾸지 않는다(FR-007). 서버 주소·계정은 저장소에 기록하지 않는다(SC-005)

**Scale/Scope**: Go 파일 1개 + `go.mod`·`go.sum`, 웹앱 설정 5개 + `package.json`·lockfile, 웹앱 import 이전 14곳(그대로 두는 `mattermost-redux` import 25곳), React 19 수정 1곳

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `003-dependency-upgrade`에서 작업하고 `--ff-only`로 반영한다. 단계 커밋 4개를 그대로 남긴다 |
| II. 기존 아키텍처·규칙 | 통과 | `server/manifest.go`는 `make apply`로 만든다. `badgesmodel` 공개 계약은 바꾸지 않는다([contracts/server-compatibility.md](contracts/server-compatibility.md)). 보호 경로(`plugin.json`, `go.mod`, `webapp/package*.json`)의 포크 변경은 원본 동기화에서 유지한다 |
| III. 도구·검사 통일 | 조건부 통과 | 웹앱에는 테스트 파일이 없어 `npm test`는 `--passWithNoTests`로 형식적으로 통과한다. verification.md에 "테스트 0개"를 함께 적는다. 구현 시작 시 기준선을 다시 잰다. 판이 바뀌면 lint 규칙 묶음도 바뀌므로 lint 결과는 "새 규칙 기준 0건"으로 판정하고, 끈 규칙은 이유를 기록한다(FR-008). Go 1.26.10은 모듈 캐시에 자동으로 받는다(설계에서 승인). golangci-lint는 기준선이 없어 미실행으로 기록한다 |
| IV. 증거 | 통과 | 단계별 검사 결과와 SC별 결과를 `verification.md`에 남긴다. 이번 변경은 의존성·설정 변경이라 새 동작 테스트를 만들지 않고, 기존 테스트·타입 검사·빌드와 화면 확인으로 검증한다. SC-005는 사용자 서버에서 확인하기 전까지 완료로 판정하지 않는다 |
| V. spec-kit·Superpowers 역할 | 통과 | tasks.md를 입력으로 구현 규율을 따른다 |
| VI. 경로 이식성 | 통과 | 저장소 상대 경로만 쓴다. 서버 주소·계정·개인 경로를 산출물에 쓰지 않는다 |
| VII. 한국어 | 통과 | 산출물을 한국어로 쓴다 |
| VIII. 다국어 | 통과 | 사용자 문자열을 바꾸지 않는다. react-intl을 호스트 제공으로 바꿔도 기존 `IntlProvider`·`getMessages` 방식을 유지한다 |
| IX. 디자인 시스템 | 해당 없음 | 화면을 바꾸지 않는다. 스크롤바 교체는 1단계 UI 작업에서 한다 |

설계 후 재확인(Phase 1 이후): 판정 변화 없음. JSX 런타임을 호스트 전역(`ReactJSXRuntime`)으로 연결하는 결정([research.md](research.md#r5-jsx-런타임))은 호스트 계약 안의 변경이라 원칙 II를 지킨다.

## Project Structure

### Documentation (this feature)

```text
specs/003-dependency-upgrade/
├── spec.md
├── plan.md                         # 이 문서
├── research.md                     # 결정과 근거, 사전 시험 결과
├── data-model.md                   # 목표 판·호스트 제공 라이브러리·보안 기준선
├── quickstart.md                   # 단계별·종단 검증 절차
├── contracts/
│   ├── host-libraries.md           # 웹앱이 호스트에서 받는 라이브러리와 externals
│   └── server-compatibility.md     # 최소 서버 판·플러그인 API 모듈·공개 계약
├── checklists/
│   └── requirements.md
├── tasks.md                        # speckit-tasks 산출물
└── verification.md                 # 구현 중 작성
```

### Source Code (repository root)

```text
plugin.json                         # 단계 1: min_server_version 12.2.0
server/manifest.go                  # 단계 1: make apply로 생성
go.mod, go.sum                      # 단계 1: server/public v0.6.0, go 1.26.10
server/utils.go                     # 단계 1: SlackAttachment → MessageAttachment
webapp/package.json                 # 단계 2~4: 판 갱신, 의존성 정리
webapp/package-lock.json            # 단계 2~4: 다시 생성
webapp/tsconfig.json                # 단계 2: 템플릿 기준(moduleResolution bundler 등)
webapp/babel.config.js              # 단계 2: 템플릿 preset, emotion·proptypes 플러그인 제거
webapp/.eslintrc.json               # 단계 2: 템플릿 규칙 묶음
webapp/webpack.config.js            # 단계 2·4: 로더 옵션, externals
webapp/jest.resolver.js, webapp/tests/   # 단계 2: jest 30 설정에 맞춤(필요 시)
webapp/src/**                       # 단계 2: lint 수정, 단계 3: import 이전, 단계 4: defaultProps 등
build/, Makefile, .github/          # 변경 없음(FR-011)
```

**Structure Decision**: 기존 구조를 그대로 쓴다. 새 소스 파일은 만들지 않는다. 템플릿의 `src/jsx_runtime.ts` 우회 파일은 12.0 미만용이므로 가져오지 않는다([research.md](research.md#r5-jsx-런타임)).

## Complexity Tracking

위반 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `003-dependency-upgrade`, `master`의 `dc56083` 위. 명세 커밋 `e3fd10f`·`ac60a9a`.
- 관련 프로젝트 지침과 필요한 스킬: `CLAUDE.md`/`AGENTS.md`, `spec-docs/workflow.md`, `.specify/implementation-discipline.md`, `.specify/upstream-policy.md`(보호 경로). 구현에 using-git-worktrees, executing-plans, test-driven-development(이번에는 기존 검사로 RED/GREEN 판정), systematic-debugging, requesting-code-review, verification-before-completion, finishing-a-development-branch를 쓴다.
- 영역별 변경을 나눌 방법: 커밋을 ① 서버 기준 ② 웹앱 빌드 도구 ③ Mattermost 웹앱 라이브러리 ④ React 계열 ⑤ 문서·검증 기록으로 나눈다. ①~④는 각각 그 단계의 검사가 모두 통과한 상태로 커밋한다.
- worktree 준비·재사용 방법과 전달할 명세 커밋: 메인 체크아웃을 `master`로 돌린 뒤 `.worktrees/003-dependency-upgrade`에 `003-dependency-upgrade`를 체크아웃한다. 명세·계획은 브랜치 커밋으로 전달한다. `.specify/feature.json`은 추적하지 않으므로 worktree에서 다시 만든다. worktree에서 `npm ci`를 새로 실행한다.
- Superpowers 실행 방식: 단계가 순차 의존이고 같은 `package.json`을 계속 고치므로 executing-plans로 직접 실행한다. 태스크 ID는 tasks.md의 T### 그대로 쓴다.
- 리뷰 방법: 단계 ①~④를 마친 뒤 requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 주고 명세 준수(특히 FR-007 화면 불변, FR-011 범위)와 코드 품질을 검토한다.
- 멈춤 조건: `react-custom-scrollbars`나 호스트 `react-bootstrap`이 React 19에서 빌드·화면 오류를 내면 구현을 멈추고 교체 여부를 사용자에게 묻는다(spec Edge Cases). 템플릿 밖 패키지를 올리거나 판을 고정해야 critical이 사라지면 그 이유를 기록한다(FR-012).
- 원본 충돌 가능성: `plugin.json`, `go.mod`, `webapp/package*.json`은 보호 경로라 원본 변경을 받을 때 포크 내용을 유지한다. `go.sum`, `server/utils.go`, 웹앱 설정·소스는 보호 경로가 아니다. 원본이 이 파일을 바꾸면 `speckit-sync`에서 새 API·새 import 경로를 유지하도록 adapt한다.
- 기준선·품질 게이트·종단 검증: 구현 시작 시 현재 `master` 기준으로 기준선(웹앱 4종, 서버 2종, `make dist`, `npm audit`)을 다시 잰다. 종단 검증은 [quickstart.md](quickstart.md)를 따른다.
- 다른 체크아웃에서 재현할 방법: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, 저장소 루트에서 quickstart 명령을 실행한다. Go는 `GOTOOLCHAIN=auto`(기본값)로 필요한 판을 받는다. 개인 경로를 쓰지 않는다.
