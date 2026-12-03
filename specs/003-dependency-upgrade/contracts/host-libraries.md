# Contract: 호스트 제공 라이브러리

플러그인 웹앱 번들(`webapp/dist/main.js`)과 OKR.BEST 12.2 호스트 웹앱 사이의 계약이다.
호스트는 `webapp/channels/src/plugins/export.ts`에서 아래 전역을 제공한다(2026-12-03 확인).

## 웹팩 externals

| import 지정자 | 호스트 전역 | 현재 | 목표 |
|---|---|---|---|
| `react` | `React` | ✓ | ✓ |
| `react-dom` | `ReactDOM` | – | ✓ |
| `react/jsx-runtime` | `ReactJSXRuntime` | – | ✓ |
| `react-intl` | `ReactIntl` | –(번들 포함) | ✓ |
| `redux` | `Redux` | ✓ | ✓ |
| `react-redux` | `ReactRedux` | ✓ | ✓ |
| `react-bootstrap` | `ReactBootstrap` | ✓ | ✓ |
| `react-router-dom` | `ReactRouterDom` | ✓ | ✓ |
| `prop-types` | `PropTypes` | ✓ | ✓ |

- 개발 모드 JSX(`react/jsx-dev-runtime`)는 production 빌드에서 쓰지 않는다. 개발 빌드에서 필요하면 `ReactJSXDevRuntime`에 연결한다.
- 플러그인은 위 라이브러리를 `devDependencies`로 두고 타입 검사·테스트에만 쓴다. 개발용 주 판은 호스트 주 판과 같아야 한다([data-model.md](../data-model.md#호스트-제공-라이브러리)).

## 판의 기준

| 라이브러리 | 호스트 12.2 판 |
|---|---|
| react, react-dom | 19.3.1 |
| react-intl | 7.1.14 |
| redux | 5.0.1 |
| react-redux | 9.3.1 |

호스트 판이 바뀌면 이 표와 개발용 판을 같이 바꾼다. 템플릿과 다르면 호스트를 따른다.

## 사용 규칙

- 호스트 React 19에서 없어지거나 무시되는 API(함수 컴포넌트 `defaultProps`, 문자열 ref, legacy context, `ReactDOM.render`, `findDOMNode`)를 쓰지 않는다(FR-006).
- 다국어는 기존처럼 플러그인 루트에서 `IntlProvider`와 `getMessages`(`webapp/src/i18n`)로 감싼다. react-intl 구현은 호스트 것을 쓴다.
- `react-custom-scrollbars`는 호스트가 제공하지 않으므로 번들에 들어간다. 이 라이브러리는 호스트 React를 external로 참조한다.

## 검증

- 번들 모듈 목록에 `node_modules/react/`, `react-dom/`, `react-intl/`, `redux/`, `react-redux/` 구현이 0개다([quickstart.md](../quickstart.md#4-호스트-제공-라이브러리-번들-제외)).
- 사용자 제공 12.2 서버에서 다섯 화면이 콘솔 오류 없이 열린다(SC-005).
