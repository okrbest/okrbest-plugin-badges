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
| T023 | 해당 없음(로컬 확인) | quickstart 3절 1~9 실행, SC-001 3단계·1.3초(자동화), SC-007 탭 229ms, 로그 내용 0건, 정리 뒤 재집계 0 |
| T024 | 해당 없음(수렴) | 수렴 결과 남은 일 없음, make check-style·test·dist 0(Go 1,417/0, jest 64/725), SC-001~008 기록 |
| T025 | 해당 없음(문서) | HANDOFF(024 PR #28 반영, 025 행과 넘기는 사항), 03-roadmap, 02-design 5.7·7절 갱신 |
| T026 | 해당 없음(마무리) | push, PR #29 생성(병합은 별도 승인) |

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

## 로컬 서버 확인(T023)

배포와 SQL은 사용자 승인 뒤 했다(025 한정). 승인 범위: 배포, 시험 요청 마감일 당기기, 시험 팀 행의 `created_at` 당기기와 작업 기록(`rr_notification_runs`) 삭제, 정리 SQL. `make deploy`로 025판을 올리고 마이그레이션 000018(`feedback`) 적용을 로그로 확인했다. 시험 팀에 칭찬 채널, 구성원 A(팀 관리자, 요청자)·B·C·D·E(영어)를 두었다. 입력·클릭은 Playwright 자동화다.

| quickstart 3절 | 결과 |
|---|---|
| 1. 메시지 메뉴로 요청(US1, SC-001) | 호스트 12.2는 플러그인 메시지 메뉴를 "작업" 단추(`actions_button`)에 둔다(008과 같음). 작업 → 피드백 요청 → (주제 입력, 동료 3명 고르기) → 요청하기. 입력을 빼면 3단계, 자동화 기준 1.3초. 대화상자에 연결한 메시지 미리보기와 [빼기], 기본 마감일 12월 28일. B·C·D에게 원본 링크가 있는 요청 카드 1개씩, A의 탭에 "응답 0/3" |
| 2. 응답(US1) | B 두 칸 201, C 좋았던 점만 201. 9자 좋았던 점은 400 `rr.feedback.strengths_length`(10자 이상). B 재응답 409 `rr.feedback.answered`. A에게 응답 DM(B는 두 칸, C는 좋았던 점만) |
| 3. 다른 사람·관리자(SC-003) | D의 탭에 B·C 내용 없음, D가 B의 피드백을 읽으면 404. 시스템 관리자로 올린 E가 피드백 읽기·요청 읽기·공개 요청을 부르면 모두 404, 탭 응답에 내용 없음. 서버 로그에 피드백 내용·주제 문자열 0건, 배포 뒤 플러그인 경고는 서명 없음 1건뿐 |
| 4. 마감 알림과 닫기(US2, SC-002) | SQL로 요청을 이틀 전 생성·오늘 마감·마감 시각 지남으로 바꾸고 작업 기록을 지웠다. 다음 주기에 응답하지 않은 D에게만 마감 알림 1개, 같은 주기에 요청이 닫히고 A에게 "피드백 요청(출시 발표 어땠나요)이 닫혔어요. 3명 중 2명이 응답했어요." 1개. 닫힌 뒤 D의 응답할 요청 0, 응답 409 `rr.feedback.closed`. 같은 날 재실행 무발송은 로컬에서 다시 돌리지 않았다(자동 시험 `TestFeedbackJobRemindsOnTheDueDayOnce`로 확인) |
| 5. 먼저 주기(US3) | C→A 201, A에게 "피드백을 먼저 보냈어요" DM |
| 6. 공개 칭찬(US4, SC-004·SC-006) | A가 B의 피드백 공개 요청 → B에게 동의 카드 1개(좋았던 점만, 더 좋아질 점 없음). B 동의 200(122ms) → 칭찬 채널에 B 이름의 칭찬 카드, 문구는 좋았던 점 그대로, 더 좋아질 점 없음. 다시 동의 409 `publish_done`. A의 받은 칭찬 목록에 들어가고 `points: null`. C의 피드백은 C가 거절 → 아무것도 올라가지 않고 다시 동의 409. A의 탭: 공개했어요(링크), 공개하지 않기로 했어요, 공개 칭찬으로 단추. 단추 → 확인 대화상자 → 요청하기 → 알림 "동의를 요청했어요"에 포커스. "공개했어요" 링크를 누르면 칭찬 게시물로 이동 |
| 7. 주간 요약(US5) | 피드백 3개를 지난주로 당기고 작업 기록을 지웠다. A에게 "피드백 3개를 받았어요. 칭찬 패널의 피드백 탭에서 볼 수 있어요." 요약. 오늘 올린 칭찬은 지난주 범위 밖이라 칭찬 줄 없음 |
| 카드 | C의 DM에 요청 카드 "응답했어요", 결정한 동의 카드 "공개하지 않기로 했어요", 대기 중 동의 카드 [동의하고 올리기] [공개하지 않기] |
| 영어 | E(en)의 DM 카드에서 Answer → 대화상자 "요청 시험's feedback request / Q4 planning doc · by December 30 / What went well · What could be even better (optional) / You can't change it once it is sent." 보내기 뒤 탭 "Feedback sent / To 요청 시험 · Q4 planning doc" |
| 어두운 테마·좁은 화면 | A의 어두운 테마에서 탭과 피드백 주기 대화상자의 글·칸·단추가 읽힌다. 390px에서 피드백 주기 대화상자 폭 390, 가로 스크롤 없음 |
| SC-007 | 다른 4명이 A에게 피드백 1,000건(API, 10초, 실패 0). 탭 API 85~89ms(받은 피드백 50건), 패널에서 탭을 눌러 목록이 보이기까지 229ms |
| 8·9. 정리 | 사용자·팀은 API로 영구 삭제. 플러그인 행은 SQL 한 트랜잭션(피드백 1,004, 요청 대상 4, 요청 2, 칭찬 게시 기록 1, 받은 사람 1, 알림 기록 1, 작업 기록 6, 칭찬 1, 설정 1)으로 지웠다. `rr_departed_settlements`는 0건이라 건드리지 않았다. 다시 센 결과 0. 사용자 배지 "?"(종류 "ㅇㅇ")는 그대로다 |

관찰(보류): 내 요청 목록의 닫힌 요청은 "12월 21일까지 · 응답 2/3"만 보이고 닫힘 표시가 없다. 계약 ui.md §2 예시에도 없다.
사람이 직접 잰 SC-001 시간은 없다(자동화 1.3초).

## 수렴과 성공 기준(T024)

speckit-converge(읽기 전용 평가): FR-001~FR-022를 구현과 증거(태스크 시험, T022 수정, T023 로컬 확인)에 대어 보았다. 남은 일 없음, `tasks.md`에 수렴 단계를 더하지 않았다.

T022 수정 뒤 게이트 복사본에서 다시 돌렸다: `make check-style` 0, `make test` 0(Go 1,417 통과 0 실패 0 건너뜀, jest 64 suites / 725), `make dist` 0.

| 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 | 통과(자동화) | 메시지 메뉴 작업 → 피드백 요청 → 요청하기, 입력 빼고 3단계, 1.3초. 사람이 직접 잰 시간 없음 |
| SC-002 | 통과 | 로컬: 요청 카드 1인 1개, 마감 알림 D 1개, 닫힘 DM 1개. 자동 시험: 같은 날 재실행·여러 서버 claim 1회 |
| SC-003 | 통과 | 로컬: 다른 구성원·시스템 관리자 404, 탭에 내용 없음, 서버 로그 내용 0건. 자동 시험: 보기·탭·응답 권한 |
| SC-004 | 통과 | 동의 없는 공개 0(동의 카드 경유만), 동시 동의 6번 중 1번만 성공(저장소 시험), 더 좋아질 점은 카드·채널 어디에도 없음 |
| SC-005 | 통과 | 자동 시험: 요청·응답·먼저 주기·공개 요청·동의의 거부 경우. 로컬: 재응답 409, 닫힌 뒤 응답 409, 거절 뒤 동의 409, 짧은 좋았던 점 400 |
| SC-006 | 통과 | 로컬: 공개 칭찬이 받은 칭찬 목록에 `points: null`로 들어감. 주간 칭찬 수는 같은 공개 칭찬 행을 세는 기존 질의로 셈(로컬에서 따로 재지 않음) |
| SC-007 | 통과 | 피드백 1,000건, 탭 API 89ms, 화면 229ms |
| SC-008 | 통과 | 기준선 Go 1,330·jest 677 대비 새 실패 0 |

## 마무리(T026)

finishing-a-development-branch: 마지막 게이트(T024) 뒤로는 문서만 바뀌었다. 브랜치는 `origin/master`(`5fa67ee`) 위에 있어 선형 반영이 된다. 사용자가 "push하고 PR 만들기"를 골랐다. `025-peer-feedback`를 push하고 PR #29(https://github.com/okrbest/okrbest-plugin-badges/pull/29)를 만들었다. 병합은 따로 승인받는다. worktree는 PR 피드백을 위해 남긴다.

사용자 승인 뒤 CI(`checks`, `Workflow wiring`) 통과를 확인하고 `master`를 `b8792eb`로 fast-forward했다. PR #29는 병합됨으로 표시된다(2026-12-21).
