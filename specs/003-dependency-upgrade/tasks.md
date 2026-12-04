---

description: "003 서버 기준·의존성 갱신 실행 태스크"
---

# Tasks: 서버 기준·의존성 갱신(OKR.BEST 12.2)

**Input**: `specs/003-dependency-upgrade/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/host-libraries.md](contracts/host-libraries.md), [contracts/server-compatibility.md](contracts/server-compatibility.md), [quickstart.md](quickstart.md)

**Tests**: 의존성·설정 변경이라 새 동작 테스트를 만들지 않는다(plan.md 원칙 IV). 각 단계는 기존 테스트, 타입 검사, lint, 빌드가 먼저 깨지는 것(RED)을 보고, 고친 뒤 모두 통과하는 것(GREEN)을 확인한다. 컴포넌트 테스트 작성은 0-4 범위다.

**Organization**: 사용자 스토리별 phase로 나누되, 실행 순서는 FR-010의 단계 순서(서버 기준 → 웹앱 빌드 도구 → Mattermost 웹앱 라이브러리 → React 계열)를 따른다. US1(P1, 12.2 설치·화면)은 네 단계가 모두 끝난 결과물로만 확인할 수 있으므로 마지막 스토리 phase에 둔다.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US3)
- 단계 검사: [quickstart.md](quickstart.md#1-단계별-검사sc-006)의 1절 명령 7개(`go vet`, `go test -race`, `npm run lint`, `npm run check-types`, `npm test`, `npm run build`, `make dist`)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선 준비

- [X] T001 메인 체크아웃을 `master`로 돌린 뒤 `.worktrees/003-dependency-upgrade`에 `003-dependency-upgrade` 브랜치의 worktree를 준비하고, 그 안에 `.specify/feature.json`(`{"feature_directory": "specs/003-dependency-upgrade"}`)을 만든다. 완료 조건: worktree에서 `git status`가 깨끗하고 `specs/003-dependency-upgrade/`의 spec·plan·tasks가 보인다
- [X] T002 worktree에서 Node 24.13.1을 쓰고 `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`를 실행한다. 완료 조건: 종료 코드 0
- [X] T003 변경 전 기준선을 측정해 `specs/003-dependency-upgrade/verification.md`를 만들고 기록한다: 단계 검사 7개, `node .specify/scripts/check-workflow-wiring.mjs`, `cd webapp && npm ls react react-dom react-intl redux react-redux --depth=0`, `npm audit --json`의 `metadata.vulnerabilities`(`data-model.md` 보안 취약점 집계.`critical` 등 갱신 전 행과 비교), `webapp/dist/main.js` 크기. 웹앱 테스트 파일이 0개라 `npm test`가 `--passWithNoTests`로 형식적으로 통과한다는 사실도 적는다. golangci-lint v2가 없으면 미실행으로 적는다

---

## Phase 2: Foundational — 단계 ① 서버 기준

**Purpose**: 서버 쪽 기준을 12.2로 올린다. 이후 모든 스토리의 `make dist`와 서버 검사가 이 위에서 돈다. 근거: [research.md R1](research.md#r1-서버-플러그인-api-모듈-v060), [contracts/server-compatibility.md](contracts/server-compatibility.md)

- [X] T004 `plugin.json`의 `min_server_version`을 `12.2.0`으로 바꾸고 `make apply`로 `server/manifest.go`를 다시 만든다(`data-model.md` 최소 서버 판.`min_server_version`, 최소 서버 판.생성 값). 생성 파일은 손으로 고치지 않는다
- [X] T005 `go get github.com/mattermost/mattermost/server/public@v0.6.0`와 `go mod tidy`로 `go.mod`·`go.sum`을 갱신한다(`data-model.md` 서버 플러그인 API 모듈.`server/public`, 서버 플러그인 API 모듈.go 지시어). Go 모듈 경로는 바꾸지 않는다(서버 플러그인 API 모듈.Go 모듈 경로). 완료 조건(RED): `go build ./...`가 `undefined: model.SlackAttachment`로 실패하는 것을 기록한다
- [X] T006 `server/utils.go`의 `model.SlackAttachment` → `model.MessageAttachment`, `model.ParseSlackAttachment` → `model.ParseMessageAttachment`로 바꾼다. 완료 조건(GREEN): `grep -rn SlackAttachment --include=*.go server badgesmodel`이 0건이고 `go vet ./...`, `go test -race ./server/... ./badgesmodel/...`가 통과한다
- [X] T007 단계 검사 7개와 [quickstart.md 2절](quickstart.md#2-서버-기준sc-002)을 실행해 `specs/003-dependency-upgrade/verification.md`에 기록하고, 단계 ① 커밋을 만든다(`build(003): raise server baseline to 12.2 and server/public v0.6.0`). 웹앱 결과는 T003 기준선과 같아야 한다

**Checkpoint**: 서버 기준 갱신 완료. SC-002 확인 가능

---

## Phase 3: User Story 2 - 개발자가 새로 받은 저장소에서 바로 빌드하고 검사한다 (Priority: P2) — 단계 ② 웹앱 빌드 도구

**Goal**: 템플릿 수준의 빌드 도구에서 웹앱 검사 4종과 `make dist`가 통과한다

**Independent Test**: [quickstart.md 6절](quickstart.md#6-새-clone-검사sc-001) 새 clone에서 7개 중 7개 통과(최종 확인은 T030)

근거: [research.md R2](research.md#r2-웹앱-빌드-도구), [data-model.md 웹앱 도구 목표 판](data-model.md#웹앱-도구-목표-판템플릿-기준)

- [X] T008 [US2] `webapp/package.json`의 빌드 도구 판을 `data-model.md` 웹앱 도구 목표 판의 typescript, @babel/core 등, eslint / @typescript-eslint, @mattermost/eslint-plugin, jest / @types/jest, webpack-cli, babel-loader / css-loader / style-loader 행대로 올린다(Babel은 `data-model.md` 웹앱 도구 목표 판의 @babel/* 행에 적힌 패키지). 템플릿의 `jest-environment-jsdom`, `@types/node` 24를 더한다. `data-model.md` 제거하는 의존성 중 빌드 도구 항목(enzyme 3종, @types/enzyme, babel-eslint, @emotion/babel-preset-css-prop, @babel/polyfill, 개별 Babel proposal 플러그인)을 뺀다. 이 단계에서 react·redux·mattermost-redux 판은 그대로 둔다
- [X] T009 [P] [US2] `webapp/babel.config.js`를 템플릿 preset 구성(preset-env 템플릿 대상 브라우저, preset-react, preset-typescript)으로 바꾸고 emotion preset과 개별 proposal 플러그인을 뺀다. JSX 런타임 전환(automatic)은 T024에서 하므로 이 단계에서는 현재 런타임을 유지한다
- [X] T010 [P] [US2] `webapp/tsconfig.json`을 템플릿 기준(`moduleResolution: "bundler"`, `strict`, `isolatedModules`, `types: ["jest", "node"]`)으로 맞춘다. `jsx`는 T024 전까지 현재 값을 유지한다. 템플릿의 `@testing-library/jest-dom` 타입은 의존성이 없으므로 넣지 않는다
- [X] T011 [P] [US2] `webapp/.eslintrc.json`을 템플릿 파일로 바꾼다(`@mattermost/eslint-plugin` 규칙 묶음)
- [X] T012 [P] [US2] `webapp/package.json`의 `jest` 설정을 템플릿 기준(jsdom, `moduleNameMapper`, `setupFilesAfterEnv: tests/setup.tsx`)으로 바꾸고 enzyme 직렬화기를 뺀다. `webapp/tests/setup.tsx`(현재 enzyme 설정뿐)에서 enzyme 설정을 빼 최소 파일로 남기고, `webapp/jest.resolver.js`에서 제거한 의존성을 쓰는 부분을 정리한다
- [X] T013 [US2] `webapp/webpack.config.js`를 webpack-cli 6·babel-loader 10·css-loader 7·style-loader 4 옵션에 맞춘다. externals는 이 단계에서 바꾸지 않는다
- [X] T014 [US2] `cd webapp && npm install --ignore-scripts --legacy-peer-deps`로 `webapp/package-lock.json`을 다시 만든다. 완료 조건(RED): `npm run lint`·`npm run check-types`의 새 위반 목록을 `specs/003-dependency-upgrade/verification.md`에 기록한다
- [X] T015 [US2] `webapp/src/**`의 lint·타입 위반을 동작을 바꾸지 않는 수정(자동 수정, import 순서, 타입 표기)으로 고친다. 동작을 바꿔야 하는 규칙만 `webapp/.eslintrc.json`에서 끄고 규칙·이유를 `specs/003-dependency-upgrade/verification.md`에 기록한다(FR-008)
- [X] T016 [US2] 단계 검사 7개를 실행해 기록하고(GREEN), 단계 ② 커밋을 만든다(`build(003): upgrade webapp build tooling to template`)

**Checkpoint**: 새 빌드 도구에서 웹앱 검사 4종 통과

---

## Phase 4: User Story 3 - 개발자가 실행 환경과 같은 기준으로 코드를 검사받는다 (Priority: P3) — 단계 ③·④

**Goal**: Mattermost 웹앱 라이브러리와 호스트 제공 라이브러리가 호스트 12.2 판과 같고, 호스트 제공 라이브러리는 번들에 들어가지 않는다

**Independent Test**: [quickstart.md 3·4절](quickstart.md#3-예전-경로제거-apisc-004)에서 예전 경로·제거 API가 0건, 번들에 들어간 호스트 라이브러리 0개, 주 판 5/5 일치

### 단계 ③ Mattermost 웹앱 라이브러리

근거: [research.md R3](research.md#r3-mattermost-redux-11-경로)

- [X] T017 [US3] `webapp/package.json`에서 `mattermost-redux`를 11.9.0으로 올리고 `@mattermost/types`·`@mattermost/client` 11.9.0을 더한다(`data-model.md` 웹앱 도구 목표 판의 mattermost-redux, @mattermost/types, @mattermost/client 행). `mattermost-redux` 11.9가 redux 5에 의존하므로 redux·react-redux도 `data-model.md` 호스트 제공 라이브러리의 redux, react-redux 행의 목표 판으로 올려 `devDependencies`로 옮기고 `@types/react-redux`를 뺀다(research.md R3). `npm ls redux`에 판이 하나만 보여야 한다. lockfile을 다시 만들고, 완료 조건(RED): `npm run check-types`의 오류 목록을 `specs/003-dependency-upgrade/verification.md`에 기록한다
- [X] T018 [US3] `webapp/src/**`의 `mattermost-redux/types/{store,users,emojis,channels}` import를 `@mattermost/types/*`로, `mattermost-redux/client/client4`의 `Client4` 클래스 import를 `@mattermost/client`로 옮긴다(research.md R3 표, 약 14곳)
- [X] T019 [US3] 타입 검사에서 드러난 selector·action의 시그니처·반환 타입 변화와 redux 5·react-redux 9 타입 변화를 같은 동작을 유지하도록 `webapp/src/**`에서 맞춘다. 완료 조건: `grep -rnE "mattermost-redux/types/(store|users|channels|emojis)|mattermost-redux/client/client4" webapp/src` 0건
- [X] T020 [US3] 단계 검사 7개와 `npm audit` 집계를 실행해 기록하고(GREEN), 단계 ③ 커밋을 만든다(`build(003): migrate to mattermost-redux 11, redux 5 and @mattermost/types`)

### 단계 ④ React 계열(호스트 기준)

근거: [research.md R4·R5](research.md#r4-react-계열호스트-기준), [contracts/host-libraries.md](contracts/host-libraries.md)

- [X] T021 [US3] `webapp/package.json`에서 호스트 제공 라이브러리를 `data-model.md` 호스트 제공 라이브러리의 react, react-dom, react-intl 행의 목표 판으로 맞추고 `devDependencies`로 옮긴다(redux·react-redux는 T017에서 끝남). `@types/react` 19.3.0·`@types/react-dom` 19를 쓰고, `data-model.md` 제거하는 의존성의 나머지(@emotion/react, @emotion/core, babel-plugin-typescript-to-proptypes, @types/react-intl, @types/react-bootstrap)를 뺀다. `core-js`·`memoize-one`은 템플릿·호환 판으로 맞추고 `react-custom-scrollbars` 4.2.1은 유지한다(`data-model.md` 웹앱 도구 목표 판.react-custom-scrollbars). lockfile을 다시 만들고 완료 조건(RED): 타입·빌드 오류 목록을 기록한다
- [X] T022 [US3] `webapp/webpack.config.js` externals에 `react-dom: 'ReactDOM'`, `react/jsx-runtime: 'ReactJSXRuntime'`, `react-intl: 'ReactIntl'`을 더한다([contracts/host-libraries.md](contracts/host-libraries.md#웹팩-externals))
- [X] T023 [P] [US3] `webapp/src/components/utils/emoji.tsx:49`의 함수 컴포넌트 `defaultProps`를 기본 매개변수로 옮긴다. 기본값과 렌더 결과는 같아야 한다
- [X] T024 [US3] `webapp/babel.config.js`의 preset-react를 automatic 런타임으로, `webapp/tsconfig.json`의 `jsx`를 `react-jsx`로 바꾼다(research.md R5). 템플릿의 `src/jsx_runtime.ts` 우회 파일과 별칭은 가져오지 않는다. 쓰지 않게 된 `React` 기본 import는 lint 규칙에 따라 정리한다
- [X] T025 [US3] React 19·react-intl 7·react-redux 9 타입에서 드러난 오류를 동작을 바꾸지 않게 `webapp/src/**`에서 고친다. `webapp/src/components/rhs/rhs_scrollbars.tsx`(react-custom-scrollbars)와 `webapp/src/components/user_popover/badge_list.tsx`(react-bootstrap)가 빌드되지 않거나 동작을 바꿔야 고쳐지면 구현을 멈추고 교체 여부를 사용자에게 묻는다
- [X] T026 [US3] [quickstart.md 3·4절](quickstart.md#4-호스트-제공-라이브러리-번들-제외sc-003)을 실행한다. 완료 조건: 예전 경로·제거 API 0건, `bundled host libs: 0`, `npm ls`의 주 판 5/5가 `data-model.md` 호스트 제공 라이브러리의 호스트 판과 일치
- [X] T027 [US3] 단계 검사 7개와 [quickstart.md 5절](quickstart.md#5-보안-취약점sc-008) `npm audit`를 실행해 기록하고(GREEN, `data-model.md` 보안 취약점 집계.critical = 0), 단계 ④ 커밋을 만든다(`build(003): align React family with OKR.BEST 12.2 host`). critical이 남으면 템플릿 밖 패키지를 올리거나 판을 고정하고 그 이유를 기록한다(FR-012). 서버 쪽 판정을 위해 `govulncheck` 실행 동의를 사용자에게 구한다. 동의하지 않으면 T034에서 푸시 후 Dependabot 수치로 판정하고, 둘 다 없으면 서버 쪽 SC-008을 미검증으로 기록한다. `webapp/dist/main.js` 크기를 T003 값과 함께 기록한다(목표 아님)

**Checkpoint**: 네 단계 커밋 완료(SC-006). SC-003·SC-004·SC-008 확인 가능

---

## Phase 5: User Story 1 - 관리자가 OKR.BEST 12.2에 플러그인을 설치하고 구성원이 그대로 쓴다 (Priority: P1) 🎯 MVP

**Goal**: 갱신한 배포판이 12.2 서버에서 켜지고 다섯 화면과 배지 부여가 갱신 전과 같이 동작한다

**Independent Test**: [quickstart.md 7절](quickstart.md#7-okrbest-122-서버-화면-확인sc-005-us1)

- [X] T028 [US1] 사용자에게 OKR.BEST 12.2 서버 주소와 관리자 계정을 요청한다. 받은 정보는 저장소·`specs/003-dependency-upgrade/verification.md`·커밋 메시지에 쓰지 않는다. 화면 비교를 위해 갱신 전 배포판(`master`에서 `make dist`)도 준비해 먼저 설치해 본다. 갱신 전 배포판이 12.2(React 19 호스트)에서 켜지지 않거나 화면이 깨지면 그 사실을 기록하고, 코드에서 정리한 기대 동작(다섯 화면의 구성 요소와 부여 흐름)을 비교 기준으로 쓴다
- [X] T029 [US1] `dist/com.okrbest.badges-0.2.2.tar.gz`를 사용자 제공 서버에 설치·활성화하고 quickstart 7절의 다섯 화면과 슬래시 명령 부여 흐름을 콘솔을 연 채 확인한다. 결과(서버 판, 화면별 결과, 콘솔 오류 수)를 `specs/003-dependency-upgrade/verification.md`에 기록한다. US1 시나리오 4는 12.2 미만 서버가 없으면 미검증으로 남긴다. 화면이 깨지면 멈추고 사용자에게 묻는다

**Checkpoint**: SC-005 확인. 이 확인 전에는 기능을 완료로 판정하지 않는다

---

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T030 [quickstart.md 6절](quickstart.md#6-새-clone-검사sc-001)대로 새 clone에서 7개 검사를 실행하고 결과(7/7)를 `specs/003-dependency-upgrade/verification.md`에 기록한다(SC-001)
- [X] T031 [P] `git diff master -- badgesmodel/ server/sqlstore/ build/ Makefile .github/`가 비어 있고 `plugin.json`의 `id`·`version`이 그대로인지 확인해 기록한다(FR-011, [contracts/server-compatibility.md](contracts/server-compatibility.md#바뀌지-않는-것fr-011))
- [X] T032 [P] `node .specify/scripts/check-workflow-wiring.mjs`를 실행해 기록한다(SC-007)
- [X] T033 requesting-code-review로 독립 리뷰를 받는다(diff, spec, contracts 전달. FR-007 화면 불변, FR-011 범위 중점). Critical·Important 지적을 해결하고 검사를 다시 실행해 `specs/003-dependency-upgrade/verification.md`에 기록한다
- [X] T034 `spec-docs/recognition/HANDOFF.md`·`spec-docs/recognition/03-roadmap.md`의 0-3 상태와 작업 환경 설명(Go 판, 웹앱 도구 판)을 갱신하고, `verification.md`에 SC-001~SC-008별 결과와 `npm audit` 전후 표를 정리해 문서 커밋을 만든다. T027에서 govulncheck를 실행하지 않았다면, 푸시를 사용자가 승인한 뒤 Dependabot 수치를 `data-model.md` 보안 취약점 집계 표의 갱신 후 행에 기록한다

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup(Phase 1)** → **단계 ①(Phase 2)** → **단계 ②(Phase 3, US2)** → **단계 ③·④(Phase 4, US3)** → **화면 확인(Phase 5, US1)** → **Polish(Phase 6)**
- 같은 `webapp/package.json`·lockfile을 단계마다 고치므로 단계끼리는 순차다(FR-010).
- US1은 P1이지만 네 단계를 모두 마친 배포판으로만 확인할 수 있어 마지막 스토리다. 단계 ① 뒤의 배포판으로 미리 설치해 보는 것은 선택이다.
- T030(새 clone)은 T029와 독립이라 서버 정보를 기다리는 동안 먼저 해도 된다.

### Within Each Phase

- 판 갱신(RED 기록) → 코드·설정 수정 → 단계 검사(GREEN) → 커밋 순서를 지킨다.
- 단계 검사가 하나라도 실패하면 다음 단계로 가지 않는다. 예상 밖 실패는 systematic-debugging으로 조사한다.

### Parallel Opportunities

- Phase 3: T009·T010·T011·T012는 서로 다른 설정 파일이라 병렬로 할 수 있다(T008 뒤, T014 전).
- Phase 4: T023은 다른 태스크와 파일이 겹치지 않는다.
- Phase 6: T031·T032는 병렬로 할 수 있다.

## Parallel Example: User Story 2

```text
T008 완료 후 함께 진행:
- T009 webapp/babel.config.js
- T010 webapp/tsconfig.json
- T011 webapp/.eslintrc.json
- T012 webapp/package.json의 jest 설정, webapp/tests/setup.tsx
```

## Implementation Strategy

### 단계별 증분

1. Setup과 기준선(T001~T003)
2. 단계 ① 서버 기준 → 커밋(T004~T007). 이 시점에도 배포판이 만들어진다
3. 단계 ② 빌드 도구 → 커밋(T008~T016)
4. 단계 ③ Mattermost 웹앱 라이브러리와 redux·react-redux → 커밋(T017~T020)
5. 단계 ④ React·react-dom·react-intl·JSX 런타임 → 커밋(T021~T027)
6. 12.2 서버 화면 확인(T028~T029). 이것이 MVP 판정(US1)이다
7. 새 clone·범위·구성 검사, 리뷰, 문서(T030~T034)

### 멈춤 조건

- `react-custom-scrollbars`·`react-bootstrap`이 React 19에서 동작하지 않을 때(T025, T029)
- critical 취약점이 템플릿 범위 안에서 사라지지 않을 때(T027). 판 고정이나 추가 갱신은 이유를 기록하고 진행한다

## Phase 7: Convergence

- [X] T035 푸시를 사용자가 승인한 뒤 GitHub Dependabot의 Go·npm 경보 수치를 `specs/003-dependency-upgrade/data-model.md` 보안 취약점 집계 표의 갱신 후 행과 `verification.md` SC-008 행에 기록해 서버 쪽 critical 0을 판정한다. govulncheck 실행에 동의하면 그 결과로 대신한다 per FR-012/SC-008 (partial)
