# 검증 기록: 시상 프로그램

## 작업 격리와 기준선(T001)

- 분류: 전체 결합 흐름. 사용자가 설계 판단을 맡겨 clarify는 건너뛰었다.
- worktree `.worktrees/023-award-programs`, 브랜치 `023-award-programs`, 시작 `master` `320937a`
- 기준선(2026-12-20): Go 1,120 통과·실패 0·건너뜀 0(PostgreSQL 15, `-race`), jest 49 suites·570 통과, 타입·lint 통과
- 실행 방식: executing-plans(순차, TDD)

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T002 | 표 시험 2건 실패: 000016 없음 | 마이그레이션 왕복·표 규칙 통과. 기존 마이그레이션 시험도 통과 |
| T003 | 컴파일 실패: `awardPeriodAt`·`nextAwardPeriod` 없음 | 날짜 시험 통과. 1년 시험에서 매월 12회·분기 4회, 빠지거나 겹친 회차 0건(SC-004) |
