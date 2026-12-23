# 검증 기록: 리더 분석과 CSV 내보내기

## 작업 격리와 기준선(T001)

- 분류: 전체 결합 흐름. 사용자가 리더 범위를 정했다("리더는 자기 범위 전체만 보는 걸로 027 진행해줘"). 나머지 설계 판단은 spec Clarifications에 적었다. clarify·analyze는 건너뛰었다(수렴 확인에서 다시 본다).
- worktree `.worktrees/027-leader-analytics`, 브랜치 `027-leader-analytics`, 시작 `master` `a94c2c3`
- 기준선(2026-12-23): 026 마지막 게이트와 같은 트리다. Go 1,441 통과·실패 0·건너뜀 0, jest 67 suites·750 통과(이 worktree에서 다시 확인한 값은 T001 줄에 적는다)
- 테스트 DB는 026 때 만든 컨테이너(`badges-test-pg-026`)를 다시 띄워 쓴다
- UI 스킬: 026과 같은 세션이다(`check-ui-skills.mjs` "nothing missing"). 새 형태가 없어 frontend-design·dataviz는 026에서 정한 것을 따른다. web-design-guidelines는 T011에서 돌린다.
- 실행 방식: executing-plans(순차, TDD). 서브에이전트는 마지막 독립 리뷰에만 쓴다

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T001 | 해당 없음(준비) | 기준선 Go 1,441·jest 67 suites/750, tsc·lint 통과 |
| T002 | viewer 없음으로 시험 실패 | 요약 계산을 analyticsSummary로 정리, viewer 추가, 026 시험 그대로 통과 |
| T003 | 리더 요청 403으로 시험 3개 실패 | 리더 범위(부서·본부), 범위 고르기 거부, 리더 아님·직책 빠짐·부서 없음·조직 없음·비활성 거부, 3명 미만 통과 |
| T004 | can_view_analytics 없음으로 실패 | 설정 응답 can_view_analytics(관리자·리더 참) 통과, 서버 패키지 전체 통과 |
| T005 | analyticsCSV 없음으로 빌드 실패 | 네 열 긴 표, 비율 소수 한 자리·빈칸, 수식 막기, ko·en 이름 통과 |
| T006 | 경로 없음으로 실패(같은 실행) | GET /analytics/export.csv: 파일 이름·머리, 요약과 같은 수, 거부(403·400), too_few 409, 리더 범위 파일. 오류 키 111→112, 서버 패키지 통과, lint 0 |
| T007 | canViewAnalytics 없음, 리더 범위 글 없음으로 시험 실패 | 탭 조건(can_view_analytics, 없으면 can_manage), 리더 범위 글·안내, 부서 고르기 숨김 통과 |
| T008 | getAnalyticsFile 없음, 단추 없음으로 시험 3개 실패 | CSV 내보내기 단추·진행·실패·다시 시도, 지금의 기간·부서로 호출, 수치 없으면 단추 없음. jest 67 suites/757, tsc·lint 통과 |
| T009 | 해당 없음(점검) | 웹앱 5개·서버 37개 키 ko·en과 자리표시자 일치. 보호 파일·마이그레이션 diff 0줄. 기존 시험 변경은 가짜 클라이언트 메서드·오류 키 개수·새 시험 추가뿐 |
| T010 | 해당 없음(게이트) | make check-style·test·dist 모두 0. Go 1,459/0/0, jest 67 suites/757. 기준선 Go 1,441·jest 750 대비 새 실패 0(SC-006) |
