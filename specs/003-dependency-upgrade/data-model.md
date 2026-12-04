# Data Model: 서버 기준·의존성 갱신

이 기능은 저장 데이터를 바꾸지 않는다. SQL 스키마, KV 키, `badgesmodel` 타입은 그대로다(FR-011).
아래는 검증 대상이 되는 구성 값이다.

## 최소 서버 판

| 필드 | 원천 | 현재 | 목표 |
|---|---|---|---|
| `min_server_version` | `plugin.json` | 5.12.0 | 12.2.0 |
| 생성 값 | `server/manifest.go` | `plugin.json`에서 생성 | `make apply`로 다시 생성 |

- 규칙: 원천은 `plugin.json` 하나다. 생성 파일은 손으로 고치지 않는다(원칙 II).
- 상태: 서버는 판이 낮으면 활성화를 거부한다(US1 시나리오 4).

## 서버 플러그인 API 모듈

| 필드 | 원천 | 현재 | 목표 |
|---|---|---|---|
| `github.com/mattermost/mattermost/server/public` | `go.mod` | v0.1.9 | v0.6.0 |
| go 지시어 | `go.mod` | 1.22(toolchain go1.22.8) | 1.26.10(모듈 요구) |
| Go 모듈 경로 | `go.mod` | `github.com/larkox/mattermost-plugin-badges` | 그대로 |

## 호스트 제공 라이브러리

웹앱이 번들에 넣지 않고 호스트 전역에서 받는 라이브러리. 개발용 판의 기준은 호스트(OKR.BEST 12.2 웹앱)다. 목록과 전역 이름은 [contracts/host-libraries.md](contracts/host-libraries.md)에 있다.

| 라이브러리 | 현재 개발용 판 | 호스트 판 | 목표 | SC-003 대상 |
|---|---|---|---|---|
| react | 17.0.2 | 19.3.1 | 19.3.1 | ✓ |
| react-dom | 17.0.3(타입) | 19.3.1 | 19.3.1 | ✓ |
| react-intl | 5.25.1(번들 포함) | 7.1.14 | 7.1.14 | ✓ |
| redux | 4.0.5 | 5.0.1 | 5.0.1 | ✓ |
| react-redux | 7.2.3 | 9.3.1 | 9.3.1 | ✓ |

- 규칙: 주 판이 호스트와 같다. 번들 모듈 목록에 이 라이브러리 구현이 없다.
- 갱신 단계: redux·react-redux는 단계 ③(`mattermost-redux` 11.9가 redux 5에 의존), react·react-dom·react-intl은 단계 ④.

## 웹앱 도구 목표 판(템플릿 기준)

| 패키지 | 현재 | 목표 |
|---|---|---|
| mattermost-redux | 5.33.1 | 11.9.0 |
| @mattermost/types, @mattermost/client | 없음 | 11.9.0 |
| typescript | 4.9.5 | 5.6.3 |
| @babel/core, @babel/cli, @babel/runtime, @babel/preset-env, @babel/preset-react, @babel/preset-typescript | 7.13 | 7.29.x(템플릿 판) |
| eslint / @typescript-eslint | 7.24.0 / 4.22.0 | 8.57.1 / 7.18.0 |
| @mattermost/eslint-plugin | 없음 | 1.1.0-0 |
| jest / @types/jest | 26.6.3 / 26.0.22 | 30.5.2 / 30.0.0 |
| webpack-cli | 4.10.0 | 6.0.1 |
| babel-loader / css-loader / style-loader | 8.4.1 / 5.2.4 / 2.0.0 | 10.1.1 / 7.1.5 / 4.0.0 |
| react-custom-scrollbars | 4.2.1 | 4.2.1(유지) |

## 제거하는 의존성

enzyme, enzyme-adapter-react-16, enzyme-to-json, @types/enzyme, babel-eslint, @emotion/react, @emotion/core, @emotion/babel-preset-css-prop, babel-plugin-typescript-to-proptypes, @babel/polyfill, 개별 Babel proposal 플러그인, @types/react-intl, @types/react-redux, @types/react-bootstrap. 사용처가 없거나 새 판에 포함된 것이다. 구현 중 사용처가 드러나면 남기고 이유를 기록한다.

## 보안 취약점 집계

| 출처 | 시점 | 전체 | critical | high | moderate | low |
|---|---|---|---|---|---|---|
| npm audit | 갱신 전 | 44 | 2 | 7 | 25 | 10 |
| GitHub Dependabot | 갱신 전 | 41 | 1 | 23 | 13 | 4 |
| npm audit | 갱신 후(2026-12-04, `8e4265e`) | 24 | **0** | 0 | 24 | 0 |
| GitHub Dependabot | 갱신 후(푸시 후) | 기록 | **0** | 기록 | 기록 | 기록 |
| govulncheck v1.10.0(Go, 심각도는 GitHub 권고 DB) | 갱신 후(2026-12-04, `934fd39`) | 5(코드가 호출하는 것 0) | **0** | 1 | 2 | 1(그 밖에 등급 없음 1) |

- 규칙: 갱신 후 critical은 0이어야 한다(FR-012). 나머지는 기록만 한다.
