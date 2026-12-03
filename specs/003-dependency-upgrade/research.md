# Research: 서버 기준·의존성 갱신

조사일 2026-12-03. 기준: OKR.BEST 12.2.0(`okrbest/okrbest`), starter-template(`okrbest/okrbest-plugin-starter-template` master).

## R1. 서버 플러그인 API 모듈 v0.6.0

- **Decision**: `go get github.com/mattermost/mattermost/server/public@v0.6.0` 후 `go mod tidy`. `go.mod`의 go 지시어는 이 모듈이 요구하는 `1.26.10`이 된다. `server/utils.go`의 `model.SlackAttachment` → `model.MessageAttachment`, `model.ParseSlackAttachment` → `model.ParseMessageAttachment`로 바꾼다.
- **Rationale**: 저장소 복사본에서 사전 시험했다. 업그레이드 직후 빌드는 `undefined: model.SlackAttachment`로 실패했고, 이름만 바꾸자 `go build ./...`, `go vet ./...` 종료 코드 0, `go test ./server/...` 통과였다. 다른 API 변경은 드러나지 않았다. 구조체 필드는 같아서 동작은 바뀌지 않는다.
- **Alternatives considered**: 템플릿보다 낮은 판(v0.1.x 최신)에 머무르기. 템플릿·호스트와 어긋나 이후 기능에서 다시 올려야 하므로 제외.
- **참고**: `build/go.mod`(Go 1.22, server/public v0.1.9)는 `make apply`용 별도 모듈이라 그대로 둔다(FR-011). `badgesmodel`에 의존하는 외부 모듈이 없어 go 1.26.10 요구가 다른 저장소에 영향을 주지 않는다.

## R2. 웹앱 빌드 도구

- **Decision**: 템플릿과 같은 판으로 올리고 설정 파일을 템플릿 기준으로 맞춘다.
  - TypeScript 5.6.3. `tsconfig.json`은 템플릿처럼 `moduleResolution: "bundler"`, `jsx: "react-jsx"`, `types: ["jest", "node"]`로 한다. `@mattermost/types`의 하위 경로 export를 해석하려면 `bundler`가 필요하다.
  - Babel 7.29: `@babel/preset-env`(템플릿의 대상 브라우저), `@babel/preset-react`(automatic), `@babel/preset-typescript`. class-properties·optional-chaining 등 개별 플러그인과 `@babel/polyfill`은 preset-env에 포함되므로 뺀다.
  - webpack-cli 6.0.1, babel-loader 10.1.1, css-loader 7.1.5, style-loader 4.0.0. webpack은 5를 유지한다.
  - eslint 8.57.1 + `@typescript-eslint` 7.18.0 + `@mattermost/eslint-plugin` 1.1.0-0. `.eslintrc.json`은 템플릿을 가져온다.
  - jest 30.5.2 + `jest-environment-jsdom`, `@types/jest` 30, `@types/node` 24. jest 설정은 템플릿을 따르되 이 저장소의 `tests/setup.tsx`·`tests/i18n_mock.json`·`jest.resolver.js`를 쓴다. enzyme 직렬화기 설정을 뺀다.
- **Rationale**: 템플릿이 OKR.BEST 12.x 플러그인의 검증된 조합이다. 설정을 같이 맞춰야 이후 템플릿 변경을 따라가기 쉽다.
- **Alternatives considered**: 판만 올리고 설정은 유지. Babel 7.13 플러그인·eslint 7 설정이 새 판에서 경고·오류를 내므로 제외.
- **새 lint 규칙**: 위반은 동작을 바꾸지 않는 수정(자동 수정, import 순서, 타입 표기)으로 고친다. 동작을 바꿔야 하는 규칙만 끄고 `verification.md`에 규칙·이유를 남긴다(FR-008).

## R3. mattermost-redux 11 경로

- **Decision**: `mattermost-redux`·`@mattermost/types`·`@mattermost/client`를 11.9.0으로 올리고 import를 아래처럼 옮긴다.

  | 현재 | 이전 후 | 사용처 수 |
  |---|---|---|
  | `mattermost-redux/types/store` | `@mattermost/types/store` | 6 |
  | `mattermost-redux/types/users` | `@mattermost/types/users` | 3 |
  | `mattermost-redux/types/emojis` | `@mattermost/types/emojis` | 2 |
  | `mattermost-redux/types/channels` | `@mattermost/types/channels` | 1 |
  | `mattermost-redux/client/client4` | `@mattermost/client`(`Client4` 클래스) | 2 |
  | `mattermost-redux/types/actions`, `actions/*`, `selectors/entities/*`, `action_types`, `client` | 그대로 | 25 |

- **함께 올리는 것**: `mattermost-redux` 11.9.0은 `redux ^5.0.0`과 `redux-thunk ^3`에 직접 의존한다(`npm view`, 2026-12-03). 최상위 redux를 4로 두면 redux 5가 따로 중첩 설치되어 `Dispatch`·`Store`·thunk 타입이 어긋난다. 그래서 redux 5.0.1과 그 타입에 맞는 react-redux 9.3.1을 이 단계에서 올린다(호스트 판, R4 표 기준).
- **Rationale**: 11.9의 `mattermost-redux`에는 `types/actions`와 `client`(Client4 인스턴스 재수출)가 남아 있고, 엔티티 타입은 `@mattermost/types`로 옮겨졌다. 템플릿도 같은 구성을 쓴다.
- **Alternatives considered**: 경로 별칭으로 예전 import를 살리기. 오래된 경로가 남아 SC-004를 어기므로 제외.
- **남은 위험**: selector·action의 시그니처나 반환 타입이 바뀐 곳은 타입 검사에서 드러난다. 같은 동작을 유지하도록 맞춘다.

## R4. React 계열(호스트 기준)

- **Decision**: 개발용 판을 호스트와 맞춘다. react·react-dom 19.3.1, `@types/react` 19.3.0, `@types/react-dom` 19, react-intl 7.1.14, redux 5.0.1, react-redux 9.3.1. redux·react-redux는 R3의 이유로 단계 ③에서 먼저 올리고, 단계 ④는 React·react-dom·react-intl·JSX 런타임을 다룬다. 호스트 제공 라이브러리는 `devDependencies`로 두고 번들에 넣지 않는다([contracts/host-libraries.md](contracts/host-libraries.md)).
- **Rationale**: 호스트 `webapp/channels/src/plugins/export.ts`가 `window.React`, `ReactDOM`, `ReactJSXRuntime`, `ReactIntl`, `Redux`, `ReactRedux`, `ReactBootstrap`, `ReactRouterDom`, `PropTypes`를 제공한다(2026-12-03 확인). 실행 판과 같은 판으로 타입·lint를 검사해야 한다(US3). 템플릿은 React 18.2지만 사용자가 호스트 기준을 택했다.
- **React 19 점검 결과**: 웹앱 소스 검색에서 제거·무시 API 사용처는 함수 컴포넌트 `defaultProps` 1곳(`webapp/src/components/utils/emoji.tsx:49`)뿐이다. 문자열 ref, legacy context, `ReactDOM.render`, `findDOMNode`, `propTypes` 직접 사용은 없다. `defaultProps`는 기본 매개변수로 옮긴다. `babel-plugin-typescript-to-proptypes`는 React 19가 propTypes를 검사하지 않으므로 뺀다.
- **유지하는 라이브러리**: `react-custom-scrollbars` 4.2.1(사용처 `webapp/src/components/rhs/rhs_scrollbars.tsx`)과 호스트 `react-bootstrap`의 `Tooltip`·`OverlayTrigger`(사용처 `webapp/src/components/user_popover/badge_list.tsx`)는 빌드와 화면에서 확인한다. 동작하지 않으면 멈추고 사용자에게 묻는다.
- **기타**: `@emotion/*`는 `webapp/src`에서 쓰지 않으므로 뺀다. `@types/react-intl`(3.0)·`@types/react-redux`·`@types/react-bootstrap`은 라이브러리 자체 타입이나 호스트 판과 맞지 않으므로 뺀다. react-bootstrap 타입이 필요하면 호스트와 같은 판의 타입을 쓴다. `core-js`·`memoize-one`은 템플릿·호환 판으로 맞춘다.

## R5. JSX 런타임

- **Decision**: Babel을 automatic 런타임으로 바꾸고 웹팩 externals에 `react/jsx-runtime` → `ReactJSXRuntime`을 더한다. 템플릿의 `src/jsx_runtime.ts` 우회 파일은 가져오지 않는다.
- **Rationale**: 템플릿 주석이 "min_server_version이 12.0이 되면 우회 파일과 별칭을 지우고 `react/jsx-runtime`을 `ReactJSXRuntime`에 연결하라"고 안내한다. 최소 서버가 12.2이고 호스트가 `window.ReactJSXRuntime`을 제공한다. React의 JSX 런타임은 같은 주 판의 React에서만 동작하므로 번들에 넣으면 안 된다.
- **Alternatives considered**: classic 런타임(`React.createElement`) 유지. 동작은 같지만 템플릿·`tsconfig`의 `react-jsx`와 어긋나고 파일마다 `React` import가 필요하다. 호스트 전역 연결이 화면 확인에서 실패하면 classic으로 되돌린다.
- **검증**: 번들 모듈 목록에 `react/jsx-runtime` 구현이 없어야 한다([quickstart.md](quickstart.md)).

## R6. 보안 취약점 기준선

- **Decision**: 완료 기준은 critical 0건(FR-012, SC-008). high 이하는 전후 건수만 기록한다. 로컬 측정은 `npm audit --json`, 원격 측정은 GitHub Dependabot(푸시 후).
- **기준선(갱신 전)**:
  - `npm audit`(현재 lockfile): 전체 44건, critical 2(form-data, mattermost-redux), high 7, moderate 25, low 10.
  - GitHub Dependabot: 41건, 모두 npm(critical 1, high 23, moderate 13, low 4). Go 경고 없음.
- **Rationale**: 두 출처는 집계 방식이 달라 숫자가 다르다. 둘 다 기록한다. critical 두 건은 각각 `mattermost-redux` 5.33과 그 의존성(form-data)에서 오므로 단계 3에서 사라질 것으로 예상한다.
- **Go**: 갱신 전 Dependabot 경고가 없다. 갱신 후 판정은 ① `govulncheck`(모듈 캐시에 도구를 받으므로 실행 전 사용자 동의) ② 동의가 없으면 푸시 후 Dependabot 수치(푸시는 사용자 승인 후) 순서로 한다. 둘 다 없으면 서버 쪽 SC-008은 미검증으로 기록한다.
- **번들 크기**: `webapp/dist/main.js` 크기를 갱신 전후로 기록한다(목표 아님).

## R7. 화면 검증 서버

- **Decision**: 사용자가 검증할 때 주는 OKR.BEST 12.2 서버(로컬 또는 스테이징)와 관리자 계정으로 확인한다. 주소·계정은 대화로만 받고 저장소·`verification.md`에 쓰지 않는다. `verification.md`에는 "사용자 제공 12.2 서버"와 서버 판만 적는다.
- **Rationale**: Clarifications 2026-12-03. SC-005를 확인하기 전에는 완료로 판정하지 않는다.
- **설치 방식**: 시스템 콘솔의 플러그인 업로드 또는 `mmctl plugin add`. 기존 `com.mattermost.badges`가 켜져 있으면 같은 `/badges` 명령·봇·SQL 테이블을 쓰므로 먼저 끈다(0-2 README 안내).
- **US1 시나리오 4**(12.2 미만 서버의 설치 거부)는 서버가 `min_server_version`으로 처리하는 동작이다. 낮은 판 서버가 없으면 미검증으로 남기고, `server/manifest.go`의 값으로 대신 확인한다.
