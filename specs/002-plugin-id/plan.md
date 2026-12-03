# Implementation Plan: 플러그인 ID 변경(com.okrbest.badges)

**Branch**: `002-plugin-id` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/002-plugin-id/spec.md`

**설계 근거**: 승인한 짧은 설계(`docs/superpowers/specs/2026-12-03-plugin-id-design.md`, 추적하지 않는 임시 문서). 확정 내용은 이 계획과 [research.md](research.md)에 옮겼다.

## Summary

플러그인 ID의 원천 두 곳(`plugin.json`의 `id`, `badgesmodel.PluginPath`)을 `com.okrbest.badges`로 바꾸고, `make apply`로 `server/manifest.go`를 다시 만든다.
웹앱은 `webapp/src/manifest.ts`가 `plugin.json`을 직접 가져오므로 따로 고치지 않는다. API 경로·액션 이름·스토어 키·아이콘 경로·웹소켓 이벤트는 모두 이 ID에서 파생된다.
두 원천이 다시 어긋나지 않도록 manifest ID와 `PluginPath`를 비교하는 Go 회귀 테스트를 먼저 추가한다.
문서(README 2종, ARCHITECTURE, plan)의 예시를 새 ID로 바꾸고, 로드맵의 KV→SQL 이전 검증을 0-2에서 0-4로 옮긴다.

## Technical Context

**Language/Version**: Go 1.22+(로컬 1.24.6), TypeScript 4.9·React 17(웹앱), Node 24.13.1(`.nvmrc`)

**Primary Dependencies**: Mattermost 플러그인 API(`server/public`), 빌드 도구 `build/manifest`

**Storage**: PostgreSQL(`server/sqlstore/`). 테이블 이름은 ID와 무관하므로 바뀌지 않는다. 플러그인 KV는 ID별로 나뉜다

**Testing**: `go test -race ./server/... ./badgesmodel/...`, 웹앱 `npm run lint`·`npm run check-types`·`npm test`, `make dist`

**Target Platform**: OKR.BEST(Mattermost) 서버 플러그인. 서버 바이너리 linux/darwin/windows amd64

**Project Type**: 서버 플러그인(Go 백엔드 + React 웹앱 번들)

**Performance Goals**: 해당 없음(식별자 변경)

**Constraints**: 생성 파일은 생성 명령으로만 만든다(원칙 II). 판 번호·Go 모듈 경로·테이블 이름은 바꾸지 않는다(FR-008)

**Scale/Scope**: 코드 2곳 + 생성 파일 1개 + 테스트 1개, 문서 5개

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `002-plugin-id`에서 작업하고 `--ff-only`로 반영한다 |
| II. 기존 아키텍처·규칙 | 통과 | 생성 파일은 `make apply`로 만든다. `badgesmodel` 변경은 [contracts/plugin-path.md](contracts/plugin-path.md)에 호환성 변경으로 명세했다 |
| III. 도구·검사 통일 | 조건부 통과 | 구현 규율의 기준선 명령으로 전후를 비교한다. Node 24.13.1이 nvm에 없어 설치가 필요하다(홈 디렉터리 변경이므로 사용자 동의 후 실행). golangci-lint v2는 기준선이 없어 미실행으로 기록한다 |
| IV. 증거 | 통과 | 회귀 테스트의 실패 → 통과를 기록한다. SC별 결과를 `verification.md`에 남긴다. 서버 설치 확인(SC-003)은 서버가 없으면 미검증으로 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | tasks.md를 입력으로 구현 규율을 따른다 |
| VI. 경로 이식성 | 통과 | 저장소 상대 경로만 쓴다. 임시 설계 문서는 추적하지 않는다 |
| VII. 한국어 | 통과 | 산출물을 한국어로 쓴다 |
| VIII. 다국어 | 해당 없음 | 사용자 문자열을 바꾸지 않는다 |
| IX. 디자인 시스템 | 해당 없음 | UI를 바꾸지 않는다 |

설계 후 재확인(Phase 1 이후): 판정 변화 없음.

## Project Structure

### Documentation (this feature)

```text
specs/002-plugin-id/
├── spec.md
├── plan.md              # 이 문서
├── research.md          # 결정과 근거
├── data-model.md        # 식별자와 파생 값
├── quickstart.md        # 검증 절차
├── contracts/
│   └── plugin-path.md   # 공개 경로 계약
├── checklists/
│   └── requirements.md
├── tasks.md             # speckit-tasks 산출물
└── verification.md      # 구현 중 작성
```

### Source Code (repository root)

```text
plugin.json                      # id 변경(원천 1)
badgesmodel/constants.go         # PluginPath 변경(원천 2, 공개 계약)
server/manifest.go               # make apply로 생성
server/plugin_id_test.go         # 새 회귀 테스트: manifest ID와 PluginPath 일치
webapp/src/manifest.ts           # 변경 없음(plugin.json을 직접 가져온다)
README.md, README_en.md          # 경로 예시
spec-docs/ARCHITECTURE.md        # ID·경로 설명
spec-docs/plan.md                # 경로 예시
spec-docs/recognition/03-roadmap.md  # 0-2·0-4 완료 기준 조정
spec-docs/recognition/HANDOFF.md     # 0-2 설명의 manifest.ts 문구 정정
```

**Structure Decision**: 기존 구조를 그대로 쓴다. 새 파일은 회귀 테스트 하나다. 테스트는 생성된 `manifest`와 `badgesmodel`을 함께 볼 수 있는 `server` 패키지에 둔다.

## Complexity Tracking

위반 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `002-plugin-id`, `master`의 `214f676` 위. 명세 커밋 `7b24254`.
- 관련 프로젝트 지침과 필요한 스킬: `CLAUDE.md`/`AGENTS.md`, `spec-docs/workflow.md`, `.specify/implementation-discipline.md`. 구현에 using-git-worktrees, executing-plans, test-driven-development, requesting-code-review, verification-before-completion, finishing-a-development-branch를 쓴다.
- 영역별 변경을 나눌 방법: 커밋을 ① 회귀 테스트(실패) ② ID 원천·생성 파일(통과) ③ 문서·로드맵으로 나눈다.
- worktree 준비·재사용 방법과 전달할 명세 커밋: `.worktrees/002-plugin-id`에 `002-plugin-id` 브랜치를 체크아웃한다. 명세·계획 커밋이 브랜치에 있으므로 따로 전달하지 않는다. `.specify/feature.json`은 추적하지 않으므로 worktree에서 다시 만든다.
- Superpowers 실행 방식: 태스크가 적고 순차 의존이므로 executing-plans로 직접 실행한다. 태스크 ID는 tasks.md의 T### 그대로 쓴다.
- 리뷰 방법: requesting-code-review로 독립 리뷰 서브에이전트에 diff와 spec을 주고 명세 준수·코드 품질을 검토한다.
- 원본 충돌 가능성: `plugin.json`, README 2종, spec-docs 문서는 보호 경로라 원본 변경을 받을 때 포크 내용을 유지한다. `badgesmodel/constants.go`와 `server/manifest.go`는 보호 경로가 아니다. 원본이 이 줄을 바꾸면 cherry-pick 충돌로 드러나며, `speckit-sync`에서 새 ID를 유지하도록 adapt한다. 회귀 테스트가 어긋남을 잡는다.
- 기준선·품질 게이트·종단 검증: 구현 규율의 기준선(2026-12-03) 명령을 변경 전후에 실행한다. 종단 검증은 [quickstart.md](quickstart.md)를 따른다.
- 다른 체크아웃에서 재현할 방법: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, 저장소 루트에서 quickstart 명령을 실행한다. 개인 경로를 쓰지 않는다.
