# 검증 기록: 관리자 분석

## 작업 격리와 기준선(T001)

- 분류: 전체 결합 흐름. 사용자가 5단계를 026 → 027 → 028로 나누는 제안에 "차례대로 진행해줘"라고 했다. 설계 판단은 맡은 것으로 보고 spec Clarifications에 적었다. brainstorming은 범위 확인으로 끝내고 clarify·analyze는 건너뛰었다(수렴 확인에서 다시 본다).
- worktree `.worktrees/026-admin-analytics`, 브랜치 `026-admin-analytics`, 시작 `master` `d19bc1d`
- 기준선(2026-12-23): Go 1,417 통과·실패 0·건너뜀 0(PostgreSQL 15 컨테이너 `badges-test-pg-026`, `-race`), jest 64 suites·725 통과, 타입·lint 통과
- UI 스킬: `node .specify/scripts/check-ui-skills.mjs` "nothing missing". frontend-design과 dataviz는 plan 단계에서 읽었다. ui-ux-pro-max는 기존 공식을 쓰므로 검색하지 않았다. web-design-guidelines는 T019에서 돌린다.
- 실행 방식: executing-plans(순차, TDD). 서브에이전트는 마지막 독립 리뷰에만 쓴다

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T001 | 해당 없음(준비) | 기준선 Go 1,417·jest 725 |
| T002 | AnalyticsQuery·AnalyticsCounts 없음으로 빌드 실패 | 칭찬 수·참여자·받은 사람, 수상 카드·지워진 카드·기간 경계·다른 팀·함께 칭찬·떠난 사람·부서 좁힘 시험 3개 통과 |
| T003 | 해당 없음(인터페이스) | AnalyticsStore를 RecognitionStore에 끼움, 가짜 저장소에 NudgeMembers·AnalyticsCounts 추가, go vet 통과 |
| T004 | analyticsRangeOf 없음으로 빌드 실패 | 기간 시험 3개 통과(일수, 날짜, 366일·미래·순서 거부, DST) |
| T005 | 경로 없음 404로 시험 4개 실패 | GET /analytics/summary: 권한, 구성원, 현재·직전 수, too_few, 기간 오류. 오류 키 109→111 |
| T006 | AnalyticsValue·Values 없음으로 빌드 실패, 서버 values 시험 실패 | 가치별 건수(쓰지 않는 가치 포함)·가치 없음, 응답 values·no_value 통과 |
| T007 | AnalyticsRelations·Flows 없음으로 빌드 실패 | 관계별·부서별 짝 수, 부서 짝 흐름, 좁힘 때 구성원이 낀 짝만 통과 |
| T008 | 서버 시험 3개 실패(relations·flows·idle_units 없음) | 조직 정보 읽기, 소규모·없어진 부서 묶기, 상위 10개, 미참여 부서, 조직 정보 없음 통과 |
| T009 | org_unit_id 무시로 시험 실패 | 부서와 아래 조직으로 좁힘, units·unit, too_few, unit_invalid 통과 |
| T010 | Weeks 없음으로 빌드 실패, 서버 weeks 시험 실패 | 월요일 주 경계, 주별 건수(빈 주 0) 통과. Go 1,437 통과 0 실패, lint 0 |
| T011 | 해당 없음(대조 시험). 첫 측정에서 부서 좁힘이 범위당 1.0초라 질의를 구성원 기준으로 바꿈 | 무작위 400건·질의 6개에서 재계산과 일치(SC-001). 1,000명·5만 건: 팀 전체 0.39초, 부서 좁힘 0.19초(SC-006, 범위 하나 기준) |
| T012 | analytics_format 모듈 없음, getAnalyticsSummary 없음으로 스위트 2개 실패 | 비율·변화·부서 트리, 클라이언트 호출 시험 7개 통과 |
| T013 | analytics_tab 모듈이 없는 상태에서 시험 작성(그 실행은 따로 보지 않음). 첫 실행에서 단언 4개와 스타일 규칙 1건 실패 | 탭 목록(여섯째 인자), 읽기·기간 단추·직접 정하기·타일·읽는 중·실패·구성원 적음 통과 |
| T014 | T013과 같은 실행 | 가치 분포 막대 목록, 주별 막대와 낭독용 표, 칭찬 없음 통과 |
| T015 | T013과 같은 실행 | 수평·부서 간 타일, 관계, 흐름, 미참여 부서, 부서 고르기, 조직 정보 없음 통과. jest 67 suites / 748, tsc·lint·src/styles 통과 |
| T016 | 해당 없음(점검) | 웹앱 50개·서버 2개 키 ko·en과 자리표시자 일치. aria-busy·role=status·변화 낭독 글은 탭 시험으로 확인 |
| T017 | 해당 없음(점검) | 보호 파일·마이그레이션 diff 0줄. 기존 시험 변경은 가짜 필드 추가·오류 키 개수·새 시험 추가뿐. 분석 저장소는 SELECT만, 분석 파일에 로그 호출 없음 |
| T018 | 해당 없음(게이트) | make check-style·test·dist 모두 0. Go 1,439/0/0, jest 67 suites/748. 기준선 Go 1,417·jest 725 대비 새 실패 0(SC-007) |
| T019 | 소규모 묶음·같은 이름 부서 서버 시험 2개, 부서 되돌리기·주별 수·autocomplete 웹 시험 3개 실패 | Important 2개와 영향으로 올린 2개 수정, 차분은 사용자 결정으로 넘김. Go 1,441/0, jest 67 suites/750, lint 0 |

## 독립 리뷰와 화면 검토(T019)

- 독립 리뷰: 서브에이전트, 범위 `d19bc1d..8d94990`, 읽기 전용. Critical 0, Important 3, Minor 9.
- 회귀 시험을 먼저 실패시킨 뒤 고친 것:
  - 소규모 부서 묶음이 한두 명일 수 있음(FR-017): 소규모 부서 구성원을 모두 합쳐 3명 미만이면 그 흐름을 뺀다.
  - 이름이 같은 부서가 합쳐짐: 부서 ID로 따로 세고 "상위 부서 / 이름"으로 보인다.
  - 고른 부서가 없어지면 화면이 실패에 갇힘: 전체로 돌아가 다시 읽는다.
  - 주별 막대의 수를 볼 수 없음: 14개까지 막대 위에 수, 더 많으면 "최대 N건".
  - 날짜 입력 `autoComplete="off"`(web-design-guidelines).
- 고치지 않은 것(Important): 상위 부서 수치에서 하위 부서들 수치를 빼면 상위 부서 직속 1~2명의 참여 여부를 추정할 수 있다(차분). 사용자에게 물었고 "지금은 두기"로 정했다(2026-12-23). 027 리더 보기 설계 때 다시 본다. spec Edge Cases에 알려진 한계로 적었다.
- Minor(보류): 자정에 시계가 바뀌는 시간대의 경계, 직전 기간의 쓰지 않는 집계, 한 스냅숏이 아닌 질의들, 쓰지 않는 조직 읽기 실패 때 500, 날짜에 연도 없음, 0건일 때 관계 묶음, 날짜 칸 `max`, 기간·부서가 주소에 남지 않음.
- 판정: 없어진 부서 묶음은 인원 검사 없음, 수상 카드 함께 칭찬은 참여로 셈(spec 시나리오 1.4 문장 수정), 리뷰어가 판단을 미룬 항목은 spec대로. 근거와 비용은 PR 본문의 판정 목록에 적는다.
- web-design-guidelines(프로젝트 사본 `references/command.md`) 검토 범위: `webapp/src/components/recognition_admin/analytics_tab.tsx`, `analytics_parts.tsx`, `analytics_format.ts`, `recognition_admin.scss`의 Analytics 블록, `tabs.ts`, `admin_view.tsx`, `index.tsx`. 통과: label·htmlFor, `<button>`·`aria-pressed`, 칸 아래 오류(role=alert)와 첫 칸 포커스, `role=status`, 진행 글 "…", Intl 숫자·날짜, tabular-nums, 긴 이름 줄바꿈, 빈 상태, 호버 상태, 움직임 줄이기, 장식 막대 aria-hidden과 낭독용 표. 포커스 링과 테마 대비는 T020에서 본다(아직 미검증).

