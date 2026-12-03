# 001 spec-workflow 도입 계획

## 기준

- 표준: spec-workflow v1.4.0(표준 저장소 커밋 `278dc00`)
- 도구: specify CLI 1.4.5, Node 22.22.0, uv, Go 1.25.4
- Superpowers: Claude 7.0.2, Codex 7.0.1, Cursor 6.1.1(플러그인 파일만 확인)
- 시작 커밋: `81de54b`(`master`)

## 판단

| 항목 | 결정 | 근거 |
|---|---|---|
| 유형 | 포크 | `upstream` 원격이 원본을 가리키고, 원본 추적용 `upstream-master` 브랜치가 이미 있다 |
| mirror | 기존 `upstream-master` 재사용 | `upstream/master`와 같은 커밋(`f58e5c8`)이므로 fast-forward로 이어 갈 수 있다 |
| 시작 상태 | A(분기 뒤 원본을 받은 적 없음) | 공통 조상 `f58e5c8`, `HEAD..upstream/master` 0개, `git cherry`의 `-` 줄 없음. 기준선이 필요 없다 |
| 보호 경로 | CI, 문서, 문맥 파일, `.gitignore`, `plugin.json`, `webapp/i18n/`, `webapp/package*.json`, `build/` | 포크가 고친 파일과 다국어·배포 관련 경로 |
| 마이그레이션 경로 | 없음(`a^`) | 저장소는 KV store만 쓰고 DB 마이그레이션이 없다 |
| 커밋 훅·포매터 | 없음 | husky·lint-staged·pre-commit 설정이 없다. `WORKFLOW_EXTRA_CHECKS`는 비워 둔다 |
| UI 스킬 | 결합한다 | 사용자가 OKR.BEST 디자인 적용을 고려해 결합을 요청했다 |

## 고친 기존 파일

- `.gitignore`: spec-workflow의 로컬 상태 무시 규칙을 덧붙였다.

## 새로 만든 파일

- `.specify/`(설정, constitution, 구현 규율, preset, extension, 검사 스크립트와 테스트, 원본 정책)
- `.claude/skills/speckit-*`, `.agents/skills/speckit-*`, `.cursor/skills/speckit-*`
- `AGENTS.md`, `CLAUDE.md`, `docs/workflow.md`, `.github/workflows/workflow-check.yml`
- `spec-docs/upstream/upstream-unmerged-commits.md`(ledger), `specs/001-adopt-workflow/`

## 발견 사항

- `webapp/package-lock.json`이 문서 커밋 `81de54b`에서 함께 삭제되었다. 의도하지 않은 삭제로 보이며, 웹앱 기준선 측정 전에 복원 여부를 정해야 한다.
- 로컬 golangci-lint(v1.64.8)는 `.golangci.yml`(v2 형식)을 읽지 못한다. 서버 lint 기준선은 v2 설치 후 측정한다.
- `go.mod`의 모듈 경로는 원본(`github.com/larkox/mattermost-plugin-badges`)을 유지하고 있다.
