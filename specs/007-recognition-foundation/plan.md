# Implementation Plan: 칭찬 기반(팀 칭찬 설정·회사 가치·관리 화면 골격·한글 명령 확인)

**Branch**: `007-recognition-foundation` | **Date**: 2026-12-07 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/007-recognition-foundation/spec.md`

## Summary

팀 단위 칭찬 설정(조직 칭찬 채널, 표준 시간대)과 회사 가치를 PostgreSQL에 저장하고, 팀 관리자·시스템 관리자가 웹 관리 화면에서 다루게 한다.

- 저장소: 새 마이그레이션 `000002`로 `rr_team_settings`, `rr_values`를 만든다.
- 서버: `/api/v1/settings`, `/api/v1/values` API와 권한 판정(`manage_team`)을 더한다.
- 웹앱: `registerNeedsTeamRoute`로 `/<팀>/com.okrbest.badges/admin` 화면을 만들고 메인 메뉴에 "칭찬 관리"를 단다. 화면은 설정·회사 가치 두 탭이고 호스트 `DESIGN.md`를 따른다.
- `/칭찬` 한글 명령은 병합하지 않는 임시 빌드로 로컬 12.2 서버에서 확인한다.

기술 결정은 [research.md](research.md), 데이터는 [data-model.md](data-model.md), 계약은 [contracts/api.md](contracts/api.md)와 [contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx·squirrel, morph 마이그레이션, gorilla/mux, react-intl, mattermost-redux `Client4`, compass 아이콘. 새 의존성은 없다.

**Storage**: PostgreSQL(호스트 DB). 새 테이블 2개(`rr_team_settings`, `rr_values`)

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`), plugintest mock(API 권한), jest(`renderToStaticMarkup` 방식, research R11), golangci-lint v2, 로컬 12.2 서버 브라우저 확인

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인, 웹·데스크톱 클라이언트

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 관리 화면 데이터는 팀당 설정 1행과 가치 최대 100행이다. 별도 성능 목표는 두지 않는다.

**Constraints**:
- 배포한 마이그레이션 `000001`을 고치지 않는다.
- `badgesmodel/` 공개 모델을 바꾸지 않는다.
- 호스트 테마 변수·토큰만 쓴다(원칙 IX).
- 모든 문자열은 ko·en(원칙 VIII).

**Scale/Scope**: 고객사 하나 = 팀 하나. 관리자 몇 명, 가치 수십 개.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `007-recognition-foundation` 브랜치, worktree 구현, rebase merge PR. `/칭찬` 확인은 푸시하지 않는 임시 브랜치에서 하고 지운다 |
| II. 기존 아키텍처 | 통과 | 새 스키마는 `000002`로만 추가. 서버 API는 `server/api.go` 라우터, 웹앱은 `webapp/src/client/`를 거친다. `badgesmodel/`과 생성 파일(`manifest.*`)은 바꾸지 않는다 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `make check-style`, `make test`, `make dist`, `go vet`. 기준선 대비 새 실패 0 |
| IV. 증거로 설명 | 통과 | 저장소·API·웹앱 테스트 RED→GREEN, quickstart 실행, SC별 결과와 미검증 항목을 `verification.md`에 기록 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 문서에 저장소 상대 경로만 쓴다. 로컬 서버 주소·계정은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 웹앱 `webapp/i18n/{ko,en}.json`, 서버 오류 메시지 `server/i18n/{ko,en}.json`. 키 일치 테스트 |
| IX. OKR.BEST 디자인 | 통과 | [contracts/ui.md](contracts/ui.md)가 `DESIGN.md` 절을 참조한다. 새 색·글꼴 없음. 간격 토큰은 대체값과 함께 `var()`로 쓴다 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/007-recognition-foundation/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api.md           # REST 계약과 오류 키
│   └── ui.md            # 화면 구성·상태·접근성·문구
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000002_recognition_foundation.up.sql      # 새 테이블·인덱스
│   ├── migrations/000002_recognition_foundation.down.sql
│   ├── recognition_store.go          # 설정·가치 저장소 메서드(한도 잠금, 순서 트랜잭션)
│   └── recognition_store_test.go     # 실제 PostgreSQL 테스트
├── recognition.go                    # 권한 판정, 입력 검증, 채널 유효성 계산
├── recognition_api.go                # /settings, /values 핸들러
├── recognition_api_test.go           # plugintest mock 권한·검증 테스트
├── api.go                            # 라우트 등록, APIErrorResponse 선택 필드
├── store.go                          # Store 인터페이스·어댑터에 메서드 추가
└── i18n/{en,ko}.json                 # 오류 메시지

webapp/
├── i18n/{en,ko}.json                 # rr.* 키
└── src/
    ├── index.tsx                     # registerNeedsTeamRoute, 메인 메뉴 "칭찬 관리"
    ├── client/api.ts                 # 설정·가치 API 메서드(오류 본문 보존)
    ├── types/recognition.ts          # 설정·가치·오류 형식
    ├── types/mattermost-webapp/index.d.ts   # registerNeedsTeamRoute 형식
    └── components/recognition_admin/
        ├── index.tsx                 # 화면 틀, 탭, 데이터 불러오기, 권한 분기
        ├── settings_tab.tsx          # 채널·시간대 폼
        ├── values_tab.tsx            # 목록, 빈 상태 예시, 순서 이동
        ├── value_modal.tsx           # 추가·편집 모달
        ├── examples.ts               # 예시 5개 메시지 키와 추가 계획 함수
        ├── value_order.ts            # 순서 이동 순수 함수
        ├── recognition_admin.scss
        └── *.test.tsx / *.test.ts
```

**Structure Decision**: 기존 서버·웹앱 두 영역 구조를 따른다. 칭찬 기능은 앞으로 커지므로 서버는 `recognition*.go`, 웹앱은 `components/recognition_admin/`으로 모아 기존 배지 코드와 섞지 않는다. 오류 메시지의 서버 i18n 키는 기존 서버 카탈로그 규칙(`server/i18n/catalog_test.go`)을 따르고, API의 `id`는 [contracts/api.md](contracts/api.md)의 `rr.*` 값을 쓴다.

## 화면 설계 (frontend-design 정리)

- **기준**: 시각 방향은 호스트 `DESIGN.md`가 정한다. frontend-design은 정보 위계와 문구에 적용했다.
- **위계**: 제목(22/700) → 탭(알약) → 패널. 설정 탭은 필드 두 개와 저장 한 곳뿐인 짧은 폼이다. 회사 가치 탭은 목록이 주인공이다.
- **개성은 한 곳**: 회사 가치 행에서 이모지를 20px로 앞세우고 이름 15/700, 설명 13/18 흐림으로 둔다. 카드 그리드나 장식 그림자는 쓰지 않는다(research R13).
- **문구**: 사용자 말로 쓴다("조직 칭찬 채널", "사용 안 함"). 동작 이름과 결과 문구를 맞춘다(추가 → 추가했어요). 오류는 무엇이 잘못됐고 어떻게 고치는지 말한다. 빈 상태는 다음 행동(예시 추가)을 권한다.
- **상태·키보드·접근성**: [contracts/ui.md](contracts/ui.md)의 공통 상태 표와 접근성 절.
- **UI 스킬 사용 기록**: UI 스킬 점검(`node .specify/scripts/check-ui-skills.mjs`) 결과 Claude·Codex용은 모두 있고, Cursor용 3개가 없다. 사용자는 Cursor 스킬을 설치하지 않기로 했다(2026-12-07). frontend-design은 이 계획 단계에서 썼다. ui-ux-pro-max 검색은 필요하지 않았다. `DESIGN.md`가 해당 근거를 모두 담고 있다. web-design-guidelines는 구현 뒤 검토에 쓴다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- **시작 브랜치와 기준 커밋**: `007-recognition-foundation`, `master`의 `b8605f0` 위. 명세 커밋 `bb0365e`. 계획도 이 브랜치에 커밋한다.
- **관련 프로젝트 지침과 필요한 스킬**:
  - 지침: `CLAUDE.md`, `spec-docs/workflow.md`(UI 작업 포함), `.specify/implementation-discipline.md`, okrbest `DESIGN.md`, `spec-docs/recognition/02-design.md`.
  - 구현 스킬: using-git-worktrees, executing-plans, test-driven-development, systematic-debugging, requesting-code-review·receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch.
  - UI 스킬: web-design-guidelines(구현 뒤 검토), frontend-design(이 계획에서 사용).
- **영역별 변경을 나눌 방법**: 커밋을 다음 순서로 나눈다.
  1. 마이그레이션 + 저장소 메서드 + 저장소 테스트
  2. 서버 권한·검증·API + API 테스트 + 서버 i18n
  3. 웹앱 클라이언트·형식·순수 함수 + 테스트
  4. 관리 화면 컴포넌트·스타일·i18n + 렌더링 테스트
  5. 등록(메뉴·경로)
  6. 문서(verification, HANDOFF, 로드맵)
- **worktree 준비·재사용 방법과 전달할 명세 커밋**:
  - 계획을 커밋한 뒤 메인 체크아웃을 `master`로 돌리고, `.worktrees/007-recognition-foundation`에 이 브랜치를 체크아웃한다.
  - `.specify/feature.json`은 worktree에서 다시 만든다.
  - `npm ci`를 실행하고 테스트 DB 컨테이너를 띄운다.
- **Superpowers 실행 방식**: executing-plans로 tasks.md를 순서대로 직접 실행한다. 저장소 → API → 웹앱이 앞 단계의 계약을 그대로 소비하므로 병렬 위임의 이득이 작다. 태스크 ID는 tasks.md의 T###를 그대로 쓴다.
- **명세 준수·코드 품질 리뷰 방법과 독립 리뷰 지원 여부**: 구현을 마친 뒤 requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 준다. 중점은 다음과 같다.
  - 권한 경계(FR-013·014): 팀 id를 주소·본문·가치 소유 팀에서 일관되게 쓰는지, `PATCH /values/{id}`가 가치의 실제 팀으로 판정하는지
  - 한도·유일성 경합(R6)
  - 순서 저장의 집합 검사(R7)
  - 오류 응답에 내부 정보가 새지 않는지
  - 접근성·디자인 토큰(contracts/ui.md)
- **원본 충돌 가능성과 포크가 수정한 원본 소유 파일에 대한 영향**:
  - `server/api.go`, `server/store.go`, `webapp/src/index.tsx`, `webapp/src/client/api.ts`는 원본 소유 파일이다. 새 기능은 별도 파일에 두고 이 파일들에는 등록 몇 줄만 더해 원본 동기화 충돌을 줄인다.
  - 마이그레이션은 포크 전용 경로(`UPSTREAM_MIGRATION_PATHS`에 등록된 SQL 저장소)다.
- **기준선·품질 게이트·종단 검증 명령**:
  - 기준선: 구현 시작 때 worktree에서 `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`를 잰다.
  - 종단 검증은 [quickstart.md](quickstart.md)를 따른다.
  - PR·병합은 사용자 승인 뒤에 한다. 로컬 서버 주소·소켓·계정은 기록하지 않는다.
- **멈춤 조건**:
  - 호스트에서 `registerNeedsTeamRoute`가 동작하지 않거나 메인 메뉴 항목에서 경로 이동이 불가능하면 멈추고 진입 방식을 다시 정한다.
  - `manage_team` 판정이 시스템 관리자(팀 비멤버)에게 거짓이면 멈추고 권한 규칙을 다시 정한다.
  - 호스트 모달·콤보박스 컴포넌트를 플러그인에서 쓸 수 없어 새 UI 라이브러리가 필요하면 멈추고 사용자에게 묻는다.
- **다른 체크아웃에서 재현할 방법**: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, golangci-lint v2.15.0, PostgreSQL 15 컨테이너(004 quickstart), 로컬 12.2 서버(`spec-docs/deploy.md`의 로컬 확인 절차).
