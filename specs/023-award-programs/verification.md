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

## 무변경 확인(T016)

- 기준 `master` `320937a`에서 `server/plugin.go`, `server/store.go`, `server/api.go`, `badgesmodel/`, `webapp/src/index.tsx`, `webapp/src/components/rhs/`, `webapp/src/components/user_popover/`, 마이그레이션 000001~000015의 diff가 없다(FR-018).
- 기존 시험에서 지운 줄은 세 줄이다: 오류 키 목록 길이 값(`server/recognition_api_test.go`), 문구 시험이 읽는 폴더 목록에 `../awards` 추가, 패널 키 목록에 `tab_awards` 추가(`i18n.test.ts`). 나머지는 가짜 저장소·클라이언트 메서드와 새 시험의 추가다. 모두 공통 규칙 안이다.
- 추천 사유와 추천 관계는 로그와 오류 문자열에 쓰지 않는다(FR-019). 아래 T017에서 검색으로 다시 본다.
| T016 | 해당 없음(확인 태스크) | 보호 파일 diff 0, 기존 시험 변경 3줄 모두 공통 규칙 안 |

## i18n과 품질 게이트(T017)

- 한국어·영어 카탈로그의 `rr.*` 키 집합과 자리표시자가 같다(`i18n.test.ts`, 서버 `TestI18n*`). 패널 키 목록은 계약과 코드와 같다.
- FR-019: 시상 코드(`server/award*.go`, `server/sqlstore/{award,nomination}_store.go`)의 로그와 오류 문자열은 고정 문구뿐이고 사유·추천한 사람·추천받은 사람을 담지 않는다.
- 게이트(2026-12-21, `ba56a64`): `go vet` 0, `make check-style` 0(golangci-lint 0건, eslint·tsc 통과), Go 전체 1,261 통과·실패 0·건너뜀 0(PostgreSQL 15, `-race`, `make test`와 같은 범위), jest 54 suites·640 통과(`src/styles` 규칙 시험 포함), `make dist` 성공.
- 기준선 대비: Go 1,120 → 1,261, jest 49·570 → 54·640.
| T017 | 해당 없음(검사 태스크) | vet·check-style·Go 1,261·jest 640·dist 모두 통과 |

## 리뷰와 화면 검토(T018)

독립 리뷰: 새 맥락의 리뷰 에이전트가 `320937a..0ab15f7`을 읽기 전용으로 검토했다(시험은 돌리지 않음). Critical 0, Important 2, Minor 11.

| 지적 | 판정 | 처리 |
|---|---|---|
| I1 끝낸 프로그램에 진행 중인 회차가 있을 때 위원이 모두 떠나면 아무도 정할 수 없다 | 받아들임 | 끝낸 프로그램도 진행 중인 회차가 있으면 위원만 바꿀 수 있게 했다(`ChangeAwardCommittee`, 관리 화면 [위원 바꾸기]). 시험 `TestChangeAwardCommittee`, `TestEndedAwardKeepsTheCommitteeChangeable`, `an ended program with an open cycle can change only its committee` RED→GREEN |
| I2 부서를 떠난 사람이 자기 추천을 거두지 못한다(작성자 판정 1) | 받아들임. 판정을 뒤집음 | 거두기는 활성 구성원이면 된다. `TestWithdrawAfterLeavingTheUnit` RED→GREEN |
| M1 올릴 수 없는 카드가 하루 종일 다시 시도된다 | 미룸 | 사용자에게 보이는 영향은 없고 로그만 쌓인다 |
| M2 회차를 여는 CTE의 건너뛴 회차가 조용하다 | 미룸 | 지금 검사로는 닿지 않는다 |
| M3 시상 이름·소개의 `@channel`이 알림을 울린다 | 미룸 | 관리자가 직접 쓴 글이다 |
| M4 저장할 때 독려 게시물이 아침이 아닌 시각에 나갈 수 있다 | 미룸 | 마감 전날 고칠 때 한 번 |
| M5 회차 하나 읽기가 목록보다 넓게 보인다 | 미룸 | 추천 내용은 새지 않는다 |
| M6 확정이 실패하면 키보드 초점이 대화상자 몸통으로 간다 | 미룸 | 오류는 role=alert로 읽힌다 |
| M7 Safari에서 단추가 클릭으로 초점을 받지 않아 초점이 몸통으로 돌아간다 | 미룸 | |
| M8 지난 수상 날짜가 브라우저 시간대다 | 미룸 | 자정 무렵에만 하루 차이 |
| M9 부서 시상의 동료 찾기에 대상이 아닌 사람이 보인다 | 미룸 | 보내면 이유를 보인다 |
| M10 추천 목록 API의 1,000건 성능은 저장소만 쟀다 | 미룸 | T019에서 체감만 본다 |
| M11 채널 밖 수상자가 배지 알림과 수상 DM을 둘 다 받는다 | 미룸 | |

리뷰가 판단을 미룬 것: 판정 2~9는 기록한 대로 둔다. 축하 표시(cosign)를 주간 참여자로 세는 것은 016 규칙 그대로다. 나중에 들어온 위원이 지난 회차 추천을 보는 것은 명세에 없어 그대로 둔다.

수정 뒤 게이트: Go 1,264 통과·실패 0·건너뜀 0, golangci-lint 0, jest 54 suites·641, tsc 0, lint 0.

화면 검토: web-design-guidelines(`references/command.md`)로 `webapp/src/components/awards/`, `recognition_panel/awards_tab.tsx`, `recognition_admin/{awards_tab,award_modal}.tsx`와 scss를 작성자가 직접 검토했다(독립 검토 아님). 찾은 것은 작은 것 셋이며 미룬다: 시상 탭 바깥 틀의 `:focus { outline: none }`(코드로만 초점을 주는 tabIndex -1 틀), 영어 지난 수상의 "ended without a winner"가 소문자로 시작, 알림 줄로 초점을 옮길 때 화면 낭독기가 두 번 읽을 수 있음.
| T018 | 리뷰 지적 I1·I2의 회귀 시험 4건 실패 | Go 1,264, jest 641, lint 0. Minor 11건과 화면 검토 3건은 판정 기록 |
