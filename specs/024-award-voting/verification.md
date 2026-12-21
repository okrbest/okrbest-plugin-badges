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
| T017 | 해당 없음(검사 태스크) | 보호 파일·api.go·badgesmodel·000001~000016 diff 없음; 기존 시험 변경은 가짜 메서드 추가·키 수·import·칩 목록, 그리고 기존 가짜 저장소 몸체 변경(`award_fake_test.go`의 memAwards 필드, `OpenAwardCycle`의 VoteUntil·BonusPoints 복사, `DecideAwardCycle`의 투표 확인·보너스, 단계 맵) — 리뷰 지적 5로 바로잡음, 저장소의 새 동작을 따라가는 데 필요해 규칙 예외로 판정; 새 로그 없음, 오류 문자열에 사람·표·금액 없음 |
| T018 | 해당 없음(게이트 태스크) | i18n 웹 814/814·서버 378/378, 024 추가 키 웹 49·서버 11 자리표시자 일치; go vet 통과; make check-style(eslint·tsc·golangci-lint 0 issues) 통과; make test(Go 1,327 통과·0 건너뜀, DB 필수; jest 57·677) 통과; make dist 통과(com.okrbest.badges-0.3.0.tar.gz). 게이트는 worktree 사본(스크래치, node_modules 재사용)에서 실행 |

## 독립 리뷰와 화면 검토(T019)

- 독립 리뷰: 새 컨텍스트 서브에이전트(opus, 읽기 전용)가 `bdf3573..241c227`을 plan.md Review Focus 항목별로 검토했다. Critical·Important 없음, Minor 7건.
- 재판정과 처리(사용자가 받는 영향 기준):
  - 1(득표수가 앱 시계로 열리고 표는 DB 시계로 받음): SC-004 위반 가능이라 고쳤다. `EndedAwardVoteCounts`가 회차를 FOR UPDATE로 잠그고 DB 시계로 마감을 확인한다. `TestEndedAwardVoteCountsWaitForTheDatabaseClock`, `TestCommitteeSeesNoVotesWhileTheDatabaseSaysOpen` 실패 확인 → 통과.
  - 4(포인트를 끈 뒤 올린 카드의 DM에 지급한 보너스가 빠짐): FR-018이라 고쳤다. DM은 지급액 `w.BonusPoints`를 쓰고 카드만 설정을 따른다. `TestAwardDMTellsThePaidBonusAfterPointsTurnOff` 실패 확인 → 통과.
  - 3(위원 선정으로 바꿨다 되돌리면 저장한 투표 일수가 아닌 기본 3일이 보임): 동작은 화면과 서버가 일치해 그대로 두고 T005 판정 기록을 바로잡았다.
  - 5(기존 가짜 저장소 몸체 변경): T017 기록을 바로잡았다.
  - 2·6·7: 미룸(아래).
- 고친 뒤 server -race 1,330 통과, go vet 통과.
- 미룬 Minor:
  - 투표 대화상자가 이미 떠난 후보를 내 표로 미리 고른 채 "투표 바꾸기"를 켜 둔다. 누르면 후보 오류 문구가 나온다(리뷰 2).
  - 한 달 전체를 추천 기간으로 두면 투표를 둘 수 없는데 도움말이 미리 말하지 않는다(리뷰 6).
  - 수상 카드마다 보너스 조회 질의가 하나 더 돈다(리뷰 7).
  - 투표 대화상자의 후보 필드 오류가 화면 낭독기에 알려지지 않는다(화면 검토).
  - 시상 설정의 새 숫자 칸 두 개에 `autoComplete='off'`가 없다(화면 검토).
- 리뷰가 판단하지 않은 항목과 판정: 회차 중 팀 시간대 변경(명세 밖, 그대로), 채널 안 수상자는 DM이 없어 카드 표시가 꺼지면 보너스를 포인트 탭에서만 봄(023 DM 규칙, 그대로), 후보가 모두 떠난 투표(대화상자가 빈 안내를 보임, 그대로), 투표 중 위원의 사유 보기(US3-4가 허용), 투표 표 FK 없음·잠금 순서·관리자 내역의 actor 숨김(기존 판정 유지), 023 카드 게시 재시도(범위 밖).
- web-design-guidelines(프로젝트 사본 `.claude/skills/web-design-guidelines`, 자체 검토): `vote_dialog.tsx`, `award_modal.tsx`, `select_dialog.tsx`, `award_cycle_card.tsx`, `recognition_panel/awards_tab.tsx`, `card_view.tsx`, `points_tab.tsx`, `point_entry_row.tsx`, `audit_lines.ts`, `points_admin_tab.tsx`, `awards.scss`. 진행 문구는 "…"로 끝나고, 라디오는 label이 감싸고, 숫자는 tabular-nums와 `formatNumber`를 쓴다. 위 Minor 2건 말고는 지적이 없다. 브라우저 확인은 T020에서 한다.
| T019 | 리뷰 지적 1·4 회귀 시험 3개 실패 확인 | server -race 1,330 통과, go vet 통과; 상세는 아래 T019 절 |

## 로컬 서버 확인(T020)

배포와 SQL은 사용자 승인 뒤 했다(024 한정). `make deploy`로 024판을 올리고 마이그레이션 000017 적용을 확인했다(`rr_award_votes`, 회차의 `vote_until`·`bonus_points`). 시험 팀에 칭찬 채널, 포인트 켜기, 시험 배지, 구성원 A(팀 관리자)·B(위원)·C·D·E(영어)를 두었다.

| quickstart 3절 | 결과 |
|---|---|
| 2. 투표(1일)·보너스 50P 프로그램 | 저장 응답 `selection: vote`, `vote_days: 1`, `bonus_points: 50`. 시작 안내에 "추천이 끝나면 12월 24일까지 투표해요." 줄이 있다 |
| 3. 추천 뒤 추천 마감을 지난 시각으로(SQL) | 다음 작업 주기(185초 뒤)에 투표 안내가 한 번 올라갔다 |
| 4. 투표(SC-001) | C가 투표 카드에서 단추 → 후보 고르기 → 투표하기 3번으로 마쳤다(자동화로 0.6초). 대화상자에 이름만 있고 사유·득표수가 없다. 카드가 "투표 바꾸기 / ○ 님에게 투표했어요"로 바뀐다. 자기 자신 투표는 `rr.awards.vote_self`. E는 투표 → 거두기 → 다시 투표가 모두 200. 투표 중 A의 패널과 관리자 목록에 투표자 수가 없고(`voters: null`), B의 추천 목록에 `votes`가 없다 |
| 5. 투표 마감을 지난 시각으로(SQL) | 다음 주기(225초 뒤)에 B에게 "투표가 끝났어요. 2명이 후보였고 3명이 투표했어요." DM. B의 패널에 "투표 3명", 선정 대화상자에 안내 문구와 "2표"·"1표"(득표순), 확인 단계에 "수상자마다 보너스 50P를 줘요." |
| 6. 확정 뒤 | 수상 카드에 +50P 칩, 수상자 포인트 탭 "시상 보너스 · 이달의 동료 +50P", `/points/me` 잔액 50·사용 0·actor 없음, 포인트 관리 감사 "시상" 칩에 "위원 시험 | 동료 시험 님에게 시상 보너스 50P를 줬어요(이달의 동료)" |
| 어두운 테마·영어·좁은 화면 | 두 번째 프로그램(투표 3일, 보너스 30P)을 투표 중으로 두고 봤다. 어두운 테마 패널에 "투표 중 · 12월 25일까지 / 수상자 보너스 30P / 투표하기 / 추천 보기". 영어 "Voting · until December 25 / Winner bonus: 30P / Vote", 대화상자 "Vote for 분기 시상 / Until December 25 · Vote for one person". 390px 화면에서 투표 대화상자가 폭 390에 맞고 가로 스크롤이 없다. 390px에서는 호스트가 앱 바를 숨겨 패널은 열 수 없었다(호스트 동작) |
| 7. 정리 | 배지·배지 종류·사용자·팀은 API로 지웠다. 플러그인 행은 SQL 한 트랜잭션으로 지웠다(표 3, 수상자 1, 추천 6, 위원 2, 카드 게시 기록 1, 받은 사람 1, 회차 2, 프로그램 2, 감사 2, 작업 기록 5, 잔액 1, 장부 1, 칭찬 1, 설정 1). 다시 센 결과 0. 사용자 배지 "?"(종류 "ㅇㅇ")는 그대로다 |

- SC-001은 자동화로 3단계·0.6초를 쟀다. 사람이 30초 안에 끝내는지는 직접 재지 않았다.
- 선정 대화상자 화면 캡처는 열리는 중에 찍혀 흐리다. 내용은 텍스트로 확인했다.
- 헤드리스 Chromium에서 회차 카드의 이모지와 일부 굵은 한글이 네모로 보인다(글꼴 문제, 023과 같음).
| T020 | 해당 없음(확인 태스크) | quickstart 3절 1~7 통과, 상세는 아래 T020 절 |

## 수렴 확인(T021)

speckit-converge로 spec·plan·tasks를 지금 코드와 대조했다(읽기 전용). 남은 일이 없어 tasks.md에 새 단계를 더하지 않았다(converged).

| 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 | 부분 확인 | 로컬 서버에서 3단계·0.6초(자동화). 사람 손으로 30초는 재지 않았다 |
| SC-002 | 통과 | `TestAwardsJobAnnouncesTheVoteOnce`, `TestClaimVoteAnnouncement`, 위원 DM 한 번 시험; 로컬에서 안내·DM 각 1건 |
| SC-003 | 통과 | `TestConcurrentVotesLeaveOne`, `TestConcurrentDecisionsPayOnce` |
| SC-004 | 통과 | 후보·회차 응답에 사유·득표수 없음(`TestCandidatesAreNamesOnly`, `TestCommitteeSeesVotesAfterTheVote`), DB 시계 확인(`TestEndedAwardVoteCountsWaitForTheDatabaseClock`, `TestCommitteeSeesNoVotesWhileTheDatabaseSaysOpen`), 새 로그 없음(T017), 로컬 투표 중 `votes`·`voters` 없음 |
| SC-005 | 통과 | `TestDecidePaysTheBonus`(장부·잔액 일치, 지급마다 감사 1줄), `TestDecideKeepsNothingWhenTheAuditFails` |
| SC-006 | 통과 | `TestVoteRefusals`, 위원 아닌 사람의 추천 목록 거부(023 시험), 포인트 꺼짐 보너스 거부(`bonus_points_off`) |
| SC-007 | 통과(저장소 수준) | `TestAwardVotesAtScale` 1,000추천·1,000표 2초 안. 화면 렌더링 시간은 재지 않았다 |
| SC-008 | 통과 | `make test` Go 1,327(리뷰 수정 뒤 -race 1,330)·jest 677, 기준선 Go 1,264·jest 641 대비 새 실패 0 |

- FR-001~FR-022는 태스크 T002~T016과 위 시험·로컬 확인으로 덮인다. 득표수가 나가는 곳은 위원 추천 목록 하나뿐이다(FR-013, `server/awards_api.go`).
- 미룬 Minor는 T019 절에 있다.
| T021 | 해당 없음(수렴 확인) | converged — 새 태스크 없음, SC별 결과는 아래 T021 절 |
| T022 | 해당 없음(문서) | HANDOFF·03-roadmap·02-design 갱신, rr_votes→rr_award_votes, 구성 검사 통과 |

## 마무리(T023)

- 마무리 전 최종 트리 검사: Go `-race` 1,330 통과·실패 0·건너뜀 0, jest 57 suites·677 통과, tsc·lint 통과.
- 사용자 승인 뒤 브랜치를 push하고 PR #28(`master` 대상)을 만들었다. `master` 반영은 CI 통과 뒤 따로 승인받는다.
