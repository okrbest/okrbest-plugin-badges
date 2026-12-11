# Verification: 주간 감사 타임과 개인 주간 요약

분류: 전체 결합 흐름(새 기능, 013 일정 계약·스키마·설정 API 변경). 설계 `docs/superpowers/specs/2026-12-11-weekly-thanks-design.md`(로컬), 명세 `spec.md`, 계획 `plan.md`, 태스크 `tasks.md`.

## 실행 방식

- 격리: `.worktrees/014-weekly-thanks`(브랜치 `014-weekly-thanks`). `.specify/feature.json`은 worktree에서 다시 썼다.
- 실행: executing-plans(순차, TDD). 원장은 `.superpowers/sdd/tasks/progress.md`(git 무시).
- 테스트 DB: 컨테이너 `badges-test-pg-014`(PostgreSQL 15). 연결 값은 명령줄 환경 변수로만 줬다.
- UI 스킬: `check-ui-skills.mjs` 결과 Cursor용 세 스킬 `missing`. 사용자가 설치하지 않기로 해(2026-12-07) 프로젝트 사본으로 진행했다.
- analyze(구현 전): CRITICAL·HIGH 0건. MEDIUM 1(FR-006 채널 미지정 처리)·LOW 3(비활성 가치 테스트, 시간대 변경 테스트, 시작 문구 명령)을 고쳤다(`d5b5d6c`).

## T001 기준선

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `make check-style` | 0 | 0 issues |
| `make test`(DB 있음) | 0 | Go 3개 패키지 통과(PASS 445줄), jest 27 suites, 205 tests |
| `make dist` | 0 | 번들 생성 |

웹앱 의존성은 Makefile 규칙(`npm install --ignore-scripts --legacy-peer-deps`)으로 설치했다. `npm ci`는 피어 의존성 충돌로 실패한다(기존 상태).

## TDD 기록

| 태스크 | RED(실패 확인) | GREEN |
|---|---|---|
