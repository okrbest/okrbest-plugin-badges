# Feature Specification: 서버 기준·의존성 갱신(OKR.BEST 12.2)

**Feature Branch**: `003-dependency-upgrade`

**Created**: 2026-12-03

**Status**: Draft

**Input**: User description: "로드맵 0-3 서버 기준·의존성 갱신. 입력: spec-docs/recognition/HANDOFF.md 0-3 행, 03-roadmap.md 0-3, 승인된 설계 docs/superpowers/specs/2026-12-03-dependency-upgrade-design.md(범위: 웹앱+Go server/public 모듈+min_server_version 12.2.0, react-custom-scrollbars 유지, 단계별 진행, React 19 호스트 기준)."

## 배경

badges 플러그인은 원본에서 가져온 오래된 기반(최소 서버 5.12, mattermost-redux 5.33, React 17, Go 플러그인 API v0.1.9) 위에 있다.
로드맵 1단계부터 칭찬·리워드 기능을 이 위에 쌓으므로, 먼저 OKR.BEST 현재 서버(12.2.0)와 플러그인 starter-template 수준으로 기반을 올린다.
플러그인 웹앱은 React·react-dom·react-intl·redux·react-redux를 호스트(OKR.BEST 웹앱)에서 받아 실행한다. 따라서 판이 다르면 템플릿보다 호스트를 기준으로 한다.

## Clarifications

### Session 2026-12-03

- Q: 웹앱 의존성의 보안 경고(Dependabot)를 0-3에서 반드시 해소해야 하는가? → A: critical 0건을 완료 기준으로 삼고, high 이하는 전후 건수만 기록한다
- Q: 플러그인 화면이 실제로 동작하는지 확인할 OKR.BEST 12.2 서버가 있는가? → A: 있다. 로컬 또는 스테이징 12.2 서버에서 확인하고, 주소와 관리자 계정은 검증할 때 사용자가 제공한다

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 관리자가 OKR.BEST 12.2에 플러그인을 설치하고 구성원이 그대로 쓴다 (Priority: P1)

OKR.BEST 12.2 서버 관리자가 새 배포판을 설치하면 플러그인이 활성화된다. 구성원은 지금과 같은 화면과 흐름으로 배지를 보고, 만들고, 부여한다. 화면은 바뀌지 않는다.

**Why this priority**: 기반 갱신의 목적은 이후 기능 개발이다. 기존 기능이 12.2에서 그대로 동작하지 않으면 갱신이 실패한 것이다.

**Independent Test**: 새 배포판을 12.2 서버에 설치하고 RHS 배지 목록, 프로필 팝오버의 배지, 채널 헤더 버튼, 앱 바 아이콘, 배지 부여 다이얼로그를 차례로 연다.

**Acceptance Scenarios**:

1. **Given** 갱신한 배포판, **When** 관리자가 OKR.BEST 12.2 서버에 설치·활성화한다, **Then** 오류 없이 켜진다.
2. **Given** 활성화한 플러그인, **When** 구성원이 위 다섯 화면을 연다, **Then** 갱신 전과 같은 모양과 동작으로 표시되고 브라우저 콘솔에 플러그인 오류가 없다.
3. **Given** 활성화한 플러그인, **When** 구성원이 슬래시 명령으로 배지를 부여한다, **Then** 부여가 완료되고 받은 사람의 배지 목록에 보인다.
4. **Given** 최소 서버 판보다 낮은 서버, **When** 관리자가 설치를 시도한다, **Then** 서버가 판이 맞지 않는다고 알리고 활성화하지 않는다.

---

### User Story 2 - 개발자가 새로 받은 저장소에서 바로 빌드하고 검사한다 (Priority: P2)

다음 작업자가 저장소를 새로 받아 정해진 명령으로 의존성을 설치하면 배포판 빌드, 웹앱 lint·타입 검사·테스트·빌드, 서버 검사·테스트가 모두 통과한다.

**Why this priority**: HANDOFF 0-3의 완료 기준이다. 0-4(검증 환경)가 이 상태 위에서 시작한다.

**Independent Test**: 깨끗한 디렉터리에 저장소를 받아 HANDOFF의 작업 환경 명령과 품질 게이트를 실행한다.

**Acceptance Scenarios**:

1. **Given** 새로 받은 저장소, **When** 웹앱 의존성을 설치하고 웹앱 검사 네 가지를 실행한다, **Then** 모두 통과한다.
2. **Given** 새로 받은 저장소, **When** 서버 정적 검사와 테스트를 실행한다, **Then** 모두 통과한다.
3. **Given** 새로 받은 저장소, **When** 배포판을 빌드한다, **Then** 배포판이 만들어진다.

---

### User Story 3 - 개발자가 실행 환경과 같은 기준으로 코드를 검사받는다 (Priority: P3)

개발자가 웹앱 코드를 고치면 타입 검사와 lint가 호스트(OKR.BEST 12.2)의 실제 라이브러리 판 기준으로 문제를 알려 준다. 호스트에서 없어진 기능을 쓰면 검사나 리뷰에서 드러난다.

**Why this priority**: 실행 환경과 다른 기준으로 검사하면 빌드는 통과하고 화면이 깨지는 일이 생긴다. 다만 기존 기능 유지(P1)와 빌드(P2)가 먼저다.

**Independent Test**: 웹앱의 개발용 라이브러리 판을 호스트 판과 비교하고, 호스트 판에서 없어진 API의 사용처를 검색한다.

**Acceptance Scenarios**:

1. **Given** 갱신한 웹앱, **When** 호스트가 제공하는 라이브러리의 개발용 판을 호스트 판과 비교한다, **Then** 주 판(major)이 같다.
2. **Given** 갱신한 웹앱, **When** 호스트의 React 판에서 없어진 API를 찾는다, **Then** 사용처가 없다.

### Edge Cases

- 유지하는 스크롤바 라이브러리나 호스트의 UI 라이브러리가 호스트의 새 React에서 동작하지 않을 수 있다. 이 경우 구현을 멈추고 교체 여부를 사용자에게 묻는다. 교체는 화면 변경이기 때문이다.
- 새 lint 규칙이 기존 코드를 대량으로 위반할 수 있다. 동작을 바꾸지 않는 수정만 하고, 끄는 규칙은 이유를 기록한다.
- 새 서버 플러그인 API에서 쓰던 함수가 바뀌었을 수 있다. 같은 동작을 유지하도록 서버 코드를 맞춘다.
- 필요한 Go 판이 로컬에 없을 수 있다. 도구가 자동으로 받아 쓰고, 받지 못하면 검증 불가로 기록한다.
- 템플릿과 호스트의 판이 다른 라이브러리가 있다. 호스트를 따른다.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 플러그인의 최소 서버 판 MUST `12.2.0`이다. 생성 파일 MUST 생성 명령으로 다시 만든다.
- **FR-002**: 서버의 플러그인 API 모듈 MUST starter-template과 같은 판(`v0.6.0`)이다. 서버 정적 검사와 테스트 MUST 통과한다.
- **FR-003**: 웹앱 의존성 MUST starter-template 수준으로 올린다. 호스트가 제공하는 라이브러리(React, react-dom, react-intl, redux, react-redux)는 호스트(OKR.BEST 12.2 웹앱)와 같은 주 판을 MUST 쓴다.
- **FR-004**: 웹앱 MUST 호스트가 제공하는 라이브러리를 번들에 넣지 않는다. react-intl도 호스트 제공으로 바꾼다.
- **FR-005**: 웹앱 코드 MUST 새 Mattermost 웹앱 라이브러리의 타입·클라이언트 위치를 쓴다. 예전 위치 import가 남지 않는다.
- **FR-006**: 웹앱 코드 MUST 호스트 React 판에서 없어지거나 무시되는 API를 쓰지 않는다.
- **FR-007**: 화면 모양과 동작 MUST 바뀌지 않는다. 스크롤바 라이브러리를 유지한다.
- **FR-008**: lint MUST starter-template의 규칙 묶음을 쓴다. 끄는 규칙은 이유를 기록한다. lint를 통과하려고 동작을 바꾸지 않는다.
- **FR-009**: 쓰지 않는 의존성(테스트용 enzyme, 쓰지 않는 스타일 라이브러리 등)을 MUST 뺀다.
- **FR-010**: 작업 MUST 단계(서버 기준 → 웹앱 빌드 도구 → Mattermost 웹앱 라이브러리 → React 계열)로 나누고, 각 단계의 끝에서 빌드와 검사가 통과한다.
- **FR-011**: 플러그인 ID·이름·판 번호, 데이터 스키마, Go 모듈 경로, 빌드·CI 구성(`build/`, Makefile, CI)은 MUST 바뀌지 않는다.
- **FR-012**: 갱신한 의존성에 심각도 critical의 알려진 보안 취약점이 MUST 남지 않는다. high 이하 취약점은 해소를 요구하지 않고 갱신 전후 건수를 기록한다. critical을 없애려고 템플릿 범위 밖의 패키지를 올리거나 판을 고정하면 그 이유를 기록한다.

### Key Entities

- **호스트 제공 라이브러리**: 플러그인이 번들에 넣지 않고 OKR.BEST 웹앱에서 받아 쓰는 라이브러리. 판의 기준은 호스트다.
- **최소 서버 판**: 플러그인을 설치할 수 있는 가장 낮은 OKR.BEST 서버 판.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 새로 받은 저장소에서 배포판 빌드, 웹앱 검사 4종(lint·타입·테스트·빌드), 서버 검사 2종(정적 검사·테스트)이 모두 성공한다(7개 중 7개).
- **SC-002**: 최소 서버 판이 12.2.0이고, 서버 플러그인 API 모듈이 템플릿과 같은 판이다.
- **SC-003**: 호스트 제공 라이브러리 5종의 개발용 주 판이 모두 호스트와 같고(5개 중 5개), 배포 번들에 이 라이브러리가 들어 있지 않다.
- **SC-004**: 예전 Mattermost 웹앱 라이브러리 위치의 import와 호스트 React에서 없어진 API의 사용처가 0건이다.
- **SC-005**: 사용자가 제공하는 OKR.BEST 12.2 서버(로컬 또는 스테이징)에서 다섯 화면과 배지 부여 흐름이 갱신 전과 같이 동작하고 브라우저 콘솔에 플러그인 오류가 0건이다. 서버 주소와 계정 정보는 저장소에 기록하지 않는다. 이 검증을 마치기 전에는 완료로 판정하지 않는다.
- **SC-006**: 단계 4개가 각각 검사를 통과한 커밋으로 남는다.
- **SC-007**: 워크플로 구성 검사가 변경 전과 같이 통과한다.
- **SC-008**: 웹앱·서버 의존성의 critical 보안 취약점이 0건이다. high·moderate·low 건수는 갱신 전후를 기록한다(갱신 전 GitHub 기준 41건: critical 1, high 23, moderate 13, low 4).

## Assumptions

- 기준 판은 OKR.BEST 서버 12.2.0(`okrbest/okrbest`), starter-template(`okrbest/okrbest-plugin-starter-template` master, 2026-12-01)이다.
- 호스트(12.2 웹앱)는 React 19.3.1, react-intl 7.1.14, redux 5.0.1, react-redux 9.3.1을 쓰고 `ReactBootstrap`·`ReactIntl`·`ReactDOM`을 플러그인에 제공한다(2026-12-03 확인).
- 운영 중인 설치가 없다. 12.2 미만 서버 지원은 필요 없다.
- 화면 검증용 OKR.BEST 12.2 서버(로컬 또는 스테이징)와 관리자 계정을 사용자가 검증 시점에 제공한다(2026-12-03 확인).
- 컴포넌트 테스트 작성과 CI는 0-4, 서버 다국어는 0-5에서 한다.
- 스크롤바 교체와 화면 재설계는 1단계 UI 작업에서 한다.
- Go 판은 도구가 자동으로 받아 쓴다(로컬 설치 변경 없음).
