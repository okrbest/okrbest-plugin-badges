# Research: 칭찬 기반

설계 근거는 승인된 설계(브레인스토밍, 2026-12-07)와 `spec-docs/recognition/02-design.md`다. 아래는 plan에서 정한 기술 결정이다.

## R1. 저장 위치와 스키마 번호

- **Decision**: morph 마이그레이션 `000002_recognition_foundation`으로 `rr_team_settings`, `rr_values`를 만든다. 내리기 스크립트(`.down.sql`)는 두 테이블을 지운다.
- **Rationale**: 원칙 II는 배포한 `000001`을 고치지 않고 새 번호로만 추가하라고 한다. 설계 7절이 `rr_` 접두사와 팀 단위 `team_id`를 정했다. 마이그레이션은 `migrations/*.sql` embed로 자동 등록된다(`server/sqlstore/migrations.go`).
- **Alternatives considered**: 기존 `system` 키-값 테이블에 JSON 저장(사용자가 방식 C로 기각), 플러그인 KV store(SQL 저장소로 옮긴 방향과 반대).

## R2. 관리자 판정

- **Decision**: `p.API.HasPermissionToTeam(userID, teamID, model.PermissionManageTeam)`이 참이면 관리자다. 읽기 권한은 `GetTeamMember(teamID, userID)`가 성공하고 `DeleteAt == 0`이거나 관리자일 때 준다.
- **Rationale**: 호스트 권한 체계에서 `manage_team`은 팀 관리자 역할과 시스템 관리자 역할에 들어 있다. 시스템 관리자는 팀 멤버가 아니어도 참이다(설계 결정 2). 기존 `BadgesAdmin` 설정은 배지 관리 전용으로 남긴다(설계 6절).
- **Alternatives considered**: `TeamMember.SchemeAdmin`만 보는 방식(시스템 관리자와 사용자 정의 권한 체계를 놓친다), `user.IsSystemAdmin()`과 조합(같은 결과를 두 번 판정한다).

## R3. 칭찬 채널 검증과 유효성 표시

- **Decision**: 저장 시 채널 값이 저장된 값과 다를 때만 `GetChannel`로 확인한다. 조건은 같은 팀, `ChannelTypeOpen`, `DeleteAt == 0`이다. 읽기 응답에는 채널 표시 이름과 `valid`, 무효 이유(`archived`·`not_public`·`not_found`·`other_team`)를 넣는다.
- **Rationale**: 설계 결정 3. 저장된 채널이 나중에 무효해져도 시간대만 바꾸는 저장을 막지 않는다. 화면은 이유별 문구를 보인다. 008은 `valid=false`를 채널 없음과 같이 다룬다.
- **Alternatives considered**: PUT마다 항상 검증(시간대 저장이 막힌다), 무효해지면 자동으로 비움(관리자가 모르게 설정이 바뀐다).

## R4. 채널 선택 UI의 데이터

- **Decision**: 웹앱이 호스트 API(`Client4.autocompleteChannels(teamId, term)`)로 팀 채널을 검색하고, 결과에서 공개(`type === 'O'`)이며 보관되지 않은 채널만 보인다. 저장된 채널의 이름은 플러그인 설정 응답에서 받는다.
- **Rationale**: 팀 채널이 많아도 검색으로 고른다. 플러그인 서버에 채널 목록 API를 새로 만들 필요가 없다. 호스트 API는 요청자 권한으로 동작하므로 볼 수 없는 채널은 나오지 않는다. 최종 검증은 서버 PUT이 한다.
- **Alternatives considered**: 플러그인 서버가 공개 채널 목록을 돌려주는 API(계약이 늘어난다), 전체 목록 한 번에 받기(채널 수에 비례해 느려진다).

## R5. 시간대 목록

- **Decision**: 웹앱은 `Intl.supportedValuesOf('timeZone')`로 목록을 만들고 검색 가능한 선택으로 보인다. 지원하지 않는 브라우저에서는 저장된 값과 Asia/Seoul, UTC만 보인다. 서버는 `time.LoadLocation`으로 검증하고 빈 값과 `Local`을 거부한다.
- **Rationale**: IANA 목록을 번들에 넣지 않는다. 서버 검증이 최종 기준이다.
- **Alternatives considered**: 서버가 목록을 내려주는 API(Go 표준 라이브러리에는 목록 함수가 없다).

## R6. 이름 유일성과 개수 한도

- **Decision**:
  - DB에 `UNIQUE INDEX (team_id, lower(btrim(name)))`를 둔다.
  - 저장 전 이름은 앞뒤 공백을 자른다. 길이는 글자 수(rune) 기준으로 1~30자다. 설명은 200자 이하다.
  - 사용 중 20개·전체 100개 한도는 트랜잭션 안에서 `SELECT … FOR UPDATE`로 팀의 설정 행을 잠근 뒤 센다. 설정 행이 없으면 기본값 행을 먼저 만든다.
- **Rationale**:
  - 같은 이름이 들어오는 경합은 유일 인덱스가 막는다.
  - 한도 초과 경합은 팀 단위 잠금으로 막는다. 관리자 몇 명이 드물게 쓰는 기능이라 잠금 비용은 무시할 수 있다.
- **Alternatives considered**: 응용 계층에서만 검사(두 관리자가 동시에 추가하면 넘친다), `pg_advisory_xact_lock`(동작은 같지만 설정 행 잠금이 더 읽기 쉽다).

## R7. 순서 저장

- **Decision**: `PUT /values/order`가 팀의 모든 가치 id를 원하는 순서로 받는다. 집합이 정확히 일치할 때만 한 트랜잭션에서 `sort_order`를 0부터 다시 매긴다. 일치하지 않으면 409를 돌려주고 화면은 목록을 새로 불러온다.
- **Rationale**: ↑↓ 한 번이 요청 하나다. 다른 관리자가 그사이 가치를 추가했으면 덮어쓰지 않고 새로 고친다.
- **Alternatives considered**: 한 항목의 위치만 보내기(경합 시 순서가 꼬인다), 분수 순서값(필요 이상으로 복잡하다).

## R8. 관리 화면 등록과 진입

- **Decision**: `registry.registerNeedsTeamRoute('/admin', RecognitionAdmin)`로 `/<팀>/com.okrbest.badges/admin`을 만든다. 메인 메뉴 "칭찬 관리"는 현재 팀 이름으로 이 경로를 연다(`history.push`, 호스트의 `WebappUtils.browserHistory`). `types/mattermost-webapp`에 `registerNeedsTeamRoute` 형식을 더한다.
- **Rationale**: 설계 9절. 호스트 registry에 함수가 있다(`webapp/channels/src/plugins/registry.ts`). 경로의 팀을 기준으로 권한을 판정한다.
- **Alternatives considered**: 모달(이후 탭이 늘면 좁다), 시스템 콘솔(팀 관리자가 못 연다).

## R9. 상태 관리

- **Decision**: 관리 화면은 화면 안의 React 상태와 플러그인 `Client`로 데이터를 다룬다. Redux 저장소에 넣지 않는다.
- **Rationale**: 설정과 가치는 이 화면에서만 쓰인다(008의 다이얼로그는 서버에서 받는다). 전역 상태를 늘리지 않는다.
- **Alternatives considered**: 기존 `reducers/index.ts`에 추가(다른 화면이 쓰지 않는 상태를 전역에 둔다).

## R10. 이모지 입력

- **Decision**: 이모지는 이름(`rocket`) 입력 칸과 미리보기로 받는다. 미리보기는 기존 `components/utils/emoji.tsx`의 `RenderEmoji`를 쓴다. 없는 이름이면 "이모지를 찾을 수 없어요"를 보인다. 서버는 형식(`^[a-z0-9_+-]{1,64}$` 또는 빈 값)만 검사한다.
- **Rationale**: 플러그인 registry에는 호스트 이모지 선택기를 여는 공개 API가 없다. 기존 배지 만들기도 이모지 이름을 받는다.
- **Alternatives considered**: 자체 이모지 선택기(범위 밖), 이모지 유니코드 문자 저장(호스트 사용자 정의 이모지를 못 쓴다).

## R11. 웹앱 테스트 방식

- **Decision**: 기존 방식(`renderToStaticMarkup` + `IntlProvider`, 모듈 mock)으로 상태별 렌더링을 검사한다. 검증·재정렬·예시 추가 계획 같은 순수 함수는 단위 테스트한다. 새 테스트 라이브러리는 들이지 않는다.
- **Rationale**: 원칙 III(도구 통일). 클릭 상호작용은 브라우저 확인과 web-design-guidelines 검토로 보완하고 verification에 따로 기록한다.
- **Alternatives considered**: `@testing-library/react` 추가(의존성 증가, 이번 범위의 이득이 작다).

## R12. `/칭찬` 확인 방법

- **Decision**: 기능 브랜치와 별개인 임시 브랜치(`spike/hangul-trigger`, 푸시하지 않음)에서 `RegisterCommand`로 `칭찬`과 `kudos`를 등록하고 고정 응답을 돌려주게 한다. 로컬 12.2 서버에 올려 웹 자동완성과 실행을 확인한다. 끝나면 서버에 정상 빌드를 다시 올리고 임시 브랜치를 지운다.
- **Rationale**: 설계 결정. 호스트 `RegisterPluginCommand`는 `AutocompleteData.IsValid`만 거치고, 트리거를 소문자로만 바꾼다(`server/channels/app/plugin_commands.go`). 클라이언트 동작은 실제로 봐야 안다.
- **Alternatives considered**: 기능 코드에 등록을 넣고 나중에 빼기(병합되는 코드에 남을 위험).

## R13. 디자인 적용(frontend-design 정리)

- **Decision**: 시각 방향은 호스트 `DESIGN.md`가 정한다. 화면의 개성은 회사 가치 목록 한 곳에 둔다. 가치 이모지를 20px로 크게 앞세우고 이름 15/700, 설명 13/18 흐림으로 정리해, 관리 화면이면서도 팀의 가치가 읽히는 목록으로 만든다. 나머지(설정 폼, 탭, 버튼)는 호스트 문법을 그대로 쓴다.
- **Rationale**: 플러그인 화면은 호스트 안에서 그려지므로 새 색·글꼴을 들이면 원칙 IX와 어긋난다. frontend-design의 "한 곳에만 대담하게"를 호스트 기준 안에서 적용한다.
- **Alternatives considered**: 카드 그리드로 가치 표시(같은 모양 카드 반복은 템플릿처럼 보이고 순서 변경이 어색하다).
