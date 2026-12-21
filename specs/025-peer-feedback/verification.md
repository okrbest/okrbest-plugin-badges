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
| T022 | 리더 넛지 수신자·지운 카드 gone·동의 DM 실패·떠난 요청자 회귀 시험 6개 실패 | Important 4개 수정, Go 1,417 통과 0 실패, lint 0, Minor 7개 보류·판정 기록 |

## 독립 리뷰와 화면 검토(T022)

- 독립 리뷰: opus 서브에이전트, 범위 `5fa67ee..77efd61`, 읽기 전용. Critical 0, Important 4, Minor 8.
- Important 4개는 회귀 시험을 먼저 실패시킨 뒤 고침.
  - 리더 넛지가 피드백을 칭찬으로 셈(FR-020 회귀): `WeeklyFeedbackReceivers`를 따로 두고 주간 요약에서만 합침.
  - 편집 시간 뒤 지운 카드가 "공개했어요"로 보임(R10): `recognition_gone`에 `post_missing_at` 포함.
  - 동의 DM 실패 시 asked에 묶임: `UnaskFeedbackPublish`로 되돌리고 500 `publish_failed`.
  - 떠난 요청자의 요청이 답할 수 있어 보임: 보기 `open`, 탭 `to_answer`, 마감 알림이 같은 판단을 씀.
- Minor(보류): DM 요청 카드 갱신 안 됨, 탭 읽기 실패 때 메시지 메뉴 요청 버려짐, 두 탭의 동의 카드 표시 어긋남, 떠나는 순간의 응답 DM, 놓친 마감일 알림, 주제 입력 `name`·`autoComplete`, 긴 주제 `overflow-wrap`.
- 판정(반대·판단 보류 항목): 동의 DM을 스스로 지운 경우, 채널이 사라지는 경합, 공개 실패 로그, 기존 시험 색인·고정값 변경, 먼저 주기 횟수, 시간대 변경, 공개 중 중단, 주간 문장, 사람 검색 필터. 근거와 비용은 PR 본문의 판정 목록에 적음.
- web-design-guidelines 검토 범위: `webapp/src/components/feedback/*.tsx`·`feedback.scss`, `recognition_panel/panel_tabs.tsx`·`index.tsx`, `recognition_send/register.tsx`. 통과: label·htmlFor, 칸 아래 오류(role=alert)·첫 오류 포커스, 진행 글 "…", 카드 링크 `<a href>`, Intl 날짜, role=status 알림, 장식 이모지 aria-hidden, 애니메이션·이미지 없음, 목록 최대 50. 동의 카드 [공개하지 않기]는 계약 ui.md §4대로 확인 없이 바로 처리(판정). 브라우저 확인은 T023에서 함(아직 미검증).
