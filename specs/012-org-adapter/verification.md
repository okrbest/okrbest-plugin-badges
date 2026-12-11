# Verification: 조직 어댑터

로컬 서버 주소·소켓·계정·DSN은 이 문서에 쓰지 않는다. 테스트 DB 환경 변수(`BADGES_TEST_POSTGRES_DSN`, `BADGES_TEST_REQUIRE_DB=true`)는 명령줄에만 둔다.

## 실행 방식

- 분류: 전체 결합 흐름. 새 데이터(마이그레이션 `000005`), 새 API, 화면 변경이 있다.
- 설계: brainstorming에서 세 가지를 사용자가 정했다.
  - 2단계 순서
  - "우리 부서" 범위(받거나 보낸 칭찬)
  - 패널 머리 줄(칭찬하기를 아래쪽으로)

  승인된 설계는 로컬 `docs/superpowers/specs/2026-12-11-org-adapter-design.md`이다. 저장소에 들어가지 않으므로 내용은 spec·plan·research에 옮겼다.
- 산출물 커밋: spec `0436428`, plan `985f902`, tasks `6b3e3f0`. 체크리스트 `checklists/requirements.md` 16/16 통과.
- 격리: using-git-worktrees.
  - 메인 체크아웃을 `master`로 돌리고 `.worktrees/012-org-adapter`에 `012-org-adapter`를 체크아웃했다.
  - `.specify/feature.json`은 worktree에서 다시 만들었다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다. TDD는 test-driven-development를 따른다.
- UI 스킬: `check-ui-skills.mjs`가 Cursor 스킬 3개 없음을 보고했다. 사용자가 전에 설치하지 않기로 해 프로젝트 사본(`.claude/skills`)으로 진행한다. frontend-design은 plan "화면 설계"에 썼고 미적 방향 단계는 적용하지 않았다.

## T001 기준선

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test`(DB 있음, 컨테이너 `badges-test-pg-012`) | 0 | Go 3개 패키지 통과(PASS 332줄), jest 26 suites, 178 tests |
| `make dist` | 0 | 번들 생성 |
