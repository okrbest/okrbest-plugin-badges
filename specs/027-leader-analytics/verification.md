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
| T011 | 내보내기 범위 웹 시험 3개, 리더 최소 인원 서버·웹 시험 2개 실패 | Important 1개와 사용자 결정(리더 빼고 3명) 반영. Go 1,461/0, jest 67 suites/760, lint 0 |

## 독립 리뷰와 화면 검토(T011)

- 독립 리뷰: 서브에이전트, 범위 `a94c2c3..3b83042`, 읽기 전용. Critical 0, Important 1, Minor 6. 리더가 자기 범위 밖을 보는 길은 찾지 못했다고 보고했다(질의 값, 본부·부서 판정, 직책·부서를 잃은 뒤, 게스트·봇·비활성, 다른 팀).
- 회귀 시험을 먼저 실패시킨 뒤 고친 것:
  - 내보내기가 마지막으로 요청한 범위를 쓰던 문제: 파일은 화면에 보이는 수치의 날짜와 범위로 받는다.
  - 리더의 최소 인원: 사용자에게 물었고 "리더 빼고 3명 이상"으로 정했다(2026-12-23). 리더는 구성원 4명 미만이면 수치를 받지 않는다. spec·계약을 고쳤다.
- 더한 시험: 본부가 아닌 부서의 리더는 하위 조직을 보지 않는다.
- Minor(보류): 범위가 줄어든 뒤 내보내기 안내, 설정 응답의 읽기 수, 리더 범위 이름의 같은 이름 구분, 전각 수식 문자, 대입 위치.
- web-design-guidelines(프로젝트 사본 `references/command.md`, 이 세션에서 026 때 읽음) 검토 범위: `analytics_tab.tsx`의 내보내기 단추·리더 범위 글, `recognition_admin.scss`의 `AnalyticsTab__scope`·`__export`. 통과: `<button>`, 진행 글 "…", 실패 글에 다음 행동과 `role=alert`, 긴 이름 줄바꿈, 다시 읽는 동안 비활성. 브라우저 확인은 T012에서 한다.

