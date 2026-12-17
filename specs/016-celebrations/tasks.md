---

description: "016 생일·입사기념일 축하 실행 태스크"
---

# Tasks: 생일·입사기념일 축하

**Input**: `specs/016-celebrations/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/schedule.md](contracts/schedule.md), [contracts/api.md](contracts/api.md), [contracts/messages.md](contracts/messages.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 일정, 대상 계산, CSV, 저장소, 일, API, 웹앱은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 로컬 서버 확인과 브라우저 확인은 자동 테스트와 따로 기록한다.

**Organization**:
- 마이그레이션, 팀 설정 열, 축하 정보 읽기·저장, 축하 대상 사람 조회, 하루 일정은 여러 스토리가 기대므로 Foundational에 둔다.
- US1(카드)·US2(인사 담당자 등록)는 P1, US3(축하하기)·US4(본인 설정·날짜 보기)는 P2, US5(팀 설정)·US6(기존 기능 그대로)은 P3이다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정·DSN은 파일·커밋·verification.md에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일(`server/store.go`, `server/plugin.go`, `webapp/src/index.tsx`)은 바꾸지 않는다. `server/api.go`에는 `initializeCelebrationAPI(apiRouter)` 등록 한 줄만 더한다. `webapp/src/components/rhs/`와 `webapp/src/components/user_popover/`는 고치지 않는다
- 배포한 `000001`~`000008`은 고치지 않는다. 칭찬 보내기·카드 경로(`recognition_send.go`, `recognition_card.go`, `utils.go`)는 바꾸지 않는다. 코어 표(`teammembers`, `users`, `bots`, `preferences`, `channels`)는 SELECT만 한다
- 생일·입사일은 로그와 오류 문자열에 쓰지 않는다. 다른 구성원의 날짜를 축하 탭 API 밖의 응답에 넣지 않는다(SC-004)
- 웹앱 문구는 `webapp/i18n/{ko,en}.json`에, 서버 문구는 `server/i18n/{ko,en}.json`에 함께 추가한다
- 스타일을 고치면 `cd webapp && npx jest src/styles`를 돌린다
- 로컬 서버 DB에 SQL로 쓰는 일(시험 데이터 정리 포함)은 사용자 승인 뒤에 한다. push, PR 생성과 `master` 반영도 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US6)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree(`.worktrees/016-celebrations`)를 준비하고 `.specify/feature.json`이 `specs/016-celebrations`를 가리키게 한다. 테스트 DB 컨테이너 `badges-test-pg-016`(postgres:15-alpine)을 띄우고 기준선(`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test` DB 있음, `make dist`, `cd webapp && npx jest src/styles`)을 잰 뒤 `specs/016-celebrations/verification.md`를 시작한다.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 표, 팀 설정, 축하 정보, 대상 사람, 하루 일정

- [X] T002 마이그레이션과 팀 설정 열을 TDD로 만든다(research R7·R11).
  - `server/sqlstore/migrations/000009_celebrations.{up,down}.sql`: [data-model.md](data-model.md)의 표 셋(CelebrationProfile, CelebrationManager, CelebrationPost)과 CHECK, 팀 설정 열 둘
  - `server/sqlstore/recognition_store.go`: [data-model.md](data-model.md) WeeklySettings.CelebrationsEnabled·WeeklySettings.AnniversaryYears, `DefaultWeeklySettings()`, 읽기·저장 SQL. `Weekly == nil` 저장은 두 열을 바꾸지 않는다. `server/sqlstore/org_store.go`의 함께 저장 경로도 같은 규칙인지 확인한다
  - 테스트 `server/sqlstore/recognition_store_test.go`(실제 DB): 행 없는 팀은 `true`·`"default"`, `false`·`"every"` 저장·읽기, `nil` 저장이 값 유지, `anniversary_years` CHECK 위반 거부, down→up 왕복
- [X] T003 [P] 축하 정보 저장소를 TDD로 만든다([data-model.md](data-model.md) CelebrationProfile.TeamID·CelebrationProfile.UserID·CelebrationProfile.BirthMonth·CelebrationProfile.BirthDay·CelebrationProfile.HireDate·CelebrationProfile.UpdatedBy·CelebrationProfile.UpdatedAt, research R7, FR-003).
  - `server/sqlstore/celebration_store.go`: 팀 프로필 전체 읽기, 한 사람 읽기, 한 사람 저장(upsert), 생일·입사일이 모두 없어지면 행 삭제, 한 사람 삭제
  - `server/celebration_store.go`: `CelebrationStore` 인터페이스와 어댑터 위임(`RecognitionStore`에 포함, 015 `weekly_store.go` 방식)
  - 테스트 `server/sqlstore/celebration_store_test.go`(실제 DB): 저장·읽기 왕복, 생일만·입사일만, 둘 다 지우면 행 없음, 생일 월·일 한쪽만 NULL과 1899-12-31 입사일은 CHECK로 거부, 다른 팀 행과 섞이지 않음, `updated_by`·`updated_at` 갱신
- [X] T004 [P] 축하 대상 사람 조회를 TDD로 만든다([data-model.md](data-model.md) "본인 축하 설정"·"계산 값" celebrationPerson, research R5).
  - `server/sqlstore/celebration_store.go`: `CelebrationPeople(teamID)` — 팀 활성 멤버(015 `NudgeMembers` 규칙: 팀을 나간 멤버·비활성 사용자·게스트·봇 제외)와 사용자 이름, `preferences`의 `celebrate_birthday`·`celebrate_anniversary`를 한 번에 SELECT(`userid = ANY(...)`)
  - 생일 켜기는 값이 `on`일 때만 참, 기념일 켜기는 값이 `off`가 아니면 참
  - 테스트 `server/sqlstore/celebration_store_test.go`(실제 DB): 멤버 규칙, 설정 없음 → 생일 꺼짐·기념일 켜짐, `on`/`off` 각각, 다른 범주·이름의 설정 무시
- [X] T005 [P] 하루 일정을 TDD로 만든다([contracts/schedule.md](contracts/schedule.md) "일정 `Daily`", research R1).
  - `server/notification_schedule.go`: `Daily{Hour, Minute}`
  - 테스트 `server/notification_schedule_test.go`: 9:00·23:59는 때(키 `YYYY-MM-DD`), 8:59는 때가 아님, 다음 날 0시는 새 키, `WhenEnabled`로 감싸 꺼지면 때가 아님, 시간대가 다른 팀은 팀 시각 기준

**Checkpoint**: 저장·조회·일정 테스트가 통과하고 기존 013~015 테스트가 그대로 통과한다.

---

## Phase 3: User Story 1 - 그날 칭찬 채널에 축하 카드가 올라간다 (Priority: P1) 🎯 MVP

**Goal**: 축하 카드가 켜진 팀에서 매일 9시~그날 안에 대상마다 카드를 한 번 올린다. 금요일에는 금·토·일을 함께 올린다.

**Independent Test**: 생일·입사일과 본인 설정이 여러 가지인 팀에서 일을 돌려 올라간 카드와 계산한 대상을 비교한다(quickstart 2절).

- [X] T006 [US1] 축하 날짜와 대상 계산을 순수 함수로 TDD로 만든다(`server/celebration.go`, [contracts/schedule.md](contracts/schedule.md) "대상 계산 `celebrationsFor`", research R1·R10, FR-007~FR-009, SC-002).
  - `celebrationDates(periodKey)`: 월~목 그날, 금 금·토·일, 토·일 없음
  - `anniversaryYearCounts(years, n)`: [data-model.md](data-model.md) "연차 규칙"
  - `celebrationsFor(dates, people, years)`: [data-model.md](data-model.md) celebrationCard 필드와 정렬, 축하 탭용 `Skipped` 표시 옵션
  - 테스트 `server/celebration_test.go`의 표: 생일 켜기·끄기, 기념일 끄기, "기본" 1·2·3·5·10·15·20·12주년, "매년" 2주년, 0주년·미래 입사일 없음, 평년 2월 29일 → 2월 28일, 윤년 2월 29일, 토·일 축하가 금요일에 `PostedEarly`, 1월 1일(일) 기념일이 전해 12월 30일(금) 회차에서 새해 연차, 생일과 기념일 같은 날 카드 둘, 같은 날 셋
- [X] T007 [P] [US1] 게시 기록 저장소를 TDD로 만든다([data-model.md](data-model.md) CelebrationPost.TeamID·CelebrationPost.UserID·CelebrationPost.Kind·CelebrationPost.Year·CelebrationPost.Status·CelebrationPost.PostID·CelebrationPost.CelebrationDate·CelebrationPost.CreatedAt, research R2).
  - `server/sqlstore/celebration_store.go`: `ClaimCelebrationPost`(INSERT … ON CONFLICT DO NOTHING, 차지했는지 돌려줌), `MarkCelebrationPosted`, `ReleaseCelebrationPost`(`pending`만 지움), `PruneCelebrationPosts(before)`, 오래된 `pending` 찾기. `server/celebration_store.go` 어댑터에 더한다
  - 테스트 `server/sqlstore/celebration_store_test.go`(실제 DB): 같은 키 두 번째 차지 실패, 동시 차지 하나만 성공, `posted` 행은 Release가 지우지 않음, 다른 연도·종류·팀은 따로, 400일 정리
- [X] T008 [US1] 카드 게시와 일 `celebrations`를 TDD로 만들고 `server/notification_kinds.go`의 `notificationJobs`에 등록한다([contracts/schedule.md](contracts/schedule.md) "일 `celebrations`"·"보관", [contracts/messages.md](contracts/messages.md) "서버 문구", research R3, FR-007·FR-010·FR-011).
  - `server/celebration.go`: 일정 `WhenEnabled{Daily{9, 0}, CelebrationsEnabled}`. 축하 날짜 → 칭찬 채널 확인(014 `postThanksTime` 규칙) → `CelebrationPeople`·팀 프로필 → `celebrationsFor` → 카드마다 차지·게시·기록. 게시물 형식 `custom_rr_celebration`과 props(research R3), `Message`는 서버 언어 문구(영어 서수 포함)
  - 보관 정리에 `PruneCelebrationPosts`를 더하고 01:00이 지난 `pending`은 경고 로그만 남긴다
  - 서버 문구 `badges.server.rr.celebrate.*`를 `server/i18n/{ko,en}.json`에 더한다
  - 테스트 `server/celebration_test.go`: 문구(ko·en, 오늘·금요일 미리, 1st·2nd·3rd·11th·12th·13th·21st), props 값, 멘션, 칭찬 채널 없음·404·보관·비공개 → 게시 0과 `nil`, 다른 오류는 돌려줌, 토·일 회차 0건
- [X] T009 [US1] 실행기 사이클로 중복 없음과 부분 실패를 TDD로 확인한다(`server/celebration_test.go`, FR-010·FR-011, SC-001·SC-003): 같은 날 여러 사이클·겹친 사이클에서 카드당 1건, 금요일에 올린 토요일 카드가 토요일에 다시 안 올라감, 카드가 올라간 뒤 날짜를 고쳐도 그해 다시 안 올라감(US1-9), 한 카드 실패에도 다른 카드 게시, 다음 사이클에 실패한 카드만 재시도, 오류 문자열과 로그에 생일·입사일이 없음(실패 수와 처음 5개 ID만, SC-004), 그날을 넘기면 0건, 칭찬 채널 없이 9시가 지난 뒤 그날 채널을 정해도 그날 0건(US1-10).
- [X] T010 [US1] 축하 카드를 웹앱에 TDD로 그린다([contracts/ui.md](contracts/ui.md) "4. 축하 카드", [contracts/messages.md](contracts/messages.md) "웹앱 카드 문구", research R3).
  - `webapp/src/components/celebration_card/register.tsx`(유형 `custom_rr_celebration` 등록), `celebration_card.tsx`, `celebration_card.scss`
  - `webapp/src/components/recognition_card/register.tsx`의 `registerRecognitionCards`에서 축하 카드 등록 함수를 부른다(`index.tsx`는 바꾸지 않는다)
  - 문구 `rr.celebrate.card.*`(ICU `selectordinal`·`plural`)를 `webapp/i18n/{ko,en}.json`에 더한다
  - 테스트 `webapp/src/components/celebration_card/celebration_card.test.tsx`: 생일·기념일·금요일 미리 문장(ko·en), 멘션, 축하한 사람 수(`reply_count` 0·1·여럿), props가 빠진 게시물은 `Message`로 대체
  - 스타일은 `spec-docs/design.md` "쓰는 값"만 쓰고 `npx jest src/styles`

**Checkpoint**: US1 독립 검증 가능(quickstart 2·3절). 축하 정보는 테스트에서 저장소로 직접 넣는다.

---

## Phase 4: User Story 2 - 인사 담당자가 생일·입사일을 등록한다 (Priority: P1)

**Goal**: 팀 관리자가 인사 담당자를 고르고, 인사 담당자는 축하 탭에서 한 사람씩 또는 CSV로 등록한다.

**Independent Test**: 팀 관리자로 인사 담당자를 지정하고, 그 사람으로 한 명 입력·CSV 미리보기·반영을 하고, 구성원은 탭과 API가 막히는지 본다(quickstart 4·5절).

- [X] T011 [US2] 인사 담당자 저장과 권한을 TDD로 만든다([data-model.md](data-model.md) CelebrationManager.TeamID·CelebrationManager.UserID, [contracts/api.md](contracts/api.md) "1. 칭찬 설정 확장"의 `celebration_managers`·`can_manage_celebrations`·`celebration_manager_ids`, research R6, FR-001·FR-002).
  - `server/sqlstore/celebration_store.go`·`server/sqlstore/recognition_store.go`: 담당자 목록 읽기, 팀 설정 저장과 한 트랜잭션으로 통째 바꾸기(nil이면 그대로)
  - `server/recognition.go` 또는 `server/celebration_api.go`: `celebrationAccessFor(userID, teamID)` — 팀 관리자이거나 (활성 멤버이고 지정된 사람)
  - `server/recognition_api.go`: GET에 `celebration_managers`(`active` 포함)·`can_manage_celebrations`, PUT의 `celebration_manager_ids`(활성 멤버만·게스트·봇 제외·중복 없음·20명까지, 빈 배열은 해제, 빠지거나 null이면 유지)
  - 테스트 `server/sqlstore/recognition_store_test.go`·`server/recognition_api_test.go`: 두 명 지정 뒤 GET, 빈 배열 해제, 필드 없는 PUT이 유지, 21명·게스트·다른 팀 사람·중복 400, 구성원 PUT 403, 팀을 떠난 담당자는 `active: false`·`can_manage_celebrations: false`
- [X] T012 [US2] 축하 탭 API와 한 사람 저장을 TDD로 만든다(`server/celebration_api.go`, `server/api.go` 등록 한 줄, [contracts/api.md](contracts/api.md) "2. 축하 탭"·"3. 한 사람 저장", research R9, FR-002~FR-004·FR-006).
  - GET: `members`(활성 멤버 전원, 정보 없으면 null), `left`, `upcoming`(7일, `post_date`, `skipped`, `paused`). `upcoming`은 T006의 `celebrationsFor`를 쓴다
  - PUT: 생일·입사일 검사([data-model.md](data-model.md) CelebrationProfile.BirthMonth·CelebrationProfile.BirthDay·CelebrationProfile.HireDate). 검사 함수는 T013의 CSV 검사와 같이 쓴다. 둘 다 null이면 204와 행 삭제, 대상은 활성 멤버 또는 `left`의 사람
  - 테스트 `server/celebration_api_test.go`: 팀 관리자·담당자 200, 구성원·떠난 담당자 403, 정보 없는 멤버 포함, 떠난 사람 `left`, 생일 꺼진 사람 `skipped: birthday_off`, 팀 꺼짐 `paused: disabled`, 채널 없음 `paused: no_channel`, 2월 30일·13월·1899년 입사일 400, 다른 팀 사람 400/404
- [X] T013 [P] [US2] CSV 읽기·검사를 순수 함수로 TDD로 만든다(`server/celebration_csv.go`, [contracts/api.md](contracts/api.md) "4. CSV 등록", research R8, FR-005).
  - 입력: CSV 문자열, 사용자 이름·이메일 → 사용자와 팀 멤버 여부 조회 함수, 기존 프로필. 출력: 추가·변경·그대로 수, 틀린 줄(줄 번호, 값, 이유 코드), 반영할 변경 목록
  - 테스트 `server/celebration_csv_test.go`: BOM, 영어·한국어 머리글, 열 순서·대소문자·공백, 머리글 오류, `@` 붙은 사용자 이름과 이메일, 한 자리 월·일, 연도 붙은 생일 `bad_birthday`, 1899-12-31 입사일 `bad_hire_date`([data-model.md](data-model.md) CelebrationProfile.HireDate), 빈 칸은 그대로 두기, `user_not_found`·`not_member`·`bad_hire_date`·`duplicate`·`empty`, 5,001줄 `csv_too_large`, 따옴표 안 쉼표
- [X] T014 [US2] CSV 등록 API를 TDD로 만든다(`server/celebration_api.go`, `server/sqlstore/celebration_store.go`의 묶음 반영, [contracts/api.md](contracts/api.md) "4. CSV 등록"). 사용자 조회는 사용자 이름·이메일 묶음 한 번. 본문 2 MiB 제한. 테스트 `server/celebration_api_test.go`: 추가 3·변경 1·틀린 2의 미리보기가 저장 0건, `apply: true`가 맞는 4명만 한 트랜잭션으로 저장, 빈 칸이 기존 입사일 유지(US2-6), 구성원 403. 100명 CSV 처리 시간을 verification.md에 적는다(SC-005 참고).
- [X] T015 [US2] 웹앱 타입·클라이언트와 축하 탭 노출을 TDD로 만든다([contracts/ui.md](contracts/ui.md) "1. 칭찬 관리 > 설정 탭(팀 관리자)"의 인사 담당자 칸·"3. 축하 탭" 노출 조건).
  - `webapp/src/types/recognition.ts`: `celebration_managers`·`can_manage_celebrations`·축하 탭 응답 타입(모두 선택 필드, 예전 서버 응답 대비)
  - `webapp/src/client/api.ts`: 축하 API 함수
  - `webapp/src/components/recognition_admin/tabs.ts`·`admin_view.tsx`·`index.tsx`: `celebrations` 탭, `can_manage_celebrations`일 때만 보임, `?tab=celebrations`로 직접 열어도 권한 없으면 설정 탭
  - `webapp/src/components/recognition_admin/celebration_fields.tsx`·`settings_tab.tsx`: 인사 담당자 고르기(`Combobox`와 `Client4.autocompleteUsers`), 지운 목록, 비활성 담당자 표시, 구성원은 이름 목록만
  - 문구 `rr.settings.managers.*`를 `webapp/i18n/{ko,en}.json`에 더한다
  - 테스트 `webapp/src/components/recognition_admin/*.test.tsx`: 탭 노출 조건, 담당자 추가·삭제 후 PUT 본문, 필드 없는 응답이면 칸 없음과 PUT에서 뺌
- [X] T016 [US2] 축하 탭 화면과 한 사람 편집 모달을 TDD로 만든다(`webapp/src/components/recognition_admin/celebrations_tab.tsx`·`celebration_modal.tsx`, [contracts/ui.md](contracts/ui.md) "3. 축하 탭"). 다가오는 축하(빠지는 사람 흐리게와 이유, `paused` 안내), 등록 인원 줄, 찾기, 이름순 표와 빈 값 "—", 떠난 사람 묶음과 삭제 확인, 모달(월·일 선택, `type=date`, 지우기, 저장 오류 표시), `aria-live` 알림. 문구 `rr.celebrations.*`. 테스트 `webapp/src/components/recognition_admin/celebrations_tab.test.tsx`·`celebration_modal.test.tsx`.
- [X] T017 [US2] CSV 모달을 TDD로 만든다(`webapp/src/components/recognition_admin/celebration_import.tsx`, [contracts/ui.md](contracts/ui.md) "3. 축하 탭"의 CSV). 파일 선택 → 텍스트로 읽어 미리보기 요청 → 수와 틀린 줄(줄 번호, 값, 이유 문구) → "맞는 N명 반영" → 목록 새로고침. 맞는 줄이 0이면 반영 단추 비활성. 테스트 `webapp/src/components/recognition_admin/celebration_import.test.tsx`.

**Checkpoint**: US2 독립 검증 가능. US1과 합치면 등록한 날짜로 카드가 올라간다.

---

## Phase 5: User Story 3 - 동료가 "축하하기"로 한 줄 축하를 남긴다 (Priority: P2)

**Goal**: 카드의 "축하하기"로 누른 사람 이름의 댓글을 단다.

**Independent Test**: 다른 구성원으로 축하하기를 보내 댓글과 축하한 사람 수를 본다(quickstart 4·5·6절).

- [X] T018 [US3] 축하하기 API를 TDD로 만든다(`server/celebration_api.go`, [contracts/api.md](contracts/api.md) "6. 축하하기", research R4, FR-013·FR-014). 테스트 `server/celebration_api_test.go`: 채널 멤버 성공과 `RootId`·`UserId`, 공개 채널 비멤버는 넣고 성공, 비공개 채널 비멤버 403 `cannot_post`, 게스트·다른 팀 403 `cannot_cheer`, 본인 400 `own_card`, 공백만·201자 400 `message`, 칭찬 카드·일반 게시물·없는 게시물 404.
- [X] T019 [US3] 축하하기 단추와 모달을 TDD로 만든다(`webapp/src/components/celebration_card/cheer_modal.tsx`·`celebration_card.tsx`, [contracts/ui.md](contracts/ui.md) "축하하기 모달"). 본인이면 모달 대신 안내, 빈 메시지 안내, 200자 제한, 보내는 중 단추 비활성, 서버 오류 코드별 문구, 성공하면 닫힘. 문구 `rr.celebrate.cheer.*`. 테스트 `webapp/src/components/celebration_card/cheer_modal.test.tsx`.

**Checkpoint**: US3 독립 검증 가능.

---

## Phase 6: User Story 4 - 구성원이 자기 축하를 켜고 끄고, 등록된 날짜를 본다 (Priority: P2)

**Goal**: 설정 창 "칭찬"에서 생일(기본 꺼짐)·기념일(기본 켜짐)을 바꾸고 자기 날짜를 읽기 전용으로 본다.

**Independent Test**: 설정 창에서 기본값과 등록된 날짜를 보고, 생일을 켠 뒤 그날 카드가 올라가는지 본다(quickstart 5·6절).

- [X] T020 [US4] 본인 정보 API를 TDD로 만든다(`server/celebration_api.go`, [contracts/api.md](contracts/api.md) "5. 본인 정보", FR-016, SC-004). 테스트 `server/celebration_api_test.go`: 본인 값만 돌려줌, 정보 없으면 둘 다 null, 다른 팀의 값 섞이지 않음, 팀 멤버가 아니면 403.
- [X] T021 [US4] 설정 창 칸을 TDD로 만든다([contracts/ui.md](contracts/ui.md) "5. 설정 창", [data-model.md](data-model.md) "본인 축하 설정", research R5, FR-015·FR-016).
  - `webapp/src/types/mattermost-webapp/index.d.ts`: 사용자 정의 섹션과 섹션별 기본값 타입
  - `webapp/src/notifications/register.ts`·`kinds.ts`: 섹션별 기본값(기존 알림 종류는 지금처럼 `on`), `celebrate_birthday`(기본 `off`)·`celebrate_anniversary`(기본 `on`) 섹션, 읽기 전용 "등록된 날짜" 사용자 정의 섹션
  - `webapp/src/notifications/celebration_dates.tsx`: 지금 팀으로 `GET /celebrations/me`, 없음 안내, 문의 안내, 오류 시 안내
  - 문구 `rr.notify.celebrate.*`를 `webapp/i18n/{ko,en}.json`에 더한다
  - 테스트 `webapp/src/notifications/register.test.ts`·`celebration_dates.test.tsx`: 섹션 순서와 기본값, 기존 알림 섹션 그대로, 날짜 표시(ko·en), 없음 안내

**Checkpoint**: US4 독립 검증 가능.

---

## Phase 7: User Story 5 - 팀 관리자가 축하 카드를 켜고 끄고 연차를 고른다 (Priority: P3)

**Goal**: 설정 API와 설정 탭에서 축하 카드 켜기와 연차를 바꾼다.

**Independent Test**: 관리자로 끄고 저장·다시 읽기, 값 없이 저장하면 유지, 구성원 거부를 본다(quickstart 4·5절).

- [X] T022 [US5] 설정 API의 축하 설정을 TDD로 만든다(`server/recognition_api.go`, [contracts/api.md](contracts/api.md) "1. 칭찬 설정 확장"의 `celebrations`, [data-model.md](data-model.md) WeeklySettings.CelebrationsEnabled·WeeklySettings.AnniversaryYears, FR-017). 테스트 `server/recognition_api_test.go`: 기본 `{true, "default"}`, 끄고 `every` 저장 뒤 GET, 한 필드만 보내면 400, `anniversary_years` 다른 값 400, `celebrations`만 보내면 감사 타임·개인 요약·리더 독려·담당자 유지, 새 필드 없는 PUT이 값 유지(US5-4), 구성원 403. 꺼진 채 9시가 지난 뒤 그날 다시 켜면 다음 사이클에 게시되는지 `server/celebration_test.go`에서 확인(US5-3).
- [X] T023 [US5] 설정 탭의 축하 묶음을 TDD로 만든다(`webapp/src/components/recognition_admin/celebration_fields.tsx`·`settings_tab.tsx`, [contracts/ui.md](contracts/ui.md) "1."·"2."). "축하 카드" `fieldset`(체크박스, 연차 라디오 둘, 도움말), 구성원 읽기 전용 줄, 필드 없는 응답이면 묶음 없음·PUT에서 뺌. 문구 `rr.settings.celebrations.*`. 테스트 `webapp/src/components/recognition_admin/settings_tab.test.tsx`.

**Checkpoint**: US5 독립 검증 가능.

---

## Phase 8: User Story 6 - 기존 기능은 그대로다 (Priority: P3)

**Goal**: 기존 칭찬 흐름, 013~015 알림과 집계가 바뀌지 않는다.

- [X] T024 [US6] 기존 동작을 테스트로 확인한다(FR-012·FR-019, SC-008): 축하 카드·댓글이 있어도 칭찬 수·주간 감사 타임·개인 주간 요약·리더 독려의 "받음"이 같음(`server/celebration_test.go` 또는 기존 테스트 파일), 축하 일 실패 중에도 칭찬 보내기와 다른 알림 일 성공, 기존 설정 탭 저장이 새 필드 없이 같은 결과, 기존 알림 설정 섹션 그대로. 모자란 곳이 있으면 고친다.
- [X] T033 [US6] 생일이 축하 탭 밖으로 새지 않는지 테스트로 확인한다(SC-004, FR-016, `server/celebration_api_test.go`·`server/celebration_test.go`): 설정 GET·PUT 응답, 축하하기 응답, 본인 정보 API의 다른 사람 요청, 축하 카드 props와 `Message`(생일을 켜지 않은 사람의 카드는 없음)에 다른 구성원의 생일·입사일이 없다. 구성원 권한으로 축하 탭·한 사람 저장·CSV 요청이 403이고 응답 본문에 날짜가 없다.

---

## Phase 9: Polish & Cross-Cutting Concerns

- [X] T025 [P] 웹앱 i18n 키 일치(FR-018)와 서버 i18n 카탈로그 검사를 확인한다(`webapp/i18n/{ko,en}.json`, `server/i18n/{ko,en}.json`).
- [X] T026 품질 게이트를 실행하고 verification.md에 기록한다. `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`, `cd webapp && npx jest src/styles`. 기준선 대비 새 실패 0(SC-008)
- [X] T027 독립 코드 리뷰(Opus)를 받고 중요 지적을 해결한다. Review Focus는 [plan.md](plan.md) "프로젝트 검토"의 목록이다. Critical·Important는 실패 테스트부터 고치고, 나머지와 판단은 verification.md에 적는다.
- [X] T034 T027 리뷰 반영: 떠난 인사 담당자가 있어도 설정 저장(서버는 이미 지정된 사람 유지 허용, 웹앱은 바뀐 목록만 전송). `server/celebration_access.go`·`server/recognition_api.go`·`webapp/src/components/recognition_admin/settings_tab.tsx`, contracts/api.md §1
- [X] T035 T027 리뷰 반영: 축하하기는 플러그인 봇이 올린 카드에만(`server/celebration_api.go`), contracts/api.md §6
- [X] T036 T027 리뷰 반영: CSV 머리글의 모르는 열·이름 없는 열 무시, 입사일 한 자리 월·일 허용(`server/celebration_csv.go`), contracts/api.md §4
- [X] T037 T027 리뷰 반영: CP949 CSV를 웹앱이 다시 디코딩(`webapp/src/components/recognition_admin/celebration_import.tsx`), research R8
- [X] T038 T027 리뷰 반영: 축하한 사람 수를 props `rr_cheered_by`로 세기. 서버는 축하하기 뒤 카드 단위 잠금 안에서 갱신, 카드는 목록 길이를 보임(`server/celebration_api.go`, `webapp/src/components/celebration_card/celebration_card.tsx`), research R3·contracts/ui.md
- [X] T028 web-design-guidelines로 설정 탭·축하 탭·모달 둘·카드·설정 창 변경 파일과 문구를 검토한다. 브라우저 확인과 동작 테스트 결과를 따로 적는다.
- [X] T029 로컬 12.2 서버에서 [quickstart.md](quickstart.md) 6절을 실행하고 verification.md에 적는다(SC-001, SC-005~SC-007). 시험 데이터는 API로 지울 수 있는 것은 API로 지우고, SQL이 필요한 정리는 사용자 승인 뒤 한다.
- [X] T030 speckit-converge로 spec·plan·tasks와 구현을 맞춰 보고 SC-001~SC-008별 결과를 verification.md에 적는다.
- [ ] T031 문서를 갱신한다. `spec-docs/recognition/HANDOFF.md`(016 상태, 로드맵 2단계 마무리, 다음 단계로 넘기는 사항), `spec-docs/recognition/03-roadmap.md`(016 완료), `spec-docs/recognition/02-design.md` 5.8(인사 담당자 입력·본인 동의·금요일 게시로 바뀐 내용).
- [ ] T032 finishing-a-development-branch로 마무리한다. 사용자 승인 뒤 push·PR(rebase merge)을 하고 병합 뒤 worktree와 테스트 DB 컨테이너를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US1 → US2 → US3 → US4 → US5 → US6 → Polish
- T002 → T003·T004·T011·T022. T003·T004·T005 → T006·T008. T006·T007 → T008 → T009
- T010(카드 화면)은 T008의 props 계약만 따르고 서버 태스크와 무관하다. T019는 T010·T018 뒤에 한다
- T011 → T012 → T014. T013은 T014 앞에 한다. T015는 T011의 계약을 따르고 T016·T017은 T012·T014의 계약을 따른다
- T020 → T021. T022 → T023(T015와 같은 `settings_tab.tsx`·`celebration_fields.tsx`이므로 T015 뒤에 한다)
- T024·T033은 T023 뒤에 한다(T033은 T008·T012·T018·T020에 기댄다). T025~T032는 순서대로 한다

## Parallel Opportunities

- T003(축하 정보)·T004(대상 사람)·T005(일정)는 서로 다른 함수·파일 묶음이다. T003·T004는 같은 `server/sqlstore/celebration_store.go`를 바꾸므로 같은 실행자가 차례로 한다.
- T007(게시 기록)은 T006(순수 함수)과 동시에 할 수 있다. T013(CSV 순수 함수)은 T011·T012와 동시에 할 수 있다.
- T010(카드 화면)은 서버 태스크와 동시에 할 수 있다.
- 실행자는 executing-plans로 순서대로 직접 실행하므로 실제로는 순차다.

## Implementation Strategy

- MVP는 US1이다. 축하 정보를 저장소로 넣으면 기념일 카드가 그날 9시에 올라간다(생일은 본인이 켜야 하므로 US4 전에는 테스트로만 확인).
- 그다음 US2로 인사 담당자가 화면과 CSV로 등록하게 하고, US3으로 축하하기, US4로 본인 동의와 날짜 보기, US5로 팀 설정, US6으로 기존 기능을 확인한다.
- 생일 카드는 US4의 설정 창 칸이 있어야 실제 사용자가 켤 수 있으므로, 배포는 US1~US4가 모두 끝난 뒤에 한다.

## Phase 10: Convergence

- [X] T039 축하 탭 "다가오는 축하"에서 올해 게시 기록(`rr_celebration_posts`, 팀·사람·종류·연도)이 있는 카드를 "올라갈 카드"로 보이지 않게 한다(`server/celebration_api.go` `upcomingCelebrations`, 필요하면 웹앱 표시) per FR-006 (partial)
