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

## T020 독립 코드 리뷰

- 방식: requesting-code-review의 code-reviewer 양식으로 새 맥락의 리뷰 서브에이전트(Opus)에 `caa37b3..aa67e31` 묶음(21커밋), spec·plan·contracts·research, 원장의 판단 기록을 줬다. 리뷰어는 코어 저장소의 조직 마이그레이션과 대조했고 `go vet`·`go test ./server/`를 돌렸다(DB 테스트는 돌리지 않음).
- 결과: Critical 0, Important 1, Minor 5. 판정은 "고친 뒤 병합".

| 지적 | 리뷰 등급 | 재판정 | 처리 |
|---|---|---|---|
| 패널을 다시 열거나 팀을 옮기면 `/org/me` 응답 전에 "우리 부서" 선택이 "전체"로 바뀐다. 응답 전 한 번 버려지는 부서 요청과 선택 탭 없는 탭 목록도 생긴다 | Important | Important. 부서원이 패널을 닫았다 열 때마다 고른 탭을 잃는다 | 고침 `6344775`. 판정을 대기·있음·없음 셋으로 나누고 "없음"일 때만 전체로 바꾼다. 고른 탭이 "우리 부서"면 판정까지 탭을 두고 목록은 그리지 않는다. 테스트 `reopening the panel keeps my team while the lookup is pending`, `moving to a team where the viewer also has a unit keeps my team` RED(선택이 "전체") → GREEN, jest 26 suites·200 tests, tsc·eslint 통과. `contracts/ui.md` 표시 조건을 맞춰 고쳤다 |
| 조직 읽기의 일시 오류(표·열 없음 외)가 설정 GET·PUT을 500으로 만든다 | Minor | Minor. 같은 DB에서 설정 읽기는 되고 조직 읽기만 실패하는 경우는 드물다 | 미룸 |
| 42703(열 없음)을 "조직 정보 없음"으로 바꾸면 플러그인 SQL의 열 이름 오타가 조용히 묻힌다 | Minor | Minor. 지금 쿼리는 실제 열 이름으로 DB 테스트를 거친다 | 미룸(처음 "없음"으로 판정될 때 한 번 경고 로그를 남기는 안) |
| `rr.leader_duty.invalid` 뒤 화면의 직책 목록이 새로 읽히지 않는다 | Minor | Minor. 문구가 새로 고침을 안내한다 | 미룸 |
| T013·T014 커밋이 단독으로는 tsc·jest가 실패한다 | Minor | Minor. 이력 이분 탐색 때만 불편하다 | 미룸. 원장 판단 기록(Task 13·14)과 같다. 병합 전에 합칠지는 사용자가 정한다 |
| 부분 인덱스 두 개가 거의 쓰이지 않는다 | Minor | Minor. 쓰기 비용이 작다 | 미룸 |

리뷰어가 판단하지 않은 항목에 대한 판단:

- `EffectiveFrom`을 보지 않는다: 그대로 둔다. 코어 저장소도 두 날짜로 거르지 않고 spec·R3은 `effectiveto`만 말한다. 틀렸다면 미래 날짜로 잡은 배치가 미리 반영된다.
- 환경 변수 플래그가 플러그인 프로세스에 닿는지: R2 결정대로 둔다. 켜진 경로는 T022에서, 꺼진 경로는 단위 테스트로 본다. 틀렸다면 호스트가 꺼도 플러그인은 조직 정보를 쓴다.
- 조직 읽기 오류 때 "우리 부서" 탭이 500: 그대로 둔다. 목록은 다시 시도 상태를 보여 준다.
- 해석할 수 없는 플래그 값은 켜짐: R2와 같아 그대로 둔다.
- 부서 범위는 지금의 조직 트리를 따른다: spec이 "지금 기준"이라고 정했다.
- 빈 탭에 칭찬하기가 둘(빈 상태와 하단): `contracts/ui.md`가 둘 다 정한다.
- 구성원이 직책 이름을 본다: R9에서 정한 대로다.
- 이름 나열 `', '`, 숨긴 탭 스크롤바: T021에서 미룬 항목이다.
- 실제 브라우저 폭과 SC-005·SC-006 시간: T022에서 잰다.

## T021 web-design-guidelines 검토

- 스킬: 프로젝트 사본 `.claude/skills/web-design-guidelines`(규칙은 `references/command.md`). 홈 디렉터리 스킬은 쓰지 않았다.
- 범위: 이 브랜치가 바꾼 UI 파일. `recognition_panel/`의 `panel.tsx`·`panel_tabs.tsx`·`index.tsx`·`recognition_list.tsx`(빈 상태 문구)·`recognition_panel.scss`, `recognition_admin/`의 `settings_tab.tsx`·`index.tsx`·`recognition_admin.scss`.

| 위치 | 판정 | 내용 |
|---|---|---|
| `settings_tab.tsx` 리더 직책 저장 오류 | 고침 | 채널·시간대 오류는 필드로 초점을 옮겨 오류를 읽히는데, 리더 직책 오류는 초점이 저장 버튼에 남고 오류 문단에 `aria-live`가 없어 화면 낭독기 사용자가 알 수 없었다. 첫 체크박스로 초점을 옮기고 체크박스에 `aria-invalid`·`aria-describedby`(오류)를 단다. 테스트 `a refused role moves focus to the list, which reads the error` RED(초점이 옮겨지지 않음) → GREEN, jest 26 suites·198 tests 통과. 커밋 `f842ef3` |
| `recognition_panel.scss` 탭 줄 | 미룸(minor) | 탭이 5개로 늘었고 스크롤바를 숨긴다. 좁은 패널이나 큰 글꼴에서 넘친 탭은 키보드 화살표로는 닿지만 마우스로는 보이는 스크롤 수단이 없다. 기본 패널 폭에서 넘치는지는 T022 브라우저 확인에서 본다 |
| `settings_tab.tsx` 회원용 직책 목록 | 미룸(minor) | 이름을 `', '`로 잇는다. `Intl.ListFormat`이 언어별 나열 방식에 맞다. 한국어·영어 모두 지금 표기로 읽힌다 |
| 패널 하단 칭찬하기 버튼 | 통과 | 글자 라벨, 아이콘 `aria-hidden`, `:focus-visible` 윤곽, hover, `prefers-reduced-motion`. 하단은 `position: fixed`가 아니라 열 배치의 마지막 칸이라 본문의 초점 항목을 가리지 않는다. 사이드바 안이라 safe-area 대상이 아니다 |
| 탭 목록 | 통과 | WAI-ARIA 탭(화살표·Home·End), `aria-selected`와 굵기로 선택 표시(색만이 아님), 숨은 우리 부서 탭이 선택돼 있으면 전체로 돌아간다 |
| 리더 직책 필드 | 통과 | `fieldset`·`legend`, `label`이 체크박스를 감싸 한 줄 전체가 누름 영역, 도움말은 `aria-describedby`, `transition: all` 없음, 긴 목록은 240px에서 스크롤 |
| 우리 부서 빈 상태 | 통과 | 제목·안내 한 줄과 칭찬하기 하나 |

브라우저에서 직접 본 결과는 T022에 따로 적는다.
