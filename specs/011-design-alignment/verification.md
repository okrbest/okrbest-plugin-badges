# Verification: OKR.BEST 디자인 정렬

로컬 서버 주소·소켓·계정·DSN은 이 문서에 쓰지 않는다. 테스트 DB 환경 변수(`BADGES_TEST_POSTGRES_DSN`, `BADGES_TEST_REQUIRE_DB=true`)는 명령줄에만 둔다.

## 실행 방식

- 분류: 전체 결합 흐름. 사용자가 질문 없이 바로 진행하고 배지 화면을 포함하라고 했다(2026-12-10). brainstorming의 질문 단계는 그 결정으로 생략했다.
- 산출물 커밋: spec `3d9c9ab`, plan `691f996`, tasks `ddf8c6e`. 체크리스트 `checklists/requirements.md` 16/16 통과.
- 격리: using-git-worktrees. 메인 체크아웃을 `master`로 돌리고 `.worktrees/011-design-alignment`에 `011-design-alignment`를 체크아웃했다. `.specify/feature.json`은 worktree에서 다시 만들었다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다. TDD는 test-driven-development를 따른다.
- UI 스킬: `check-ui-skills.mjs`가 Cursor 스킬 3개 없음을 보고했다. 사용자가 전에 설치하지 않기로 해 프로젝트 사본(`.claude/skills`)으로 진행한다. frontend-design의 미적 방향 단계는 적용하지 않았다(plan "화면 설계": 등록된 기준을 기존 화면에 맞추는 일).

## T001 기준선

환경: Node(`nvm use`), `npm ci --ignore-scripts --legacy-peer-deps`, PostgreSQL 15 컨테이너 `badges-test-pg-011`, golangci-lint(Go bin 경로를 `PATH`에 더해 실행). 기준 커밋 `ddf8c6e`.

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test`(DB 있음) | 0 | `server`·`server/i18n`·`server/sqlstore` ok. jest 24 suites, 152 tests 통과 |
| `make dist` | 0 | 번들 생성 |

## T002~T003 규칙 함수

- RED: `npx jest src/styles/design_rules.test.ts` → `Cannot find module './design_rules'`(테스트 17개 실행 전 실패).
- GREEN: `webapp/src/styles/design_rules.ts`의 `checkScss` 구현 뒤 17/17 통과. eslint 0, `tsc --noEmit` 0.
- 변형 확인(테스트가 규칙을 실제로 잡는지): 표시 없는 비그리드 예외를 허용하도록 바꾸면 2개 실패, `--link-color-rgb`를 허용하도록 바꾸면 1개 실패. 되돌렸다.

## T004~T006 저장소 스캔과 칭찬 화면

- RED: `npx jest src/styles/design_scan.test.ts` → 제외 목록 확인은 통과, 스캔은 위반 13건으로 실패.
  - 표시만 필요한 허용 값 9건: 아이콘 글리프 16·20(`font-size`), 알약 모서리 14(`radius`), 탭 좌우 패딩 10(`spacing`).
  - 실제 위반 4건(모두 칭찬 관리):
    - 스켈레톤 맥동 `animation … 1.2s`(DESIGN 5장 500ms 이하)
    - 떠 있는 목록 `box-shadow`에 헤어라인 없음
    - 목록 행 `font-size: 14px`
    - 목록 행 `padding: 6px …`
  - 규칙이 너무 엄격했던 1건: 18px 섹션 제목의 `line-height: 24px`. DESIGN 4.2 subtitle "18/22+, 행간 비율 1.25 이상"에 맞으므로 규칙에 24를 더했다.
- 규칙 보완(테스트 먼저):
  - 표시 뒤에 이유를 쓸 수 있게 표시를 "주석의 첫 단어"로 읽는다.
  - 줄 높이 24를 허용한다.
  - 새 테스트 2개가 실패(RED)한 뒤 통과(GREEN)했다.
  - contracts/style-rules.md도 맞췄다.
- 고친 것:
  - 칭찬 관리 스켈레톤은 움직이지 않는 자리 표시로 바꿨다(010 패널과 같은 방식). 맥동 keyframes와 움직임 줄이기 분기도 지웠다.
  - 떠 있는 목록은 테두리 대신 중형 마감(헤어라인 0.13 + `0 8px 24px`)을 쓴다.
  - 목록 행은 15/22로 바꾸고, 패딩 6에는 메뉴 행 예외 표시를 달았다.
  - 칭찬 카드와 칭찬 패널은 표시만 달았다. 값은 그대로다.
- GREEN: `npx jest src/styles` 19/19. 웹앱 jest 전체 26 suites, 171 tests 통과.

## T007 배지 화면 덮어쓰기 층

- `webapp/src/styles/okrbest_overrides.scss`를 만들고 `components/recognition_panel/register.tsx`에서 불러온다. webpack `resolve.modules`에 `src`가 있어 `styles/…`로 풀린다.
- 특이도: 루트를 겹쳐 써서 원본보다 한 단계 높다.
  - `.AllBadgesRow.AllBadgesRow .badge-icon`(0,3,0) > 원본 `.AllBadgesRow .badge-icon`(0,2,0)
  - `.BadgeDetails.BadgeDetails .badge-info .created-by`(0,4,0) > 원본(0,3,0)
  - `.UserRow.UserRow .badge-user-remove a`(0,3,1) > 원본(0,2,1)
  - `!important`는 없다.
- 판단: 마크업을 보니 행에서 누를 수 있는 것은 배지 이미지 링크뿐이었다. 행 전체 호버는 누를 수 있는 곳을 잘못 알리므로 호버와 손가락 커서를 이미지 링크(패딩 4, 타깃 40)에 줬다. spec FR-004·US1 AC4와 contracts/ui.md를 이에 맞췄다.
- 원본 선택자 오타(`.badge-descrition`) 대신 실제 클래스 `.badge-description`에 문단 여백 0을 적용했다.
- 확인:
  - `npx jest src/styles src/components/recognition_panel/register.test.tsx` 21/21 통과(덮어쓰기 파일도 스캔 대상).
  - eslint 0.
  - `git diff --stat master -- webapp/src/components/rhs webapp/src/components/user_popover`의 출력이 없다.
  - 계산값은 T014 브라우저 확인에서 잰다.

## T008 팝오버 배지 목록

- 덮어쓰기 층에 `#badgePlugin#badgePlugin …`(3,0,0)을 더했다. 원본 `#badgePlugin #showMoreButton`(2,0,0)보다 높다.
- 원본 호버가 `rgba(var(--center-channel-color), …)`(트리플이 아닌 변수)를 써서 색이 계산되지 않던 결함을 `-rgb` 트리플로 바로잡았다. 실제 호버 변화는 T014에서 잰다.
- 그 밖에 바꾼 값:
  - "배지 주기" 버튼: 줄 높이 10 → 18, 글자 12 → 13/600, inline-flex에 간격 4. 원본의 `gap: 6px`은 flex가 아니어서 적용되지 않았다.
  - "더 보기" 버튼: 24×24, 모서리 8, 왼쪽 여백 8, 글리프 16.
  - 두 버튼에 키보드 포커스 링을 더했다.
- 확인: `npx jest src/styles` 19/19 통과, 원본 diff 0줄.

## T009~T010 기준을 지키는 문서

- `spec-docs/design.md`를 새로 썼다. 담은 내용:
  - 기준 판(GitHub 링크와 커밋 `9aa6b4e280`)과 작업 순서
  - 쓰는 값 표와 DESIGN 절
  - 플러그인 화면별 공식
  - 덮어쓰기 층 규칙과 동기화 때 확인할 선택자 목록
  - 규칙 검사 표와 표시법
  - 판 올리기 절차와 알려진 한계
- `spec-docs/workflow.md` "UI 작업"과 `CLAUDE.md`·`AGENTS.md` "UI 작업"에서 참조 문서와 검사 명령을 가리킨다. 두 지침 파일의 UI 절은 같은 내용을 유지한다.
- `node .specify/scripts/check-workflow-wiring.mjs` → `Workflow wiring OK`.

## T011 품질 게이트

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test`(DB 있음) | 0 | `server`·`server/sqlstore`는 서버 코드가 그대로라 같은 입력의 캐시 통과, `server/i18n` 실행 통과. jest 26 suites, 171 tests(기준선 24/152 + 규칙 테스트 2 suites, 19 tests) |
| `make dist` | 0 | 번들 생성 |

- 기준선 대비 새 실패 0.
- 일부러 실패시키기: `recognition_card.scss`에 `font-size: 11px;`을 넣고 `npx jest src/styles`를 돌렸다. `components/recognition_card/recognition_card.scss:9 font-size font-size: 11px;`로 실패했다. 되돌린 뒤 작업 트리 변경은 없다.
- 원본 불변: `git diff --stat master -- webapp/src/components/rhs webapp/src/components/user_popover`의 출력이 없다.

## T012 독립 코드 리뷰

- 실행: requesting-code-review. 리뷰 서브에이전트에 `5e6fbbe..2abf84b` diff와 spec·contracts·plan을 줬다. 판정은 "고친 뒤 병합 가능"이다. Critical은 없었다.
- 받기: receiving-code-review. 지적마다 코드와 대조해 판정했다.

| 지적 | 등급 | 판정 | 처리 |
|---|---|---|---|
| 값 안 `//`(`url(http://…)`, `url(//…)`)를 주석으로 읽어 다음 선언을 놓침 | Important | 맞음. 재현됨 | 문자열·괄호 밖에서만 주석으로 읽는 스캐너로 바꿈 |
| `transition-property`, `-delay`, `animation-delay`를 검사하지 않음 | Important | 맞음. 계약은 `transition*`, `animation*`을 말함 | 속성 이름을 `^(transition\|animation)(-[a-z-]+)?$`로 넓힘 |
| 한 줄 `@include x;`·`$v: …;`, 문자열 안 `;`, 줄 주석 안 `/*`가 선언을 삼킴 | Minor | 맞음 | 같은 스캐너와 문자열을 아는 끝 찾기로 함께 고침 |
| 다른 `var()` 대체 값 안의 `var(--okr-…)`를 보지 않음 | Minor | 맞음 | 괄호 짝을 맞춰 모든 `var()`를 꺼내 검사 |
| 헤어라인 비교가 쉼표 뒤 공백에 민감 | Minor | 맞음 | 값의 쉼표·괄호 공백을 맞춘 뒤 비교 |
| 테두리의 원색·이름 색을 잡지 않음 | Minor | 계약 범위 밖 | 후속 규칙 후보로 남김 |
| 배지 이미지 링크가 40px보다 클 수 있음 | Minor | 브라우저에서 확인 | 40×40으로 측정되어 고치지 않음(T014) |
| 더 보기 버튼 글자색이 전환 없이 바뀜 | Minor | 맞음 | 전환에 `color`를 더함. 브라우저에서 `background-color, color` 확인 |
| 덮어쓰기 import가 관계없는 파일에 있음 | Minor | 위치는 유지 | `index.tsx`는 원본 소유 파일이라 등록만 넣는다. 대신 import가 빠지면 실패하는 테스트를 `design_scan.test.ts`에 더함 |
| `border-radius: 8px / 4px`의 `/`를 위반으로 봄 | Minor | 맞음, 영향 없음 | DESIGN이 타원 모서리를 쓰지 않아 남김 |

- RED: 새 규칙 테스트 6개가 기대한 이유로 실패했다(`Tests: 6 failed, 17 passed, 23 total`). import 보호 테스트는 import를 지운 상태에서 실패했고, 되돌린 뒤 통과했다.
- GREEN: `npx jest src/styles` 26 passed. eslint·tsc 통과.
- 게이트(수정 뒤):

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues(`~/go/bin`을 PATH에 넣어 실행) |
| `make test`(DB 있음) | 0 | Go 패키지 통과, jest 26 suites, 178 tests |
| `make dist` | 0 | 번들 생성 |

## T013 web-design-guidelines 검토

- 스킬: 프로젝트 사본 `.claude/skills/web-design-guidelines`(고정 판 `references/command.md`).
- 범위: `webapp/src/styles/okrbest_overrides.scss`, 바뀐 `recognition_admin.scss`·`recognition_card.scss`·`recognition_panel.scss`, 덮어쓰는 원본 배지 컴포넌트(`components/rhs/`, `components/user_popover/badge_list.tsx`).

```text
## webapp/src/styles/okrbest_overrides.scss

okrbest_overrides.scss:124 - flex 글 칸이 긴 낱말을 줄바꿈하지 않음 → overflow-wrap: anywhere (고침)
okrbest_overrides.scss:42,183 - 배경·색 전환(80ms). transform/opacity는 아니지만 DESIGN 5의 호버 규칙이고 움직임 줄이기 때 끔 → 유지
✓ transition: all 없음, prefers-reduced-motion 있음, 팝오버 버튼 :focus-visible 있음, 색은 모두 테마 변수

## 원본 배지 컴포넌트 (스타일 밖, FR-014로 손대지 않음)

all_badges_row.tsx, user_badge_row.tsx - href 없는 <a>는 키보드로 닿지 않음 → 알려진 한계
all_badges_row.tsx - 이미지 alt 없음 → 알려진 한계
user_badge_row.tsx, user_row.tsx - 배지 제거가 확인 없이 바로 실행됨 → 원본 동작, 범위 밖
all_badges.tsx 등 - 제목이 <b> → 알려진 한계

## recognition_admin.scss, recognition_card.scss, recognition_panel.scss

✓ pass (이번 변경: 목록 마감·행 값·표시 주석)
```

- 고친 항목의 RED→GREEN은 브라우저로 확인했다. 배지 이름을 띄어쓰기 없는 200자로 바꿨을 때, 고치기 전 배포에서는 글자 폭 1800px이 칸 폭 289px을 넘었고(FAIL), 고친 뒤 배포에서는 289/289였다(PASS).

## T014 브라우저 확인(quickstart 5)

- 환경: 로컬 12.2 서버. 리뷰 수정을 반영해 `make deploy`로 다시 배포한 빌드다. Playwright(headless Chromium, 1280×900, 밝은 테마)로 계산값을 읽었다. 시험 팀·사용자 3명·배지 유형·배지 8개(설명 두 문단 1개 포함)를 만들고 받는 사람에게 8개를 모두 줬다.

| 확인 | 결과 | 측정값 |
|---|---|---|
| 배지 목록 글자 크기(SC-002) | PASS | 38개 글, 12px 미만 0, 6단 밖 0 |
| 배지 행 | PASS | 패딩 8 12, 테두리 1px 0.12, 모서리 6, 간격 8, gap 12 |
| 화면 제목 | PASS | 15/22/700 |
| 이름·부가 정보 | PASS | 15/22/700, 12/16 색 0.72 |
| 두 문단 설명 | PASS | 문단 여백 0 |
| 이미지 링크 호버 | PASS | 손가락 커서, 배경 투명 → 0.08, 행 배경은 그대로 |
| 이미지 링크 크기 | PASS | 40×40(이모지 32 + 패딩 4) |
| 배지 상세 글자 크기·머리 | PASS | 12개 글 모두 단계 안. gap 12, 패딩 0, 아래 16 |
| 받은 사람 행 | PASS | 목록 행 마감, 사유 12px 기울임 없음 |
| 한 사람의 배지 글자 크기 | PASS | 50개 글, 12px 미만 0 |
| 팝오버 글자 크기 | PASS | 12px 미만 0 |
| 팝오버 더 보기 버튼(SC-004) | PASS | 24×24, 모서리 8, 왼쪽 8, 전환 `background-color, color`, 호버 배경 0.08 |
| 배지 부여 버튼·제목 | PASS | 13/18/600 gap 4, 제목 12/600 |
| 칭찬 관리 채널 목록 | PASS | 테두리 0, 헤어라인 0.13 + 그림자, 행 15/22 |
| 긴 배지 이름 | PASS | 띄어쓰기 없는 200자가 칸 안에서 줄바꿈 |

- 카드·패널 계산값 불변: 두 파일의 diff는 줄 끝 표시 주석뿐이다(`git diff master -- webapp/src/components/recognition_card webapp/src/components/recognition_panel/*.scss`에서 선언 값 변경 없음). 브라우저로 따로 재지는 않았다.
- 미검증: 어두운 테마. 색은 모두 테마 변수라 따라갈 것으로 보지만 화면으로 보지는 않았다. 이미지 URL 배지(이모지가 아닌 배지)의 링크 크기도 재지 않았다.
- 정리: 배지 유형을 삭제 대화상자로 지워 배지 8개가 0개가 된 것을 확인했다. 시험 팀과 사용자 3명을 영구 삭제하고 조회되지 않음을 확인했다. 계정 정보가 든 임시 파일도 지웠다.

## T015 수렴 확인(speckit-converge)

- 결과: **converged**. spec·plan·tasks와 현재 코드 사이에 남은 일이 없어 tasks.md에 수렴 단계를 더하지 않았다. extensions.yml에 converge 훅은 없다.
- 확인 범위: FR-001~FR-014, SC-001~SC-006, US1~US4 수용 시나리오 16개, plan의 덮어쓰기 층·검사 위치 결정, constitution 원칙.
- 계약 밖 추가 1건(`overflow-wrap: anywhere`)은 T013 지적으로 넣었고 `contracts/ui.md`에 적었다. FR-014(마크업·동작 불변)와 어긋나지 않는다.

| 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 규칙 위반 0 | 충족 | `design_scan.test.ts` 통과(T012 게이트) |
| SC-002 12px 미만 0, 6단 안 | 충족 | 배지 목록 38, 상세 12, 사람별 50, 팝오버 2개 글 모두 단계 안(T014) |
| SC-003 규칙마다 실패로 잡힘 | 충족 | `design_rules.test.ts`가 14개 규칙 각각의 위반을 잡음. 리뷰 뒤 놓치던 형태 6가지도 테스트로 추가 |
| SC-004 더 보기 호버 배경 변화 | 충족 | `rgb(255, 255, 255)` → `rgba(29, 28, 29, 0.08)`(T014) |
| SC-005 기존 검사 새 실패 0, 원본 diff 0 | 충족 | check-style·test·dist 0. `git diff --stat master -- webapp/src/components/rhs webapp/src/components/user_popover server` 출력 없음 |
| SC-006 문서에서 한 단계 | 충족 | `spec-docs/workflow.md`, `CLAUDE.md`, `AGENTS.md`의 UI 절이 `spec-docs/design.md`와 `npx jest src/styles`를 가리킴 |

## T016 마무리

- finishing-a-development-branch. 마지막 트리에서 `make check-style`, `make test`, `make dist`를 다시 돌려 모두 0으로 끝났다.
- 사용자 승인(2026-12-10)으로 `011-design-alignment`를 push하고 PR #14를 열었다(base `master`, rebase merge 예정).
- 사용자 승인(2026-12-10)으로 PR #14를 rebase merge하고, 병합 뒤 worktree·로컬 브랜치·테스트 DB 컨테이너를 정리한다.
