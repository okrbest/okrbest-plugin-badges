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
| T004 | 컴파일 실패: `AwardProgram` 없음 | 저장소 시험 통과. 동시에 열기 8건 중 1건, 시각 칸은 한 번만 차지 |
| T005 | 컴파일 실패: `runAwards` 없음 | 작업 시험 12건 통과. 안내·독려 한 번(SC-003), 채널 복구, 게시 실패 뒤 다시 |
| T006 | 관리자 API 시험이 경로가 없어 실패 | 관리자 API 시험 통과. Go 전체 1,195 통과·실패 0(-race), golangci-lint 0건 |
| T007 | 클라이언트 시험 10개가 메서드가 없어 실패 | client/api 시험 통과 |
| T008 | 시상 탭 시험이 컴포넌트가 없어 실패 | jest 50 suites·595 통과, tsc 0, lint 0 |
| T009 | 저장소·API 시험이 메서드와 경로가 없어 빌드 실패 | 추천 시험 통과, Go 전체는 아래 게이트 참고 |
| T010 | 대화상자·카드 시험이 모듈이 없어 실패 | jest 52 suites·614 통과, tsc 0, lint 0 |
| T011 | 저장소·API 시험이 없는 메서드(AwardNominations, DecideAwardCycle 등)로 빌드 실패 | 시상 시험 통과(저장소 1,000건 SC-007 포함), 전체는 T012 뒤 함께 |
| T012 | 카드 시험이 기존 확정 동작(unposted 고정값, 카드 없음)과 없는 저장소 메서드로 실패 | 시상 시험 통과. 첫 전체 실행에서 시험 환경의 봇 계정 누락으로 1건 실패해 환경을 고침 |
| T013 | award 필드·RecognitionAward가 없어 빌드 실패, 웹앱 제목 시험 1건 실패 | Go 전체 1,257, jest 52 suites·615 통과, tsc·lint 0 |
| T014 | select_dialog.test.tsx: 모듈 없음으로 실패. 구현 뒤 확인 단계 초점 실패(단추 재사용) 확인 | 선정 대화상자 시험 10건 통과(단추에 key로 초점 수정) |
| T015 | FinishedAwardCycles·목록 API 빌드 실패, awards_tab 모듈 없음, 패널 탭 시험 7건 실패 | Go 1,261·실패 0·건너뜀 0, golangci-lint 0, jest 54 suites·640, tsc 0, lint 0 |
