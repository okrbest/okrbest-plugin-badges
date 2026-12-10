# Implementation Plan: 칭찬 패널(전체·받은 칭찬·보낸 칭찬·배지 탭)

**Branch**: `010-recognition-panel` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/010-recognition-panel/spec.md`

## Summary

오른쪽 패널을 "칭찬" 패널로 바꾼다. "전체"·"받은 칭찬"·"보낸 칭찬" 탭에는 팀의 칭찬을 최신순으로 모으고, "배지" 탭에는 기존 배지 화면을 그대로 둔다.

- 먼저 009의 공개 채널 보기 판정을 호스트 채널 읽기 규칙으로 고친다(research R1·R2).
- 서버: 판정 함수 하나, 목록 API(`GET /recognitions`), 저장소 목록 질의, 취소·숨김 뒤 변경 이벤트. 새 스키마는 없다.
- 웹앱: 패널 컴포넌트, 탭 상태 리듀서, 목록 클라이언트, `CardView`의 `item` 변형, 진입점 등록 변경, i18n.

기술 결정은 [research.md](research.md), 데이터는 [data-model.md](data-model.md), 계약은 [contracts/api.md](contracts/api.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx, gorilla/mux, go-i18n, react-intl, react-redux. 새 의존성은 없다.

**Storage**: PostgreSQL(호스트 DB). 새 테이블·열·색인 없음(research R5)

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`), plugintest mock(권한·채널·설정·웹소켓), jest(리듀서, 패널 상호작용, `renderToStaticMarkup`), golangci-lint v2, 로컬 12.2 서버(두 브라우저)

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 패널은 웹·데스크톱만(모바일은 플러그인 RHS를 그리지 않음)

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 공개 칭찬 200개 팀에서 첫 묶음 2초 안(SC-005). 목록 요청 하나에 저장소 읽기 최대 4번(후보 50 × 4 = 상한 200)과 묶음당 받는 사람·가치 읽기 1번씩, 채널 판정은 채널 수만큼. 열린 패널 항목 갱신 3초 안(SC-007)

**Constraints**:
- 배포한 마이그레이션 `000001`~`000004`를 고치지 않는다. 새 마이그레이션도 만들지 않는다.
- 배지 RHS 컴포넌트(`components/rhs/`)와 팝오버(`components/user_popover/`)를 고치지 않는다(research R8).
- 원본 소유 파일 `webapp/src/index.tsx`, `server/api.go`, `server/store.go`에는 등록·위임·새 메서드만 더한다.
- 009의 변경 이벤트 받는 사람 범위를 넓히지 않는다(FR-019).
- 모든 문자열은 ko·en(원칙 VIII). 로컬 서버 정보는 기록하지 않는다(원칙 VI).

**Scale/Scope**: 고객사 하나 = 팀 하나. 하루 칭찬 수십~수백 건. 공개 칭찬은 대부분 조직 칭찬 채널 하나.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `010-recognition-panel` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 스키마 변경 없음. 서버는 `server/recognition_panel*.go`와 저장소 새 메서드, 판정 수정은 009 파일(`recognition_card.go`) 안. 웹앱은 `components/recognition_panel/`, 서버 호출은 `client/api.ts`로만. 원본 소유 파일에는 등록·위임만 더한다(`index.tsx`의 RHS 등록 대상·토글 동작 교체, `api.go` 경로 등록, `store.go` 인터페이스) |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`. 기준선 대비 새 실패 0 |
| IV. 증거로 설명 | 통과 | 009 결함 회귀 RED→GREEN, 저장소·서버·웹앱 TDD, quickstart 실행, SC별 결과를 `verification.md`에 기록. 009 verification의 잘못된 기대를 정정(research R2) |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 웹앱 `rr.panel.*` ko·en, 키 일치 테스트. 서버 새 문구 없음(오류는 기존 `rr.request.invalid`·`rr.forbidden`) |
| IX. OKR.BEST 디자인 | 통과 | 패널은 `DESIGN.md` 토큰·공식(6.2 알약, 3장 리듬, 8장 상태, 9장 접근성)만 쓴다(아래 "화면 설계"). 새 색·간격 리터럴 없음 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/010-recognition-panel/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api.md           # 보기 판정 변경, 목록 API, 이벤트 확장
│   └── ui.md            # 칭찬 패널
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── recognition_page_store.go        # ListRecognitionPage, 커서 형식
│   └── recognition_page_store_test.go   # 실제 PostgreSQL 테스트
├── recognition_card.go                  # canReadRecognitionChannel(판정 수정), loadCardViewer
├── recognition_card_api.go              # takeBackRecognition 뒤 이벤트
├── recognition_card_hooks.go            # "게시물 없음" 뒤 이벤트(두 경로)
├── recognition_panel.go                 # 목록 조립: 후보 읽기·거르기·상한·항목 캐시·post_link
├── recognition_panel_api.go             # GET /recognitions
├── recognition_store.go / store.go      # Store 인터페이스·어댑터 메서드
├── api.go                               # 경로 등록 한 줄
└── *_test.go

specs/009-recognition-cards/verification.md   # T029 A10 정정 주석(research R2)

webapp/
├── i18n/{en,ko}.json                    # rr.panel.* 키
└── src/
    ├── index.tsx                        # RHS 등록 대상·제목·토글 교체
    ├── action_types/index.ts            # PANEL_TAB_SELECTED
    ├── actions/actions.ts               # selectPanelTab
    ├── reducers/index.ts                # panelTab
    ├── selectors/index.ts               # getPanelTab
    ├── constants.ts / types/general.ts  # 탭 상수·상태 형식
    ├── types/recognition.ts             # RecognitionPanelItem, RecognitionPage
    ├── client/api.ts                    # listRecognitions
    ├── components/recognition_card/card_view.tsx   # variant·context 속성
    └── components/recognition_panel/
        ├── index.tsx                    # 등록용 연결 컴포넌트(IntlProviderWrapper)
        ├── panel.tsx                    # 머리줄·탭·탭 내용
        ├── panel_tabs.tsx               # tablist 키보드
        ├── recognition_list.tsx         # 읽기·커서·더 보기·빈 화면·오류
        ├── panel_item.tsx               # 맥락 줄·함께 칭찬·이벤트 다시 읽기
        ├── recognition_panel.scss
        └── *.test.tsx
```

**Structure Decision**: 008·009처럼 칭찬 기능을 별도 파일로 모은다. 판정은 순수 함수와 호스트 질의 한 곳(`canReadRecognitionChannel`)으로 나눠 plugintest로 표를 시험한다. 목록 조립은 저장소 읽기와 판정을 주입해 경계(상한, 빈 묶음, 커서)를 단위 테스트한다. 웹앱 목록은 클라이언트를 주입하는 순수 컴포넌트와 redux 연결 컴포넌트로 나눈다(009 `RecognitionCard`와 같은 방식).

## 화면 설계

frontend-design 스킬로 설계했다. 시각 방향은 `DESIGN.md`가 정하므로 자유 축은 "패널에서 무엇을 앞세울지"와 "목록의 밀도"다.

**대상과 역할**: 업무 중 오른쪽 패널을 연 구성원이 팀의 최근 칭찬을 위에서 아래로 훑고, 마음에 닿는 칭찬에 한 번 눌러 함께한다. 받은 칭찬 탭은 나중에 다시 꺼내 보는 기록이다. 패널에서 가장 눈에 띄어야 하는 것은 사람들이 쓴 칭찬 메시지 자체다.

**토큰(새 값 없음)**:

| 역할 | 값 |
|---|---|
| 바탕 | `var(--center-channel-bg)` |
| 글 | `var(--center-channel-color)`, 보조 글 `rgba(var(--center-channel-color-rgb), 0.72)` |
| 구분선 | 머리줄 아래·항목 사이 `rgba(var(--center-channel-color-rgb), 0.12)` 1px(009 카드 테두리와 같은 값) |
| 탭 알약(6.2) | 높이 28, r14, 글 13/600, 좌우 10(등록된 탭 좌우 패딩), 사이 4. 기본 글 보조색, 호버 `rgba(var(--center-channel-color-rgb), 0.08)`, 고른 탭 `rgba(var(--button-bg-rgb), 0.08)` 배경 + `var(--button-bg)` 글(8장 선택 공식, 색 단독이 아니도록 고른 탭은 굵기 700) |
| 칭찬하기 | 높이 28, r8, 좌우 12, 글 13/600, `var(--button-bg)` 배경 + `var(--button-color)` 글, compass 별 16 + 간격 4. 패널에서 유일한 채운 버튼 |
| 항목 | `CardView variant="item"`: 테두리·모서리 없음, 안쪽 `16px 20px`(space-4·space-5, 메시지 거터) |
| 맥락 줄 | 12/16. 채널 링크 600 `var(--link-color)`, 날짜 400 보조색, 오른쪽 정렬. 머리줄과 간격 4 |
| 빈 화면 | 왼쪽 정렬, 안쪽 `24px 20px`. 별 아이콘 20을 40×40 r8 칸(`rgba(var(--button-bg-rgb), 0.08)`) 안 중앙, 제목 15/22/700, 설명 13/20 보조색, 버튼은 칭찬하기와 같은 공식. 요소 사이 8 |
| 자리 표시 | 항목 높이 세 줄의 블록 `rgba(var(--center-channel-color-rgb), 0.08)` r4, 움직임 없음 |
| 더 보기 | 폭 100% 텍스트 버튼, 높이 32, 13/600 `var(--link-color)`, 호버 0.08 배경 |
| 포커스 | 2px `var(--button-bg)` 외곽선, offset 2(009와 같음) |
| 모션 | 탭·버튼 배경 80ms linear만. `prefers-reduced-motion`이면 끈다 |

**배치(패널 폭 400 기준)**:

```text
┌ 호스트 RHS 머리: 칭찬                                    ✕ ┐
├────────────────────────────────────────────────────────────┤
│ (전체) 받은 칭찬  보낸 칭찬  배지            [☆ 칭찬하기]   │ 12/16 패딩, 높이 52
├─ 1px ──────────────────────────────────────────────────────┤
│ ~칭찬                                       12월 9일 21:14 │ 맥락 줄 12/16
│ ☆ 지훈님이 민지님, 준호님을 칭찬했어요                       │ 15/22/700
│ ┃ 배포 장애를 밤새 막아 줘서 고마워요                        │ 15/22 + 2px 규선
│ (🔥 주도성) (🤝 협업)                                       │
│ 원본 메시지 보기                                           │
│ (☆ 함께 칭찬 3)                                            │
├─ 1px ──────────────────────────────────────────────────────┤
│ 감사 메시지                                  12월 8일 18:02 │
│ ☆ 수진님이 감사 메시지를 보냈어요                            │
│ ┃ ...                                                      │
├─ 1px ──────────────────────────────────────────────────────┤
│                         더 보기                            │ 높이 32
└────────────────────────────────────────────────────────────┘

빈 화면("전체"):
│ ┌──┐                                                       │
│ │☆ │  40×40 r8 연한 칸                                     │
│ └──┘                                                       │
│ 아직 칭찬이 없어요                                  15/700 │
│ 동료의 좋은 일을 처음으로 칭찬해 보세요.             13/20 │
│ [☆ 칭찬하기]                                               │
```

- 탭 줄이 좁으면(영어 문구, 좁은 RHS) 탭 목록만 가로로 스크롤하고 칭찬하기는 오른쪽에 고정한다.
- "배지" 탭을 고르면 머리줄 아래 전체가 기존 배지 화면이다. 배지 화면은 자기 스크롤을 가지므로 탭 내용 칸은 `flex: 1; min-height: 0`이다.

**기본값을 피한 검토**:

- 첫 안은 "탭 아래 칭찬마다 둥근 카드를 쌓고 카드 사이 8px 간격"이었다. 이것은 SaaS 카드 묶음 기본값이다. 패널 폭 400에서 테두리 안의 테두리가 되어 메시지 폭도 줄인다. 그래서 항목을 구분선으로 나누는 목록으로 바꿨다. 호스트 스레드 목록(6.6)과 같은 읽기 리듬이고, 009 카드의 메시지 규선이 그대로 주인공이 된다.
- 맥락 정보를 "~칭찬 · 12월 9일 21:14"처럼 가운뎃점으로 잇던 안을 버렸다. 채널(누를 곳)과 날짜(읽을 것)는 역할이 다르므로 양 끝에 나눠 둔다.
- 빈 화면을 가운데 정렬한 큰 그림과 문구로 두던 안을 버렸다. 목록 글과 같은 왼쪽 거터에 두고, 칭찬하기 버튼 하나로 다음 행동을 분명히 한다.
- 자리 표시에 반짝이는 애니메이션을 넣지 않는다. 뷰당 모션을 1~2개로 절제하는 원칙(5장)과 맞지 않는다.
- 탭을 밑줄형으로 두는 안 대신 호스트 스레드 목록·파일 패널과 같은 알약(6.2)을 쓴다.

**문구**: 동작 이름을 맞춘다. 패널의 "칭찬하기"는 008 메시지 메뉴의 "칭찬하기"와 같은 다이얼로그를 연다. "함께 칭찬"은 009와 같다. 빈 화면은 상태를 말하고 다음 행동을 권한다. 오류는 무엇이 안 됐는지와 "다시 시도"를 준다.

**UI 스킬 사용 기록**:

- `node .specify/scripts/check-ui-skills.mjs` 결과 Claude·Codex용 세 스킬은 있고 Cursor용 세 개가 없다. 사용자는 Cursor 스킬을 설치하지 않기로 했다(2026-12-07).
- frontend-design: 이 절의 설계에 썼다.
- ui-ux-pro-max: 쓰지 않았다. `DESIGN.md`가 탭·목록·빈 화면·접근성 근거를 모두 주고, 탭 키보드 동작은 WAI-ARIA tabs 패턴을 따른다.
- web-design-guidelines: 구현 뒤 `components/recognition_panel/`, 바뀐 `components/recognition_card/card_view.tsx`, 관련 공통 컴포넌트(`utils/emoji`, `utils/badge_image`) 검토에 쓴다. 브라우저 확인은 quickstart 5절에 따로 기록한다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- **시작 브랜치와 기준 커밋**: `010-recognition-panel`, `master`의 `e0451a5` 위. 명세 커밋 `ff57cba`. 계획도 이 브랜치에 커밋한다.
- **관련 프로젝트 지침과 필요한 스킬**:
  - 지침: `CLAUDE.md`, `spec-docs/workflow.md`, `.specify/implementation-discipline.md`, `spec-docs/recognition/02-design.md`, `spec-docs/recognition/HANDOFF.md`, okrbest `DESIGN.md`.
  - 구현 스킬: using-git-worktrees, executing-plans, test-driven-development, systematic-debugging, requesting-code-review·receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch.
  - UI 스킬: web-design-guidelines(구현 뒤 검토).
- **영역별 변경을 나눌 방법**: 커밋을 다음 순서로 나눈다.
  1. 009 결함: 판정 회귀 테스트(RED) → `canReadRecognitionChannel` → 009 verification 정정
  2. 저장소 `ListRecognitionPage` + 테스트
  3. 목록 조립(거르기·상한·커서·항목 캐시·`post_link`) + API + 테스트
  4. 취소·숨김 뒤 이벤트 + 테스트
  5. 웹앱 탭 상태(리듀서·액션·선택자) + 진입점 등록 + 테스트
  6. 웹앱 클라이언트·형식, `CardView` 변형, 패널·목록·항목 컴포넌트 + i18n + 테스트
  7. 문서(verification, HANDOFF, 로드맵)
- **worktree 준비·재사용 방법과 전달할 명세 커밋**:
  - 계획을 커밋한 뒤 메인 체크아웃을 `master`로 돌리고 `.worktrees/010-recognition-panel`에 이 브랜치를 체크아웃한다.
  - `.specify/feature.json`은 worktree에서 다시 만든다.
  - `npm ci`를 실행하고 테스트 DB 컨테이너 `badges-test-pg-010`을 띄운다.
- **Superpowers 실행 방식**: executing-plans로 tasks.md를 순서대로 직접 실행한다. 판정 → 저장소 → 조립 → 이벤트 → 웹앱이 앞 단계를 그대로 소비하므로 병렬 위임의 이득이 작다.
- **명세 준수·코드 품질 리뷰 방법과 독립 리뷰 지원 여부**: 구현을 마친 뒤 requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 준다. 중점은 다음과 같다.
  - 감사 메시지와 읽을 수 없는 채널의 칭찬이 목록으로 새지 않는지(SC-002·SC-003)
  - 판정이 호스트 `HasPermissionToReadChannel`과 같은지(게스트, 컴플라이언스, 비공개 전환)
  - 커서가 살펴본 자리를 가리켜 중복·빠짐·무한 반복이 없는지(빈 묶음, 상한)
  - 이벤트 추가가 받는 사람 범위를 넓히지 않고, 취소 뒤 카드 동작을 해치지 않는지
  - 원본 소유 코드(`components/rhs/`, `components/user_popover/`)를 바꾸지 않았는지, 배지 경로가 모두 살아 있는지
  - 늦은 응답·팀 전환·탭 전환에서 다른 탭·팀의 항목이 섞이지 않는지
- **원본 충돌 가능성과 포크가 수정한 원본 소유 파일에 대한 영향**:
  - `webapp/src/index.tsx`: RHS 등록 대상과 토글 동작, 진입점 문구 키를 바꾼다. 원본이 이 등록부를 바꾸면 동기화 때 충돌할 수 있으므로 HANDOFF에 기록한다.
  - `server/api.go`(경로 등록), `server/store.go`(인터페이스)는 한 줄씩 더한다.
  - `components/rhs/`, `components/user_popover/`는 그대로다.
- **기준선·품질 게이트·종단 검증 명령**:
  - 기준선: 구현 시작 때 worktree에서 `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`를 잰다.
  - 종단 검증은 [quickstart.md](quickstart.md)를 따른다.
  - PR·병합은 사용자 승인 뒤에 한다.
- **멈춤 조건**:
  - 로컬 12.2 서버에서 공개 채널 비멤버의 `HasPermissionToTeam(read_public_channel)`이 거짓이면 멈추고 research R1을 다시 정한다.
  - 배지 화면을 패널 탭 안에 넣었을 때 스크롤·높이가 깨지고 원본 컴포넌트를 고치지 않고는 맞출 수 없으면 멈추고 감싸는 방식을 다시 정한다.
  - 팝오버의 배지 경로가 `setRHSView` 없이 RHS를 여는 경우가 있으면 멈추고 research R8을 다시 정한다.
  - SC-005(200개에서 2초)를 넘기면 멈추고 `000005` 색인 또는 후보 상한을 다시 정한다(research R5).
- **다른 체크아웃에서 재현할 방법**: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, golangci-lint v2.15.0, PostgreSQL 15 컨테이너(004 quickstart), 로컬 12.2 서버(`spec-docs/deploy.md`의 로컬 확인 절차).
