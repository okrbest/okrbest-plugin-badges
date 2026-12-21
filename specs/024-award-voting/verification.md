# 검증 기록: 시상 투표와 보너스 포인트

## 작업 격리와 기준선(T001)

- 분류: 전체 결합 흐름. 사용자가 설계 질문을 생략하고 판단을 맡겼다("네 판단으로 진행해줘"). brainstorming은 접근 비교 한 번으로 끝내고 clarify·analyze는 건너뛰었다(판단은 spec Clarifications).
- worktree `.worktrees/024-award-voting`, 브랜치 `024-award-voting`, 시작 `master` `bdf3573`
- 기준선(2026-12-21): Go 1,264 통과·실패 0·건너뜀 0(PostgreSQL 15 컨테이너 `badges-test-pg-024`, `-race`), jest 54 suites·641 통과, 타입·lint 통과
- UI 스킬: `node .specify/scripts/check-ui-skills.mjs` "nothing missing". frontend-design·web-design-guidelines·ui-ux-pro-max가 세션 스킬 목록에 있다
- 실행 방식: executing-plans(순차, TDD). 서브에이전트는 마지막 독립 리뷰에만 쓴다

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T001 | 해당 없음(준비) | 기준선 Go 1,264·jest 641 |
| T002 | 표 시험 실패: selection 열 없음(000017 없음) | 000017 왕복·표 규칙 통과, 기존 sqlstore 시험 전부 통과. 투표 표는 FK 없음(000016 down 시험 보존, data-model 갱신) |
| T003 | 빌드 실패: awardVoteLastDay·awardVoteUntil·validAwardVotePeriod 없음 | 투표 마감 시각·마지막 날·다음 회차 겹침(2월·분기·한 번) 8+1건 통과 |
| T004 | 빌드 실패: AwardProgram.VoteDays·BonusPoints, AwardCycleDates.VoteUntil, AwardStepVoteAnnounced 없음 | 프로그램 왕복, 회차 복사, 진행 중 회차 유지, 오래된 프로그램 값으로는 열지 않음, 투표 안내 차지 통과. 기존 Award 시험 통과 |
| T005 | 새 시험 6개 실패: selection·vote_days·bonus_points 무시, points_enabled 없음 | 기본값, 값 검증 7건, 투표+보너스 생성과 회차 복사, 다음 회차부터 적용, 포인트 끈 팀의 보너스 유지, 끝낸 프로그램의 변경 거부 통과. 기존 Award 시험 통과 |
| T006 | api.test 새 3줄 실패(메서드 없음, tsc TS7053) | jest 54 suites·644, tsc·lint 통과. 관리자 표의 voting 상태 이름을 더해 Record 타입을 채움 |
| T007 | 새 시험 7건 실패(요약·라디오·투표 기간·보너스 칸 없음) | jest 54 suites·652, tsc·lint 통과. 기존 awards_tab 시험 무변경 |
| T008 | vote 시험 빌드 실패(저장소 메서드 없음) | 넣기·바꾸기·거두기, 기간 경계(DB 시각, 위원 선정·결정된 회차 포함), 추천받지 않은 후보·자기 자신, 동시 12표 → 1표, 득표수·투표자 수 통과. sqlstore -race 전체 통과 |
| T009 | awardDecidableAt 없음(빌드 실패) | voting 상태, 투표 안내 한 번, 추천 0건은 투표 없음, 위원 DM은 투표 뒤(투표자 수), 채널 복구, 지난 투표 건너뛰기 통과. 기존 award 시험 무변경. server 전체 통과(오류 키 수 시험 86→89 갱신) |
| T010 | 새 API 시험 5건 실패(경로 404, 필드 없음) | 후보(이름만, 자기 제외, 떠난 후보 제외, 대상 아님 403, 기간 밖 409), 투표·바꾸기·거두기, 거절 사유, 다른 사람 표 없음, 투표 뒤 투표자 수(관리자·위원만), 관리자 목록 vote_ends_on·voters, 위원 회차 무변경 통과. server 전체 통과(오류 키 수 89→92) |
| T011 | vote_dialog 모듈 없음(두 suite 실행 실패) | 대화상자(fieldset·후보·비밀 안내·보내는 중·바꾸기·거두기·거절 시 값 유지·닫힌 투표·빈 후보·불러오기 실패), 투표 카드(상태별·초점 복귀), 시작 카드 투표 줄, 투표 회차 추천 공개 안내 통과. jest 56 suites·663, tsc·lint 통과. 기존 카드 시험은 가짜 클라이언트 메서드만 추가 |
| T012 | AwardWinner.BonusPoints 없음(빌드 실패), API 투표 중 확정이 already_decided로 답함 | 투표 중 확정 409(저장소·API), 보너스 장부·잔액·감사 한 줄씩·멱등 키, 포인트 꺼짐·보너스 0은 지급 없음, 동시 확정 8회에 지급 한 번, 감사 실패 시 확정·장부·잔액 되돌림, 장부 합계 = 잔액 통과. sqlstore -race·server 전체 통과 |
| T013 | 득표순 시험 실패(023 순서 그대로) | 투표 중에는 votes 없음·023 순서, 투표 뒤 득표순·0표 숫자, 투표자 이름 없음, 1,000추천·1,000표 2초 안(SC-007) 통과. server 전체 통과 |
| T014 | 새 시험 6개 실패 확인(카드 줄·DM·award_name·보낸 사람 숨김; 취소·한도 가드 2개는 구조상 통과) | server -race 1,325 통과, go vet 통과 |
| T015 | 웹 새 시험 8개 실패 확인, 서버 points_enabled 시험 실패 확인 | jest 57 suites·672 통과, tsc·lint 통과, server 패키지 통과 |
| T016 | 패널 새 시험 5개 실패 확인, 서버 목록 points_enabled 시험 실패 확인 | jest 57 suites·677 통과, tsc·lint 통과, server 패키지 통과 |
| T017 | 해당 없음(검사 태스크) | 보호 파일·api.go·badgesmodel·000001~000016 diff 없음; 기존 시험 변경은 가짜 메서드·키 수·import·칩 목록뿐; 새 로그 없음, 오류 문자열에 사람·표·금액 없음 |
| T018 | 해당 없음(게이트 태스크) | i18n 웹 814/814·서버 378/378, 024 추가 키 웹 49·서버 11 자리표시자 일치; go vet 통과; make check-style(eslint·tsc·golangci-lint 0 issues) 통과; make test(Go 1,327 통과·0 건너뜀, DB 필수; jest 57·677) 통과; make dist 통과(com.okrbest.badges-0.3.0.tar.gz). 게이트는 worktree 사본(스크래치, node_modules 재사용)에서 실행 |
