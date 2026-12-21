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
