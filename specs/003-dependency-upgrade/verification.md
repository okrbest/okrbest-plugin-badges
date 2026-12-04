# Verification: 서버 기준·의존성 갱신

분류: 전체 결합 흐름(로드맵 0-3) / 작업 위치: `.worktrees/003-dependency-upgrade`(브랜치 `003-dependency-upgrade`)

## 실행 방식

- 격리: using-git-worktrees. 메인 체크아웃을 `master`로 돌리고 `git worktree add .worktrees/003-dependency-upgrade 003-dependency-upgrade`.
- 실행: executing-plans 방식으로 tasks.md를 직접 순차 실행(단계가 같은 `package.json`을 순차로 고친다). 태스크 ID는 tasks.md의 T### 그대로.
- 환경: Node 24.13.1, 로컬 Go 1.24.6(`GOTOOLCHAIN=auto`), golangci-lint 없음(미실행).
- 단계 검사 7개: `go vet ./...`, `go test -race ./server/... ./badgesmodel/...`, `npm run lint`, `npm run check-types`, `npm test`, `npm run build`, `make dist`.

## 기준선(T003, 커밋 `29832ed`, 2026-12-03)

| 검사 | 종료 코드 | 비고 |
|---|---|---|
| go vet | 0 | |
| go test -race | 0 | `server` 패키지 통과. 나머지 패키지는 테스트 파일 없음 |
| npm run lint | 0 | eslint 7 규칙 |
| npm run check-types | 0 | TypeScript 4.9 |
| npm test | 0 | **테스트 파일 0개.** `--passWithNoTests`로 형식적 통과 |
| npm run build | 0 | |
| make dist | 0 | `dist/com.okrbest.badges-0.2.2.tar.gz` |
| check-workflow-wiring | 0 | `Workflow wiring OK: 3 integrations × 11 skills (fork)` |
| golangci-lint | 미실행 | 설치되어 있지 않음 |

- `webapp/dist/main.js`: 2,751,176 bytes
- `npm audit`: 전체 44(critical 2, high 7, moderate 25, low 10)
- 개발용 판(`npm ls`): react 17.0.2, react-intl 5.25.1, redux 4.0.5, react-redux 7.2.3, react-dom 없음(타입만)

## 단계 ① 서버 기준(T004~T007)

- T004: `plugin.json` `min_server_version` 5.12.0 → 12.2.0, `make apply`로 `server/manifest.go` 생성(같은 값 확인).
- T005: `go get github.com/mattermost/mattermost/server/public@v0.6.0` → go 지시어 1.22 → 1.26.10, toolchain 줄 제거(도구가 go1.26.11을 자동으로 받음). `go mod tidy` 종료 코드 0. 간접 의존성 다수 갱신(grpc 1.84, x/crypto 0.58 등).
  - RED: `go build ./...` 실패 — `server/utils.go:151:25: undefined: model.SlackAttachment` 외 3건.
- T006: `server/utils.go`의 `SlackAttachment`·`ParseSlackAttachment` → `MessageAttachment`·`ParseMessageAttachment`.
  - GREEN: `grep -rn SlackAttachment --include=*.go server badgesmodel` 0건, `go build`·`go vet` 0, `go test -race` 통과.
- T007 단계 검사: go vet 0, go test -race 0, lint 0, check-types 0, npm test 0(테스트 0개), build 0, make dist 0. 웹앱 결과·`main.js` 크기(2,751,176)·audit(44/critical 2)는 기준선과 같다.
- 범위: `git diff master -- badgesmodel/ server/sqlstore/ build/ Makefile .github/` 출력 없음.

## 단계 ② 웹앱 빌드 도구(T008~T016)

- T008: TypeScript 5.6.3(dependencies → devDependencies), Babel 7.29.7(core·preset-env·preset-react·preset-typescript), eslint 8.57.1, `@typescript-eslint` 7.18.0, `@mattermost/eslint-plugin` 1.1.0-0, eslint-plugin-import 2.32.0·react 7.37.5·react-hooks 4.6.0, jest 30.5.2 + jest-environment-jsdom 30.5.2, jest-junit 17, `@types/jest` 30.0.0, `@types/node` 24.19.2, webpack-cli 6.0.1, babel-loader 10.1.1, css-loader 7.1.5, style-loader 4.0.0.
  - 제거: enzyme 3종, `@types/enzyme`, babel-eslint, babel-jest, `@emotion/babel-preset-css-prop`, `@babel/polyfill`, 개별 Babel proposal·syntax 플러그인 4개, `@babel/cli`, `@babel/runtime`, eslint-import-resolver-webpack, jest-canvas-mock.
- T009: `babel.config.js`를 템플릿 preset 구성으로. JSX 런타임은 단계 ④까지 classic 유지. `babel-plugin-typescript-to-proptypes`는 단계 ④(T021)에서 패키지와 함께 뺀다.
- T010: `tsconfig.json`을 템플릿 기준(`module: esnext`, `moduleResolution: bundler`, `types: [jest, node]`, `include: [src, tests]`)으로. `jsx: react`(단계 ④까지), 기존 `typeRoots`(`src/types`)는 유지.
- T011: `.eslintrc.json`을 템플릿(`plugin:@mattermost/react`)으로. `react/jsx-uses-react`·`react/react-in-jsx-scope` 끄기는 JSX 런타임을 바꾸는 단계 ④(T024)에서 넣는다.
- T012: jest 설정을 템플릿 기준(jsdom, `testEnvironmentOptions.url`)으로. `tests/setup.tsx`의 enzyme 설정 제거. `jest.resolver.js`(jest 26의 `node:` 접두사 우회)는 jest 30에서 필요 없어 삭제. `--passWithNoTests`는 테스트 0개라 유지.
- T013: `webpack.config.js`의 `resolve.extensions`에서 webpack 5가 쓰지 않는 `'*'` 제거. SCSS(`.scss` 7개)와 PNG(`apple-sheet.png`)를 쓰므로 sass-loader·file-loader 규칙은 유지.
- T014 RED: 새 규칙 기준 lint 172건(24개 파일) — import/order 106, consistent-type-imports 48, semi 10, react/jsx-indent 3, type-annotation-spacing 2, ban-ts-comment 1, no-restricted-imports 1, array-type 1. 타입 오류 0건.
- T015 수정(동작 불변): `eslint --fix`로 167건 자동 수정(import 정리·세미콜론·타입 표기). 자동 수정 diff에서 import 외 변경은 `;`·공백·`Array<…>` 표기뿐임을 확인.
  - `src/components/rhs/rhs_scrollbars.tsx`: JSX 닫는 괄호 줄바꿈(서식).
  - `src/actions/actions.ts`: `@ts-ignore` 제거. `@ts-expect-error`로 바꾸자 TS2578(쓰지 않는 지시문)이 나와 지시문 자체가 필요 없음을 확인.
  - **끈 규칙**: `src/components/user_popover/badge_list.tsx`의 `react-bootstrap` import 한 줄에서 `no-restricted-imports`. 규칙은 호스트 내부 래퍼(`components/overlay_trigger`)를 쓰라고 하지만 플러그인에는 제공되지 않는다. 바꾸면 툴팁 동작이 바뀐다(FR-007).
- T016 단계 검사: go vet 0, go test -race 0, lint 0, check-types 0, npm test 0(테스트 0개), build 0, make dist 0.
  - `main.js` 2,705,060 bytes(기준선 2,751,176). build의 sass `legacy-js-api` 경고는 기준선에도 있다(14줄).
  - `npm audit`: 전체 33(critical 2, high 1, moderate 30, low 0).

## 단계 ③ Mattermost 웹앱 라이브러리와 redux(T017~T020)

- T017: `mattermost-redux` 11.9.0, `@mattermost/types`·`@mattermost/client` 11.9.0, redux 5.0.1·react-redux 9.3.1(dependencies → devDependencies), `@types/react-redux` 제거. `npm ls redux`에 5.0.1 하나만 보임(모두 deduped).
  - RED: `tsc` 오류 22건 — 예전 경로 모듈 없음(TS2307) 14건, `GenericAction` 없음(TS2305) 2건, `reselect` 모듈 없음 1건과 그에 딸린 암시적 any 5건.
- T018: 타입 import를 `@mattermost/types/{store,users,channels,emojis}`로, `Client4` 클래스·`ClientError`를 `@mattermost/client`로 옮김. 그대로 두는 경로(`mattermost-redux/client`의 Client4 인스턴스, actions, selectors)는 유지.
- T019:
  - `GenericAction`(mattermost-redux 11에서 제거) → redux의 `AnyAction`(같은 모양: `type` + 임의 필드). `src/index.tsx`, `src/reducers/index.ts`, `src/types/mattermost-webapp/index.d.ts`.
  - `reselect`는 예전에 mattermost-redux 5를 통해 간접 설치되던 패키지였다. 새 의존성을 더하지 않고 `mattermost-redux/selectors/create_selector`(reselect 4 기반, 첫 인자로 이름)로 바꿈(`src/selectors/index.ts`, selector 5개).
  - `src/components/rhs/user_badge_row.tsx`: 12.2 타입에서 `UserCustomStatus.duration`이 필수가 됨. 요청 본문을 바꾸지 않으려고(FR-007) 값은 그대로 두고 `as UserCustomStatus`로 단언. **배지로 상태 설정 동작은 T029 화면 확인에서 확인한다.**
  - GREEN: 예전 경로 import 0건(`grep -rnE "mattermost-redux/types/(store|users|channels|emojis)|mattermost-redux/client/client4" webapp/src`), tsc 0, lint 0.
- T020 단계 검사: go vet 0, go test -race 0, lint 0, check-types 0, npm test 0(테스트 0개), build 0, make dist 0.
  - `main.js` 3,725,304 bytes(단계 ② 2,705,060). 번들에 들어가는 mattermost-redux 11의 새 의존성 때문이다(plan Performance Goals, 기록만).
  - `npm audit`: 전체 24(**critical 0**, high 0, moderate 24, low 0).

## 단계 ④ React 계열(T021~T027)

- T021: react·react-dom 19.3.1, react-intl 7.1.14(dependencies → devDependencies), `@types/react`·`@types/react-dom` 19.3.0(호스트와 같은 판), core-js 3.51.0(템플릿 판), memoize-one 6.0.0(최신, 유지), react-custom-scrollbars 4.2.1(유지).
  - 제거: `@emotion/react`, `@emotion/core`, `babel-plugin-typescript-to-proptypes`(Babel 설정에서도 제거), `@types/react-intl`, 그리고 `webapp/src`에서 쓰지 않는 `@types/react-router-dom`·`@types/react-transition-group`(FR-009).
  - `@types/react-bootstrap`은 빼지 않고 호스트와 같은 0.32.37로 올림. `badge_list.tsx`가 `Tooltip`·`OverlayTrigger` 타입을 쓰고, 호스트도 같은 타입 판을 쓴다(research.md R4 "호스트와 같은 판의 타입").
  - `npm ls`의 `react-custom-scrollbars` peer 범위(`^16` 이하) 불일치는 React 17일 때도 같았고 `--legacy-peer-deps` 설치 방식에서 무시된다. 소스는 클래스 컴포넌트·콜백 ref만 쓴다(research.md).
  - tsc 오류 0건(React 19 타입에서 새 오류 없음).
- RED(이 단계의 실패 검사): quickstart 4절 번들 검사 `bundled host libs: 6`(react-intl 6개 모듈), 제거 API 검색 1건(`src/components/utils/emoji.tsx:49` `defaultProps`).
- T022: externals에 `react-dom: ReactDOM`, `react/jsx-runtime: ReactJSXRuntime`, `react-intl: ReactIntl` 추가.
- T023: `RenderEmoji`의 `defaultProps`(`emojiStyle: {}`, `size: 16`, 쓰이지 않는 `emoji: ''`)를 기본 매개변수 `emojiStyle = {}`, `size = 16`으로 옮김. 렌더 결과는 같다.
- T024: preset-react `runtime: 'automatic'`, tsconfig `jsx: react-jsx`, `.eslintrc.json`에 템플릿의 `react/jsx-uses-react`·`react/react-in-jsx-scope` off 추가. 템플릿의 `src/jsx_runtime.ts` 우회 파일은 가져오지 않음. 기존 `import React`는 `React.CSSProperties` 등 타입 참조가 있고 lint가 요구하지 않아 그대로 둠.
- T025: React 19·react-intl 7·react-redux 9 타입에서 고칠 오류 없음. `rhs_scrollbars.tsx`·`badge_list.tsx` 빌드 정상. 화면 동작은 T029에서 확인.
- T026(SC-003·SC-004): 예전 경로 import 0, 제거 API 0(`defaultProps|findDOMNode|ReactDOM.render|contextTypes|childContextTypes`), 문자열 ref 0, `bundled host libs: 0`, externals `React, ReactIntl, ReactJSXRuntime, ReactRedux, Redux, ReactBootstrap, PropTypes`(`react-dom`은 소스가 import하지 않아 목록에 없음). 개발용 판: react 19.3.1, react-dom 19.3.1, react-intl 7.1.14, redux 5.0.1, react-redux 9.3.1 — 호스트 주 판(19, 19, 7, 5, 9)과 5/5 일치.
- T027 단계 검사: go vet 0, go test -race 0, lint 0, check-types 0, npm test 0(테스트 0개), build 0, make dist 0. 주석 문구 수정 뒤 lint·tsc·build·make dist를 다시 실행해 모두 0.
  - `main.js` 3,664,208 bytes.
  - `npm audit`: 전체 24(**critical 0**, high 0, moderate 24, low 0). 갱신 전 44(critical 2, high 7, moderate 25, low 10).
  - Go 쪽 SC-008: `govulncheck` 실행 동의를 사용자에게 요청 중. 동의가 없으면 T034에서 푸시 후 Dependabot 수치로 판정한다.

## 마무리 검사(T030~T032)

- T030(SC-001): `git -c core.autocrlf=false archive HEAD`(커밋 `8424929`)를 빈 디렉터리에 풀고 `npm ci --ignore-scripts --legacy-peer-deps`(0) 후 7개 검사 — go vet 0, go test -race 0, lint 0, check-types 0, npm test 0(테스트 0개), build 0, make dist 0. **7/7 통과.** worktree 세션에서 저장소 밖으로 `git clone`하는 명령이 거부되어 `git archive`로 대신했다. 추적 파일만 들어 있고 `node_modules`·미추적 파일이 없다는 점은 새 clone과 같다.
- T031(FR-011): `git diff --stat master -- badgesmodel/ server/sqlstore/ build/ Makefile .github/` 출력 없음. `plugin.json` `id` `com.okrbest.badges`, `version` `0.2.2` 그대로.
- T032(SC-007): `node .specify/scripts/check-workflow-wiring.mjs` 종료 코드 0, `Workflow wiring OK: 3 integrations × 11 skills (fork)`.

## 코드 리뷰(T033)

- 방식: requesting-code-review. 독립 리뷰 서브에이전트(opus)에게 범위 `29832ed..8424929`, spec·plan·research·contracts·verification, ledger의 판단 기록을 넘겼다. 리뷰어는 gate를 직접 실행하지 않고, diff와 `node_modules`, 호스트 `export.ts`, 호스트의 사용자 상태 검증 코드, 빌드된 `dist/main.js`를 읽었다.
- 결과: Critical 0, Important 0, Minor 5. 판정: "12.2 화면 확인(T029) 통과 후 병합 가능".
- 리뷰어가 확인한 근거(요약): 번들의 externals가 호스트 전역을 가리키고 React·react-intl·`jsxDEV` 코드가 번들에 없다. debug 빌드도 `react/jsx-runtime`만 쓴다. 호스트 `CustomStatus.AreDurationAndExpirationTimeValid`가 빈 duration을 허용하므로 `as UserCustomStatus` 단언은 안전하다. `@mattermost/client` 11.9의 `Client4`는 예전과 같은 상대 URL·쿠키 인증·CSRF 방식이다. `create_selector`는 reselect 4와 같다. `react-custom-scrollbars`는 React 19에서 제거된 API를 쓰지 않는다. v0.6.0에서 쓰는 pluginapi 호출이 모두 남아 있다. lint 자동 수정은 형식만 바꿨다.
- Minor 처리:
  - 반영: `.eslintrc.json`의 `header/header: off` 이유를 남긴다 → 템플릿과 같은 설정이며, 이 포크의 소스는 라이선스 헤더 규칙을 따르지 않는다(`webapp/src`의 ts·tsx 30개 중 7개에만 헤더가 있다). 끄지 않으면 헤더가 없는 기존 파일 전부에 헤더를 추가해야 하는데, 이는 동작과 무관한 대량 변경이다(FR-008).
  - 보류: `@mattermost/client`를 런타임 import하는데 devDependency에 있다. webpack이 모두 번들하므로 동작에는 영향이 없다.
  - 보류: `src/index.tsx`의 선행 빈 줄과 위치가 어긋난 `import/no-unresolved` disable 주석(형식).
  - 보류: 호스트 제공 라이브러리 판을 두 곳에서 관리한다(contracts에 이미 적혀 있다).
  - 보류: 번들 크기 증가(이미 기록됨).
- 리뷰어가 T029에서 확인하라고 한 항목: 프로필 팝오버의 react-bootstrap 툴팁, RHS 스크롤, "Set status to this badge", 사용자 지정 이모지 배지 표시.

## 화면 확인(T028~T029)

- 대상 서버: 이 기기의 로컬 개발 서버(OKR.BEST 12.2.0, `localhost:8065`). 로컬 모드 소켓으로 배포하므로 계정 정보가 필요 없다. QA 팀 `badgesqa`와 QA 계정 2개(`badgesqa-admin`·`badgesqa-member`)를 로컬 모드로 만들었다. 비밀번호는 저장소에 두지 않는다.
- 설치·활성화(US1 시나리오 1): 갱신 전 배포판(`min_server_version` 5.12.0)과 갱신 후 배포판(12.2.0)을 `build/bin/pluginctl deploy`로 차례로 올렸고, 둘 다 `active`가 되었다. 현재는 갱신 후 배포판이 올라가 있다.
- **이미 있던 결함 발견(0-3과 무관)**: 배지 유형 만들기 대화상자를 서버 API(`/api/v4/actions/dialogs/submit` → `/createType`)로 제출하면 갱신 전·후 모두 실패한다.
  - 갱신 전: `failed to insert type …: pq: unsupported jsonb version number 123`
  - 갱신 후: 같은 오류에 `(XX000)`이 붙는다.
  - 원인: `server/sqlstore/type_store.go:18-19`가 권한 정보(`can_grant`·`can_create`)를 `[]byte`로 jsonb 컬럼에 넘긴다. lib/pq는 `[]byte`를 바이너리 형식으로 보내고, PostgreSQL은 jsonb 바이너리의 첫 바이트를 판 번호로 읽는데 그 자리에 JSON의 `{`(123)가 온다. KV→SQL 이전 커밋(`c87faa5`)부터 있던 코드다.
  - 영향: 새 DB에서 배지 유형을 만들 수 없어 배지 만들기·부여·화면의 배지 표시를 확인할 수 없다.
  - **해결(별도 국소 버그 수정, master `29bf4c9`)**: 분류 6(국소 버그 수정)으로 `fix/type-jsonb-binary` 브랜치에서 고쳤다. 권한 정보를 문자열(텍스트 JSON)로 넘기도록 `marshalPermissionScheme`을 바꿨고, 같은 함수를 쓰는 KV→SQL 유형 이전 경로도 함께 고쳐졌다. 이 브랜치는 그 위로 rebase했다.
    - 회귀 테스트: `server/sqlstore/type_store_test.go`(`binary_parameters=yes`, 임시 스키마). 수정 전에는 위 오류로 실패했고(RED), 수정 후에는 통과했다(GREEN). `BADGES_TEST_POSTGRES_DSN`이 없으면 건너뛴다. DSN은 실행할 때 서버 설정에서 읽고 저장소에 두지 않는다.
    - 독립 리뷰: Critical·Important 없음, 병합 가능. Minor M1(URL이 아닌 DSN 안내)은 반영했다. M2(KV 이전 경로 전용 테스트), M3(CI에서 Go 테스트를 돌리지 않음), M4(플러그인 RPC SQL 경로는 단위 테스트가 거치지 않음; 아래 실제 서버 확인으로 대신함), M5(강제 종료 시 임시 스키마가 남음)는 보류했다.
    - rebase 후 확인: 게이트 7/7 통과, audit critical 0. 회귀 테스트도 0-3 의존성에서 통과했다. 갱신 후 배포판을 로컬 12.2.0에 다시 올렸고, `/createType`이 200을 돌려주며 `badge_types`에 권한 JSON이 올바르게 저장되었다.
- 브라우저 준비: Playwright(호스트 e2e 도구, Chromium 151)를 처음 실행했을 때는 시스템 라이브러리(`libnspr4`, `libnss3`, `libasound2t64`)가 없어 뜨지 않았다. 사용자가 이 라이브러리를 설치한 뒤에 실행했다.
- 확인 데이터: QA 유형 1개, 배지 14개(사용자 정의 이모지 `qabadge` 배지 1개 포함)를 만들어 `badgesqa-member`에게 부여했다. 실행할 때마다 슬래시 명령 부여용 배지를 1개씩 더 만들었다.
- 비교 방법: 같은 서버와 같은 데이터에서 갱신 전 웹앱(master `29bf4c9` 빌드)과 갱신 후 배포판을 차례로 설치하고, 같은 스크립트로 확인했다. 화면 언어는 한국어, 브라우저는 headless Chromium이다.

| 확인 항목 | 갱신 전 | 갱신 후 |
|---|---|---|
| 채널 헤더 버튼: 12.2는 앱 바가 켜져 있으면 헤더에 따로 그리지 않는다(호스트 동작) | 헤더 0개 | 헤더 0개 |
| 앱 바 아이콘으로 RHS 전체 배지 열기 | 통과 | 통과 |
| RHS 목록 스크롤(react-custom-scrollbars) | 통과(scrollTop 0→901) | 통과(scrollTop 0→997) |
| 사용자 정의 이모지 배지 이미지(`/api/v4/emoji/<id>/image` 200) | 통과 | 통과 |
| 앱 바 아이콘으로 RHS 닫기 | 통과 | 통과 |
| 프로필 팝오버 배지(최대 7개)와 더보기 버튼 | 통과 | 통과 |
| 배지에 마우스를 올리면 react-bootstrap 툴팁(부여자·부여일) | 통과 | 통과 |
| 팝오버에서 배지 부여 대화상자 열기 | 통과 | 통과 |
| `/badges grant --user … --badge …` 부여 | 통과 | 통과 |
| 내 배지 RHS의 "이 뱃지를 상태로 설정"으로 사용자 지정 상태 설정 | 통과 | 통과 |

- 화면 비교: RHS 전체 배지 목록과 프로필 팝오버의 배치·아이콘·글자는 갱신 전후가 같다. RHS 제목의 글리프가 깨지는 것은 두 판 모두 같으며, headless 환경의 글꼴 문제로 보인다.
- 콘솔 오류(관리자·멤버 세션 합계):
  - 호스트 403: 갱신 전 3건, 갱신 후 3건. 플러그인 요청이 아니며 두 판에 모두 나온다.
  - `/api/v4/emoji/name/<시스템 이모지>` 404: 갱신 전 46건, 갱신 후 0건. 예전 번들은 시스템 이모지도 사용자 정의 이모지 API로 찾았다.
  - React 개발 모드 경고 `Each child in a list should have a unique "key" prop`: 두 판 모두 세션마다 1건. 프로필 팝오버를 열 때 나온다. 원인은 `webapp/src/components/user_popover/badge_list.tsx`가 key 없이 배열에 넣는 배지 요소다. 갱신 전부터 있던 플러그인 경고이며, 개발 모드 호스트에서만 출력된다.
    - **해결(분류 6 국소 버그 수정, 이 브랜치 커밋 `9c0a35f`)**: 사용자가 별도 수정을 골랐다. master의 jest 26 환경은 `node:stream`을 해석하지 못해 컴포넌트 테스트를 하나도 돌릴 수 없으므로, 사용자 결정에 따라 테스트 환경이 갖춰진 이 브랜치에 별도 커밋으로 넣었다.
    - 수정: 팝오버 배지 요소에 `key={`${badge.id}-${badge.time}`}`를 붙였다. 같은 배지를 여러 번 받을 수 있고(`multiple`), 서로 다른 배지의 부여 시각이 같을 수 있어 둘을 묶었다.
    - 회귀 테스트: `webapp/src/components/user_popover/badge_list.test.tsx`. 수정 전에는 key가 null이라 실패했고(RED), 수정 후에는 통과한다. key를 `badge.id`만으로 바꾸면 실패하는 것도 확인했다.
    - 독립 리뷰: Critical·Important 없음, 병합 가능. 같은 id 데이터를 테스트에 넣으라는 Minor는 반영했다. 다음 Minor는 보류했다.
      - `rhs/user_badges.tsx:118`의 `key={badge.time}`, `rhs/badge_details.tsx:116`의 `key={ownership.time}`: 같은 밀리초에 동시에 부여할 때만 겹친다.
      - 테스트가 `#contentContainer`의 첫 자식이라는 위치에 의존한다.
    - 확인: 게이트 7/7 통과, audit critical 0. 다시 배포한 뒤 같은 화면 스크립트로 확인했다. 10개 항목이 모두 통과했고, key 경고는 0건이었다.
  - 남은 콘솔 오류는 호스트 403(`/api/v4/trial-license/prev` 등) 3건뿐이다. 플러그인에서 나온 오류는 0건이다.
- US1 시나리오 4(12.2 미만 서버에서 설치 거부): 12.2 미만 서버가 없어 미검증이다.
- 스크린숏과 스크립트는 저장소 밖 임시 경로에 두었고, 저장소에는 넣지 않았다.

## 최종 확인(T034, 2026-12-04, 커밋 `8e4265e`)

- 새 트리 검사(SC-001 재실행): 두 결함 수정과 테스트가 들어온 뒤라 다시 실행했다. `git archive HEAD`를 빈 디렉터리에 풀고 `npm ci --ignore-scripts --legacy-peer-deps`(0) 후 7개 검사를 돌렸다.
  - go vet 0, go test -race 0, lint 0, check-types 0, npm test 0(테스트 1개 통과), build 0, make dist 0. **7/7 통과.**
  - `server/sqlstore` 회귀 테스트는 `BADGES_TEST_POSTGRES_DSN`이 없으면 건너뛴다. DSN을 넣은 실행은 위 화면 확인 절에 기록했다.
- 구성 검사: `check-workflow-wiring` 종료 코드 0.

### npm audit 전후

| 시점 | 전체 | critical | high | moderate | low |
|---|---|---|---|---|---|
| 갱신 전(T003) | 44 | 2 | 7 | 25 | 10 |
| 단계 ② 뒤 | 33 | 2 | 1 | 30 | 0 |
| 단계 ③ 뒤 | 24 | 0 | 0 | 24 | 0 |
| 갱신 후(T034) | 24 | **0** | 0 | 24 | 0 |

### 성공 기준

| 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 새 저장소에서 7개 검사 성공 | 통과 | 위 새 트리 검사 7/7 |
| SC-002 `min_server_version` 12.2.0, server/public 템플릿 판 | 통과 | `plugin.json` 12.2.0, `go.mod` server/public v0.6.0(T004~T005) |
| SC-003 호스트 라이브러리 5종 주 판 일치, 번들 미포함 | 통과 | 5/5 일치, `bundled host libs: 0`(T026) |
| SC-004 예전 경로 import·제거 API 0건 | 통과 | 모두 0건(T026) |
| SC-005 12.2에서 다섯 화면·부여 흐름이 갱신 전과 같고 플러그인 콘솔 오류 0건 | 통과(1건 미검증) | 10개 항목 모두 갱신 전과 같다. 플러그인 콘솔 오류 0건(key 경고 수정 뒤). 12.2 미만 서버에서 설치를 거부하는지(US1 시나리오 4)는 해당 서버가 없어 미검증이다 |
| SC-006 단계 4개가 각각 검사를 통과한 커밋 | 통과 | `24a1f12`·`c49e18d`·`8ff53d3`·`4f44545`(master `29bf4c9` 위로 rebase한 뒤의 해시), 단계마다 7/7 |
| SC-007 워크플로 구성 검사 통과 | 통과 | 위 구성 검사 |
| SC-008 critical 0건 | 통과 | 웹앱: npm audit critical 0. 서버: govulncheck critical 0(아래 T035) |

### 서버 의존성 취약점(T035, 2026-12-04)

- 사용자 동의를 받아 `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`(v1.10.0)를 실행했다. 종료 코드 0. "Your code is affected by 0 vulnerabilities": 플러그인 코드가 호출하는 취약 함수는 없다.
- govulncheck는 심각도를 주지 않으므로 공개 ID로 GitHub 권고 DB의 등급을 조회했다.

| ID | 모듈 | 등급 | 수준 | 고친 판 |
|---|---|---|---|---|
| GO-2026-6860 / CVE-2026-78661 | golang.org/x/net v0.61.0 | high | 패키지 import(호출 없음) | v0.62.0 |
| GO-2026-6866 / CVE-2026-97045 | golang.org/x/net v0.61.0 | medium | 패키지 import(호출 없음) | v0.62.0 |
| GO-2026-6278 / GHSA-w67g-5rqw-f597 | github.com/gorilla/websocket v1.5.3 | medium | 패키지 import(호출 없음) | 정식 판 없음(커밋만) |
| GO-2026-4503 / CVE-2026-26958 | filippo.io/edwards25519 v1.1.0 | low | 패키지 import(호출 없음) | v1.1.1 |
| GO-2026-5932 | golang.org/x/crypto v0.58.0 (`openpgp`) | 등급 없음(유지 중단 안내) | 모듈만 요구, 패키지 미사용 | — |

- critical은 0건이다. FR-012에 따라 high 이하는 해소하지 않고 기록만 한다. 모두 server/public v0.6.0을 거쳐 들어오는 간접 의존성이다.
