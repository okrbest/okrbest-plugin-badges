# 검증 기록: 동료 피드백

## 작업 격리와 기준선(T001)

- 분류: 전체 결합 흐름. 사용자가 설계 판단을 맡겼다("네 판단으로 진행해줘"). brainstorming은 요청 확인과 질문 하나로 끝내고 clarify·analyze는 건너뛰었다(판단은 spec Clarifications, 대조는 수렴 확인에서).
- worktree `.worktrees/025-peer-feedback`, 브랜치 `025-peer-feedback`, 시작 `master` `5fa67ee`
- 기준선(2026-12-21): Go 1,330 통과·실패 0·건너뜀 0(PostgreSQL 15 컨테이너 `badges-test-pg-025`, `-race`), jest 57 suites·677 통과, 타입·lint 통과
- UI 스킬: `node .specify/scripts/check-ui-skills.mjs` "nothing missing". frontend-design·web-design-guidelines·ui-ux-pro-max가 세션 스킬 목록에 있다. frontend-design은 plan 단계에서 읽었다(plan.md 화면 설계)
- 실행 방식: executing-plans(순차, TDD). 서브에이전트는 마지막 독립 리뷰에만 쓴다

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T001 | 해당 없음(준비) | 기준선 Go 1,330·jest 677 |
| T002 | 표 시험 실패: 000018 파일·rr_feedback_requests 없음 | 000018 왕복, 상태·공개 상태 CHECK, 한 번 응답 부분 유일 색인, 자기 피드백 거부 통과. sqlstore 전체 통과 |
| T003 | 빌드 실패: FeedbackRequest·CreateFeedbackRequest·AnswerFeedback 등 없음 | 요청 저장·읽기, 열린 요청 10개(동시 6건 중 1건, 지난 요청 제외), 한 번 응답(동시 8건 → 1건), 요청자·미대상 거부, DB 시각 마감·닫힘, 먼저 주기, 목록 넷 통과. -race 3회, 전체 Go 통과 |
| T004 | 빌드 실패: FeedbackStore 없음 | 인터페이스·어댑터를 RecognitionStore에 끼움, 메모리 가짜 저장소(열린 요청 제한·한 번 응답·주제) 시험 통과, 전체 Go 통과 |
| T005 | jest: feedback client 8건·reducer openFeedback·탭 목록 실패, tsc가 openFeedback·pendingFeedback 없음 | jest 57 suites/686, tsc·lint 통과, Go 1,339 통과 |
| T006 | 요청 테스트 6개 작성 후 구현을 먼저 써 버려, 경로 등록을 빼서 전부 404로 실패함을 확인하고 마감일 하한을 바꿔 due_today 실패도 확인 | RequestFeedback 6개 통과, Go 1,366 통과, golangci-lint 0 |
| T007 | 요청 보기·응답 테스트 5개가 경로 없음(404)으로 실패 | Feedback 테스트 통과, Go 1,377 통과, golangci-lint 0 |
| T008 | 탭 테스트 2개가 경로 없음으로 실패 | FeedbackTab 통과, Go 1,379 통과, golangci-lint 0 |
| T009 | feedback 테스트 3개 파일이 모듈 없음으로 실패, 패널 연결 테스트 2개가 피드백 탭 없음으로 실패 | jest 60 suites/705, tsc·lint·styles 통과, Go 1,379 통과 |
| T010 | 카드 테스트(모듈 없음)·메뉴 테스트(등록 1개)·서버 팀 prop 단언이 실패 | jest 61 suites/710, tsc·lint 통과, Go 1,379 통과 |
| T011 | Claim 저장소·가짜 테스트가 메서드 없음으로 빌드 실패 | q.sh sqlstore Feedback ok, Go 1,382 통과 0 실패, lint 0 |
| T012 | runFeedback·feedbackKind 없음으로 빌드 실패 | TestFeedbackJob 5개 통과, Go 1,387 통과 0 실패, lint 0 |
| T013 | POST /feedback 경로 없음으로 404(400·403 기대) 실패 | TestGiveFeedback 3개 통과, Go 1,400 통과 0 실패, lint 0 |
| T014 | give_dialog 모듈 없음으로 스위트 실패, 탭의 주기 단추 테스트 실패 | jest 62 suites / 715 통과, tsc·lint 통과 |
| T015 | 공개 전이 저장소·가짜 테스트가 메서드 없음으로 빌드 실패 | q.sh sqlstore Feedback ok(동시 동의 6→1), Go 1,404 통과 0 실패, lint 0 |
| T016 | feedbackPublishPostType 등 없음으로 빌드 실패 | TestGetOneFeedback·TestPublish 7개 통과(동시 동의는 T015 저장소 시험), Go 1,411 통과 0 실패, lint 0 |
| T017 | publish_dialog·publish_card 모듈 없음으로 스위트 실패, 탭 공개 상태·단추 테스트 2개 실패 | jest 64 suites / 725 통과, tsc·lint 통과, src/styles 통과 |
| T018 | FeedbackCount 필드 없음으로 저장소·서버 테스트 빌드 실패 | TestWeeklySummaryCountsFeedback 2개 통과, Go 1,413 통과 0 실패, lint 0 |
| T019 | 동의 카드 결정 뒤 포커스 단언 실패(activeElement가 body) | 문구 ko·en·자리표시자 대조 이상 없음, 카드 포커스 이동 수정, feedback jest 7 suites / 36 통과, tsc·lint 통과 |
| T020 | 해당 없음(점검) | 보호 파일·마이그레이션 diff 없음, 기존 시험 변경은 공통 규칙 안(이름 하나 판정), 로그·오류에 내용·사람 짝 없음 |
| T021 | 해당 없음(게이트) | make check-style·test·dist 모두 0, Go 1,413/0, jest 64/725, 기준선 대비 새 실패 0(SC-008), ko·en 키·자리표시자 일치(FR-022) |
