# Verification: 조직 어댑터

로컬 서버 주소·소켓·계정·DSN은 이 문서에 쓰지 않는다. 테스트 DB 환경 변수(`BADGES_TEST_POSTGRES_DSN`, `BADGES_TEST_REQUIRE_DB=true`)는 명령줄에만 둔다.

## 실행 방식

- 분류: 전체 결합 흐름. 새 데이터(마이그레이션 `000005`), 새 API, 화면 변경이 있다.
- 설계: brainstorming에서 세 가지를 사용자가 정했다.
  - 2단계 순서
  - "우리 부서" 범위(받거나 보낸 칭찬)
  - 패널 머리 줄(칭찬하기를 아래쪽으로)

  승인된 설계는 로컬 `docs/superpowers/specs/2026-12-11-org-adapter-design.md`이다. 저장소에 들어가지 않으므로 내용은 spec·plan·research에 옮겼다.
- 산출물 커밋: spec `0436428`, plan `985f902`, tasks `6b3e3f0`. 체크리스트 `checklists/requirements.md` 16/16 통과.
- 격리: using-git-worktrees.
  - 메인 체크아웃을 `master`로 돌리고 `.worktrees/012-org-adapter`에 `012-org-adapter`를 체크아웃했다.
  - `.specify/feature.json`은 worktree에서 다시 만들었다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다. TDD는 test-driven-development를 따른다.
- UI 스킬: `check-ui-skills.mjs`가 Cursor 스킬 3개 없음을 보고했다. 사용자가 전에 설치하지 않기로 해 프로젝트 사본(`.claude/skills`)으로 진행한다. frontend-design은 plan "화면 설계"에 썼고 미적 방향 단계는 적용하지 않았다.

## T001 기준선

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test`(DB 있음, 컨테이너 `badges-test-pg-012`) | 0 | Go 3개 패키지 통과(PASS 332줄), jest 26 suites, 178 tests |
| `make dist` | 0 | 번들 생성 |

## T002~T017 TDD 기록

각 태스크는 실패 테스트를 먼저 돌려 실패 이유를 확인한 뒤 구현했다.

| 태스크 | RED(실패 확인) | GREEN |
|---|---|---|
| T002 마이그레이션 | `TestOrgAdapterMigration*`: `relation` 열 없음(42703) | `go test ./server/sqlstore/` 통과 |
| T003 코어 표 읽기 | `s.OrgProfiles undefined`(컴파일 실패) | 표 없음·`kind` 없음 `ErrOrgUnavailable`, 유효 기간·비활성·다른 팀·종류 틀림을 빈 값으로 처리 |
| T004 리더 직책 저장 | `s.LeaderDutyIDs undefined` | 중복 제거, nil 유지, 빈 배열 해제, 팀 범위 |
| T005 분류·범위 | `undefined: orgSnapshot` | 분류 표 16가지, 직급 하나뿐인 팀, 조직 정보 없음, `same_unit`, 범위(본부·다단계·순환) |
| T006 스냅숏 읽기 | `p.readOrgSnapshot undefined` | 읽기 네 번, 표 없음이면 한 번, 플래그 거짓 값이면 0번, 그 밖의 오류 반환 |
| T007 받는 사람 기록 저장 | `r.RecipientOrg undefined` | 기록 저장, 없으면 `unknown`, 칭찬 수정이 기록을 바꾸지 않음 |
| T008 보내기 기록 | `RecipientOrg`가 nil(3개 실패) | 공개·감사 메시지 기록, 조직 없음 `unknown`, 읽기 오류에도 성공과 로그 1건 |
| T009 보내기 경로 | 처음부터 통과(기존 연결 확인). 기록 줄을 지우면 세 경로 모두 실패함을 확인하고 되돌림 | 한 줄 명령, 다이얼로그, 메시지 메뉴 |
| T010 저장소 `department` | `undefined: RecognitionTabDepartment` | 받은·보낸 쪽 부서, 공개만, 숨김 제외, 다른 팀 제외, 커서, 빈 범위 검사 오류 |
| T011 패널 `department` | 400 `rr.request.invalid` | 같은 부서, 하위 부서, 본부, 부서 간, 다른 부서 제외, 감사 메시지·읽을 수 없는 채널·숨긴 칭찬 제외, 옮긴 사람, 조직 없음·플래그 끔 빈 목록 |
| T012 `GET /org/me` | 404(경로 없음) | 400·403, 조직 없음, 소속 있음·없음, 비활성 부서, 플래그 끔, 읽기 오류 500 |
| T013 웹앱 클라이언트 | `getOrgMe is not a function` | `src/client` 11 tests |
| T014 패널 화면 | 5개 실패(탭 수, 머리 줄·아래쪽 칸, 탭 표시, 팀 이동, 빈 화면) | 패널 6 suites 51 tests, `npx jest src/styles` 통과 |
| T015 설정 API | 3개 실패(응답에 필드 없음, 400 없음) | 활성 직책만, 직책 아님·비활성 거부, 조직 없음은 빈 배열만, 구성원 403. 오류 ID 수 테스트 17→18 |
| T016 설정 탭 | 7개 실패 | 관리자 체크박스, 구성원 읽기 글, 안내, 오류, 플래그 끔 숨김. admin 7 suites 63 tests |
| T017 조직 없음 묶음 | 처음부터 통과(기존 경로 확인). 플래그 판정을 끄면 "host flag off"가 실패함을 확인하고 되돌림 | 표 없음·플래그 끔에서 보내기, 설정 GET·PUT, `/org/me`, `department` |

실행 중 판단은 아래와 같다.

- T013은 웹앱 형식만 바꾸고, 목록 빈 화면 표의 `department` 항목은 T014 커밋에서 넣었다. T013 커밋 하나만으로는 `tsc`가 실패한다.
- T014 커밋 뒤에 `recognition_admin/i18n.test.ts`가 새 패널 키 세 개 때문에 실패했다. T014에서 패널 테스트만 돌렸기 때문이다. T016 커밋에서 키 목록을 고쳤다.
- 부서 탭에서 조직 읽기 오류는 빈 목록이 아니라 500이다. 계약은 범위가 빈 경우만 빈 목록으로 정한다.

## T018 문구 카탈로그

- 웹앱 `i18n/{ko,en}.json`: 162/162 키 일치. 새 키는 `rr.panel.tab_department`, `rr.panel.empty_department_title`·`_body`, `rr.settings.leader.label`·`help`·`none`·`unavailable`이다.
- 서버 `server/i18n/{ko,en}.json`: 234/234 키 일치. 새 키는 `badges.server.rr.leader_duty_invalid`다.
- 패널 키 계약 테스트(`recognition_admin/i18n.test.ts`)와 서버 오류 ID 번역 테스트(`TestRecognitionErrorIDsAllTranslate`)가 통과했다.

## T019 품질 게이트

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | |
| `make check-style` | 0 | 처음 실행 때 gofmt 1건(`recognition_api.go` 정렬)이 나와 고친 뒤 다시 실행했다. golangci-lint 0 issues |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0 | Go 3개 패키지 통과(PASS 413줄), jest 26 suites, 197 tests |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` |

기준선보다 새로 실패한 검사는 없다. 테스트는 jest 178개에서 197개로, Go PASS 줄은 332줄에서 413줄로 늘었다.
