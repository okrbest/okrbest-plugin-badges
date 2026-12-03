# 001 spec-workflow 도입 검증

검사 대상: `001-adopt-workflow` 작업 트리(시작 커밋 `81de54b`), 2026-12-03

## 성공 기준

| 기준 | 명령 | 종료 코드 | 결과 |
|---|---|---|---|
| SC-001 | `node .specify/scripts/check-workflow-wiring.mjs` | 0 | `Workflow wiring OK: 3 integrations × 11 skills (fork)` |
| SC-002 | `node .specify/scripts/tests/workflow-env.test.mjs` | 0 | pass 6, fail 0 |
| SC-002 | `node .specify/scripts/tests/workflow-wiring.test.mjs` | 0 | pass 44, fail 0 |
| SC-002 | `node .specify/scripts/tests/upgrade-integrations.test.mjs` | 0 | pass 11, fail 0 |
| SC-002 | `node .specify/scripts/tests/agent-setup.test.mjs` | 0 | pass 11, fail 0 |
| SC-002 | `node .specify/scripts/tests/upstream-sync.test.mjs` | 0 | pass 34, fail 0 |
| SC-002 | `node .specify/scripts/tests/ui-skills.test.mjs` | 0 | pass 11, fail 0 |
| SC-003 | `specify integration status --json` | 0 | status ok, 통합 3개, missing·modified·invalid 0 |
| SC-004 | `specify workflow resolve speckit` | 0 | `converge: project:project-converge` |
| SC-005 | `bash .specify/scripts/bash/upstream-sync.sh status` | 0 | pending 0, last processed `f58e5c8`, 기준선 불필요(상태 A) |
| SC-006 | `git status --short` | 0 | 도입 대상 파일만 보인다. `git check-ignore`로 ledger와 `speckit-*` 스킬이 추적됨을 확인했다 |

## 개인 환경

`node .specify/scripts/check-agent-setup.mjs`(결과는 개발자마다 다르다):

- Claude: spec-kit 11/11, Superpowers 7.0.2 ok
- Codex: spec-kit 11/11, Superpowers 7.0.1 ok
- Cursor: spec-kit 11/11, Superpowers 6.1.1은 플러그인 파일만 확인했다. 새 Agent 대화에서 활성화 여부를 확인해야 한다

`node .specify/scripts/check-ui-skills.mjs`:

- Claude: frontend-design, web-design-guidelines, ui-ux-pro-max 모두 개인 범위에서 ok
- Codex·Cursor: frontend-design, web-design-guidelines는 ok. ui-ux-pro-max는 처음에 missing이었고, 사용자 동의를 받아
  `npx skills add nextlevelbuilder/ui-ux-pro-max-skill --skill ui-ux-pro-max -g -a codex cursor -y`로 설치한 뒤 다시 검사해서 ok를 확인했다

## 미검증 항목

- 세 앱의 새 세션에서 스킬을 실제로 로드하는 확인(spec-workflow 11 설치 후 동작 확인)은 실행하지 않았다.
- 대표 UI 과제로 스킬 로드 → 설계 참조 → 코드 리뷰 → 브라우저 확인을 진행하는 확인은 실행하지 않았다. UI 스킬은 설치 확인만 마친 상태다.
- GitHub Actions에서 `workflow-check.yml`이 실제로 실행되는지는 push 후에 확인해야 한다.
- 제품 코드 기준선 중 golangci-lint(로컬 v1이 v2 설정을 거부)와 웹앱 검사(lockfile·node_modules 없음)는 미측정이다.
