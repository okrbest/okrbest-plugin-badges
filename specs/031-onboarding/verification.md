# Verification: 온보딩

## 분류와 준비

- 분류: 전체 결합 흐름. 근거: 새 화면(시작하기), 새 API(기본 배지 세트), 안내 문서
- brainstorming은 조사 뒤 설계 방향을 사용자에게 알리는 것으로 갈음했다(마법사의 형태, 배지 세트, 안내 문서의 위치). clarify·analyze는 건너뛴다
- 테스트 DB는 026 때 만든 컨테이너를 쓴다
- UI: `node .specify/scripts/check-ui-skills.mjs` 결과 빠진 스킬 없음(2026-12-24). frontend-design 지침으로 화면을 설계했다(plan.md "화면 설계"). web-design-guidelines 검토와 브라우저 확인은 아래에 따로 적는다
- 실행 방식: executing-plans(순차, TDD). 서브에이전트는 독립 리뷰에만 쓴다

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T001 | 해당 없음(준비) | 기준선 Go 1,499·jest 67 suites/760(030 마지막 게이트와 같은 트리 `0090400`) |
