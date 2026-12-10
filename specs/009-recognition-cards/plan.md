# Implementation Plan: 칭찬 카드 상호작용(카드, 함께 칭찬, 15분 안 수정·취소, 배지 붙이기)

**Branch**: `009-recognition-cards` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/009-recognition-cards/spec.md`

## Summary

008의 공개 칭찬 게시물과 감사 DM을 칭찬 카드로 바꾸고, 카드에서 함께 칭찬·15분 안 수정·취소를 하며, 보낼 때 배지를 붙인다.

- 저장소: `000004`로 칭찬에 `badge_id`·`post_missing_at`을 더하고, 함께 칭찬·칭찬 게시물 테이블을 만들고, `badge_ownership`에 `recognition_id`를 더한다.
- 서버: 상태 API·함께 칭찬·취소 API, 웹소켓 이벤트, 수정 명령·다이얼로그, 배지 칸과 검색, 칭찬 배지 부여·구독 알림, 게시물 기록, 수정·삭제 훅.
- 웹앱: `custom_rr_recognition` 카드 컴포넌트와 이벤트 처리.

기술 결정은 [research.md](research.md), 데이터는 [data-model.md](data-model.md), 계약은 [contracts/api.md](contracts/api.md)·[contracts/command.md](contracts/command.md)·[contracts/messages.md](contracts/messages.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi, `cluster.Mutex`), sqlx·squirrel, morph 마이그레이션, gorilla/mux, go-i18n(서버), react-intl(웹앱). 새 의존성은 없다.

**Storage**: PostgreSQL(호스트 DB). 새 테이블 2개, 열 3개

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`), plugintest mock(API·훅·게시·DM·웹소켓), 시각 주입(15분 경계), jest(`renderToStaticMarkup`과 상호작용 테스트), golangci-lint v2, 로컬 12.2 서버(브라우저 자동화 두 계정)

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 카드와 버튼은 웹·데스크톱, 모바일은 게시물 글

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 다른 사람의 카드 갱신 3초 안(SC-003). 함께 칭찬 한 번에 DM 작업 최대 10건(받는 사람 수). 카드 하나에 상태 읽기 1회, 이벤트마다 1회

**Constraints**:
- 배포한 마이그레이션 `000001`~`000003`을 고치지 않는다.
- `badgesmodel/` 공개 모델과 기존 `notifyGrant`·`GrantBadge` 동작을 바꾸지 않는다(FR-027).
- 모든 문자열은 ko·en(원칙 VIII).
- 로컬 서버 정보는 기록하지 않는다(원칙 VI).

**Scale/Scope**: 고객사 하나 = 팀 하나. 하루 칭찬 수십~수백 건, 칭찬 하나에 동참 수십 명.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `009-recognition-cards` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 스키마는 `000004`로만 추가(기존 `badge_ownership`은 새 마이그레이션의 `ALTER`로만). 새 기능은 `server/recognition_card*.go`, 웹앱 `components/recognition_card/`. 원본 소유 파일(`server/plugin.go`, `server/api.go`, `server/store.go`, `webapp/src/index.tsx`)에는 등록·훅·메서드만 더한다. `notifyGrant`는 바꾸지 않고 새 함수를 더한다. 웹앱은 `client/api.ts`로만 서버를 부른다 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `make check-style`, `make test`, `make dist`, `go vet`. 기준선 대비 새 실패 0 |
| IV. 증거로 설명 | 통과 | 저장소·서버·웹앱 RED→GREEN, quickstart 실행, SC별 결과와 미검증 항목(모바일)을 `verification.md`에 기록 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `badges.server.rr.*`(dialog·edit·dm·post 키), 웹앱 `rr.card.*`. 키 일치 테스트. 훅 거절 이유만 서버 기본 언어(수정한 사람을 알 수 없음, contracts/command.md) |
| IX. OKR.BEST 디자인 | 통과 | 카드는 `DESIGN.md` 토큰·공식만 쓴다(아래 "화면 설계"). 새 색·간격 리터럴 없음 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/009-recognition-cards/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api.md           # 상태·함께 칭찬·취소 API, 웹소켓 이벤트
│   ├── command.md       # 배지 칸·검색, 수정 명령·다이얼로그, 훅 거절
│   ├── messages.md      # 카드 게시물·사본·함께 칭찬 DM·구독 알림 문구
│   └── ui.md            # 칭찬 카드
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000004_recognition_cards.up.sql / .down.sql
│   ├── recognition_store.go            # badge_id 저장, 게시물 기록, 동참, 수정, 취소, post_missing_at
│   ├── ownership_store.go              # 칭찬 배지 부여(recognition_id)
│   └── *_test.go                       # 실제 PostgreSQL 테스트
├── recognition_send.go                 # 카드 형식·게시물 기록·배지 부여·감사 카드와 사본 (008 흐름 수정)
├── recognition_send_dialog.go          # badge 칸·배지 검색·제출 검사
├── recognition_send_command.go         # --edit 분기
├── recognition_send_messages.go        # 배지 줄, 사본·함께 칭찬 DM 문구
├── recognition_card.go                 # 보임·권한 판정, 상태 본문, 함께 칭찬 동기화, 수정, 취소, 이벤트
├── recognition_card_api.go             # /recognitions 경로
├── recognition_card_dialog.go          # 수정 다이얼로그 정의·제출
├── recognition_card_hooks.go           # MessageWillBeUpdated·MessageHasBeenDeleted, 수정 허용 표
├── recognition_badge.go                # notifyRecognitionBadge(구독 게시물만)
├── recognition_store.go / store.go     # Store 인터페이스·어댑터 메서드
├── api.go                              # 경로 등록 몇 줄
├── plugin.go                           # 훅 메서드 위임 몇 줄
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json                   # rr.card.* 키
└── src/
    ├── index.tsx                       # 카드·이벤트 등록 몇 줄
    ├── types/mattermost-webapp/index.d.ts   # registerWebSocketEventHandler
    ├── types/recognition.ts            # 카드 상태 형식
    ├── client/api.ts                   # 카드 API 네 개
    ├── reducers/                       # 칭찬별 갱신 번호
    └── components/recognition_card/
        ├── recognition_card.tsx        # 상태 읽기·대체 표시
        ├── card_view.tsx               # 순수 표시(테스트 대상)
        ├── cosign_button.tsx
        ├── cancel_confirm.tsx
        ├── recognition_card.scss
        └── *.test.tsx
```

**Structure Decision**: 008처럼 칭찬 기능을 별도 파일로 모으고 원본 소유 파일에는 등록만 더한다. 15분 판정·권한 판정·문구 조립·수정 허용 판정은 시각과 의존을 주입하는 순수 함수로 두어 plugintest 없이 테스트한다. 칭찬별 직렬화(research R5)는 `recognition_card.go` 한 곳에서 잡는다.

## 화면 설계

frontend-design 스킬로 설계했다. 이 플러그인은 OKR.BEST 안의 한 요소이므로 시각 방향은 `DESIGN.md`가 정한다. 따라서 자유 축은 "무엇을 드러낼지"와 "어디에 무게를 둘지"뿐이다.

**대상과 역할**: 업무 채널을 읽던 동료가 칭찬 한 건을 2초 안에 읽고, 원하면 한 번 눌러 함께한다. 보낸 사람은 같은 카드에서 바로잡는다.

**토큰(새 값 없음)**:

| 역할 | 값 |
|---|---|
| 바탕 | `var(--center-channel-bg)` |
| 글 | `var(--center-channel-color)`, 보조 글 `rgba(var(--center-channel-color-rgb), 0.72)` |
| 카드 테두리 | `rgba(var(--center-channel-color-rgb), 0.12)` 1px(`--border-default`). 떠 있는 표면이 아니므로 그림자 없음(6.1은 떠 있는 표면 공식) |
| 강조(메시지 규선, 눌린 함께 칭찬) | 규선 `rgba(var(--button-bg-rgb), 0.48)` 2px, 눌린 알약 `rgba(var(--button-bg-rgb), 0.14)` + `var(--link-color)` 글(6.5 틴트 공식) |
| 위험 동작 | `rgb(var(--semantic-color-danger))` 글 + "칭찬 취소" 글자(색 단독 금지) |
| 모서리 | 카드 `--radius-m` 8, 칩 12(높이 24의 절반), 알약 14(높이 28) |
| 간격 | 카드 안 `12px 16px`, 줄 사이 8, 칩 사이 4, 아래줄 버튼 사이 8 |
| 글자 | 머리줄 15/22/700, 메시지 15/22/400, 칩 13/18/600, 원본 줄 13/20, 시각 12/16 |
| 아이콘 | compass `icon-star-outline` 16(머리줄), 함께 칭찬 16. 이모지 아이콘은 쓰지 않는다. 가치 이모지와 배지 이미지는 사용자 내용이므로 기존 `components/utils/emoji`·`badge_image`로 그린다 |
| 모션 | 함께 칭찬 배경 80ms linear만. `prefers-reduced-motion`이면 끈다 |

**배치**:

```text
┌─ 1px #border-default · r8 · 12/16 ─────────────────────────────┐
│ ☆ 지훈님이 민지님, 준호님을 칭찬했어요                (15/700) │
│ ┃ 배포 장애를 밤새 막아 줘서 고마워요                 (15/22)  │
│ ┃ 롤백까지 마무리해 줬어요                                      │
│ (🔥 주도성) (🤝 협업) (🏅 위기 해결사)              칩 24 r12  │
│ 원본 메시지 보기                                    (13/20)    │
│ (☆ 함께 칭찬 3)                    수정  취소   21:14          │
└────────────────────────────────────────────────────────────────┘
취소 확인을 열면 아래줄이 바뀐다:
│ 이 칭찬을 취소할까요? 카드와 알림, 배지가 모두 사라져요.        │
│                               [그대로 두기]  [칭찬 취소]       │
```

- 왼쪽 정렬, 최대 폭은 호스트 메시지 폭을 따른다. 메시지 줄 길이는 호스트 본문 폭에 맡긴다.
- 무게는 한곳에 둔다. 사용자가 쓴 메시지에 2px 규선을 두어 카드의 주인공으로 만들고, 나머지(머리줄 아이콘, 칩, 원본 줄, 아래줄)는 조용히 둔다.

**기본값을 피한 검토**:

- 처음 안은 "둥근 카드 + 연한 그림자 + 머리줄 박수 이모지 + 큰 숫자 배지"였다. 이것은 SaaS 카드 묶음과 같은 기본값이고, DESIGN.md의 이모지 아이콘 금지와 떠 있는 표면 규칙에도 어긋난다. 그래서 그림자를 빼고 테두리 1px로 바꿨다. 머리줄 아이콘은 008 "칭찬하기"와 같은 compass 별로 바꿔 동작 어휘를 맞췄다. 숫자는 함께 칭찬 알약 안에 넣었다.
- 함께 칭찬을 할 수 없는 사람에게 비활성 버튼을 보이던 안을 버렸다. 누를 수 없는 컨트롤 대신 수만 글로 보인다.
- 취소 확인은 모달 대신 카드 안의 확인 줄로 한다. 대상이 바로 위에 보이고 호스트 모달 쌓임에 기대지 않는다.

**문구**: 동작 이름을 하나로 맞춘다. "함께 칭찬"(버튼)과 "함께 칭찬했어요"(DM)를 쓰고, 취소는 "칭찬 취소"(버튼)와 "칭찬을 취소했어요"(필요할 때)를 쓴다. 오류는 무엇이 안 됐고 무엇을 할 수 있는지 말한다.

**UI 스킬 사용 기록**:

- `node .specify/scripts/check-ui-skills.mjs` 결과 Claude·Codex용 세 스킬은 있고 Cursor용 세 개가 없다. 사용자는 Cursor 스킬을 설치하지 않기로 했다(2026-12-07).
- frontend-design: 이 절의 설계에 썼다.
- ui-ux-pro-max: 쓰지 않았다. `DESIGN.md`가 필요한 근거를 모두 주므로 새 UX 근거 검색이 필요 없었다.
- web-design-guidelines: 구현 뒤 `components/recognition_card/`와 관련 공통 컴포넌트(`utils/emoji`, `utils/badge_image`) 검토에 쓴다. 브라우저 확인은 quickstart 5절에 따로 기록한다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- **시작 브랜치와 기준 커밋**: `009-recognition-cards`, `master`의 `93dde16` 위. 명세 커밋 `e1ffcf4`. 계획도 이 브랜치에 커밋한다.
- **관련 프로젝트 지침과 필요한 스킬**:
  - 지침: `CLAUDE.md`, `spec-docs/workflow.md`, `.specify/implementation-discipline.md`, `spec-docs/recognition/02-design.md`, `spec-docs/recognition/HANDOFF.md`, okrbest `DESIGN.md`.
  - 구현 스킬: using-git-worktrees, executing-plans, test-driven-development, systematic-debugging, requesting-code-review·receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch.
  - UI 스킬: web-design-guidelines(구현 뒤 검토).
- **영역별 변경을 나눌 방법**: 커밋을 다음 순서로 나눈다.
  1. 마이그레이션 + 저장소 메서드 + 저장소 테스트
  2. 보임·권한·15분 판정과 상태 본문(순수 함수) + 테스트
  3. 보내기 흐름 변경(카드 형식, 게시물 기록, 감사 카드·사본) + 테스트
  4. 배지 칸·검색·검사·부여·구독 알림 + 테스트
  5. 상태·함께 칭찬·취소 API, 함께 칭찬 DM 동기화, 이벤트 + 테스트
  6. 수정 명령·다이얼로그 + 테스트
  7. 수정·삭제 훅과 수정 허용 표 + 테스트
  8. 웹앱 카드·클라이언트·이벤트·i18n + 테스트
  9. 문서(verification, HANDOFF, 로드맵)
- **worktree 준비·재사용 방법과 전달할 명세 커밋**:
  - 계획을 커밋한 뒤 메인 체크아웃을 `master`로 돌리고 `.worktrees/009-recognition-cards`에 이 브랜치를 체크아웃한다.
  - `.specify/feature.json`은 worktree에서 다시 만든다.
  - `npm ci`를 실행하고 테스트 DB 컨테이너를 띄운다.
- **Superpowers 실행 방식**: executing-plans로 tasks.md를 순서대로 직접 실행한다. 저장소 → 판정 → 흐름 → API → 훅 → 웹앱이 앞 단계를 그대로 소비하므로 병렬 위임의 이득이 작다.
- **명세 준수·코드 품질 리뷰 방법과 독립 리뷰 지원 여부**: 구현을 마친 뒤 requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 준다. 중점은 다음과 같다.
  - 감사 메시지 내용이 상태 API·이벤트로 제3자에게 가지 않는지(SC-006)
  - 동시 동참·동참과 취소 경합에서 DM 중복이나 잔여가 없는지(research R5·R6)
  - 취소 뒤 흔적 0(SC-004), 다른 경로 배지를 지우지 않는지
  - 수정 허용 표가 사용자 수정을 통과시키지 않고, 플러그인 수정과 호스트 고정을 막지 않는지(research R3)
  - 삭제 훅이 자기 삭제·15분 경계·다른 연결 게시물을 바르게 처리하는지(research R4)
  - 숨은 `--edit`·다이얼로그 `state`·API 경로의 ID를 믿지 않고 다시 검사하는지
  - 기존 배지 부여·알림이 바뀌지 않았는지(FR-027)
- **원본 충돌 가능성과 포크가 수정한 원본 소유 파일에 대한 영향**:
  - `server/plugin.go`(훅 메서드), `server/api.go`(경로 등록), `server/store.go`(인터페이스), `server/sqlstore/ownership_store.go`(새 메서드), `webapp/src/index.tsx`(등록)는 원본 소유 파일이다. 등록·위임·새 메서드만 더한다.
  - `badge_ownership`에 열을 더하는 것은 원본 스키마 변경이다. 원본이 같은 테이블을 바꾸면 동기화 때 충돌할 수 있으므로 HANDOFF에 기록한다.
- **기준선·품질 게이트·종단 검증 명령**:
  - 기준선: 구현 시작 때 worktree에서 `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`를 잰다.
  - 종단 검증은 [quickstart.md](quickstart.md)를 따른다.
  - PR·병합은 사용자 승인 뒤에 한다.
- **멈춤 조건**:
  - `custom_rr_recognition` 게시물의 멘션이 알림을 만들지 않거나 호스트가 이 형식을 거부하면 멈추고 알림·형식을 다시 정한다(research R2).
  - 사용자가 카드 게시물을 기본 수정할 때 훅 거절이 동작하지 않거나, 플러그인 `UpdatePost`가 훅과 다른 프로세스에서 돌아 허용 표가 맞지 않으면 멈추고 research R3을 다시 정한다.
  - 플러그인 웹소켓 이벤트가 채널 브로드캐스트로 오지 않으면 멈추고 SC-003 방식을 다시 정한다.
  - 수정 다이얼로그의 정적 다중 선택 기본값이 웹에서 채워지지 않으면 멈추고 미리 채우기 방식을 다시 정한다.
- **다른 체크아웃에서 재현할 방법**: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, golangci-lint v2.15.0, PostgreSQL 15 컨테이너(004 quickstart), 로컬 12.2 서버(`spec-docs/deploy.md`의 로컬 확인 절차).
