# Implementation Plan: 배포 경로(버전 태그 → 검사된 릴리스 → 운영 서버 수동 업로드)

**Branch**: `006-deploy-path` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/006-deploy-path/spec.md`

## Summary

`v*` 태그 푸시에 반응하는 `.github/workflows/release.yml`을 추가한다. 실행 순서는 세 단계다.

1. **사전 검사(guard)**: 태그 형식, 태그 = `plugin.json` 버전, 태그 커밋이 `origin/master`에 포함되는지, 같은 이름 릴리스가 없는지 확인한다.
2. **품질 게이트(checks)**: 기존 `ci.yml`을 재사용 가능한 워크플로(`workflow_call`)로 만들어 그대로 호출한다. 호출될 때만 번들을 실행 산출물로 넘긴다.
3. **릴리스(release)**: 쓰기 권한은 이 단계만 가진다. 넘겨받은 번들의 ID·버전을 확인하고 SHA-256 체크섬 파일을 만든다. 초안 릴리스에 두 파일을 올린 뒤 공개한다.

사전 검사는 셸 스크립트 하나(`.github/scripts/release-guard.sh`)로 만든다. 가짜 `gh`와 임시 Git 저장소로 거부 3종과 정상 1종을 확인하는 테스트를 함께 두고, PR 검사에서도 그 테스트를 돌린다.

운영 절차는 [spec-docs/deploy.md](../../spec-docs/deploy.md)에 쓴다.

마지막으로 버전을 `0.3.0`으로 올리고, 매니페스트의 원본 저장소 링크를 이 저장소로 바꾼다. `master`에 반영한 뒤 사용자 승인을 받아 `v0.3.0` 태그를 단다. 받은 파일은 로컬 12.2 서버에 설치해 확인한다.

## Technical Context

**Language/Version**: GitHub Actions YAML, Bash(러너 `ubuntu-24.04`), 버전 읽기는 Node(러너·로컬에 이미 있음). 플러그인 코드(Go 1.26, TypeScript)는 바꾸지 않는다

**Primary Dependencies**: 기존 고정 Actions(checkout·setup-go·setup-node·golangci-lint-action). 새로 쓰는 것은 `actions/upload-artifact` v7.0.2(`cf430e030ddbb5b0abf93d22962f4752f3646cd9`)와 `actions/download-artifact` v8.0.2(`9000827ccba6bdab643e8b6fd33ac0654aef8333`)이고, 커밋 해시로 고정한다. 릴리스 생성은 러너에 깔린 `gh`를 쓴다(외부 Action 추가 없음)

**Storage**: GitHub 릴리스(영구), 실행 산출물(1일 보관, 작업 사이 전달용)

**Testing**: `bash .github/scripts/release-guard.test.sh`(임시 저장소·가짜 `gh`). 워크플로 문법은 actionlint v1.7.12로 확인한다(`go run`, 캐시는 scratch 경로, 설치 안 함). 실제 릴리스 1회와 로컬 12.2 설치로 종단을 확인한다

**Target Platform**: GitHub Actions(공개 저장소 `okrbest/okrbest-plugin-badges`, 기본 토큰 권한 읽기, 브랜치 보호·ruleset 없음), OKR.BEST 12.2 서버

**Project Type**: 빌드·배포 경로(CI 설정 + 운영 문서)

**Performance Goals**: 해당 없음(태그 실행 시간은 기존 CI + 1~2분)

**Constraints**:
- 운영 주소·토큰을 저장소·GitHub 비밀값·로그에 두지 않는다
- 품질 게이트 정의는 한 곳에만 둔다
- 쓰기 권한은 릴리스 작업만 갖는다
- 기존 릴리스를 덮어쓰지 않는다

**Scale/Scope**:
- 바꾸는 파일: `ci.yml` 1개
- 새 파일: `release.yml`, 스크립트 4개(사전 검사·게시와 각 테스트), `spec-docs/deploy.md`
- 매니페스트(`plugin.json`과 생성 파일 `server/manifest.go`)
- 문서 3개: README, HANDOFF, 로드맵

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `006-deploy-path`에서 작업하고 rebase merge PR로 반영한다. 태그는 `master`에 반영된 커밋에만 단다(FR-004가 이 원칙을 자동으로 강제) |
| II. 기존 아키텍처·규칙 | 통과 | `build/`·Makefile은 바꾸지 않는다(기존 `make dist`의 번들 이름을 그대로 쓴다). `server/manifest.go`는 `make apply`로만 다시 만든다. `dist/`는 커밋하지 않는다. `badgesmodel`·API·마이그레이션 불변 |
| III. 도구·검사 통일 | 통과(이 기능이 강화) | 릴리스가 PR 검사와 같은 워크플로를 호출해 게이트가 하나다(SC-004). 새 도구는 설치하지 않는다(actionlint는 `go run` 일회 실행) |
| IV. 증거 | 통과 | 검사 스크립트는 테스트를 먼저 쓰고 RED를 본다. 실제 릴리스·체크섬·로컬 설치·되돌리기를 `verification.md`에 기록한다. 운영 업로드는 사용자 결과를 받기 전까지 미완료로 둔다 |
| V. spec-kit·Superpowers 역할 | 통과 | tasks.md를 입력으로 구현 규율을 따르고 implement 뒤 converge를 실행한다 |
| VI. 경로 이식성 | 통과 | 저장소 상대 경로와 환경변수만 쓴다. 로컬 소켓 경로·서버 주소는 문서에 예시 변수로만 쓴다 |
| VII. 한국어 | 통과 | 문서는 한국어다. 워크플로 주석·스크립트 메시지는 기존 CI처럼 영어다 |
| VIII. 다국어 | 해당 없음 | 사용자 화면 문구를 바꾸지 않는다 |
| IX. 디자인 시스템 | 해당 없음 | UI 변경 없음 |

설계 후 재확인(Phase 1 이후): 판정 변화 없음. 매니페스트의 `homepage_url`·`support_url`·`release_notes_url`을 이 저장소로 바꾸는 것은 R5의 판단이다. 원본 동기화에서 `plugin.json` 충돌은 이미 ID 변경(0-2)으로 생기는 범위다.

## Project Structure

### Documentation (this feature)

```text
specs/006-deploy-path/
├── spec.md
├── plan.md              # 이 파일
├── research.md          # R1~R8 결정
├── data-model.md        # 태그·릴리스·번들·체크섬의 규칙
├── quickstart.md        # 종단 검증 절차
├── contracts/
│   ├── release-workflow.md   # 시작 조건·작업·권한·산출·실패 조건
│   └── deploy-runbook.md     # spec-docs/deploy.md가 담아야 할 절차
├── checklists/requirements.md
├── tasks.md             # /speckit-tasks가 만든다
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
.github/
├── workflows/
│   ├── ci.yml               # 바꿈: workflow_call 추가, 호출될 때만 번들 산출물 전달, 검사 스크립트 테스트 단계 추가
│   └── release.yml          # 새 파일: guard → checks(ci.yml 호출) → release
└── scripts/
    ├── release-guard.sh       # 새 파일: 사전 검사 4가지
    ├── release-guard.test.sh  # 새 파일: 임시 저장소·가짜 gh로 정상 1 + 거부 5(형식·버전·master 미포함·기존 릴리스·릴리스 확인 오류)
    ├── release-publish.sh     # 새 파일(리뷰 반영): 태그 이동·기존 초안 확인 → 초안 생성 → 그 초안을 id로 공개
    └── release-publish.test.sh  # 새 파일: 가짜 gh로 정상 1 + 거부 5

plugin.json                  # version 0.3.0, 링크 3개를 이 저장소로
server/manifest.go           # make apply로 재생성
spec-docs/deploy.md          # 새 파일: 운영 배포 절차
README.md                    # 배포 절차 링크
spec-docs/recognition/HANDOFF.md, spec-docs/recognition/03-roadmap.md   # 0-6 완료 기준 변경
```

**Structure Decision**:
- 스크립트는 `build/`(원본 템플릿 소유)가 아니라 `.github/scripts/`에 둔다. 원본 동기화와 겹치지 않게 하기 위해서다.
- `webapp/src/manifest.ts`는 `plugin.json`을 import하므로 생성 결과가 바뀌지 않는다.

## Complexity Tracking

해당 없음(헌법 위반 없음).

## 프로젝트 검토

- **시작 브랜치와 기준 커밋**: `006-deploy-path`, `master`의 `77aa25f` 위. 명세 커밋은 `b9ec628`이고, 계획도 이 브랜치에 커밋한다.
- **관련 프로젝트 지침과 필요한 스킬**:
  - 지침: `CLAUDE.md`, `spec-docs/workflow.md`, `.specify/implementation-discipline.md`, OKR.BEST 서버 spec 034(읽기 참고).
  - 구현 스킬: using-git-worktrees, executing-plans, test-driven-development(검사 스크립트), systematic-debugging, requesting-code-review·receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch.
  - UI 스킬은 쓰지 않는다.
- **영역별 변경을 나눌 방법**: 커밋을 다음 다섯 개로 나눈다.
  1. 검사 스크립트와 테스트
  2. `ci.yml` 재사용화와 테스트 단계
  3. `release.yml`
  4. 버전 올림·매니페스트
  5. 배포 문서·README·HANDOFF·로드맵
- **worktree 준비·재사용 방법과 전달할 명세 커밋**:
  - 계획을 커밋한 뒤 메인 체크아웃을 `master`로 돌리고, `.worktrees/006-deploy-path`에 이 브랜치를 체크아웃한다.
  - `.specify/feature.json`은 worktree에서 다시 만든다.
  - 웹앱 검사를 위해 worktree에서 `npm ci`를 실행한다.
- **Superpowers 실행 방식**: 태스크가 적고 같은 파일(`ci.yml`·`release.yml`)을 이어서 고치므로 executing-plans로 순서대로 직접 실행한다. 태스크 ID는 tasks.md의 T###를 그대로 쓴다.
- **명세 준수·코드 품질 리뷰 방법과 독립 리뷰 지원 여부**: 구현을 마친 뒤 requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 준다. 중점은 다음과 같다.
  - 권한 최소화(FR-008)
  - 게이트 단일화(FR-002)
  - 덮어쓰기 불가(FR-005)
  - 스크립트 인젝션: 태그 이름을 `run:`에 직접 넣지 않고 환경변수로 넘기는지
  - 비밀값 비노출(FR-009)
- **원본 충돌 가능성과 포크가 수정한 원본 소유 파일에 대한 영향**:
  - `plugin.json`의 링크·버전은 원본 동기화 때 충돌할 수 있다. 포크 값을 유지한다(`speckit-sync`에서 adapt).
  - `.github/`는 이 포크가 0-4에서 새로 만든 영역이다.
- **기준선·품질 게이트·종단 검증 명령**:
  - 기준선: 구현 시작 때 worktree에서 `go vet`, `make check-style`, `make test`(DB 있음), `make dist`를 잰다.
  - 새 검사: `bash .github/scripts/release-guard.test.sh`, `bash .github/scripts/release-publish.test.sh`, actionlint.
  - 종단 검증은 [quickstart.md](quickstart.md)를 따른다.
  - PR·태그 푸시·릴리스 생성은 사용자 승인 뒤에 한다.
  - 로컬 서버 주소·소켓·계정은 기록하지 않는다.
- **멈춤 조건**:
  - 재사용 워크플로로 바꾸면 PR 검사 이름·동작이 달라지는 문제가 생기면 멈추고 R1을 다시 정한다.
  - 운영 업로드 방법이 문서 범위를 넘는 서버 설정 변경을 요구하면 멈추고 사용자에게 묻는다.
- **다른 체크아웃에서 재현할 방법**: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, golangci-lint v2.15.0, PostgreSQL 15 컨테이너(004 quickstart). 검사 스크립트 테스트는 bash·git·node만 있으면 된다.
