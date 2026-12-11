# Verification: 알림 기반

로컬 서버 주소·소켓·계정·DSN은 이 문서에 쓰지 않는다. 테스트 DB 환경 변수(`BADGES_TEST_POSTGRES_DSN`, `BADGES_TEST_REQUIRE_DB=true`)는 명령줄에만 둔다.

## 실행 방식

- 분류: 전체 결합 흐름. 새 데이터(마이그레이션 `000006`), 새 정기 실행, 새 설정 칸이 있다.
- 설계: brainstorming에서 사용자가 두 가지를 정했다.
  - 개인 설정과 상한은 정기 알림에만 적용(결정 A)
  - 개인 설정은 호스트 계정 설정에만 둔다(결정 A)

  승인된 설계는 로컬 `docs/superpowers/specs/2026-12-11-notification-foundation-design.md`이다. 저장소에 들어가지 않으므로 내용은 spec·plan·research에 옮겼다.
- 산출물 커밋: spec `43ea939`, plan `9cae93a`, tasks `4e60619`. 체크리스트 `checklists/requirements.md` 16/16 통과.
- 격리: using-git-worktrees. 메인 체크아웃을 `master`로 돌리고 `.worktrees/013-notification-foundation`에 브랜치를 체크아웃했다. `.specify/feature.json`은 worktree로 복사했다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다. TDD는 test-driven-development를 따른다.
- UI 스킬: `check-ui-skills.mjs`가 Cursor 스킬 3개 없음을 보고했다. 사용자가 전에 설치하지 않기로 해 프로젝트 사본(`.claude/skills`)으로 진행한다.

## T001 기준선

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test`(DB 있음, 컨테이너 `badges-test-pg-013`) | 0 | Go 3개 패키지 통과(PASS 384줄), jest 26 suites, 200 tests |
| `make dist` | 0 | 번들 생성 |

## TDD 기록

각 태스크는 실패 테스트를 먼저 돌려 실패 이유를 확인한 뒤 구현했다.

| 태스크 | RED(실패 확인) | GREEN |
|---|---|---|
