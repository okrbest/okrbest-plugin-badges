# 검증 기록: 떠난 사람의 포인트 정산

## 작업 격리와 기준선(T001)

- 분류: 전체 결합 흐름. 사용자가 설계 판단을 맡겨 clarify는 건너뛰었다.
- worktree `.worktrees/022-departed-points`, 브랜치 `022-departed-points`, 시작 `master` `2355fa5`
- 기준선(2026-12-20): Go 1,068 통과·실패 0·건너뜀 0(PostgreSQL 15, `-race`), jest 48 suites·546 통과, 타입·lint 통과
- 실행 방식: executing-plans(순차, TDD)

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T002 | 컴파일 실패: 새 종류 상수 없음 | 마이그레이션 왕복·표 규칙 통과. 기존 마이그레이션 시험도 통과 |
| T003 | 컴파일 실패: `ListDeparted`·`IsDeparted` 없음 | 저장소 시험 통과. 1,000명 중 200명 목록 4ms(SC-006) |
| T004 | TestDeparted 시험이 404로 실패(경로 없음) | API 시험 통과. `/points/people`의 404 규칙은 그대로 |
| T005 | 클라이언트 시험 2건 실패: 메서드 없음 | 클라이언트 시험 통과 |
| T006 | 시험 파일 실패: `departed_section` 없음 | 구획 시험 8건 통과, 기존 포인트 관리 탭 시험 그대로 통과 |
