# Verification: 생일·입사기념일 축하

DB 연결 값, 로컬 서버 주소·계정·토큰은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 분류와 실행 방식

- 분류: 전체 결합 흐름(새 기능, 새 표·API·화면, 설정 계약 확장)
- 단계: brainstorming → specify → plan → tasks → analyze(상위 4건 반영) → implement. clarify는 설계 단계에서 질문을 마쳐 건너뛰었다
- 격리: `.worktrees/016-celebrations`(브랜치 `016-celebrations`). `.specify/feature.json`은 `specs/016-celebrations`
- 실행: executing-plans(순차, 이 세션이 직접 실행), test-driven-development. 태스크별 서브에이전트는 쓰지 않는다. 최종 리뷰는 독립 서브에이전트로 받는다
- 테스트 DB: 컨테이너 `badges-test-pg-016`(PostgreSQL 15)
- UI 스킬: `check-ui-skills.mjs`에서 Cursor용 세 스킬 `missing` 3. 사용자가 설치하지 않기로 해(2026-12-07) 프로젝트 사본(`.claude/skills`)을 쓴다

## T001 기준선(구현 전, 커밋 `508aae8`)

| 검사 | 결과 |
|---|---|
| `go vet ./server/... ./badgesmodel/...` | 종료 0 |
| `make check-style` | 0 issues, 종료 0 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | Go ok(server, i18n, sqlstore), jest 27 suites / 228 tests, 종료 0 |
| `make dist` | 종료 0 |
| `cd webapp && npx jest src/styles` | 26 tests, 종료 0 |

- 웹앱 의존성은 Makefile 규칙(`npm install --ignore-scripts --legacy-peer-deps`)으로 설치했다.
- 처음 잰 기준선은 T002 테스트 파일을 쓰는 동안 같은 worktree에서 돌아 그 파일의 컴파일 오류(`check-style`·`make test` 실패)가 섞였다. 버리고 `508aae8`의 별도 detached worktree에서 다시 쟀다(위 표). 이후 기준선·게이트는 편집과 겹치지 않게 돌린다.

## 태스크 기록

### T002 마이그레이션과 팀 설정 열

- RED: `CelebrationsEnabled`·`AnniversaryYears`·`AnniversaryYearsDefault` 없음(컴파일 실패)
- GREEN: `000009_celebrations`(표 셋, 팀 설정 열 둘, CHECK), 읽기·저장 SQL. 새 테스트 `TestCelebrationSettings*`, `TestCelebrationsMigrationRoundTrip` 통과
- 014 테스트 두 곳(`TestWeeklySettingsDefaults`·`TestWeeklySettingsSaveAndKeep`, `TestPutSettingsSavesWeeklySettings`)의 `WeeklySettings` 리터럴이 새 필드를 몰라 실패했다. 기본값이 바뀐 것이고 저장된 값 유지 규칙은 그대로이므로 기대값에 새 필드의 기본값을 더했다. 운영 코드는 `DefaultWeeklySettings()`로만 구조체를 만든다
- `go test ./server/sqlstore`(DB) ok, `go test -run 'Weekly|Settings' ./server` ok

### T003·T004 축하 정보 저장소와 축하 대상 사람

- RED: `CelebrationProfile`·`CelebrationPeople` 없음(컴파일 실패)
- GREEN: `server/sqlstore/celebration_store.go`, `server/celebration_store.go`(인터페이스·어댑터, `RecognitionStore`에 포함)
- `hire_date`는 `to_char(..., 'YYYY-MM-DD')`로 읽고 `$n::date`로 쓴다
- 본인 설정 범주(`pp_<plugin ID>`)는 저장소가 manifest를 모르므로 인자로 받는다. 조회는 `preferences` LEFT JOIN 두 번으로 한 쿼리에 끝낸다(data-model의 "한 번에 SELECT"와 같은 효과)
- 테스트: 저장·읽기 왕복, 생일만·입사일만, 둘 다 비우면 행 삭제, 다른 팀 분리, CHECK(월·일 짝, 13월, 32일, 1899-12-31), 멤버 규칙, 설정 없음·on·off·다른 범주

### T005 하루 일정

- RED: `Daily` 없음(컴파일 실패)
- GREEN: `Daily{Hour, Minute}`. 키는 팀 날짜 `YYYY-MM-DD`. 시각 전에는 `("", false)`
- 테스트: 8:59·9:00·23:59, 다음 날 0시와 9시, 토요일, 1월 1일, 9:30 분 단위, 서울 9시 = 뉴욕 전날 19시(팀 날짜 키), `WhenEnabled`로 감싸 축하를 끈 팀은 때가 아님
- `go test ./server` ok

### T006 축하 날짜와 대상 계산

- RED: `civilDate`·`celebrationDates`·`celebrationsFor` 없음(컴파일 실패)
- GREEN: `server/celebration.go`의 순수 함수 `celebrationDates`, `anniversaryYearCounts`, `celebrationPeopleOf`, `celebrationsFor`
- 결정(analyze U1): `celebrationsFor`에 `includeSkipped bool` 인자를 더했다. 게시 일은 `false`, 축하 탭의 다가오는 축하는 `true`로 부른다. `dates[0]`이 회차 날짜이고 나머지는 `PostedEarly`다
- 테스트: 생일 켜기·끄기, 기념일 끄기, 기본 연차 1·3·5·10·15·20(2·12 제외), 매년 2주년, 0주년·미래 입사일 없음, 평년 2월 29일 → 28일(윤년 28일은 아님, 29일은 둘), 금요일 묶음 `PostedEarly`, 2027-12-31(금) 회차의 2028-01-01 기념일이 새해 연차, 같은 날 생일·기념일 둘과 세 사람, `Skipped` 표시, 멤버와 프로필 합치기
- `go test ./server` ok

### T007 게시 기록 저장소

- RED: `CelebrationPostKey` 없음(컴파일 실패)
- GREEN: `ClaimCelebrationPost`(INSERT … ON CONFLICT DO NOTHING, 영향 행 수로 차지 여부), `MarkCelebrationPosted`, `ReleaseCelebrationPost`(`pending`만 지움), `PendingCelebrationPostsBefore`, `DeleteCelebrationPostsBefore`
- 테스트(실제 DB, `-race`): 두 번째 차지 실패, 게시된 카드는 새 날짜로도 그해 다시 차지 못함, 실패 뒤 해제하면 다시 차지, 다른 연도·종류·팀은 따로, 8개 동시 차지 중 하나만 성공, 오래된 `pending`만 목록, 기준 이전 행 삭제

### T008 카드 게시와 일 `celebrations`

- RED: `celebrationPostType`·`postCelebrations`·`englishOrdinal` 없음(컴파일 실패)
- GREEN: `celebrationsJob()`(`WhenEnabled{Daily{9,0}, CelebrationsEnabled}`)을 `notificationJobs`에 등록, `postCelebrations`, `celebrationPost`, `englishOrdinal`, 실행기 정리 단계의 `cleanCelebrationPosts`(400일 정리, 오래된 `pending` 경고)
- 결정: 서버 카탈로그 검사(`TestCatalogsHaveSameVerbs`)가 언어마다 같은 인자·순서를 요구해 계약의 ko `%[2]d`·en `%[4]s` 문구가 실패했다. 기념일 문구 인자를 `%[1]s` 이름, `%[2]s` 연차 표기, `%[3]s` 요일로 바꾸고, 연차 표기 방식은 카탈로그 키 `years_style`(ko `plain`, en `ordinal`)이 정한다. 대체 언어 규칙(지원 안 하는 언어는 영어)을 그대로 따른다. `contracts/messages.md`를 고쳤다
- 결정(analyze U2): 오래된 `pending` 경고는 "차지한 지 1시간이 넘은 뒤 첫 사이클에 한 번"으로 정했다. 저장소 함수는 `PendingCelebrationPostsBetween(from, to)`로 바꿨다(실행기 간격만큼의 창). `contracts/schedule.md`를 고쳤다
- 테스트 환경: 공용 `notificationStoreMix`에 메모리 축하 저장소를 넣었다(실행기 정리 단계가 모든 사이클에서 부르므로 015 사이클 테스트가 nil 저장소로 패닉했다). `gateEnv.failPost`로 게시물별 실패를 만든다
- 테스트: 생일·기념일 문구(ko)와 props, 금요일 미리 문구(ko·en, 토·일 요일 이름, 1st), 서수 표, 채널 없음·비공개·보관·다른 팀·없음 → 게시 0과 `nil`(로그에 채널 ID), 토·일 회차는 읽지도 않음, 읽기 실패는 오류(재시도), 등록과 일정(9시 전·끔)
- `go test ./server ./server/i18n` ok

### T009 실행기 사이클·중복 없음·부분 실패

- 테스트(`server/celebration_job_test.go`): 같은 날 9:00~23:55 여러 사이클에서 카드당 1건, 동시 4회 실행에서 1건, 금요일에 올린 토요일 카드가 토·일에 다시 안 올라감, 올린 뒤 날짜를 고쳐도 그해 다시 안 올라감(US1-9), 한 카드 실패에도 다른 카드 게시·다음 사이클에 실패한 카드만 재시도, 오류 문자열 형식과 ID 5개 제한, 오류·경고 로그에 날짜 없음(SC-004), 지난 날은 다음 날 올리지 않음, 채널을 그날 늦게 정해도 그날 0건·다음 날부터(US1-10), 끈 뒤 그날 다시 켜면 다음 사이클 게시(US5-3), 연차 기본·매년, 오래된 `pending` 경고 1회·다시 게시 안 함, 400일 정리 기준
- T008 구현을 검증하는 테스트라 처음부터 통과했다. 실패를 잡는지 변이로 확인했다: 차지 여부 무시 → 동시 실행·날짜 변경 테스트 실패, 해제 생략 → 재시도 테스트 실패, 경고 창을 0부터로 → 1회 경고 테스트 실패. 하루 여러 사이클·주말 테스트는 실행기 완료 기록과 주말 빈 날짜 집합이 먼저 막아 차지 변이에 실패하지 않는다(다른 층을 지키는 테스트)
- 테스트 도움 함수 `allowLogs`가 경고 로그도 모으게 했다(`loggedWarnings`)
- `go test ./server ./server/i18n` ok

### T010 웹앱 축하 카드

- RED: `celebration_card` 모듈 없음(테스트 묶음 실패)
- GREEN: `webapp/src/components/celebration_card/celebration_card.tsx`(카드), `celebration_card.scss`(칭찬 카드와 같은 테두리·여백·글자 값, 강조는 이모지), `register.tsx`(`custom_rr_celebration` 등록). `recognition_card/register.tsx`의 `registerRecognitionCards`가 등록 함수를 부른다(`index.tsx`는 그대로). 문구 `rr.celebrate.card.*` 7개를 `webapp/i18n/{ko,en}.json`에 더했다(기존 순서는 유지)
- 결정: 금요일에 미리 올린 카드인지는 `rr_celebration_date`가 토·일인지로 정한다. 주말에는 카드가 올라가지 않으므로 시간대 계산이 필요 없다. 요일 이름은 `Intl.DateTimeFormat(사용자 언어, UTC)`로 만든다
- 결정: 게시물 props에는 사용자 ID만 있다(R3). 사용자 이름은 호스트가 불러 둔 사용자에서 찾고, 없으면 `Client4.getUser`로 불러온다. 찾기 전이거나 못 찾으면 게시물 `Message`를 그대로 보인다. `mattermost-redux/actions/users`는 ESM 의존성 때문에 Jest에서 불러올 수 없고 번들도 커져서 쓰지 않았다
- "축하하기" 단추와 본인 안내 문구, `rr.celebrate.card.cheer`는 T019에서 더한다
- 테스트(`celebration_card.test.tsx`): 생일·기념일 당일 문장(ko·en, 3rd·11th·21st), 금요일 미리 문장(토·일, ko·en), `@username` 멘션, 이모지는 `aria-hidden`, 축하한 사람 수(`reply_count` 0이면 숨김·1·여럿, en 단수·복수), props가 빠지거나 틀리면(종류 없음·모르는 종류·날짜 형식·기념일 연차 없음·이름 모름) `Message`로 대체
- 테스트(`register.test.tsx`): 불러 둔 사용자 이름 사용(서버 요청 없음), 모르는 사용자는 불러올 때까지 `Message` 뒤 카드, 불러오기 실패면 `Message` 유지. 구현 뒤 쓴 테스트라 변이로 확인했다: 불러온 이름 무시 → 둘째 테스트 실패, 불러 둔 사용자도 요청 → 첫째 테스트 실패
- `recognition_card.test.tsx` 등록 테스트에 `custom_rr_celebration` 등록 확인을 더했다(등록 호출을 빼면 실패함을 확인)
- `cd webapp && npx jest` 29 묶음 236개 통과(기준 228개 + 8), `npx jest src/styles` 통과, `npx tsc --noEmit` 0, `npx eslint`(변경 파일) 0

### T011 인사 담당자 저장과 권한

- RED: 저장소 `CelebrationManagerIDs`·`TeamRecognitionSettings.CelebrationManagerIDs` 없음, API 테스트의 메모리 저장소 `managers` 없음(컴파일 실패)
- GREEN:
  - `server/sqlstore/celebration_store.go`: `CelebrationManagerIDs`(정렬, 없으면 빈 목록), `replaceCelebrationManagers`(통째로 바꾸고 중복은 한 번)
  - `server/sqlstore/recognition_store.go`·`org_store.go`: `TeamRecognitionSettings.CelebrationManagerIDs`(`db:"-"`)를 두고 `SaveTeamRecognitionSettingsWithLeaders`가 같은 트랜잭션에서 바꾼다. nil이면 그대로다
  - `server/celebration_access.go`: `celebrationAccessFor`(팀 관리자, 또는 지정된 사람이면서 담당자가 될 수 있는 사람), `canBeCelebrationManager`(팀 활성 멤버, 비활성·게스트·봇 아님), `validCelebrationManagers`(20명까지, 중복 없음), `withCelebrationManagers`
  - `server/recognition_api.go`: GET·PUT 응답에 `celebration_managers`(`active`)·`can_manage_celebrations`, PUT 요청에 `celebration_manager_ids`(틀리면 400 `rr.request.invalid`, 칸 `celebration_manager_ids`)
- 결정: 담당자 저장은 설정 구조체의 필드로 넘긴다. `SaveTeamRecognitionSettingsWithLeaders`의 서명을 바꾸면 012 호출과 테스트를 모두 고쳐야 해서다
- 결정: 지정된 뒤 게스트가 되거나 비활성이 된 사람은 지정할 때와 같은 규칙으로 권한이 없고 `active: false`로 남는다
- 테스트(실제 DB): 두 명 지정 뒤 정렬된 목록, nil 유지, 빈 목록 해제, 다른 팀 따로, 리더 직책과 함께 저장, 긴 ID로 실패하면 설정 변경도 되돌림
- 테스트(API): 빈 목록·구성원 `false`·팀 관리자 `true`, 두 명 지정 뒤 구성원도 목록을 읽음, 담당자는 `can_manage_celebrations: true`이지만 `can_manage: false`, 필드 없음·null 유지, 빈 배열 해제, 21명·중복·게스트·봇·팀 밖·떠난 사람·없는 사람·빈 ID·팀 밖 시스템 관리자 400(저장 그대로), 20명 200, 구성원·담당자 PUT 403, 떠난 사람·팀 밖·게스트가 된 담당자 `active: false`이고 권한 없음, 떠난 사람 GET 403
- 변이 확인: 게스트 검사 제거, 중복 검사 제거, 저장된 담당자를 모두 활성으로, 게스트가 된 담당자에게 권한 → 모두 테스트 실패
- `go vet ./...` 0, `go test ./...`(DB) ok

### T012 축하 탭 API와 한 사람 저장

- RED: 테스트 8개 중 7개 실패(경로 없음 404). 로그 검사 테스트는 경로가 없어도 통과하는 지킴 테스트다
- GREEN: `server/celebration_api.go`
  - `GET /celebrations`: `members`(축하 대상 멤버 전원, 정보 없으면 `null`이고 `updated_*` 없음), `left`, `upcoming`(팀 시각 오늘부터 7일, 회차 날짜마다 `celebrationDates`·`celebrationsFor(…, true)`), `paused`(`disabled`·`no_channel`)
  - `PUT /celebrations/{user_id}`: 두 키 필수, `null`은 지움, 둘 다 `null`이면 204와 행 삭제. 대상은 팀 활성 멤버이거나 정보가 남아 있는 떠난 사람
  - 검사 함수 `validBirthday`(2월 29일 허용), `validHireDate`(`YYYY-MM-DD`, 실제 날짜, 1900-01-01 이후). T013 CSV 검사가 같이 쓴다
  - `server/api.go`에 `p.initializeCelebrationAPI(apiRouter)` 한 줄
- 결정: 틀린 값은 400 `rr.request.invalid`에 칸 이름(`birthday`·`hire_date`·`user_id`)을 붙인다. 계약에 새 오류 ID가 없어 기존 ID와 칸으로 웹앱이 문구를 고른다. 대상이 팀 밖이면 404 대신 400 `user_id`다(tasks의 "400/404" 중 하나)
- 결정: `activeCelebrationMember`(T011의 담당자 검사 이름을 바꿈)를 축하 대상 검사에도 쓴다. 게스트·봇·비활성은 대상이 아니다
- 테스트(`server/celebration_api_test.go`): 팀 관리자·시스템 관리자·담당자 200, 구성원·지정 안 된 사람·떠난 담당자·팀 밖·게스트 403, `team_id` 없음 400, 정보 없는 멤버 포함, 다른 팀 정보 제외, 떠난 사람 `left`, 7일 목록(오늘 생일 꺼짐 `birthday_off`, 목요일 3주년, 금요일 5주년, 토요일 생일의 `post_date` 금요일, 다음 주 화요일 1주년 꺼짐 `anniversary_off`, 어제·8일째 제외, 매년 규칙의 2주년), 팀 꺼짐 `disabled`, 채널 빈 값·비공개·보관·다른 팀·없음·설정 없음 `no_channel`, 저장과 응답, `null`로 생일만 지움, 둘 다 `null` 204·행 삭제, 2월 30일·13월·0일·4월 31일·일 없음·1899년·2월 30일 입사·한 자리·시각 붙은 값 400(응답에 날짜 없음), 키 없음·배열 400, 1900-01-01 허용, 팀 밖·게스트·봇 400 `user_id`, 떠난 사람 삭제 204, 구성원·떠난 담당자·지정 안 된 사람 403, 로그에 날짜 없음
- 변이 확인: 1900 하한 제거, 게시 날짜를 축하 날짜로, 채널 사용 가능 여부 무시, 떠난 사람 편집 막기, 2월 29일 거절 → 모두 테스트 실패(컴파일되는 변이로 확인)
- `go vet ./...` 0, `go test ./...`(DB) ok

### T013 CSV 읽기·검사(순수 함수)

- RED: `csvUser`·`planCelebrationImport` 없음(컴파일 실패)
- GREEN: `server/celebration_csv.go`의 `planCelebrationImport(text, lookup, existing)`. BOM 제거, 영어·한국어 머리글(순서·대소문자·공백 무시), `encoding/csv`로 읽고 줄 번호는 `FieldPos`로 센다. 사람 찾기는 사용자 이름·이메일 묶음 한 번(`csvLookup`). 빈 칸은 저장된 값을 그대로 둔다. 반영할 변경은 추가·변경된 사람만 담는다
- 이유 순서: `user_not_found` → `not_member` → `duplicate` → `empty` → `bad_birthday` → `bad_hire_date`. 같은 사람이 두 번째로 나오면 앞 줄이 틀렸어도 `duplicate`다. 생일·입사일 검사는 T012의 `validBirthday`·`validHireDate`를 같이 쓴다
- 결정: 모르는 열과 같은 열이 두 번 있는 머리글은 `errCSVHeader`다(열 이름 오타를 조용히 무시하지 않으려고). 따옴표가 깨진 줄처럼 CSV로 읽을 수 없는 파일도 `errCSVHeader`로 돌려준다. 계약에 다른 형식 오류 코드가 없어서다
- 테스트(`server/celebration_csv_test.go`): 영어·한국어 머리글, BOM, 열 순서·대소문자·공백, CRLF, 마지막 줄바꿈 없음, 따옴표, 머리글 오류(빈 파일·사용자 열 없음·날짜 열 없음·모르는 열·같은 열 두 번·깨진 따옴표), 날짜 열 하나만, `@` 붙은 사용자 이름·대소문자 섞인 이메일·앞뒤 공백, 한 자리 월·일, 2월 29일, 틀린 줄 12종(없는 사람·멤버 아님·게스트·연도 붙은 생일·2월 30일·1899년·없는 입사일·중복 3종·빈 이름·따옴표 안 쉼표), `empty`, 추가 1·변경 1·그대로 2와 빈 칸 유지, 5,000줄 읽음·5,001줄 `csv_too_large`, 조회 실패는 오류이고 날짜를 담지 않음(SC-004), 조회는 한 번
- 변이 확인: 중복 검사 제거, 빈 칸이 값을 지움, 줄 제한 하나 어긋남, `@`로 시작하는 이름을 이메일로, 생일 날짜 검사 제거, 같은 열 두 번 허용 → 모두 테스트 실패
- `go vet ./...` 0, `go test ./server ./server/i18n` ok

### T014 CSV 등록 API

- RED: 저장소 `CelebrationCSVUsers`·`SaveCelebrationProfiles` 없음(컴파일 실패), API 테스트 4개 실패(경로 없음)
- GREEN:
  - `server/sqlstore/celebration_store.go`: `CelebrationCSVUsers`(사용자 이름·이메일을 소문자로 한 번에 찾고, 축하 대상 멤버인지 `CelebrationPeople`과 같은 규칙으로 표시), `SaveCelebrationProfiles`(한 트랜잭션)
  - `server/celebration_api.go`: `POST /celebrations/import`. 본문 2 MiB 제한(`http.MaxBytesReader`, 넘으면 `csv_too_large`), `csv` 없으면 400, `apply` 없으면 미리보기, 반영은 맞는 줄만 팀·저장한 사람·시각을 채워 한 번에 저장
  - 오류 ID `rr.celebrations.csv_header`·`rr.celebrations.csv_too_large`와 서버 문구(ko·en). 기존 테스트 `TestRecognitionErrorIDsAllTranslate`의 개수를 20 → 22로 고쳤다
- 테스트(실제 DB): 사용자 이름·이메일 대소문자 무시, 떠난 사람·게스트·봇·비활성·다른 팀은 `Member: false`, 빈 입력은 쿼리 없음, 묶음 저장과 실패 시 전부 되돌림(1899년 CHECK)
- 테스트(API): 추가 3·변경 1·틀린 2 미리보기는 저장 0건, `apply: true`는 맞는 4명만 한 번에 저장(빈 칸이 기존 입사일 유지, US2-6), 저장 실패는 500이고 아무것도 바뀌지 않음, 머리글 오류·5,001줄·2 MiB 초과·`csv` 없음·문자열 아님, `apply` 기본 미리보기, 구성원·떠난 담당자·지정 안 된 사람 403
- 변이 확인: 미리보기도 저장, 본문 제한 제거, 팀 ID 안 채움 → 모두 테스트 실패
- SC-005 참고: 실제 DB에서 100명 CSV의 사람 찾기와 저장이 약 37 ms(`TestCelebrationImportOfAHundredPeople`, 로컬 테스트 DB 컨테이너)
- `go vet ./...` 0, `go test ./...`(DB) ok

### T015 웹앱 타입·클라이언트, 축하 탭 노출, 인사 담당자 고르기

- RED: 탭 노출 테스트 3개 실패(`adminTabs`·`shownTab` 없음, `?tab=celebrations`를 설정 탭으로 읽음), 담당자 테스트는 `./celebration_fields` 모듈 없음과 5개 실패
- GREEN:
  - `webapp/src/types/recognition.ts`: `celebration_managers`·`can_manage_celebrations`·`celebration_manager_ids`(모두 선택 필드), 축하 탭·저장·CSV 응답 타입
  - `webapp/src/client/api.ts`: `getCelebrations`, `saveCelebrationDates`(204면 `undefined`), `importCelebrations`
  - `tabs.ts`: `adminTabs(canManageCelebrations)`, `shownTab`(볼 수 없는 탭이면 설정 탭), `readTab`이 `celebrations`를 읽는다. `admin_view.tsx`는 받은 탭 목록을 그리고 화살표 키도 그 목록을 따른다. `index.tsx`는 `can_manage_celebrations`로 탭을 정한다. 축하 탭 내용은 T016에서 넣는다
  - `celebration_fields.tsx`: `ManagersFields`(fieldset·legend, 라벨 붙은 `Combobox`, 이름과 `@username`, 떠난 사람 표시, 글자 "제거" 단추와 이름 넣은 `aria-label`, 20명이면 검색 칸을 막고 이유를 보임, 서버 오류), `ManagersValue`(구성원은 이름만)
  - `settings_tab.tsx`: 저장된 담당자 이름을 `Client4.getProfilesByIds`로 한 번에 불러오고, 검색은 `Client4.autocompleteUsers(text, 팀, '')`. 고른 사람·게스트·봇을 후보에서 뺀다. 응답에 `celebration_managers`가 없으면 칸을 숨기고 PUT에서 뺀다. 서버 오류 칸 `celebration_manager_ids`는 칸 아래에 보이고 검색 칸으로 초점을 옮긴다
  - 스타일: `RecognitionAdmin__people`·`__person`·`__personName`·`__personNote`·`__textButton`(기존 값만 사용). 문구 `rr.admin.tab.celebrations`, `rr.settings.managers.*` 8개(ko·en)
- 테스트: 세 번째 탭과 패널, 영어 이름, 권한 없으면 두 탭과 설정 탭으로 대체, `readTab`; 담당자 칸 표시(라벨·목록·떠남·제거 단추·도움말), 20명 막기와 이유, 빈 목록과 오류, 구성원 이름 목록, 영어; 설정 탭에서 이름 불러오기, 검색 후보에서 고른 사람·게스트·봇 제외, 추가·제거 뒤 PUT 본문, 서버 거절 오류, 구성원은 검색 칸 없음, 예전 서버는 칸 없음·이름 요청 없음·PUT에서 뺌
- 변이 확인: 게스트를 후보에 남김, 예전 서버에도 담당자 목록을 보냄 → 모두 테스트 실패
- `npx jest` 249개 통과, `npx jest src/styles` 통과, `npx tsc --noEmit` 0, `npx eslint`(변경 폴더) 0
- 브라우저 확인은 T029에서 한다(아직 하지 않음)

### T016 축하 탭 화면과 한 사람 편집 모달

- RED: `celebration_modal.test.tsx`·`celebrations_tab.test.tsx` 모두 모듈 없음으로 실패. 이후 모달 테스트 1개(저장 중 문구를 "저장하는 중…"으로 잘못 기대)를 기존 문구 "저장 중…"으로 고침. 탭 테스트 1개(취소 뒤 초점)는 상태 반영 전에 초점을 옮겨 실패 → 그림이 바뀐 뒤 effect에서 초점을 옮기도록 고침
- GREEN:
  - `celebration_modal.tsx`: 제목 "{이름} 님의 축하 정보", 생일은 fieldset·legend와 월·일 선택 칸(라벨 있음, 달마다 날 수, 2월 29일), 입사일은 `type="date"`·`min="1900-01-01"`, 칸마다 "비우기"(이름 넣은 `aria-label`). 보내기 전 검사 `checkDraft`(월·일 한쪽만, 그 달에 없는 날, 형식·실제 날짜·1900년 이전) → 칸 옆 문구와 첫 오류 칸 초점. 달을 바꿔 그 날이 없으면 일을 비운다. 저장 중에는 저장 단추를 막는다
  - `celebrations_tab.tsx`: 다가오는 축하(게시일과 요일, 🎂·🎉는 `aria-hidden`, 토·일 축하는 "이번 토요일 생일", 본인 설정으로 빠지면 흐린 글씨와 이유, 7일 안에 없을 때 문구, `paused` 안내), 등록 인원 줄, 이름·사용자 이름 찾기(브라우저 안), 이름순 표(`th scope="col"`, 빈 값은 "—"와 화면 낭독기용 "등록 안 됨", 이름 넣은 편집 단추), 떠난 사람은 접힌 `details`에 수와 함께, 삭제는 줄 안 확인(초점은 "취소", Esc로 닫힘, 취소하면 그 줄 삭제 단추로 초점), 결과는 `aria-live="polite"`, 삭제 실패는 `role="status"`
  - 이름은 `Client4.getProfilesByIds`를 100명씩 나눠 부른다. 이미 받은 이름은 다시 부르지 않는다
  - `index.tsx`: `can_manage_celebrations`일 때 `celebrationsPanel`로 연결. `settings_tab.tsx`의 `displayName`을 내보내 같이 쓴다
  - 스타일: `RecognitionAdmin__upcoming*`·`__celebrationsMembers`·`__toolbar`·`__table*`·`__left*`·`__confirm`·`__dateRow`·`__paused`(기존 값과 토큰만), 모달의 `select:focus-visible`. 문구 `rr.celebrations.modal.*` 12개, `rr.celebrations.*` 35개(ko·en)
- 테스트 35개: 모달 13개(라벨·월 12개·달마다 날 수·오류 연결·저장 오류 alert·저장 중·영어·달 바꾸기·비우기·보내기 전 검사·맞는 값 저장·`draftOf`/`datesOf`·`daysIn`·`checkDraft`), 탭 22개(다가오는 축하·빠지는 사람·빈 목록·`paused` 둘·등록 인원·표와 "—"·찾기·이름순과 모르는 이름은 끝·떠난 사람·삭제 확인·알림·영어, 불러오기와 이름, 100명씩 나눠 부르기, 저장 뒤 다시 읽기와 알림, 서버 거절 칸 표시와 초점, 저장 실패 alert, 보내기 전 오류 초점, 삭제 확인 뒤 저장·다시 읽기·초점, 취소·Esc, 삭제 실패 알림, 불러오기 실패와 다시 시도)
- 변이 확인 9개: 이름 나눠 부르기 1000명, 주말 앞당김 무시, 빠짐 표시 제거, 모르는 이름 앞으로, 사용자 이름 찾기 제거, 그 달에 없는 날 허용, 1900년 이전 허용, 달 바꿔도 일 유지, 서버 거절 칸 무시 → 모두 테스트 실패
- `npx jest` 284개 통과(32개 묶음, 스타일 규칙 포함), `npx tsc --noEmit` 0, `npx eslint src` 오류 0(경고 14개는 원본 소유 파일의 기존 경고)
- CSV 단추와 모달은 T017에서 넣는다. 브라우저 확인은 T029에서 한다(아직 하지 않음)

### T017 CSV 모달

- RED: `celebration_import.test.tsx`는 모듈 없음으로 실패. 탭의 CSV 단추·반영 흐름 테스트 2개는 단추가 없어 실패
- GREEN:
  - `celebration_import.tsx`: 머리글 안내(영어·한국어)와 형식 안내, 라벨 붙은 파일 선택(`accept=".csv,text/csv"`, 입력은 화면에서 숨기고 라벨에 초점 표시), 고르면 바로 `FileReader`로 읽어 미리보기 요청, 요청 중 "확인하는 중…"과 반영 단추 막기, 추가·변경·그대로 수, 틀린 줄(줄 번호, 값, 이유 문구 6종) 목록, "맞는 N명 반영"(N = 추가 + 변경, 0이면 막음), 반영은 같은 내용을 `apply: true`로 보냄. 1 MiB가 넘는 파일은 보내지 않고 이유를 보임. 서버가 거절한 이유(`csv_header`·`csv_too_large`)는 서버 문구로, 그 밖은 일반 문구로 `role="alert"`. 마지막에 고른 파일의 답만 반영한다. 미리보기 영역은 `aria-live="polite"`
  - `celebrations_tab.tsx`: 찾기 칸 옆 "CSV로 등록" 단추. 열 때마다 새 대화상자(빈 상태)로 시작하고, 반영 뒤 "N명을 반영했어요."를 `aria-live`로 알리고 목록을 다시 읽는다. 닫히면 연 단추로 초점을 돌린다
  - 스타일 `RecognitionAdmin__fileRow`·`__fileInput`·`__fileName`·`__importPreview`·`__importErrors`(최대 높이와 스크롤). 문구 `rr.celebrations.import.*` 21개(ko·en)
- 테스트 12개: 안내·파일 라벨·처음엔 반영 막힘, 고르면 미리보기 요청과 확인 중 표시·수·틀린 줄·반영 단추, 이유 6종, 맞는 줄 0이면 막힘, 반영 요청과 반영 수, 반영 실패는 열린 채 alert, 1 MiB 초과는 보내지 않음, 서버 거절 이유, 새 파일의 답만 반영, 영어; 탭에서 단추 위치, 반영 뒤 알림·다시 읽기·닫힘
- 변이 확인 6개: 크기 검사 제거, 오래된 답 반영, 0명이어도 반영 허용, 그대로인 사람도 셈, 반영을 미리보기로 보냄, 반영 뒤 다시 읽지 않음 → 모두 테스트 실패
- `npx jest` 296개 통과(33개 묶음, 스타일 규칙 포함), `npx tsc --noEmit` 0, `npx eslint src` 오류 0(경고 14개는 원본 소유 파일의 기존 경고)
- 브라우저 확인(실제 파일 선택 창, 키보드 초점)은 T029에서 한다(아직 하지 않음)

### T018 축하하기 API

- RED: `server/celebration_cheer_test.go` 8개 테스트가 경로 없음(404)과 빈 응답으로 실패
- GREEN:
  - `server/celebration_api.go`: `POST /celebrations/cheer`. 순서: 본문(`post_id` 없음·JSON 아님 400 `rr.request.invalid`) → 게시물이 없거나 `custom_rr_celebration`이 아니거나 지워짐, 채널 없음 404 `rr.not_found` → 채널 팀의 활성 멤버가 아니거나 게스트·봇·비활성 403 `rr.celebrations.cannot_cheer`(`activeCelebrationMember` 재사용) → 축하받는 본인 400 `rr.celebrations.own_card` → 앞뒤 공백을 지운 메시지가 1~200자(문자 수)가 아니면 400 `rr.celebrations.message`(field `message`) → 보관된 채널, 멤버인데 글쓰기 권한 없음, 비공개 채널 비멤버, 공개 채널 넣기 실패는 403 `rr.celebrations.cannot_post` → 누른 사람 이름으로 `RootId`=카드인 댓글을 만들고 `{"post_id"}` 200
  - 공개 채널 비멤버는 `AddChannelMember`로 넣는다(칭찬 보내기와 같은 규칙). 멤버 여부는 기존 `isChannelMember` 재사용(파일 변경 없음)
  - 오류 ID 5개(`rr.not_found`, `rr.celebrations.cannot_cheer`·`own_card`·`message`·`cannot_post`)와 서버 문구(ko·en). `TestRecognitionErrorIDsAllTranslate`의 개수를 22 → 27로 바꿈
  - 로그에는 게시물·사용자 ID와 오류만 남기고 메시지·날짜는 남기지 않는다(SC-004)
- 테스트 8개(하위 4개 포함): 멤버 댓글(`UserId`·`ChannelId`·`RootId`·공백 지움, 채널에 넣지 않음), 공개 채널 비멤버 넣고 성공, 넣기 실패·비공개 비멤버(넣기 시도 없음)·권한 없는 멤버·보관 채널 403, 게스트·다른 팀·떠난 사람·봇 403, 본인 400, 빈 값·공백·201자 400과 200자 성공, 칭찬 카드·일반 게시물·없는 게시물 404, 본문 없음 400
- 변이 확인 11개(컴파일되지 않은 2개는 컴파일되는 형태로 다시 실행): 본인 검사, 팀 멤버 검사, 글쓰기 권한, 비공개 채널 넣기, 201자 허용, 게시물 종류, 공백 지우기, 보관 채널, `RootId` → 모두 테스트 실패
- `go vet ./...` 0, `go test ./...`(시험 DB) ok, `make check-style` 0 issues
- 테스트는 `celebration_api_test.go` 대신 새 파일 `celebration_cheer_test.go`에 두었다(축하 탭 테스트와 분리)

### T019 축하하기 단추와 모달

- RED: 카드 테스트 3개 실패(단추·본인 안내 없음), `cheer_modal.test.tsx`는 모듈 없음, 등록 테스트 2개 실패(단추로 모달을 열 수 없음, 본인 안내 없음)
- GREEN:
  - `celebration_card.tsx`: `viewer`(지금 보는 사람 ID·게스트 여부)와 `onCheer`. 축하받는 본인에게는 단추 대신 "댓글로 인사해 보세요", 게스트와 아직 모르는 사람에게는 단추 없음, 그 밖에는 "축하하기" `button`. 축하한 사람 수는 그대로(0이면 없음)
  - `cheer_modal.tsx`: 제목 "@이름 님에게 축하 한마디", 라벨 붙은 한 줄 `input`(`maxLength=200`), 글자 수 "n/200"(이모지 1자), 빈 메시지는 보내지 않고 칸 아래 안내·`aria-invalid`·초점, 앞뒤 공백을 지워 보냄, 보내는 중 "보내는 중…"과 막힌 단추(두 번 보내지 않음), 서버 오류 ID별 문구 5종과 그 밖의 실패 문구를 `role="alert"`로 보이고 닫지 않음, 성공하면 닫음
  - `register.tsx`: 현재 사용자로 `viewer`를 만들고(역할에 `system_guest`면 게스트), 단추를 누르면 매번 새 모달을 열어 `client.cheerCelebration(post.id, message)`를 부른다. 닫히면 연 단추로 초점을 돌린다. `client/api.ts`에 `cheerCelebration` 추가
  - 스타일: `CelebrationCard__cheer`(칭찬 카드 함께 칭찬 단추와 같은 알약 모양 값), `__own`, `CheerModal__*`. 문구 `rr.celebrate.card.cheer`·`own`, `rr.celebrate.cheer.*` 13개(ko·en)
  - `recognition_card.test.tsx`: 등록 경로가 모달을 불러오게 되어 호스트 제공 `react-bootstrap`의 가상 mock 한 줄을 더함(테스트만 변경)
- 테스트 15개 추가: 카드 4개(동료에게 단추와 수, 본인 안내, 게스트·모르는 사람 단추 없음, 누르면 `onCheer`), 모달 5개(제목·라벨·제한·영어, 글자 수, 빈 메시지, 공백 지움·보내는 중·한 번만·닫힘, 오류 6종과 네트워크 실패), 등록 3개(보내기와 닫힘, 본인, 게스트) 외 기존 유지
- 변이 확인 8개: 게스트에게 단추, 본인 판별 제거, 빈 메시지 허용, 공백 그대로 보냄, 성공해도 닫지 않음, 오류 문구 대응 제거, 보내는 중 단추 허용, 게스트 판별 → 모두 테스트 실패
- `npx jest` 308개 통과(34개 묶음, 스타일 규칙 포함), `npx tsc --noEmit` 0, `npx eslint src` 오류 0
- 브라우저 확인(채널의 카드에서 모달·댓글·수 증가)은 T029에서 한다(아직 하지 않음)

### T020 본인 정보 API

- RED: `server/celebration_api_test.go`에 더한 4개 테스트가 경로 없음으로 실패
- GREEN: `server/celebration_api.go`에 `GET /celebrations/me?team_id=`. `team_id` 없음 400 `rr.request.invalid`, 팀 멤버(`recognitionAccessFor`)가 아니면 403 `rr.forbidden`, 그 팀의 요청한 사람 본인 줄만 읽어 `{"birthday", "hire_date"}`만 돌려준다(누가 언제 바꿨는지는 빼고, 없으면 둘 다 `null`). 요청에 다른 사람 ID를 넣을 길이 없다(SC-004)
- 테스트 4개: 본인 값만·바꾼 사람 정보 없음·다른 사람은 자기 값, 정보 없으면 null, 다른 팀 값이 섞이지 않음, 팀 밖·떠난 사람 403과 `team_id` 없음 400
- 변이 확인: 권한 검사 제거, 바꾼 사람 정보까지 돌려줌 → 테스트 실패. 팀을 바꿔 읽는 변이는 컴파일되는 형태를 만들지 못해 실행하지 않음(팀 구분은 저장소 조회의 `team_id` 조건이고 저장소 테스트가 다룬다)
- `go vet ./...` 0, `go test ./...`(시험 DB) ok, `golangci-lint` 0 issues

### T021 설정 창 칸

- RED: `celebration_dates.test.tsx` 모듈 없음, 등록 테스트 1개 실패(축하 섹션 없음)
- GREEN:
  - `notifications/kinds.ts`: `SettingChoice`(이름·제목·도움말·기본값)와 `CELEBRATION_CHOICES` — `celebrate_birthday`(기본 `off`), `celebrate_anniversary`(기본 `on`). 이름과 범주 `pp_com.okrbest.badges`는 서버 조회(`sqlstore/celebration_store.go`)와 같다
  - `notifications/register.ts`: `registerNotificationSettings`가 다섯 번째 인자로 더할 섹션(선택 칸·사용자 정의 섹션)을 받는다. 알림 종류는 지금처럼 `notify_<종류>`·기본 `on`, 그 뒤에 축하 섹션 둘과 "등록된 날짜". 섹션이 하나도 없으면 등록하지 않는 규칙은 유지. 원본 소유 `webapp/src/index.tsx`는 바꾸지 않았다(같은 함수를 그대로 부름)
  - `notifications/celebration_dates.tsx`: 호스트의 닫힌 섹션 모양(`section-min`)으로 제목을 직접 그림(호스트가 사용자 정의 섹션의 제목은 그리지 않음). 지금 팀으로 `GET /celebrations/me`, 생일 "3월 14일"·입사일 "2023년 5월 2일"(`Intl`, 사용자 언어), 한쪽만 있으면 "등록되지 않음", 둘 다 없으면 "아직 등록되지 않았어요.", 끝에 문의 안내, 불러오는 중·실패(팀 없음 포함) 안내, `aria-live="polite"`. 플러그인 문구를 쓰도록 `IntlProviderWrapper`로 감쌈
  - `types/mattermost-webapp/index.d.ts`: 사용자 정의 섹션 형식, `client/api.ts`: `getMyCelebrations`. 문구 `rr.notify.celebrate.*` 12개(ko·en)
- 테스트 7개 추가: 섹션 순서·축하 칸의 이름·기본값·도움말·사용자 정의 섹션, 기존 알림 섹션 그대로, 날짜 표시(ko·en), 한쪽 없음·둘 다 없음, 실패·불러오는 중, 지금 팀으로 요청, 실패·팀 없음
- 변이 확인 6개: 생일 기본 켜짐, 날짜 섹션 빠짐, 섹션 기본값 무시, 한쪽만 있을 때 없음 처리, 팀 없음 검사 제거, 실패 처리 제거 → 모두 테스트 실패
- `npx jest` 315개 통과(35개 묶음), `npx tsc --noEmit` 0, `npx eslint src` 오류 0(import 순서 1건 고침)
- 호스트 설정 창에서의 실제 모습·저장은 T029 브라우저 확인에서 본다(아직 하지 않음)

### T022 설정 API의 축하 설정

- RED: `server/recognition_api_test.go`에 더한 4개 테스트가 `celebrations` 필드 없음(GET에 없음, 잘못 보내도 200)으로 실패
- GREEN: `server/recognition_api.go`의 응답에 `celebrations{enabled, anniversary_years}`, 요청에 `celebrations`(nil이면 유지). 보내면 두 필드가 다 있어야 하고 `anniversary_years`는 `default`·`every`만, 어기면 400 `rr.request.invalid`(field `celebrations`). 저장은 기존 주간 설정 묶음(`WeeklySettings.CelebrationsEnabled`·`AnniversaryYears`)과 같은 경로라 팀 관리자만 바꾼다
- 테스트 4개: 기본 `{true, "default"}`와 끄고 `every` 저장 뒤 GET·다시 켬, `celebrations`만 보내면 감사 타임·개인 요약·리더 독려·담당자 유지와 새 필드 없는 PUT·`null`이 값 유지(US5-4), 잘못된 값 6종 400·저장 안 됨, 구성원·인사 담당자 403
- US5-3(꺼진 채 9시가 지난 뒤 그날 다시 켜면 다음 사이클에 게시)은 T011의 `server/celebration_job_test.go` `TestCelebrationTurnedOnAgainTheSameDay`가 이미 확인한다. 같은 내용을 `server/celebration_test.go`에 다시 쓰지 않았다
- 변이 확인 7개: 연차 값 검사 제거, enabled 검사 제거, 변경으로 치지 않음, field 빠짐, 연차 저장 안 함, 켬/끔 저장 안 함, 응답의 연차 고정 → 모두 테스트 실패
- `go vet ./...` 0, `go test ./...`(시험 DB) ok, `golangci-lint` 0 issues

### T023 설정 탭의 축하 묶음

- RED: `webapp/src/components/recognition_admin/settings_tab.test.tsx`에 더한 9개 중 7개 실패(묶음 없음). 구 서버 경우 2개는 묶음이 없으니 처음부터 통과
- GREEN:
  - `types/recognition.ts`: `AnniversaryYears`·`CelebrationsSetting`, 응답·저장 요청의 `celebrations`(선택)
  - `celebration_fields.tsx`: `CelebrationsFields` — "생일·입사기념일 축하" `fieldset`, 감싼 `label`의 체크박스(`aria-describedby`로 도움말), 도움말, 안쪽 `fieldset`·`legend` "축하할 입사 연차"의 라디오 둘(같은 `name`). `CelebrationsValue` — 구성원에게 "켜짐 (1·3·5·10주년, 그 뒤 5년마다)"·"켜짐 (매년)"·"꺼짐"
  - `settings_tab.tsx`: 리더 독려 아래, 인사 담당자 위에 둔다(contracts/ui.md §1). 켬/끔이나 연차가 저장값과 다르면 저장 가능, 되돌리면 다시 막힘. 응답에 `celebrations`가 없으면(예전 서버) 묶음·읽기 줄을 보이지 않고 PUT에서 뺀다. 저장 뒤 응답 값으로 맞춘다
  - 문구 `rr.settings.celebrations.*` 9개(ko·en). 새 스타일 없음(기존 `__field`·`__check`·`__timeLabel`)
- 테스트 9개: 폼 5개(구조·순서·도움말 연결, 고른 값 표시, 구성원 읽기 줄 3가지, 필드 없으면 없음, 영어), 탭 4개(끄고 매년으로 저장, 연차만 바꿔도 저장 가능·되돌리면 막힘, 예전 서버는 없음·PUT에서 뺌, 구성원은 조작 없음)
- 변이 확인 8개: 연차를 변경으로 치지 않음, PUT에서 뺌, 예전 서버에도 보냄, 구성원 줄 빠짐, 라디오가 값을 바꾸지 않음, 구성원 연차 문구 틀림, 도움말 연결 빠짐, 라디오 표시 안 함 → 모두 테스트 실패(처음에 컴파일되지 않은 2개는 컴파일되는 형태로 다시 돌림)
- `npx jest` 324개 통과(35개 묶음, 스타일 규칙 포함), `npx tsc --noEmit` 0, `npx eslint src` 오류 0(경고 14개는 원본 소유 파일의 기존 경고)
- 실제 설정 탭 모습·저장은 T029 브라우저 확인에서 본다(아직 하지 않음)

### T024 기존 동작 확인

- 성격: 기존 동작을 고정하는 테스트라 처음부터 통과한다. 대신 각 테스트가 변화를 잡는지 변형으로 확인했다. 모자란 곳은 없어 제품 코드는 바꾸지 않았다
- 구조 확인: `server/recognition_send*.go`·`recognition_card*.go`·`recognition_panel*.go`·`weekly_*.go`·`leader_nudge.go`·`notification_gate.go`에는 축하 코드 참조가 없다(`grep -i celebrat`). 칭찬 수·감사 타임·주간 요약·리더 독려는 `rr_recognitions` 계열 표와 호스트 멤버 표만 읽고, 축하는 `rr_celebration_*` 표와 일반 게시물을 쓴다. 칭찬 보내기는 예약 일과 다른 실행 경로(HTTP·대화창)라 축하 일 실패가 닿지 않는다
- `server/sqlstore/celebration_isolation_test.go` `TestCelebrationsLeaveRecognitionCountsAlone`(시험 DB): 칭찬 하나로 감사 타임 통계, 주간 요약 대상·내용, 리더 독려 대상, 받은 칭찬·전체 목록을 잰 뒤 두 사람의 생일·입사일, 게시된 축하 카드 기록 둘, 실패한 기록 하나를 더해도 모두 같다. 변형 확인: 칭찬 하나를 더하면 실패
- `server/celebration_job_test.go` `TestCelebrationFailureLeavesTheOtherJobsAlone`: 등록된 일 목록 그대로, 축하 읽기가 실패하는 동안 금요일 감사 타임 게시와 월요일 주간 요약 DM이 나가고 축하 일은 끝나지 않은 채 남는다. 회복 뒤 다음 사이클에 카드가 올라가고 요약은 두 번 가지 않는다. 변이 확인: 실행기의 복구를 없애고 실패 시 panic → 테스트 실패
- 축하 카드 댓글: 축하하기는 카드에 일반 댓글(`RootId`)을 달 뿐이고 칭찬 표에 쓰지 않는다(T018). 위 DB 테스트의 측정값은 게시물 표를 읽지 않는다
- 새 필드 없는 설정 저장: 서버는 T022 `TestPutSettingsCelebrationsKeepsTheOtherSettings`(US5-4), 웹앱은 기존 "an older server ..." 테스트들의 저장 본문 정확 비교가 그대로 통과
- 기존 알림 설정 섹션: T021 `register.test.ts`의 "기존 알림 섹션 그대로" 테스트
- `go vet ./...` 0, `go test -count=1 ./...`(시험 DB) ok, `golangci-lint` 0 issues

### T033 날짜가 축하 탭 밖으로 새지 않음(SC-004)

- 성격: 이미 만든 API·카드가 지키는지 확인하는 테스트라 처음부터 통과한다. 변이로 민감도를 확인했다. 제품 코드는 바꾸지 않았다
- `server/celebration_api_test.go` `TestCelebrationDatesStayInTheirAPIs`: 두 사람(생일 꺼진 축하받는 사람, 요청하는 구성원)의 생일·입사일을 저장한 뒤
  - 설정 GET(구성원·팀 관리자·인사 담당자·다른 사람)과 설정 PUT 응답, 축하하기 응답과 그 댓글에 날짜 필드(`birthday`·`hire_date`·`month`·`day`)도, 두 사람의 날짜 값도 없다
  - 본인 정보 API에 `user_id`를 붙여 다른 사람을 물어도 요청한 사람 본인 값만 온다
  - 구성원·떠난 담당자·팀 밖·게스트의 축하 탭·한 사람 저장·CSV 요청은 403이고 본문에 날짜가 없으며 아무것도 저장되지 않는다
  - 그동안 남은 오류·경고 로그에 날짜 값이 없다
- `server/celebration_job_test.go` `TestCelebrationCardsCarryNoOtherDates`: 12월 17일 사이클에서 생일을 켜지 않은 두 사람의 생일 카드는 없고, 올라간 카드의 props는 `from_plugin`·`rr_celebration_user_id`·`rr_celebration_kind`·`rr_celebration_date`(올해 축하일)·연차 카드의 `rr_celebration_years`뿐이며, 본문·props에 입사일·생일 원값과 다른 사람의 이름·날짜가 없다
- 변이 확인 4개: 본인 정보가 `user_id`를 따름, 생일 꺼짐 무시, 카드에 props 하나 더, 축하 탭 권한 검사 제거 → 모두 테스트 실패
- `go vet ./...` 0, `go test ./...`(시험 DB) ok, `golangci-lint` 0 issues

### T025 문구 키 확인

- 웹앱: `webapp/i18n/{ko,en}.json`의 `rr.*` 키는 서로 같다(한쪽에만 있는 키 0). 소스 전체를 훑으면 카탈로그에 없는 `rr.*` 문자열 22개는 모두 서버 오류 ID(응답 `id`와 비교하는 값)이고 메시지 키는 없다
- 기존 검사 `webapp/src/components/recognition_admin/i18n.test.ts`는 관리 화면·메뉴·보내기 대화창만 훑었다. 016이 키를 더한 카드(`recognition_card`·`celebration_card`)와 설정 창 칸(`notifications`)까지 훑도록 넓히고, `t('rr.…')` 도우미 표기도 잡게 했다
  - 변형 확인: `cheer_modal.tsx`·`kinds.ts`·`celebration_dates.tsx`의 키 하나를 카탈로그에 없는 이름으로 바꾸면 각각 실패
- 서버: `server/i18n/{ko,en}.json` 267개 키가 같고, 기존 `server/i18n/catalog_test.go`(같은 키·같은 형식 동사·빈 문구 없음·코드 키와 양방향 일치)가 축하 키 13개를 포함해 통과
- `npx jest` 324개 통과, `go test -count=1 ./server/i18n` ok

### T026 품질 게이트(커밋 `a3ad5da`, 작업 트리 깨끗한 상태)

| 검사 | 기준선(T001) | 지금 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 종료 0 | 종료 0 |
| `make check-style` | 0 issues, 종료 0 | 0 issues, 종료 0 |
| `make test`(시험 DB, `BADGES_TEST_REQUIRE_DB=true`) | Go ok 3개, jest 27 suites / 228 tests | Go ok 3개(server, i18n, sqlstore), jest 35 suites / 324 tests, 종료 0 |
| `make dist` | 종료 0 | 종료 0(`dist/com.okrbest.badges-0.3.0.tar.gz`) |
| `cd webapp && npx jest src/styles` | 26 tests | 26 tests, 종료 0 |

- 기준선 대비 새 실패 0(SC-008). jest는 016 테스트 8개 묶음·96개가 늘었다
- `npx eslint src`의 경고 14개는 원본 소유 파일의 기존 경고이고 오류는 0이다(check-style에 포함)

### T027 독립 코드 리뷰

- 방식: requesting-code-review로 독립 서브에이전트(Opus) 한 번, 범위 `f6eeb9b..487d817`. Review Focus는 plan.md "프로젝트 검토"의 목록에 마이그레이션·시간대·클러스터 동시 실행·원본 파일(`server/api.go`)을 더했다. 리뷰어는 DB 없는 Go 테스트만 직접 돌렸고 웹앱 jest·DB 테스트는 이 문서의 기록을 믿었다. `celebrations_tab.tsx`는 일부만 읽었다고 밝혔다
- 판정: Critical 0, Important 2, Minor 6. "수정 후 병합 가능"
- receiving-code-review로 지적마다 코드와 대조했다. 사용자 결정(2026-12-17): CP949 받기, 모르는 열 무시, 입사일 한 자리 월·일 허용, 축하 수를 `rr_cheered_by`로 세기. 이 넷은 spec·research·contracts·tasks를 먼저 고친 뒤(`b02ded3`) 구현했다(T034~T038)

| 지적 | 판단 | 처리 |
|---|---|---|
| I1 떠난 인사 담당자가 있으면 설정 저장이 400 | 타당. 웹앱은 매번 목록 전체를 보냈고 서버는 비활성 ID를 거부했다. 012 리더 직책은 GET에서 비활성 직책을 빼 같은 문제가 없다 | T034 `c9d03be`: 서버는 이미 지정된 사람 유지 허용, 웹앱은 바뀐 목록만 전송. 계약 §1 보정 |
| I2 CP949 CSV가 머리글 오류 | 타당. `readAsText`가 UTF-8 고정 | T037 `2dd71dd`: UTF-8 결과에 U+FFFD가 있으면 EUC-KR로 다시 읽음. jsdom에 `TextDecoder`가 없어 `FileReader.readAsText(file, 'euc-kr')`를 씀 |
| M1 모르는 열·끝 빈 열로 파일 거부 | 사용자 결정으로 반영 | T036 `df798dc` |
| M2 입사일 한 자리 월·일 | 사용자 결정으로 반영(CSV만, 한 사람 저장은 그대로) | T036 `df798dc` |
| M3 "N명이 축하"가 댓글 수 | 타당. 사용자 결정으로 props 목록 방식 | T038 `4b59258`: 카드 단위 클러스터 잠금 안에서 `rr_cheered_by`에 추가. props만 바꾸면 호스트가 `EditAt`을 바꾸지 않음(호스트 `app/post.go` UpdatePost 확인). 갱신 실패는 경고만 |
| M4 위조 카드에 축하하기 | 타당(칭찬 카드도 같은 구조인 기존 성격) | T035 `68a8ec7`: 봇이 올린 카드가 아니면 404. 웹앱 쪽 대체 렌더링은 칭찬 카드와 같이 하지 않음 |
| M5 다가오는 축하에 이미 올라간 카드가 섞임 | 미반영. 미리보기는 게시와 같은 대상 함수를 쓰는 설계(research R9)이고 잘못 올라가는 카드는 없다. 화면 정확도 개선으로 다음 단계에 넘김 | T031 HANDOFF에 적는다 |
| M6 게시 기록 갱신 실패 시 1시간 뒤 잘못된 경고 | 미반영. 기능 영향 없음, 로그만 부정확 | T031 HANDOFF에 적는다 |

- "Declined to judge" 7줄(차지 후 멈춘 카드 미재게시, CreatePost 타임아웃 중복, 금요일 회차 누락, 읽기 전용 채널 우회, Excel 날짜 자동 변환, MySQL, 축하 탭 세부)은 모두 research·spec의 기존 결정이거나 범위 밖이라는 리뷰어 판단에 동의한다. 축하 탭 세부는 T028에서 본다
- 회귀 테스트(빨강 확인 뒤 수정): `TestPutSettingsKeepsANamedManagerWhoLeft`(400→200), 설정 탭 "saves another setting without sending the unchanged list…", `TestCheerOnlyOnACelebrationCard`의 위조 카드(200→404), `TestCheerAddsThePersonToTheCardOnce`·`TestCheerKeepsTheReplyWhenTheCountCannotBeSaved`(컴파일 실패→통과), 카드 "counts the people who pressed Celebrate…", `TestCSVIgnoresOtherColumns`·`TestCSVReadsOneDigitHireDates`, 가져오기 "reads a file Korean Excel saved as CP949…"
- 변이 확인: 축하 수의 중복 검사 제거, `countCheer` 호출 제거 → 모두 실패

#### 게이트(커밋 `2dd71dd`, 작업 트리 깨끗한 상태)

| 검사 | 결과 |
|---|---|
| `go vet ./server/... ./badgesmodel/...` | 종료 0 |
| `make check-style` | 0 issues, 종료 0 (`golangci-lint`는 `~/go/bin`을 PATH에 넣어 실행) |
| `make test`(시험 DB `badges-test-pg-016`, `BADGES_TEST_REQUIRE_DB=true`) | Go ok 3개(server, i18n, sqlstore — sqlstore는 바뀐 파일이 없어 cached), jest 35 suites / 328 tests, 종료 0 |
| `make dist` | 종료 0 (`dist/com.okrbest.badges-0.3.0.tar.gz`) |
| `cd webapp && npx jest src/styles` | 26 tests, 종료 0 |

- 브라우저에서 확인하지 않았다(설정 탭 저장, 카드의 축하 수 갱신, CP949 파일 올리기). T029에서 본다

### T028 UI 검토(web-design-guidelines)

- UI 스킬: `check-ui-skills.mjs`에서 Cursor용 세 스킬이 `missing`이었다. 사용자가 이번에는 설치하기로 해(2026-12-17) `npx skills add … -a cursor -y -g`로 설치했다. 설치 위치가 Codex와 함께 쓰는 `~/.agents/skills`라 ui-ux-pro-max 개인 사본이 프로젝트 판과 달라졌고(`differs`, 19개 파일), 개인 사본을 프로젝트 `.agents/skills/ui-ux-pro-max`로 맞췄다. 다시 돌린 결과 "nothing missing". Cursor는 새 세션부터 읽는다
- 스킬: 프로젝트 사본 `.claude/skills/web-design-guidelines`(고정 커밋 `434b7f9`의 규칙). frontend-design은 새 화면 설계가 아니라 쓰지 않았고, ui-ux-pro-max 검색은 필요하지 않았다
- 방식: 규칙 대조는 서브에이전트 한 번(코드 읽기만). 결과는 이 세션이 코드와 컴파일 결과로 하나씩 확인했다
- 범위: `celebration_card/`(카드·scss·축하하기 창·등록), `recognition_admin/`의 `celebration_fields`·`celebration_import`·`celebration_modal`·`celebrations_tab`, `settings_tab`·`recognition_admin.scss`·`admin_view`·`index`·`tabs`의 016 변경, `notifications/`의 `celebration_dates`·`kinds`·`register` 016 변경, `webapp/i18n` 축하 키. 공통 컴포넌트(Combobox, Icon, 호스트 Modal)는 판단에 필요한 만큼만 봤다

| 지적 | 판단 | 처리 |
|---|---|---|
| (높음) 모달용 규칙이 `.RecognitionAdmin` 안에 있어 포털 모달에 적용되지 않음(파일 고르기 초점 링 등) | 오판. Sass `&__x`는 최상위 `.RecognitionAdmin__x`로 컴파일된다. 컴파일 결과에서 `.RecognitionAdmin__fileInput:focus-visible + label`, `.RecognitionAdmin__dateRow`, `.RecognitionAdmin__importErrors`가 최상위임을 확인했다 | 반영하지 않음 |
| (보통) 같은 원인으로 날짜 행·가져오기 목록 스타일 빠짐 | 오판(위와 같음) | 반영하지 않음 |
| (보통) 떠난 사람 삭제 확인 `role=group`에 이름 없음 | 타당 | 질문에 id를 주고 `aria-labelledby` 연결 |
| (보통) 인사 담당자 "제거" 뒤 초점이 사라짐 | 타당 | 다음 사람의 제거 단추, 없으면 찾기 칸으로 초점 이동 |
| (낮음) 삭제 중 `disabled`로 초점을 잃고 실패하면 복구 안 됨 | 타당 | `aria-disabled`로 바꾸고 클릭을 무시. 흐린 모양은 scss로 |
| (낮음) 축하하기의 서버 글자 수 오류가 칸에 연결되지 않음 | 타당(`maxLength`가 있어 이모지처럼 서버와 세는 방식이 다를 때만 남) | `aria-invalid`·`aria-describedby` 연결, 칸으로 초점 |
| (낮음) `__textButton`에 비활성 모양 없음 | 타당 | 기존 단추와 같은 `:disabled` 규칙 |
| (낮음) `summary` 초점 링 | 타당 | 공통 `:focus-visible` 목록에 추가 |
| (낮음) 틀린 줄의 긴 값 줄바꿈 | 타당 | `__importErrors`에 `overflow-wrap: anywhere` |
| (낮음) `1 MiB` 줄바꿈 | 타당 | ko·en 문구와 기본 문구에 줄바꿈 없는 공백 |
| (낮음) 20명이 차면 콤보박스 `disabled`로 초점 잃음 | 미반영. 20명은 상한이고 안내 문구가 바로 아래에 보인다 | 기록만 |
| (낮음) 이름을 불러오기 전 사용자 ID 원문 표시 | 미반영. 불러오기 실패 때만 남는 표시 | 기록만 |
| (낮음) CSV 반영 중 submit `disabled`로 초점 잃음 | 미반영. 실패는 `role=alert`로 읽고 모달 초점 가두기가 다음 Tab에서 되찾는다 | 기록만 |
| (낮음) 구성원 목록 가상화 없음, 찾기 결과 수 알림 없음 | 미반영. 팀 규모에서 렌더 부담이 작고, 0명일 때 안내가 있다 | 기록만 |
| (낮음) 영어 sentence case, 곧은 아포스트로피 | 미반영. 기존 키 전체가 같은 규약이라 016만 바꾸지 않는다 | 기록만 |

- 통과(지적 없음): `celebration_card.tsx`·`.scss`(초점 링, reduced-motion, `Intl` 요일), 카드 등록(닫으면 연 단추로 초점), `celebration_modal.tsx`(라벨·legend, 첫 오류 칸 초점), 관리 화면 탭 구조, 설정 창 칸
- 범위 밖: html `color-scheme`·theme-color·viewport·글꼴·skip link·페이지 overscroll(호스트 소관), 네이티브 select 색(호스트 `.form-control`), 입사일 `YYYY-MM-DD` 표기(contracts/ui.md §3)
- 테스트: 삭제 확인 그룹 이름, 삭제 중 `aria-disabled`와 두 번째 클릭 무시, 담당자 제거 뒤 초점(다음 사람 → 찾기 칸), 서버 글자 수 오류의 칸 연결·초점·입력 시 해제. 처음에 jsdom은 `disabled` 단추의 초점을 빼앗지 않아 초점 단언이 통과했으므로, `aria-disabled` 속성 단언으로 바꿔 빨강을 확인했다
- 검사(커밋 `aca728c`): `npx jest` 35 suites / 329 tests(스타일 규칙 포함), `npx tsc --noEmit` 0, `npx eslint src` 오류 0(경고 14개는 원본 소유 파일의 기존 경고)
- 브라우저 확인과 실제 동작은 하지 않았다. T029에서 설정 탭·축하 탭·두 모달·카드·설정 창을 직접 보고 따로 적는다

### T029 로컬 12.2 서버

워크트리 `6c161f7`에서 `make deploy`(로컬 소켓)로 올린 플러그인으로 quickstart 6절을 실행했다. 서버 주소·소켓·계정·토큰은 적지 않는다. 시험 계정 비밀번호는 작업 중 임시 파일에만 두었고 끝난 뒤 지웠다. 브라우저 조작은 Playwright(헤드리스 Chromium, `ko-KR`)로 했다.

| 단계 | 결과 |
|---|---|
| 1 스키마 | `badges_schema_migrations` 최대 9. `rr_celebration_managers`·`rr_celebration_posts`·`rr_celebration_profiles` 표, `rr_team_settings.celebrations_enabled` 기본 `true`·`anniversary_years` 기본 `'default'`(둘 다 NOT NULL) |
| 2 준비 | 시험 팀과 계정 4개(관리자·인사 담당자·구성원 둘), 공개 채널 "칭찬". 015와 같이 로컬 소켓으로 팀 관리자 역할을 줄 수 없어 관리자에게 시스템 관리자 역할을 줬다 |
| 3 팀 관리자 | 설정 탭에서 칭찬 채널·서울 시간대·인사 담당자 지정을 저장("저장했어요"). 축하 묶음은 켜짐과 "1·3·5·10주년, 그 뒤 5년마다"가 기본, 담당자 목록과 도움말 표시. 페이지 오류 0 |
| 3 인사 담당자(SC-005) | 탭이 "설정·회사 가치·축하" 셋으로 보였다. 한 사람 편집 창에서 구성원 생일 12-17 저장. CSV는 CP949로 저장하고 모르는 열(`이름`)과 한 자리 입사일(`2023-1-5`)을 넣은 세 사람 파일로 올렸다. 미리보기 "추가 3명 · 변경 0명 · 그대로 0명", "3명을 반영했어요", 표에 `2023-01-05`. 파일 고르기부터 반영까지 2.3초 |
| 4 구성원(SC-007) | 계정 메뉴 > 설정 > 칭찬에 "내 생일 축하 카드 / 받지 않기"(기본 꺼짐), "내 입사기념일 축하 카드 / 받기", 등록된 날짜(생일 12월 17일, 입사일 등록되지 않음)와 안내. "받기"로 저장하자 닫힌 칸이 바로 "받기", DB `celebrate_birthday = on` |
| 5 게시(SC-001·SC-002) | 10:35(서울) 회차에 인사 담당자의 입사 1주년 카드 하나만 올라갔다. 생일 축하를 켜지 않은 구성원(12-17)과 2주년(기본 규칙 밖) 관리자 카드는 없다. 구성원이 생일 축하를 켠 것은 이 회차 뒤(10:37)라 그날 카드는 없었다(아래 "관찰"). 생일 카드를 보려고 구성원 생일을 12-16으로 고치고 팀을 Pacific/Honolulu(12-16 오후)로 옮기자 다음 회차 10:40에 생일 카드가 올라갔다. 기록은 `anniversary … 2026-12-17 posted`, `birthday … 2026-12-16 posted` 두 줄뿐 |
| 6 축하하기(SC-006) | 채널 밖 구성원이 축하하기를 누르자 채널에 들어가 댓글이 달렸다. 축하 수 1명 → (인사 담당자) 2명 → (같은 구성원 다시) 2명 그대로. 축하하기 한 번은 단추부터 반영까지 3초 안(1.5초 대기 포함). 축하받는 본인에게는 단추 없이 "댓글로 인사해 보세요". 페이지 오류 0 |
| 7 테마 | 밝은 테마와 Onyx에서 축하 탭·한 사람 편집 창·카드·축하하기 창을 봤다. 글자·테두리·단추가 테마 변수를 따르고 읽기 어려운 곳은 없었다 |
| 8 정리 | 시험 사용자 4명과 팀을 로컬 소켓 API로 영구 삭제했다. 사용자·팀·환경설정 행 0. 플러그인 표에 이 팀 행 10개(`rr_team_settings` 1, `rr_celebration_profiles` 4, `rr_celebration_posts` 2, `rr_celebration_managers` 1, `rr_notification_runs` 2)가 남았다. 로컬 DB에 쓰는 일이라 사용자 승인을 받은 뒤 지운다(결과는 이 절 아래에 덧붙인다) |

관찰:

- 그날 회차(9시 뒤 첫 실행)가 끝난 뒤 본인이 생일 축하를 켜면 그날 카드는 올라가지 않는다. 회차 키가 날짜라 같은 날 다시 돌지 않기 때문이다(research R1). spec은 이 경우를 정하지 않았고 9시 게시라는 설계와 맞아 고치지 않는다. 다음 단계로 넘기는 사항에 적는다
- 리뷰 Minor 5가 실제로 보였다. 팀 시간대를 옮긴 뒤 "다가오는 축하"에 이미 올라간 두 카드가 계속 "올라갈 카드"로 보였다. 연도 단위 기록 때문에 다시 게시되지는 않는다
- 헤드리스 환경에 이모지 글꼴과 한글 고정폭 글꼴이 없어 카드·다가오는 축하의 🎂·🎉와 CSV 안내의 한글 머리글 `<code>`가 네모로 그려졌다. 본문 한글은 웹 글꼴로 정상이다. 일반 데스크톱 브라우저에서의 이모지·한글 코드 글꼴은 확인하지 않았다
- 한 사람 편집 창의 입사일은 브라우저 기본 날짜 칸이라 헤드리스 Chromium에서 `01/05/2023`처럼 보였다. 표시 형식은 브라우저·OS 언어를 따른다

미확인: 금요일 묶음(토·일 카드)과 2월 29일·연말연시는 실제 서버에서 기다리지 않았다(서버 테스트 `TestCelebrationCardsAtTheWeekend`, `TestCelebrationDates`로 대신). 모바일 앱의 카드 표시는 보지 않았다.

정리 결과(2026-12-17, 사용자 승인): 이 시험 팀 ID의 행만 한 트랜잭션으로 지웠다(`rr_celebration_posts` 2, `rr_celebration_profiles` 4, `rr_celebration_managers` 1, `rr_notification_runs` 2, `rr_team_settings` 1). 이 팀 ID의 행은 `team_id` 열이 있는 모든 `rr_` 표에서 0이다. 다른 팀의 행은 건드리지 않았다.

### T030 수렴 확인

speckit-converge 절차로 spec의 FR-001~FR-019, SC-001~SC-008, US1~US6 수용 시나리오, Edge Cases, plan 결정(마이그레이션 9, `Daily` 일정, 카드 단위 기록, `server/api.go` 한 줄), constitution 원칙 I~IX를 현재 코드와 대조했다. 결과는 `tasks_appended`다. 차이 하나(partial 1, LOW)를 `tasks.md` Phase 10에 T039로 더했다(`393d325`).

| ID | 유형 | 심각도 | 출처 | 근거 | 남은 일 |
|---|---|---|---|---|---|
| F1 | partial | LOW | FR-006 | `upcomingCelebrations`가 게시 기록을 보지 않아, 올해 이미 올라간 카드(오늘 올라간 카드, 올라간 뒤 날짜를 고친 카드)가 "올라갈 카드"로 보인다. T029에서 실제로 보였고 리뷰 Minor 5와 같다 | T039 |

| 성공 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 9:00부터 10분 안 | 충족 | 실행기 5분 주기와 `Daily{9,0}`(`TestDailyDue`, `TestCelebrationCycleRunsOncePerDay`). 로컬에서 서울 10:35, 하와이 전환 뒤 10:40 회차에 게시 |
| SC-002 대상 100% 일치 | 충족 | `TestCelebrationsFor`·`TestCelebrationDates`·`TestAnniversaryYearCounts`·`TestCelebrationPeopleOf`·`TestCelebrationCardsAtTheWeekend`(켜기·끄기, 연차 두 규칙, 토·일, 2월 29일, 1월 1일, 미래 입사일, 떠난 사람, 게스트·봇). 로컬에서 켜지 않은 생일·2주년 제외 확인 |
| SC-003 중복 0 | 충족 | `TestCelebrationOverlappingCyclesPostOnce`, `TestCelebrationWeekendCardsAreNotPostedAgain`, `TestCelebrationNotPostedAgainAfterADateChange`, 실제 DB `TestCelebrationPostClaimRace` |
| SC-004 켜지 않은 생일 노출 0 | 충족 | T033 `TestCelebrationDatesStayInTheirAPIs`·`TestCelebrationCardsCarryNoOtherDates`, `TestCelebrationAPILogsNoDates` |
| SC-005 100명 CSV 2분 안 | 충족 | 실제 DB `TestCelebrationImportOfAHundredPeople`, 로컬 브라우저 3명 CP949 파일 미리보기~반영 2.3초. 100명 파일을 브라우저로 올리지는 않았다 |
| SC-006 축하하기 30초 안 | 충족 | 로컬 브라우저 세 번 모두 3초 안(1.5초 대기 포함) |
| SC-007 설정 창 1분 안 | 충족 | 로컬 브라우저에서 날짜 확인 뒤 "받기" 저장, DB `celebrate_birthday=on` |
| SC-008 새 실패 0 | 충족 | T027 게이트(`2dd71dd`)와 T028 웹앱 검사(`aca728c`). T039 뒤 게이트를 다시 돌린다 |

차이로 보지 않은 것(T031에서 HANDOFF에 넘김): 그날 회차 뒤 본인이 생일 축하를 켜면 그날 카드가 없는 동작(spec이 정하지 않았고 9시 게시 설계와 맞음), 리뷰 Minor 6(게시 기록 갱신 실패 때 1시간 뒤 잘못된 경고, 로그만 영향).

### T039 다가오는 축하에서 이미 올라간 카드 빼기(수렴 F1)

- 방식: test-driven-development. 축하 탭은 그해 게시 기록(올라갔거나 올리는 중)이 있는 카드를 "다가오는 축하"에 넣지 않는다. 7일 범위가 해를 넘을 수 있어 올해와 다음 해 기록을 읽는다. 저장소에 `CelebrationPostKeysFor(teamID, fromYear, toYear)`를 더했다. 계약 §2와 research R9에 규칙을 적었다
- RED: `TestCelebrationTabLeavesOutCardsAlreadyPosted`가 올라간 두 카드를 목록에 남긴 채 실패, `TestCelebrationPostKeysFor`(실제 DB)는 메서드가 없어 컴파일 실패
- GREEN: 오늘 올라간 기념일, 금요일에 미리 올라간 토요일 생일은 빠지고, 지난해 기록과 다른 팀 기록은 영향이 없다. 12월 28일부터의 주에서 2027년 기록이 있는 카드가 빠진다
- 변이 확인 2개: 읽는 연도를 올해로만 줄임, 거르기를 끔 → 모두 실패
- 게이트(커밋 `ed2a311`, 작업 트리 깨끗한 상태): `go vet` 0, `make check-style` 0 issues, `make test`(시험 DB) Go ok 3개(sqlstore 포함, 캐시 아님)·jest 35 suites / 329 tests, `make dist` 0, `npx jest src/styles` 26 tests. 기준선 대비 새 실패 0(SC-008)
- 수렴 재확인: F1 말고 다른 차이가 없었으므로 남은 차이는 없다(converged). 로컬 서버에 다시 올려 화면을 보지는 않았다

### T031 문서 갱신

- 분류: 기존 작업 재개(문서만 변경). 코드·계약·데이터는 바꾸지 않았다
- `spec-docs/recognition/HANDOFF.md`: 머리말을 2단계 완료(016 PR 반영 대기, 015는 PR #18로 반영됨)와 다음 3단계로 고침, 4-2절 016 행을 완료로 채움, "016을 마친 뒤 남기는 사항(2단계 마무리)" 절 추가(축하 정보 저장, 권한, 카드와 게시 기록, 축하 수, 세는 규칙, 알려진 동작, 로컬 시험 흔적, 미룬 작은 개선, 미검증)
- `spec-docs/recognition/03-roadmap.md`: 2단계 016을 완료(PR 반영 대기)로 표시
- `spec-docs/recognition/02-design.md` 5.8: 인사 담당자 입력과 CSV, 본인 동의(생일 기본 꺼짐), 팀 시각 9시와 금요일 주말분 게시, 축하 수, 팀 연차 선택("기본"·"매년")으로 고침. 보너스 포인트 줄은 3단계 몫이라 그대로 둠
- 확인: 문서에 적은 이름(`rr_cheered_by`, `rr_celebration_card_`, `custom_rr_celebration`, 표 이름, `celebration_access.go`, 설정 필드)과 경로를 코드·계약에서 grep으로 대조했다. 4-2절 앵커 제목은 바뀌지 않았다. 문서만 바꿔 테스트는 다시 돌리지 않았다

### T032 마무리

- 방식: finishing-a-development-branch의 "push와 PR"(사용자 승인 2026-12-17). 기준 브랜치 `master`(`origin/master` `f6eeb9b`에서 갈라짐, 뒤처진 커밋 0). 015는 이미 PR #18로 반영돼 있어 HANDOFF·로드맵의 015 상태를 고쳤다(`3ceed9b`)
- 게이트(커밋 `3ceed9b`, 작업 트리 깨끗한 상태, 테스트 캐시 비움): `go vet` 0, `make check-style` 0 issues, `make test`(시험 DB) Go ok 3개·PASS 678줄·jest 35 suites / 329 tests, `make dist` 0, `npx jest src/styles` 26 tests
- PR #19(`016-celebrations` → `master`). CI `checks`(4분 39초)와 `Workflow wiring` 통과
- 남은 일: rebase merge로 반영(사용자 결정) 뒤 worktree와 시험 DB 컨테이너 `badges-test-pg-016` 정리
