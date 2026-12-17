# Research: 생일·입사기념일 축하

명세의 Clarifications와 설계 문서(`docs/superpowers/specs/2026-12-16-celebrations-design.md`, 로컬 전용)에서 정한 사항을 기술 결정으로 옮긴다. 결정의 근거로 삼은 코드 사실은 2026-12-16 코드 조사에서 확인했다. 남은 NEEDS CLARIFICATION은 없다.

## R1. 하루 일정과 금요일 묶음

- **Decision:** 일정 `Daily{Hour, Minute}`를 더한다. 팀 시각이 그날 `Hour:Minute` 이후면 때이고, 회차 키는 팀 시각 날짜 `YYYY-MM-DD`다. 축하 일정은 `WhenEnabled{Daily{9, 0}, CelebrationsEnabled}`다. 일(job)은 회차 날짜에서 "축하 날짜 집합"을 만든다. 월~목은 그날 하루, 금요일은 금·토·일, 토·일은 빈 집합이다.
- **Rationale:** 013 실행기는 회차 키가 바뀌면 다시 돌고, 키가 같으면 완료 기록으로 건너뛴다. 날짜 키를 쓰면 그날을 넘긴 회차는 다음 날 키로 바뀌어 자연스럽게 버려진다(명세 FR-007 "그날을 넘기면 올리지 않음"). 토·일 회차는 빈 집합으로 즉시 끝난다.
- **Alternatives considered:** `Weekly`를 요일마다 일곱 개 등록(일이 일곱 개로 늘고 금요일 묶음이 흩어짐), 토·일 회차를 아예 때가 아니게 함(완료 기록이 없어도 되지만 일정이 요일 규칙을 알아야 함. 묶음 규칙을 일 한곳에 두기 위해 고르지 않음).

## R2. 카드 한 장 단위의 중복 방지

- **Decision:** 새 표 `rr_celebration_posts(team_id, user_id, kind, year, status, post_id, created_at)`, 기본 키 `(team_id, user_id, kind, year)`를 둔다. 게시 전에 `pending` 행을 넣고(이미 있으면 건너뜀), 게시가 성공하면 `posted`와 `post_id`를 쓰고, 실패하면 행을 지운다. `year`는 원래 축하 날짜(토·일이면 그 토·일)의 연도다. 일은 실패가 하나라도 있으면 오류를 돌려 실행기가 다음 사이클에 다시 돈다.
- **Rationale:** 014 감사 타임은 (종류, 팀, 회차) 단위 기록만 있어, 게시 뒤 기록 전에 멈추면 중복될 수 있다. 축하는 사람마다 카드가 있고 명세가 "팀·사람·종류·연도마다 한 번"(FR-010, SC-003)을 요구하므로 카드 단위 기록이 필요하다. 연도 키라서 날짜를 고쳐도 그해에는 다시 올라가지 않는다. 013 `ClaimNotification`과 같은 "먼저 차지, 실패하면 풀기" 방식이다.
- **Alternatives considered:** 013 `rr_notification_log` 재사용(DM 관문의 상한·끄기 판정과 섞이고 `period_key`가 문자열이라 연도 규칙을 숨김), 게시물 검색으로 중복 확인(느리고 지운 게시물에 약함).
- **남는 위험:** 게시가 성공했는데 `posted` 기록 전에 서버가 멈추면 `pending` 행이 남아 다시 올리지 않는다. 중복보다 누락을 고르는 것이며, 01:00(팀 시각)이 지난 `pending` 행은 로그로 남긴다.

## R3. 축하 카드 게시물

- **Decision:** 봇이 사용자 정의 게시물 유형 `custom_rr_celebration`으로 올린다. 속성은 `from_plugin`, `rr_celebration_user_id`, `rr_celebration_kind`(`birthday`·`anniversary`), `rr_celebration_years`(기념일), `rr_celebration_date`(`YYYY-MM-DD`, 원래 축하 날짜)다. `Message`에는 서버 언어 문구 전체를 넣는다(모바일·알림·검색용). 웹앱은 `registerPostTypeComponent`로 카드와 "축하하기" 버튼을 그린다. 축하한 사람 수는 축하하기 API가 카드 props `rr_cheered_by`(축하한 사람 ID 목록, 중복 없음)에 더한 사람 수다. 카드 단위 클러스터 잠금 안에서 카드를 다시 읽고 고친다. props만 바꾸면 호스트가 `EditAt`을 바꾸지 않아 "(수정됨)"이 붙지 않는다. 댓글 수(`reply_count`)는 본인의 감사 댓글과 같은 사람의 반복 축하까지 세므로 쓰지 않는다(T027 리뷰).
- **Rationale:** 칭찬 카드(`custom_rr_recognition`, `recognition_card/register.tsx`)와 같은 방식이다. 상태 API 없이 게시물 속성만으로 그릴 수 있다. 축하는 칭찬 표(`rr_recognitions`)에 들어가지 않으므로 칭찬 수·패널·주간 요약·리더 독려 집계에서 저절로 빠진다(FR-012).
- **Alternatives considered:** 첨부(attachment) 버튼(post action 통합이 없고 칭찬 카드와 모양이 다름), 일반 텍스트 게시물(버튼을 둘 수 없음).
- 카드 보호 훅(`recognition_card_hooks.go`)은 칭찬 카드만 다룬다. 축하 카드는 봇 게시물이라 일반 사용자가 고칠 수 없으므로 훅을 더하지 않는다.

## R4. "축하하기"

- **Decision:** 웹앱이 자체 작은 입력 창(관리 화면 `value_modal.tsx`와 같은 모달 공식)을 열고, 새 API `POST /celebrations/cheer`에 `{post_id, message}`를 보낸다. 서버는 카드 게시물인지, 누른 사람이 팀 활성 멤버이고 게스트가 아닌지, 본인이 아닌지 확인한다. 칭찬 채널이 공개 채널이고 멤버가 아니면 `AddChannelMember`로 넣는다. 그 뒤 누른 사람 이름으로 카드의 댓글(`RootId`)을 만든다. 메시지는 앞뒤 공백을 지우고 1~200자다.
- **Rationale:** REST 경로에는 대화창을 여는 `trigger_id`가 없다. 칭찬 편집처럼 슬래시 명령을 거치면 원본 소유 파일(`server/command.go`의 명령 흐름, `server/api.go`의 대화창 경로)에 손을 더 대야 한다. 자체 모달은 서버 경로 하나와 웹앱 컴포넌트 하나로 끝나고 테스트가 쉽다. 채널 넣기는 칭찬 보내기(`recognition_send.go` `joinSender`)와 같은 규칙이다(명세 Clarifications).
- **Alternatives considered:** `/kudos --celebrate <post_id>` 명령으로 호스트 대화창 열기(원본 소유 파일과 명령 파서 확장), 이모지 반응만 쓰기(설계의 "한 줄 메시지"와 다름).
- 비공개 칭찬 채널은 `describeRecognitionChannel`이 유효하지 않다고 보므로 카드가 올라가지 않는다. 그래도 서버는 비공개 채널의 비멤버를 막는다(명세 US3-3).

## R5. 본인 설정과 기본값

- **Decision:** 사용자 환경설정 `pp_com.okrbest.badges`에 `celebrate_birthday`(없으면 꺼짐)와 `celebrate_anniversary`(없으면 켜짐)를 둔다. 웹앱의 설정 창 등록(`notifications/register.ts`)을 넓힌다. 섹션마다 기본값을 받게 하고, 두 축하 섹션과 읽기 전용 "등록된 날짜" 섹션(호스트의 `PluginConfigurationCustomSection`)을 알림 종류 섹션 뒤에 더한다. 로컬 형식 선언(`types/mattermost-webapp/index.d.ts`)에 사용자 정의 섹션을 더한다. 서버는 팀 멤버의 두 값을 코어 `preferences` 표에서 한 번에 SELECT한다.
- **Rationale:** 013과 같은 곳(설정 창 "칭찬")에서 찾게 한다. 사람 단위 값이라 모든 팀에 같이 적용된다(FR-015). 호스트가 섹션 기본값과 사용자 정의 섹션을 지원한다(`okrbest/webapp/channels/src/types/plugins/user_settings.ts`).
- **Alternatives considered:** 013 알림 종류로 등록(DM 관문의 상한·끄기와 섞이고 기본값이 켜짐으로 고정), 플러그인 표에 저장(설정 창과 따로 놀고 화면을 새로 만들어야 함).
- 기존 `notify_*` 섹션의 기본값(`on`)과 동작은 그대로다.

## R6. 인사 담당자

- **Decision:** 새 표 `rr_celebration_managers(team_id, user_id)`. 설정 API에 `celebration_manager_ids`를 더한다(빼면 유지, 보내면 통째로 바꿈, 그 팀 활성 멤버만 허용, 최대 20명). 설정 탭의 고르기 칸은 기존 `Combobox`에 `Client4.autocompleteUsers`(팀 범위) 결과를 넣어 만든다. 축하 권한은 `admin || (member && 지정됨)`이다. 지정됐지만 팀을 떠났거나 비활성인 사람은 권한이 없고, 설정 탭에 표시만 남는다.
- **Rationale:** 012 리더 직책(`rr_leader_duties`, `leader_duty_ids`)과 같은 저장·API 규칙이다. 사용자 고르기 컴포넌트가 없어 기존 콤보박스를 쓴다.
- **Alternatives considered:** `rr_team_settings`에 배열 열(다른 설정 열과 성격이 달라 012처럼 표를 나눔), 호스트 역할·권한 체계 확장(원본 코드 변경).

## R7. 축하 정보 저장

- **Decision:** 새 표 `rr_celebration_profiles(team_id, user_id, birth_month, birth_day, hire_date, updated_by, updated_at)`, 기본 키 `(team_id, user_id)`. `birth_month`·`birth_day`는 함께 NULL이거나 함께 값이 있고(CHECK), 2월 29일까지 허용한다. `hire_date`는 `DATE`다. 둘 다 NULL이 되면 행을 지운다.
- **Rationale:** 팀 단위 권한과 맞춘다(명세 Assumptions). 생일 연도를 받지 않는다(FR-003).
- **Alternatives considered:** 사람 단위 저장(여러 팀의 인사 담당자가 서로의 값을 덮어씀), 코어 사용자 정의 프로필 속성(사용자가 고르지 않음).

## R8. CSV 등록

- **Decision:** 웹앱은 파일을 텍스트로 읽어(1 MiB까지) `POST /celebrations/import`에 `{csv, apply}`로 보낸다. 서버가 `encoding/csv`로 읽고 검사한다. `apply=false`는 미리보기만 돌려주고, `apply=true`는 같은 내용을 다시 검사해 맞는 줄만 한 트랜잭션으로 저장하고 같은 형식의 결과를 돌려준다. 줄 수는 5,000줄까지다. 요청 본문은 서버에서 2 MiB로 자른다.
- **Rationale:** 플러그인에 파일 업로드 처리가 없고 웹앱 클라이언트는 JSON만 보낸다. 검사 규칙을 서버 한곳(Go)에 두면 미리보기와 반영이 같은 규칙을 쓰고 실제 DB로 시험할 수 있다. 미리보기 상태를 서버에 남기지 않는다(설계의 "빌더에게 맡김").
- **Alternatives considered:** 브라우저에서 파싱해 줄 배열을 보냄(검사가 두 곳으로 나뉨), multipart 업로드(새 처리 코드, 이득 없음).
- 웹앱은 파일을 UTF-8로 엄격히 디코딩하고, 실패하면 `euc-kr`(CP949)로 다시 디코딩한다. 한국어 Excel의 "CSV(쉼표로 분리)" 기본 저장이 CP949이기 때문이다(T027 리뷰). 서버는 계속 UTF-8 문자열만 받는다.
- 머리글은 영어·한국어 둘 다 받고 대소문자·앞뒤 공백을 무시한다. 모르는 열과 이름 없는 열은 무시하고, 아는 열이 두 번 나오면 머리글 오류다(T027 리뷰). BOM을 지운다. 사람은 사용자 이름, `@` 붙은 사용자 이름, 이메일로 찾는다.

## R9. 다가오는 축하와 떠난 사람

- **Decision:** 축하 탭 API가 오늘부터 7일 동안의 회차 날짜마다 같은 대상 계산 함수(R10)를 돌려 "올라갈 카드"와 "본인 설정 때문에 올라가지 않을 카드"를 함께 돌려준다. 팀 활성 멤버가 아닌 사람의 축하 정보는 `left` 목록으로 따로 돌려준다.
- 그해 게시 기록이 있는 카드(오늘 이미 올라간 카드, 올라간 뒤 날짜를 고친 카드)는 목록에서 뺀다. 7일 범위가 해를 넘을 수 있어 올해와 다음 해 기록을 함께 읽는다(T039, 리뷰 Minor 5).
- **Rationale:** 게시와 미리보기가 같은 함수를 쓰면 화면과 실제 카드가 어긋나지 않는다.

## R10. 대상 계산

- **Decision:** 순수 함수 `celebrationsFor(dates []civilDate, people []celebrationPerson, years YearsRule) []celebrationCard`. 입력은 팀 활성 멤버(게스트·봇 제외)와 그 축하 정보, 두 본인 설정이다. 2월 29일은 평년에 2월 28일로 본다. 연차는 원래 축하 날짜의 연도 − 입사 연도이고, 1 이상이며 연차 규칙(`default`: 1·3·5·10, 이후 5의 배수 / `every`: 모든 해)에 들 때만 카드가 된다. 결과는 날짜, 종류(생일 먼저), 사용자 이름 순이다.
- **Rationale:** 경계(2월 29일, 연말연시, 금요일 묶음, 미래 입사일)를 표 테스트로 시험할 수 있다(SC-002).

## R11. 팀 설정 저장

- **Decision:** 마이그레이션 `000009_celebrations`에서 `rr_team_settings`에 `celebrations_enabled boolean NOT NULL DEFAULT true`와 `anniversary_years varchar(16) NOT NULL DEFAULT 'default'`(CHECK `default`·`every`)를 더한다. Go는 014 `WeeklySettings`에 `CelebrationsEnabled`, `AnniversaryYears`를 더한다. 설정 API에는 `celebrations: {enabled, anniversary_years}`(빼면 유지, 보내면 두 필드 모두 필요)를 더한다.
- **Rationale:** 015와 같은 경로다. 참여 장치의 팀 설정이 한 구조체에 모인다.
