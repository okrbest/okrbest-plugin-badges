# 001 spec-workflow 도입

## 목적

spec-kit(명세 파이프라인)과 Superpowers(구현 규율)를 결합한 spec-workflow v1.4.0을 이 저장소에 도입한다.
Claude·Codex·Cursor가 같은 명세 흐름과 구현 절차를 따르게 하고, 원본(larkox/mattermost-plugin-badges)의 변경을 커밋 단위로 평가해서 받아 오게 한다.

## 프로필 요약

| 항목 | 값 |
|---|---|
| 유형 | 포크 프로젝트(기본 모듈 + 원본 동기화 모듈) |
| 기본 브랜치 | `master` |
| 에이전트 | `claude codex cursor-agent`, 기본 `claude` |
| 문맥 파일 | `AGENTS.md`, `CLAUDE.md` |
| 운영 문서 | `docs/workflow.md` |
| 원본 | `upstream/master`, mirror `upstream-master` |
| 선택 모듈 | UI 디자인 스킬 결합(설계 정본: okrbest/okrbest의 `DESIGN.md`) |

## 성공 기준

- SC-001: `node .specify/scripts/check-workflow-wiring.mjs`가 `Workflow wiring OK: 3 integrations × … (fork)`를 출력한다.
- SC-002: `.specify/scripts/tests/`의 모든 테스트가 통과한다.
- SC-003: `specify integration status --json`에서 세 통합의 상태가 ok이고 수정·누락 파일이 0개다.
- SC-004: `specify workflow resolve speckit`이 converge 단계를 `project:project-converge`로 해석한다.
- SC-005: `upstream-sync.sh status`의 pending 수가 실제 미반영 원본 커밋 수(0)와 같다.
- SC-006: `git status`에는 도입 대상 파일만 보이고 개인 설정 파일은 보이지 않는다.

## 범위 밖

- constitution 원칙의 최종 확정. 설치한 원칙은 초안이며 `speckit-constitution`으로 확정한다.
- 기존 코드·빌드 설정 변경, `webapp/package-lock.json` 복원.
- 개인 홈 디렉터리의 스킬 설치(ui-ux-pro-max의 Codex·Cursor 사본).
