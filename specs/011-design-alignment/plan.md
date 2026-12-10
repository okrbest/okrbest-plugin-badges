# Implementation Plan: OKR.BEST 디자인 정렬

**Branch**: `011-design-alignment` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/011-design-alignment/spec.md`

## Summary

플러그인 웹 화면을 OKR.BEST `DESIGN.md`(`9aa6b4e280`)에 맞춘다. 앞으로의 작업도 그 기준을 지키게 한다.

- **배지 화면:** 원본 배지 화면(`components/rhs/`)과 팝오버 배지 목록(`components/user_popover/`)은 덮어쓰기 층 `webapp/src/styles/okrbest_overrides.scss`로 맞춘다. 원본 파일은 고치지 않는다(research R1·R2).
- **칭찬 화면:** 칭찬 관리의 떠 있는 목록 마감과 글자 크기를 고친다. 칭찬 카드와 칭찬 패널은 쓰임새 표시만 더한다(R7).
- **규칙 검사:** `webapp/src/styles/design_rules.ts`와 jest 테스트 두 개를 둔다. `make test`가 모든 스타일 파일을 검사한다(R3~R5).
- **참조 문서:** `spec-docs/design.md`를 두고, 운영 문서와 에이전트 지침이 이를 가리키게 한다(R9).

기술 결정은 [research.md](research.md), 검사 규칙은 [contracts/style-rules.md](contracts/style-rules.md), 화면 값은 [contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다. 데이터 변경이 없으므로 data-model.md는 두지 않는다.

## Technical Context

**Language/Version**: TypeScript 5·React 19, SCSS(웹앱). 서버는 바꾸지 않는다.

**Primary Dependencies**: 새 의존성 없음. jest(기존), Node `fs`·`path`(테스트 안에서만).

**Storage**: 해당 없음.

**Testing**:
- jest: 규칙 단위 테스트, 저장소 스캔 테스트.
- 로컬 12.2 서버: Playwright 헤드리스로 계산된 스타일을 잰다. 스크립트는 저장소 밖에 둔다.

**Target Platform**: OKR.BEST 웹·데스크톱. 토큰 대체 값으로 Mattermost에서도 같은 값이 된다.

**Project Type**: Mattermost 플러그인 웹앱 스타일.

**Performance Goals**: 스캔 테스트가 1초 안에 끝난다(스타일 파일 10여 개).

**Constraints**:
- `components/rhs/`, `components/user_popover/`의 원본 파일 diff 0줄.
- `webapp/src/index.tsx`, `package.json`, Makefile은 바꾸지 않는다.
- 마크업·문구·동작·접근성 속성은 바꾸지 않는다(FR-014).
- `!important`는 쓰지 않는다.

**Scale/Scope**: 스타일 파일 11개(원본 7, 플러그인 3, 새 덮어쓰기 1), 새 TS 파일 3개, 문서 5개.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `011-design-alignment` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 원본 소유 파일은 고치지 않는다. 덮어쓰기 층은 플러그인 소유 파일이고 플러그인 등록 모듈이 불러온다 |
| III. 도구와 검사 통일 | 통과 | 새 의존성·새 명령 없음. 규칙 검사는 기존 `make test`(jest) 안에서 돈다 |
| IV. 증거로 설명 | 통과 | 규칙별 RED→GREEN, 스캔 위반 0, 브라우저 계산값, 원본 diff 0을 verification.md에 기록 |
| V. spec-kit·Superpowers 역할 | 통과 | spec → plan → tasks → implement(worktree, TDD, 리뷰, 검증, converge, finishing). 사용자가 질문 없이 진행을 골랐다(brainstorming 질문 생략, 2026-12-10) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로와 GitHub 링크만. 로컬 서버 정보 기록 없음 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어 |
| VIII. 다국어 | 해당 없음 | 새 문구 없음 |
| IX. OKR.BEST 디자인 | 통과 | 이 기능의 목적. 새 값 없이 등록 토큰·공식만 쓴다 |

위반 없음.

## Project Structure

### Documentation (this feature)

```text
specs/011-design-alignment/
├── spec.md
├── plan.md
├── research.md
├── quickstart.md
├── contracts/
│   ├── style-rules.md
│   └── ui.md
├── checklists/requirements.md
├── tasks.md            # speckit-tasks
└── verification.md     # implement
```

### Source Code (repository root)

```text
webapp/src/
├── styles/
│   ├── design_rules.ts          # 새: checkScss 규칙 함수
│   ├── design_rules.test.ts     # 새: 규칙별 단위 테스트
│   ├── design_scan.test.ts      # 새: webapp/src 전체 스캔, 제외 목록
│   └── okrbest_overrides.scss   # 새: 원본 배지 화면·팝오버 덮어쓰기 층
├── components/
│   ├── recognition_panel/register.tsx    # 덮어쓰기 층 import 한 줄
│   ├── recognition_admin/recognition_admin.scss  # 떠 있는 목록 마감, 14→15, 표시
│   ├── recognition_card/recognition_card.scss    # 표시만
│   ├── recognition_panel/recognition_panel.scss  # 표시만
│   ├── rhs/                      # 그대로
│   └── user_popover/             # 그대로
spec-docs/
├── design.md                     # 새: 플러그인 디자인 참조
└── workflow.md                   # UI 작업 절에 참조 문서·검사
CLAUDE.md, AGENTS.md              # UI 작업 절에 한 줄
```

**Structure Decision**: 덮어쓰기 층과 규칙 검사는 `webapp/src/styles/`에 모은다. 컴포넌트 공치 원칙(DESIGN 10.1)의 예외다. 원본 컴포넌트 옆에 두면 원본 폴더에 플러그인 파일이 섞여 동기화 때 구분하기 어렵다.

## 화면 설계

- 값은 [contracts/ui.md](contracts/ui.md)를 따른다. 근거 절은 research R6·R7에 있다.
- frontend-design은 새 화면이나 시각적 재설계에 쓰는 스킬이다. 이 기능은 등록된 기준을 기존 화면에 맞추는 일이라 새 시각 방향을 정하지 않는다. 그래서 frontend-design의 미적 방향 단계는 적용하지 않는다.
- 새 UX 근거가 필요하지 않으므로 ui-ux-pro-max도 검색하지 않는다.
- 구현 뒤 web-design-guidelines로 덮어쓰기 층과 바뀐 스타일을 검토한다.
- 배지 행: 이미지(32)와 글 묶음을 12 간격으로 놓는다. 글은 이름 15/700 → 설명 13 → 보조 정보 12 순으로 위계를 둔다. 카드형 테두리 행은 패널의 칭찬 항목(구분선 행)과 다르다. 원본 배지 화면의 구조를 유지하기 위해서다.
- 다크 테마는 OKR.BEST도 정밀 설계 전이다(DESIGN 12.2). 색은 테마 변수만 쓰고 대비는 미검증으로 기록한다.

## Complexity Tracking

위반 없음.

## 프로젝트 검토

- **시작 브랜치와 기준 커밋**: `011-design-alignment`. master `5e6fbbe`(010 병합 뒤)에서 시작한다.
- **관련 프로젝트 지침과 필요한 스킬**:
  - 지침: `CLAUDE.md`, `AGENTS.md`, `spec-docs/workflow.md`(UI 작업), constitution IX.
  - 스킬: using-git-worktrees, executing-plans, test-driven-development, requesting-code-review, web-design-guidelines, verification-before-completion, speckit-converge, finishing-a-development-branch.
  - `check-ui-skills.mjs` 결과: Cursor 스킬 3개가 없다. 사용자가 전에 설치하지 않기로 했으므로 프로젝트 사본(`.claude/skills`)으로 진행한다.
- **영역별 변경을 나눌 방법**:
  1. 규칙 검사(테스트 먼저)
  2. 칭찬 화면 표시·수정(스캔 통과)
  3. 덮어쓰기 층
  4. 문서
- **worktree**: spec·plan·tasks를 커밋한 뒤 `.worktrees/011-design-alignment`에 같은 브랜치를 체크아웃한다. `npm ci`를 하고 `.specify/feature.json`을 다시 만든다.
- **Superpowers 실행 방식**: executing-plans로 tasks.md를 순서대로 직접 실행한다. 규칙 함수가 뒤 단계의 검사 기준이므로 순차가 맞다.
- **리뷰 방법**: requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 준다. 중점은 다음과 같다.
  - 규칙 파서가 여러 줄 선언, 중첩, 주석, 선택자의 `#id`를 잘못 읽지 않는가.
  - 규칙이 너무 느슨해 위반을 놓치거나 너무 엄격해 정상 값을 막지 않는가.
  - 덮어쓰기 특이도가 원본을 모두 이기는가. 원본 오타 선택자를 바로 다뤘는가.
  - 칭찬 카드와 패널의 계산값이 바뀌지 않았는가.
  - 원본 파일 diff가 0인가.
- **원본 충돌 가능성**:
  - 원본 파일은 바꾸지 않는다.
  - 원본이 클래스·ID 이름을 바꾸면 덮어쓰기가 빠진다. `spec-docs/design.md`에 선택자 목록과 동기화 때 확인할 일을 적는다.
- **기준선·품질 게이트·종단 검증 명령**:
  - 게이트: `go vet ./server/... ./badgesmodel/...`, `make check-style`(golangci-lint는 Go bin 경로를 `PATH`에 더해 실행), `make test`(테스트 DB 환경 변수는 명령줄에만), `make dist`.
  - 종단: quickstart 5절.
- **다른 체크아웃에서 재현**: 저장소 상대 경로와 위 명령만 쓴다. 브라우저 확인 스크립트는 저장소에 넣지 않고 절차만 quickstart에 적는다.
