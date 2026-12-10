# okrbest-plugin-badges 개발 절차

이 문서는 이 저장소에서 spec-kit과 Superpowers를 함께 쓰는 방법을 정한다. 원칙의 정본은
[constitution](../.specify/memory/constitution.md)이고, 프로젝트 값의 정본은 `.specify/workflow.env`다.
표준은 spec-workflow v1.4.0을 따른다.

## 준비

이 저장소에서 개발하는 사람마다 한 번 준비한다.

- Git 2.40 이상과 Node 20 이상
- specify CLI 1.4.5(`specify --version`으로 확인한다). 판이 다르면 아래 "업그레이드" 절을 먼저 확인한다.
- 쓰는 에이전트마다 Superpowers 플러그인. `brainstorming`, `using-git-worktrees`, `subagent-driven-development`, `executing-plans`,
  `test-driven-development`, `systematic-debugging`, `requesting-code-review`, `receiving-code-review`,
  `verification-before-completion`, `finishing-a-development-branch`를 실제로 읽을 수 있어야 한다. 설치하지 못한 에이전트에서는
  [구현 규율](../.specify/implementation-discipline.md)의 절차를 직접 따르고 미설치 사실을 기록한다.

준비가 끝나면 `node .specify/scripts/check-workflow-wiring.mjs`가 `Workflow wiring OK`를 출력하는지 확인한다.
이어서 `node .specify/scripts/check-agent-setup.mjs`로 쓰는 앱마다 spec-kit 스킬과 Superpowers 플러그인의 상태를 확인한다.
`missing`은 설명에 나온 방법으로 설치한다. `check`는 스크립트가 판정하지 못한 항목이므로 그 앱의 새 세션에서 스킬 목록을 확인한다.
쓰지 않는 앱은 `--agents claude,codex`처럼 빼고 실행한다. 플러그인을 설치한 뒤에는 세션을 새로 연다.

## 요청을 먼저 분류한다

<!-- spec-workflow v1.4.0: routing -->
모든 요청은 편집 전에 다음 순서로 판단한다. 파일 수·수정 줄 수·예상 시간보다 동작과 영향 범위를 기준으로 삼는다.
이 절차는 에이전트가 문맥 지침을 읽고 실행한다. 셸이나 별도 분류기가 대화 내용을 가로채 실행하는 방식은 아니다.

1. **의도 확인**: 조회·설명·검토인지, 실제 변경 요청인지 구분한다. 검토만 요청했다면 발견한 문제를 임의로 고치지 않는다.
2. **현재 상태 확인**: 관련 지침, 작업 브랜치·미커밋 변경, 기존 spec·plan·tasks와 검증 결과를 읽는다. 전체 저장소를 매번 조사할 필요는 없다.
3. **경로 선택**: 아래 표를 위에서부터 적용한다. 서로 독립된 요청은 나눠 분류한다. 하나의 변경이 여러 조건에 걸리면 가장 넓은 영향에 맞춘다.
4. **분류 공유**: 편집 전에 `분류: … / 근거: … / 절차: …`를 짧게 알린다. 분류 자체에 별도 승인을 요구하지 않는다. 조회는 답변에 근거를 함께 적어도 된다.
5. **실행과 재분류**: 선택한 절차로 진행하고 새 영향이 드러나면 다시 판단한다. 완료할 때 변경 내용, 검사 결과, 미검증 항목을 남긴다.

사용자가 특정 단계나 실행 방식을 명시하면 그 요청을 우선한다. 선택한 단계의 입력과 선행 조건을 확인하고,
부족한 부분만 보완한다. 이미 승인한 범위를 다시 승인받거나 완료한 단계를 반복하지 않는다.
판단할 근거가 부족하면 먼저 읽기 전용으로 조사한다. 사용자 의도나 수용 기준을 결정할 수 없을 때만 필요한 질문을 한다.

| 분류 | 판단 기준 | 작동 절차 |
|---|---|---|
| 조회·설명·검토 | 코드·설정·문서를 바꾸라는 요청이 없다 | 자료 확인 → 답변 또는 리뷰. 브랜치·worktree·spec을 새로 만들지 않는다 |
| 원본 동기화 | 포크 원본의 변경을 평가하거나 반영한다 | 원본 정책과 `speckit-sync`를 따른다. `spec`으로 결정한 변경은 전체 결합 흐름으로 넘긴다. 원본 정책의 커밋별 결정 절차를 유지한다 |
| 원칙 변경 | 코딩·아키텍처·품질 원칙 자체를 바꾼다 | constitution 개정 → 영향받는 spec·plan·tasks·규칙 확인 및 갱신 → 일관성 검사. 기능 변경이 필요하면 전체 결합 흐름으로 연결한다 |
| 기존 작업 재개 | 기존 spec·plan·tasks가 요청과 수용 기준을 이미 포함한다 | 해당 기능·태스크·작업 공간과 완료 증거를 확인하고 미완료 단계부터 재개한다. 구현 단계는 Superpowers 구현 절차를 그대로 적용한다 |
| 단순 수정 | 아래 단순 수정 조건을 모두 충족한다 | 작업 브랜치에서 수정 → diff 검토 → 관련 검사. 새 spec·plan·tasks나 worktree를 의무로 만들지 않는다 |
| 국소 버그 수정 | 기대 동작이 기존 명세·테스트 등으로 확인되고, 기존 설계 안에서 제한된 원인을 고쳐 그 동작을 복원한다 | `systematic-debugging` → 재현·실패하는 회귀 테스트 확인 → 최소 수정 → 통과 → 리뷰·완료 전 검증. 코드 수정 전 격리 환경을 준비·확인한다 |
| 전체 결합 흐름 | 새 기능·수용 기준, 설계 결정, API·데이터·권한·호환성 변경이 필요하거나 위의 단축 조건을 충족하지 못한다 | brainstorming → constitution 확인·개정 → specify → 필요 시 clarify → plan → tasks → 필요 시 analyze → implement → converge → 브랜치 마무리 |

원본 동기화는 포크 모듈이 있는 프로젝트에만 적용한다. 없는 프로젝트에서는 원본 관계와 정책부터 설정한다.
기존 작업 재개는 검증을 생략하는 경로가 아니다. 요구가 달라졌다면 영향을 받는 명세·계획·태스크를 먼저 갱신한다.
전체 결합 흐름을 적용해도 같은 기능의 산출물을 재사용하고, 변경이 필요한 가장 이른 단계부터 진행한다.

### 단순 수정은 조건을 모두 확인한다

- 사용자 동작과 수용 기준을 바꾸지 않는다.
- 공개 API, 데이터 형식·스키마, 권한·인증, 호환성, 의존성의 실행 동작을 바꾸지 않는다.
- 수정 위치와 영향 범위를 확인했다. 새로운 설계 선택이나 여러 구성 요소의 연쇄 변경이 없다.
- 검증 방법이 분명하다. 문서 링크·표현·포맷·해당 설정 검사 등으로 변경을 확인할 수 있다.

오탈자·링크 교정·포맷 정리는 대개 이 조건에 맞는다. 요구사항 문서의 동작 기준 변경은 단순 수정이 아니다.
설정 한 줄이라도 인증, 데이터 보존, 배포 동작을 바꾸면 영향에 맞춰 전체 결합 흐름을 적용한다.
의존성 업데이트도 버전 숫자의 길이가 아니라 동작·호환성 영향을 조사해 판단한다.
국소 버그 수정은 새 동작을 정하거나 계약·스키마를 바꾸지 않아야 한다. 원인이 불명확하면 먼저 조사한 뒤 분류한다.

### 작업 중 영향이 커지면 전환한다

새 요구·설계 선택, API·데이터·권한·호환성 변화, 여러 구성 요소로 번지는 수정이 드러나면 단축 절차의 구현을 멈춘다.
`재분류: 국소 버그 수정 → 전체 결합 흐름 / 근거: … / 재개 단계: …`처럼 이유와 다음 단계를 알린다.
관련 spec·plan·tasks를 만들거나 갱신한 뒤 구현을 재개한다. 완료한 유효 작업과 사용자 변경을 보존한다.
사용자 판단이 필요한 요구 변경은 구현 전에 확인한다. 이미 승인한 범위 안의 절차 전환은 다시 승인받지 않는다.
테스트 실패 자체가 전체 흐름의 조건은 아니다. 먼저 원인을 조사하고 요구·설계·영향 범위가 달라지는지 확인한다.

### 실행과 기록을 남긴다

국소 버그 수정에는 `using-git-worktrees`, `test-driven-development`, `requesting-code-review`,
`receiving-code-review`, `verification-before-completion`을 적용한다. 지원하지 않는 기능은 구현 규율의 순차 절차로 대체하고 한계를 기록한다.
새 기능 명세를 만들 필요는 없지만 재현 조건·기대 동작·회귀 테스트·리뷰 결과는 남긴다.
단순 수정에도 diff 검토와 관련 검사는 필요하다. 문서·포맷 수정에 무관한 테스트를 새로 만들지는 않는다.
작업 종료에는 현재 권한과 브랜치 규칙에 따라 마무리한다. 검증 통과만으로 병합·push 권한을 얻지는 않는다.

기존 기능은 `specs/<feature>/verification.md`에 분류·근거·전환 이력과 검증 결과를 기록한다.
별도 명세가 없는 단축 작업은 응답 또는 사용하는 PR·이슈에 남긴다. 기록만을 위해 빈 spec을 만들지 않는다.

```text
분류: 국소 버그 수정
근거: 기존 수용 기준을 어긴 경계값 오류이며 API·데이터 형식은 그대로 유지한다.
절차: 원인 조사 → 격리 확인 → 회귀 테스트 실패 확인 → 수정 → 리뷰·검증
검증: <명령과 결과 또는 미실행 이유>
```

## 브랜치

| 이름 | 역할 |
|---|---|
| `master` | 공표 기준. 모든 작업 브랜치를 선형으로만 반영한다. |
| `NNN-기능` | 기능 작업. `specs/NNN-기능/`과 이름을 맞춘다. |
| `fix/이름`, `chore/이름` | 명세 전체가 필요하지 않은 작은 수정 |
| `upstream-master` | `upstream/master` 브랜치를 fast-forward로만 추적하는 mirror. 자체 커밋을 넣지 않고 origin에 push하지 않는다. |
| `sync/upstream-YYYYMMDD` | 원본 커밋을 하나씩 평가해서 반영하는 작업 |

변경 작업은 작업 브랜치에서 시작한다. 기존 작업을 재개하면 해당 브랜치와 worktree를 확인하고 재사용한다. 조회·설명·검토만 할 때는 새 브랜치를 만들지 않는다. 사용자 변경을 stash하거나 reset해서 숨기지 않는다.

```bash
git switch master
git switch -c 002-기능-이름
```

origin을 사용하는 저장소는 작업 브랜치를 만들기 전에 fetch하고 기본 브랜치를 fast-forward한다. 새 로컬 프로젝트는 원격 없이 시작할 수 있다.
문서 단계부터 격리가 필요하면 worktree를 먼저 만들고 이후 재사용한다.

spec-kit은 Git 브랜치를 만들지 않는다. 먼저 브랜치를 만든 뒤 같은 번호로 명세를 만든다.

## 기능 개발 흐름

스킬은 Claude Code에서 `/speckit-specify`, Codex에서 `$speckit-specify`, Cursor에서 `/speckit-specify`처럼 부른다.

1. Superpowers `brainstorming`으로 요구·제약·설계를 정리한다. 요구가 이미 충분하면 짧게 확인한다. 승인된 범위를 다시 승인받지 않는다.
2. `speckit-constitution`으로 원칙을 수립한다. 이후 기능에서는 기존 원칙을 확인하고 필요한 경우만 개정한다.
3. `speckit-specify`로 무엇을 왜 만드는지 정의하고, 필요하면 `speckit-clarify`로 보완한다.
4. `speckit-plan`과 `speckit-tasks`로 계획·과제를 만든다. 필요하면 `speckit-analyze`로 누락·충돌을 확인한다.
5. `speckit-implement`가 [구현 규율](../.specify/implementation-discipline.md)을 읽고 다음을 실행한다.
   코드 수정 전에 `using-git-worktrees`로 격리를 준비·확인한다. tasks.md를 입력으로 `subagent-driven-development` 또는 `executing-plans`를 실행하고,
   `test-driven-development`로 실패 → 최소 구현 → 통과 → 리팩터링을 반복한다.
6. `requesting-code-review`와 `receiving-code-review`로 검토·수정한 뒤 `verification-before-completion`으로 최신 증거를 남긴다.
7. `speckit-converge`로 명세와 실제 구현을 비교한다. 남은 과제가 생기면 같은 구현·리뷰·검증 절차로 돌아간다.
8. 완료 조건을 충족하면 `finishing-a-development-branch`로 병합·PR·유지 등 마무리를 진행한다. 선형 반영 규칙을 우선한다.

`writing-plans`의 별도 계획은 만들지 않는다. 정본은 spec·plan·tasks이며, 실행용 메모는 원본 태스크 ID와 연결한다.
명령·리뷰·검증 결과는 `verification.md`에 기록한다. 지원하지 않는 스킬이나 서브에이전트는 동등한 순차 절차로 대체하고 한계를 기록한다.

```bash
git switch master
git merge --ff-only <작업 브랜치>
```

PR을 쓰면 rebase merge만 허용한다. squash와 merge commit은 쓰지 않는다. push와 PR 생성은 사용자가 결정한다.
단축 절차의 조건과 전환 기준은 위의 요청 분류 절을 따른다.

## 검증 명령

```bash
node .specify/scripts/check-workflow-wiring.mjs
node .specify/scripts/tests/workflow-env.test.mjs
node .specify/scripts/tests/workflow-wiring.test.mjs
node .specify/scripts/tests/upgrade-integrations.test.mjs
node .specify/scripts/tests/agent-setup.test.mjs
specify integration status --json
node .specify/scripts/check-agent-setup.mjs   # 개인 환경. 결과는 개발자마다 다르다
```

원본 동기화 도구의 테스트는 `node .specify/scripts/tests/upstream-sync.test.mjs`다.

코드 변경의 품질 게이트는 다음과 같다. 영역별 명령과 현재 기준선은 [구현 규율](../.specify/implementation-discipline.md#이-프로젝트의-검증-수단)에 있다.

```bash
make check-style   # eslint, tsc, golangci-lint(v2)
make test          # go test -race ./server/..., jest
make dist          # 서버·웹앱 빌드와 배포판 생성
```

이미 실패하거나 실행할 수 없는 검사는 변경 전후에 같은 명령을 실행해서 실패 목록을 비교한다.
새 실패가 없음을 `specs/<feature>/verification.md`에 기록하고, 실행하지 못한 검사는 이유와 함께 미검증으로 적는다.

## UI 작업

웹앱 UI는 OKR.BEST 디자인 시스템([okrbest/okrbest](https://github.com/okrbest/okrbest)의 `DESIGN.md`)을 설계 정본으로 삼는다.
`plan.md`에서 `DESIGN.md`의 해당 절(테마 CSS 변수, 레이아웃 토큰, 타이포그래피, 컴포넌트 문법, 접근성)을 참조하고 같은 토큰을 복사하지 않는다.
플러그인 화면은 호스트 앱 안에서 렌더링되므로 Mattermost 테마 CSS 변수와 호스트의 기존 컴포넌트 표현을 먼저 확인한다.
플러그인에 적용하는 기준 판, 쓰는 값, 원본 배지 화면 덮어쓰기 층, 규칙 검사와 표시법은 [플러그인 디자인 참조](design.md)에 있다.
스타일 규칙 검사(`webapp/src/styles/design_scan.test.ts`)는 `make test`에서 돈다. 위반이 있으면 실패하므로 표시(`// icon`, `// pill`, `// grid-exception`)나 기준 값으로 고친다.

| 스킬 | 역할 | 설치 범위 |
|---|---|---|
| `ui-ux-pro-max` | 빠진 UX 근거와 React 스택 지침을 검색한다 | 개인(`-g`). Claude는 `~/.claude/skills`, Codex·Cursor는 `~/.agents/skills`(2026-12-03 설치) |
| `frontend-design` | 새 화면의 정보 위계·레이아웃을 구체화한다 | 개인(`-g`) |
| `web-design-guidelines` | 변경한 UI 코드의 접근성·포커스·반응형을 검토한다 | 개인(`-g`) |

세 스킬의 기준 판은 아직 고정하지 않았다. 팀이 같은 판을 써야 하면 프로젝트 범위로 옮기고 이 표를 갱신한다.
UI 작업을 시작할 때 `node .specify/scripts/check-ui-skills.mjs`로 설치 상태를 확인한다.
스킬 사용 순서와 검증 방법은 spec-workflow의 UI 디자인 스킬 결합 가이드를 따르고, 문맥 파일의 "UI 작업" 규칙을 적용한다.

## 업그레이드

spec-kit 1.4.5는 preset과 extension을 기본 통합(`claude`)에만 합성한다. 다른 통합을 일반 upgrade하면
그 통합의 스킬에서 프로젝트 규칙이 사라지는데도 `specify integration status`는 ok를 보고한다.
그래서 통합 업그레이드는 다음 스크립트로만 한다. 먼저 `git clone`으로 만든 임시 사본에서 실행해서 diff를 확인한다.

```bash
bash .specify/scripts/bash/upgrade-integrations.sh
```

preset 원본을 고쳤다면 `specify preset remove`를 쓰지 않는다(원본 디렉터리까지 지운다). 임시 사본에서 다음 순서로 진행한다.

```bash
TMP=$(mktemp -d)
git clone -q . "$TMP/preset-edit" && cd "$TMP/preset-edit"
mkdir "$TMP/preset-src"
cp -a .specify/presets/project-workflow/preset.yml .specify/presets/project-workflow/commands \
  .specify/presets/project-workflow/templates "$TMP/preset-src/"
# $TMP/preset-src에서 규칙을 고친다.
specify preset update project-workflow --dev "$TMP/preset-src"
bash .specify/scripts/bash/upgrade-integrations.sh --recompose
```

`--force`는 이 스크립트 안에서만 쓴다. 통합 업그레이드에 직접 붙이지 않는다.

## 원본을 반영한다

원본 반영은 [원본 정책](../.specify/upstream-policy.md)과 `speckit-sync` 스킬을 따른다. 미반영 커밋을 오래된 순서로 하나씩 평가하고,
커밋마다 결정을 받아 cherry-pick·adapt·exclude·spec·건너뜀 중 하나로 처리한다. 진행 상태는 `spec-docs/upstream/upstream-unmerged-commits.md`에서 본다.

```bash
bash .specify/scripts/bash/upstream-sync.sh update          # fetch, mirror fast-forward, ledger 갱신
bash .specify/scripts/bash/upstream-sync.sh status          # 읽기 전용 요약
bash .specify/scripts/bash/upstream-sync.sh next            # 가장 오래된 미반영 커밋
bash .specify/scripts/bash/upstream-sync.sh signals <hash>  # 현재 HEAD 기준 판단 재료
```

### 수정한 원본 소유 파일

원본 동기화에서 충돌이 나면 이 목록을 기준으로 해결한다.

| 파일 | 수정 내용 | 이유 |
|---|---|---|
| `README.md` | 한국어로 번역했다. 영어 원문은 `README_en.md`로 옮겼다 | 한국어 사용자를 위한 포크 |
| `webapp/package-lock.json` | `81de54b`에서 삭제된 뒤 Node 24.13.1·npm 11.8.0으로 다시 만들었다 | 재현 가능한 설치 |
| `webapp/package.json`, `webapp/tests/setup.tsx`, `.nvmrc` | `mattermost-webapp` git 의존성을 빼고 webpack·babel-loader를 올렸다. react-intl·memoize-one·react-custom-scrollbars를 추가했다 | Node 24에서 빌드하기 위해서, 그리고 다국어 지원 |
| `server/store.go`, `server/store_atomic.go`(삭제), `server/sqlstore/` | KV store를 PostgreSQL 저장소로 바꿨다. 원본의 배지 회수를 SQL로 다시 구현했다(`DeleteOwnershipEntry`) | 트랜잭션이 필요한 기능(포인트 장부 등)의 기반 |
| `server/api.go`, `server/command.go`, `server/utils.go`, `server/plugin.go` | `mattermost/server/public` 라이브러리로 옮기고 다이얼로그 요청 해석을 바꿨다. 쓰이지 않는 대시보드 API를 지웠다 | SQL 저장소 통합 |
| `go.mod`, `go.sum`, `build/`, `Makefile`, `plugin.json` | Go 1.22·`mattermost/server/public`으로 올리고 arm64 빌드를 추가했다 | SQL 저장소 통합, ARM 서버 지원 |
| `webapp/i18n/`, `webapp/src/` 컴포넌트 | 사용자 문자열을 react-intl 메시지(en·ko)로 옮겼다(PR #1 반영) | 한국어 지원 |
| `.gitignore` | spec-workflow의 로컬 상태 무시 규칙을 추가했다 | 워크플로 도입 |
| `AGENTS.md`, `CLAUDE.md` | 새로 만들었다(원본에는 없다) | 에이전트 문맥 파일 |
| `.github/workflows/workflow-check.yml` | 새로 만들었다(원본 CI는 `.circleci/`) | 워크플로 구성 검사 |
| `docs/` | 아키텍처·다국어·구현 방안·운영 문서를 추가했다 | 포크 문서 |

## 표준을 다시 적용한다

복사한 파일의 `spec-workflow vX.Y.Z` 표기로 쓰고 있는 표준 판을 확인한다. 표준이 바뀌면 spec-workflow의 변경 기록을 보고,
같은 렌더링 도구로 바뀐 템플릿과 스크립트를 다시 복사한 뒤 wiring 검사와 테스트를 실행한다.

<!-- spec-workflow v1.4.0 -->
