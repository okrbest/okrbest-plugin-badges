---

description: "007 칭찬 기반 실행 태스크"
---

# Tasks: 칭찬 기반(팀 칭찬 설정·회사 가치·관리 화면 골격·한글 명령 확인)

**Input**: `specs/007-recognition-foundation/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**:
- 서버 저장소·API와 웹앱 순수 함수·렌더링은 TDD로 만든다(constitution IV). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 클릭·키보드 상호작용, 대비, 로캘 표시는 로컬 12.2 서버에서 직접 확인하고 자동 테스트와 따로 기록한다(research R11).

**Organization**:
- 마이그레이션, 권한 판정·오류 응답, 웹앱 클라이언트, 관리 화면 틀은 US1~US3이 함께 기대므로 Foundational에 둔다.
- US3(구성원 읽기 전용·권한 경계)은 US1·US2의 API와 화면 위에서 권한 표 전체를 확인한다.
- US4(`/칭찬` 확인)는 다른 스토리와 독립이며 병합되는 코드를 만들지 않는다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·소켓 경로·토큰·계정은 파일·커밋·verification.md에 쓰지 않는다
- 원본 소유 파일(`server/api.go`, `server/store.go`, `webapp/src/index.tsx`, `webapp/src/client/api.ts`)에는 등록·연결 몇 줄만 더하고 기능 코드는 새 파일에 둔다(plan 프로젝트 검토)
- 웹앱 문자열은 `webapp/i18n/{ko,en}.json`, 서버 오류 메시지는 `server/i18n/{ko,en}.json`에 함께 추가한다
- 색은 호스트 테마 변수, 간격은 `var(--okr-space-n, <px>)`, 글자는 `DESIGN.md` 4.2 스케일만 쓴다([contracts/ui.md](contracts/ui.md))
- PR 생성과 `master` 반영은 각각 사용자 승인 뒤에 한다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US4)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree를 준비하고 기준선을 잰 뒤 verification.md를 시작한다.
  - 메인 체크아웃을 `master`로 돌리고 `.worktrees/007-recognition-foundation`에 `007-recognition-foundation`을 체크아웃한다. `.specify/feature.json`을 다시 만든다.
  - `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, PostgreSQL 15 테스트 컨테이너를 띄운다.
  - 기준선: `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`의 종료 코드와 요약을 `specs/007-recognition-foundation/verification.md`에 적는다.
  - 커밋: `docs(007): start verification record`.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 모든 스토리가 쓰는 스키마, 권한·오류 응답, 웹앱 클라이언트, 관리 화면 틀

- [X] T002 마이그레이션 `000002`를 TDD로 만든다.
  - 먼저 `server/sqlstore/recognition_store_test.go`에 테스트를 쓴다: 마이그레이션 뒤 두 테이블이 있고, 같은 팀에서 대소문자·앞뒤 공백만 다른 이름을 두 번 넣으면 유일 인덱스가 거부한다. RED를 본다.
  - `server/sqlstore/migrations/000002_recognition_foundation.up.sql`·`.down.sql`을 쓴다. 열과 인덱스는 [data-model.md](data-model.md)의 `rr_team_settings.team_id`·`rr_team_settings.recognition_channel_id`·`rr_team_settings.timezone`·`rr_team_settings.updated_by`·`rr_team_settings.updated_at`, `rr_values.id`·`rr_values.team_id`·`rr_values.name`·`rr_values.description`·`rr_values.emoji`·`rr_values.sort_order`·`rr_values.active`·`rr_values.created_by`·`rr_values.created_at`·`rr_values.updated_by`·`rr_values.updated_at`, 인덱스 `idx_rr_values_team_name`·`idx_rr_values_team_order`를 따른다.
  - down을 적용한 뒤 다시 up이 되는지 확인한다. `000001`은 건드리지 않는다.
  - 커밋: `feat(sqlstore): add recognition settings and values tables`.
- [X] T003 권한 판정과 오류 응답을 TDD로 만든다.
  - 먼저 `server/recognition_test.go`에 plugintest mock 테스트를 쓴다: `manage_team` 참 → 관리자·멤버, 활성 팀 멤버 → 멤버, 탈퇴(`DeleteAt > 0`) 또는 멤버 아님 → 둘 다 거짓, 팀 멤버가 아니어도 `manage_team` 참(시스템 관리자) → 관리자. RED를 본다.
  - `server/recognition.go`에 판정 함수와 `writeRecognitionError`(오류 `id` → 요청자 로캘 메시지, 선택 필드 `field`·`existing_value`)를 둔다. `server/api.go`의 `APIErrorResponse`에 선택 필드를 더한다(research R2, [contracts/api.md 공통](contracts/api.md#공통)).
  - 오류 키 13개의 ko·en 메시지를 `server/i18n/{ko,en}.json`에 추가하고 기존 카탈로그 테스트(`server/i18n/catalog_test.go`)가 통과하는지 본다. 500 응답에는 내부 오류 문장을 넣지 않는다.
  - 커밋: `feat(server): add recognition permission checks and error responses`.
- [X] T004 [P] 웹앱 형식과 클라이언트를 만든다.
  - `webapp/src/types/recognition.ts`: 설정·채널 유효성·가치·목록 응답·오류 형식([contracts/api.md](contracts/api.md)).
  - `webapp/src/client/api.ts`: 6개 엔드포인트 메서드. 실패하면 오류 본문(`id`, `message`, `field`, `existing_value`)을 담은 예외를 던진다. 기존 메서드는 바꾸지 않는다.
  - `webapp/src/types/mattermost-webapp/index.d.ts`에 `registerNeedsTeamRoute(route, component)` 형식을 더한다.
  - `npm run check-types`로 확인한다. 커밋: `feat(webapp): add recognition client and types`.
- [X] T005 관리 화면 틀을 TDD로 만든다(T004 뒤).
  - 먼저 `webapp/src/components/recognition_admin/index.test.tsx`에 렌더링 테스트를 쓴다: 불러오는 중(`aria-busy`), 불러오기 오류와 [다시 시도], 팀 멤버 아님 안내, 탭 두 개(`role=tablist`, `aria-selected`)와 `?tab=` 값에 따른 선택 탭. RED를 본다.
  - `webapp/src/components/recognition_admin/index.tsx`와 `recognition_admin.scss`를 만든다. 주소의 팀으로 `GET /settings`를 불러와 `can_manage`로 분기하고, 탭 패널 자리에 설정·회사 가치 컴포넌트를 둔다(이 태스크에서는 빈 자리). 탭은 좌우 화살표로 이동한다([contracts/ui.md 진입과 경로·구성·공통 상태](contracts/ui.md)).
  - `webapp/src/index.tsx`에 `registerNeedsTeamRoute('/admin', …)`와 메인 메뉴 "칭찬 관리"를 등록한다. 메뉴는 현재 팀 이름으로 `/<팀>/com.okrbest.badges/admin`을 연다(research R8).
  - `rr.admin.*` 키를 `webapp/i18n/{ko,en}.json`에 추가한다.
  - 커밋: `feat(webapp): add recognition admin screen shell`.

**Checkpoint**: 스키마·권한·화면 틀이 준비되어 각 스토리를 진행할 수 있다.

---

## Phase 3: User Story 1 - 팀 관리자가 팀 칭찬 설정을 정한다 (Priority: P1) 🎯 MVP

**Goal**: 팀 관리자가 조직 칭찬 채널과 표준 시간대를 보고 저장한다.

**Independent Test**: 팀 관리자로 설정 탭에서 채널과 시간대를 저장하고 다시 열어 값이 유지되는지 확인한다(quickstart 1·2·5-1).

- [X] T006 [US1] 설정 저장소 테스트를 쓴다(RED).
  - `server/sqlstore/recognition_store_test.go`: 행이 없을 때 기본값(채널 없음, `Asia/Seoul`, `updated_at` 0), 저장 후 읽기, 다시 저장하면 갱신, 채널 비우기, `updated_by`·`updated_at` 기록.
  - 규칙 근거: [data-model.md](data-model.md)의 `rr_team_settings.recognition_channel_id`·`rr_team_settings.timezone`·`rr_team_settings.updated_by`·`rr_team_settings.updated_at`.
- [X] T007 [US1] 설정 저장소를 구현한다.
  - `server/sqlstore/recognition_store.go`에 설정 읽기·저장(upsert)을 둔다. `server/store.go`의 `Store` 인터페이스와 어댑터에 연결한다.
  - T006이 통과하는지 본다. 커밋: `feat(sqlstore): store team recognition settings`.
- [X] T008 [US1] 설정 API 테스트를 쓴다(RED).
  - `server/recognition_api_test.go`:
    - `GET /settings`: 기본값, 채널 표시 이름과 `valid`, 무효 이유 4종(`not_found`·`other_team`·`not_public`·`archived`), `can_manage`.
    - `PUT /settings`: 정상 저장, 채널 검증 실패 4종(`rr.settings.channel_invalid`), 시간대 오류·빈 값·`Local`(`rr.settings.timezone_invalid`), 저장된 무효 채널을 그대로 두고 시간대만 바꾸는 저장 성공, 채널 비우기.
  - 규칙 근거: [data-model.md](data-model.md)의 `rr_team_settings.recognition_channel_id`·`rr_team_settings.timezone`. 응답 형식은 [contracts/api.md 팀 칭찬 설정](contracts/api.md#팀-칭찬-설정).
- [X] T009 [US1] 설정 API를 구현한다.
  - `server/recognition_api.go`에 핸들러와 채널 유효성 계산(research R3)을 두고, `server/api.go`에 경로 두 개를 등록한다.
  - T008이 통과하는지 본다. 커밋: `feat(server): add team recognition settings API`.
- [X] T010 [US1] 설정 탭을 TDD로 만든다.
  - 먼저 `webapp/src/components/recognition_admin/settings_tab.test.tsx`: 기본값 표시, 무효 채널 안내(이유별 문구, 아이콘+글), 마지막 변경 표시, 저장 버튼 비활성(변경 없음), 저장 중·저장 완료·검증 오류(`aria-invalid`, `aria-describedby`) 렌더링. RED를 본다.
  - `webapp/src/components/recognition_admin/settings_tab.tsx`:
    - 채널 선택: `Client4.autocompleteChannels`로 검색하고 공개·보관되지 않은 채널만 보인다. "선택 안 함"을 둔다(research R4).
    - 시간대 선택: `Intl.supportedValuesOf('timeZone')`, 미지원이면 저장값·Asia/Seoul·UTC(research R5).
    - 상태: 저장 중, 저장 완료(체크 아이콘+글, `role=status`), 서버 오류의 필드 표시.
  - `rr.settings.*` 키를 ko·en에 추가한다([contracts/ui.md 설정 탭](contracts/ui.md#설정-탭)).
  - 커밋: `feat(webapp): add recognition settings tab`.

**Checkpoint**: US1만으로 팀 설정을 저장하고 확인할 수 있다.

---

## Phase 4: User Story 2 - 팀 관리자가 회사 가치를 만들고 관리한다 (Priority: P1)

**Goal**: 팀 관리자가 가치를 추가·수정·정렬·사용 안 함으로 관리하고, 가치가 없으면 예시 5개로 시작한다.

**Independent Test**: 가치 없는 팀에서 예시를 모두 추가하고, 하나 편집·하나 사용 안 함·순서 변경 후 다시 열어 유지되는지 확인한다(quickstart 1·2·3·5-2).

- [X] T011 [US2] 가치 저장소 테스트를 쓴다(RED).
  - `server/sqlstore/recognition_store_test.go`:
    - 추가: 맨 뒤 순서, 이름 공백 자르기.
    - 이름 중복: 대소문자·공백·사용 안 함 포함. 기존 가치를 돌려준다.
    - 한도: 사용 중 20개, 전체 100개. 두 고루틴의 동시 추가가 한도를 넘지 않는다.
    - 수정: 이름·설명·이모지·사용 여부. 사용 안 함 → 사용 중 전환에도 한도 검사.
    - 순서: 전체 id 집합이 같을 때만 0부터 다시 매김. 다를 때 불일치 오류.
    - 다른 팀의 가치 id는 찾지 못한다.
  - 규칙 근거: [data-model.md](data-model.md)의 `rr_values.name`·`rr_values.description`·`rr_values.emoji`·`rr_values.sort_order`·`rr_values.active`와 검증 규칙 표, research R6·R7.
- [X] T012 [US2] 가치 저장소를 구현한다.
  - `server/sqlstore/recognition_store.go`에 목록·추가·수정·순서 저장을 둔다. 한도 검사는 트랜잭션 안에서 `rr_team_settings` 행을 `FOR UPDATE`로 잠근 뒤 한다. 행이 없으면 기본값 행을 먼저 만든다(이 행은 `rr_team_settings.updated_by`를 빈 문자열, `rr_team_settings.updated_at`을 0으로 둔다. [data-model.md](data-model.md)).
  - `server/store.go`에 연결한다. T011이 통과하는지 본다. 커밋: `feat(sqlstore): store company values`.
- [X] T013 [US2] 가치 API 테스트를 쓴다(RED).
  - `server/recognition_api_test.go`:
    - 길이·형식 오류: `rr.values.name_length`, `rr.values.description_length`, `rr.values.emoji_format`(`field` 포함).
    - 충돌: `rr.values.name_taken`(`existing_value` 포함), `rr.values.active_limit`, `rr.values.total_limit`, `rr.values.order_mismatch`.
    - `rr.values.not_found`: 다른 팀 가치.
    - 응답 형식: `active_count`·`total_count`·한도 값.
  - 규칙 근거: [data-model.md](data-model.md)의 `rr_values.name`·`rr_values.description`·`rr_values.emoji`·`rr_values.active`. 형식은 [contracts/api.md 회사 가치](contracts/api.md#회사-가치).
- [X] T014 [US2] 가치 API를 구현한다.
  - `server/recognition_api.go`에 4개 핸들러를 둔다. `PATCH /values/{id}`는 가치가 실제로 속한 팀으로 권한을 판정한다. `server/api.go`에 경로를 등록한다.
  - T013이 통과하는지 본다. 커밋: `feat(server): add company values API`.
- [X] T015 [P] [US2] 예시와 순서 이동 순수 함수를 TDD로 만든다.
  - 먼저 `webapp/src/components/recognition_admin/examples.test.ts`, `value_order.test.ts`를 쓴다: 예시 5개 순서와 메시지 키, 이미 있는 이름(대소문자·공백 무시)을 건너뛰는 추가 계획, 위·아래 이동과 끝 행 처리. RED를 본다.
  - `webapp/src/components/recognition_admin/examples.ts`, `value_order.ts`를 구현한다. 예시 이름·설명 키 `rr.values.example.*`를 ko·en에 추가한다(설계 5.3절 문구).
  - 커밋: `feat(webapp): add value examples and ordering helpers`.
- [X] T016 [US2] 회사 가치 탭을 TDD로 만든다(T015 뒤).
  - 먼저 `webapp/src/components/recognition_admin/values_tab.test.tsx`: 관리자 목록(이모지·이름·설명·사용 중/사용 안 함 글), "사용 중 n/20", 순서 버튼의 대상 포함 `aria-label`과 끝 행 비활성, 20개 도달 시 추가 비활성과 안내, 빈 상태 예시 5개와 [예시 모두 추가]. RED를 본다.
  - `webapp/src/components/recognition_admin/values_tab.tsx`: 순서 변경 후 포커스 유지와 `aria-live` 안내, 순서 불일치(409)면 목록을 새로 불러온다. 예시 모두 추가는 건너뛴 이름을 안내한다([contracts/ui.md 회사 가치 탭](contracts/ui.md#회사-가치-탭)).
  - 가치 행 스타일은 research R13(이모지 20px, 이름 15/700, 설명 13/18 흐림 2줄)을 따른다.
  - 커밋: `feat(webapp): add company values tab`.
- [X] T017 [US2] 가치 추가·편집 모달을 TDD로 만든다(T016 뒤).
  - 먼저 `webapp/src/components/recognition_admin/value_modal.test.tsx`: 추가·편집 제목과 버튼 이름, 글자 수 표시(이름 30, 설명 200), 이모지 미리보기와 "이모지를 찾을 수 없어요", 서버 필드 오류 표시, 사용 안 함인 같은 이름 가치에 대한 [다시 사용]. RED를 본다.
  - `webapp/src/components/recognition_admin/value_modal.tsx`: 호스트 모달을 쓰고 열 때 이름 칸 포커스, Esc·[취소]로 닫고 여는 버튼으로 포커스를 돌린다. 이모지 미리보기는 `components/utils/emoji.tsx`의 `RenderEmoji`(research R10).
  - 규칙 근거: [data-model.md](data-model.md)의 `rr_values.name`·`rr_values.description`·`rr_values.emoji`. 화면 검증은 서버와 같은 한도를 쓴다.
  - 커밋: `feat(webapp): add value add and edit dialog`.

**Checkpoint**: US1·US2로 관리자 흐름 전체를 쓸 수 있다.

---

## Phase 5: User Story 3 - 구성원은 회사 가치를 보고, 관리할 수 없다 (Priority: P2)

**Goal**: 권한 경계를 화면과 API 모두에서 지킨다.

**Independent Test**: 구성원·팀 관리자·팀 멤버가 아닌 시스템 관리자·다른 팀 사용자로 같은 화면과 API를 시도해 결과를 비교한다(quickstart 2·5-6).

- [X] T018 [US3] 권한 표 전체를 API 테스트로 확인한다.
  - `server/recognition_api_test.go`에 표 기반 테스트를 더한다: 4종 사용자 × (설정 읽기·저장, 가치 읽기·비활성 포함 읽기·추가·수정·순서). 기대값은 [contracts/api.md 공통](contracts/api.md#공통)과 각 엔드포인트의 권한 열을 따른다. 멤버의 `total_count`가 사용 중 수와 같은지도 확인한다.
  - 실패하는 칸이 있으면 해당 핸들러를 고친다. 커밋: `test(server): cover recognition permission matrix`.
- [X] T019 [US3] 구성원 읽기 전용 화면을 TDD로 만든다.
  - 먼저 `index.test.tsx`·`values_tab.test.tsx`에 테스트를 더한다: `can_manage=false`이면 설정 탭은 "팀 관리자만 칭찬 설정을 바꿀 수 있어요", 회사 가치 탭은 사용 중 가치만(순서·편집·추가·개수 없음), 가치가 없으면 "아직 회사 가치가 없어요." RED를 본다.
  - `index.tsx`·`settings_tab.tsx`·`values_tab.tsx`를 고친다. 구성원은 `include_inactive` 없이 목록을 부른다.
  - 커밋: `feat(webapp): show read-only recognition values to members`.

---

## Phase 6: User Story 4 - 유지보수자가 한글 명령 `/칭찬` 사용 가능 여부를 확인한다 (Priority: P2)

**Goal**: 008이 쓸 명령 이름을 사실로 정한다.

**Independent Test**: 임시 빌드에서 `/칭` 자동완성과 `/칭찬`·`/kudos` 실행 결과를 기록한다(quickstart 6).

- [ ] T020 [US4] 임시 빌드로 `/칭찬`을 확인하고 기록한다.
  - 기능 브랜치에서 `spike/hangul-trigger` 임시 브랜치를 만든다(푸시하지 않음). `server/command.go`에 `칭찬`·`kudos` 등록과 고정 응답을 넣고 `make dist`로 만든다(research R12).
  - 로컬 12.2 서버에 올려 웹 자동완성(`/칭`)과 실행(`/칭찬`, `/kudos`)을 확인한다. 모바일은 확인할 수 있으면 확인하고, 아니면 미검증으로 둔다.
  - 기능 브랜치 빌드를 다시 올리고 임시 브랜치를 지운다. `git diff master... -- server/command.go`에 등록이 없는지 확인한다.
  - 결과와 008이 쓸 명령 이름(`/칭찬`+`/kudos` 또는 `/kudos`만)을 `specs/007-recognition-foundation/verification.md`에 적는다. 커밋: `docs(007): record hangul slash trigger check`.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: 다국어 확인, 전체 게이트, 브라우저 확인, UI 검토, 리뷰, 기록, 반영

- [ ] T021 다국어 키 일치를 확인한다.
  - `webapp/i18n/{ko,en}.json`의 `rr.*` 키 집합이 같은지 검사하는 테스트를 `webapp/src/components/recognition_admin/i18n.test.ts`에 둔다. 서버는 기존 카탈로그 테스트로 확인한다(SC-006 자동 부분).
  - 커밋: `test(webapp): check recognition message keys`.
- [ ] T022 전체 품질 게이트를 실행하고 기준선과 비교한다(quickstart 4, SC-007).
  - `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`, `node .specify/scripts/check-workflow-wiring.mjs`. 새 실패 0개를 verification.md에 적는다.
- [ ] T023 로컬 12.2 서버에서 quickstart 5를 수행한다(SC-001·002·004·005·006·007).
  - 1~8번을 직접 수행하고 걸린 시간, 동작 수, 키보드 전용 결과, 라이트·다크 대비 측정값, 로캘별 결과, 권한 결과, 기존 배지 화면 결과를 verification.md에 적는다. 확인하지 못한 항목은 미검증으로 적는다.
- [ ] T024 web-design-guidelines로 UI를 검토한다.
  - 범위: `webapp/src/components/recognition_admin/` 전체와 쓴 공통 컴포넌트(`components/utils/emoji.tsx`, 호스트 모달·버튼 클래스).
  - 지적을 고치고 다시 검사한다. 사용한 스킬, 검토 범위, 결과, 미검증 항목을 verification.md에 적는다.
- [ ] T025 requesting-code-review로 독립 리뷰를 받는다.
  - 범위: `master..HEAD` diff, spec, contracts.
  - 중점: plan 프로젝트 검토의 리뷰 중점(권한 경계, 한도·유일성 경합, 순서 집합 검사, 오류 응답 정보 노출, 접근성·디자인 토큰).
  - receiving-code-review로 Critical·Important를 고치고 다시 검사한다. 고친 결과와 미루는 Minor를 verification.md에 적는다.
- [ ] T026 문서를 갱신한다.
  - `spec-docs/recognition/HANDOFF.md`와 `spec-docs/recognition/03-roadmap.md` 1단계에 007 완료와 `/칭찬` 확인 결과를 적는다.
  - 커밋: `docs(007): record recognition foundation`.
- [ ] T027 PR을 만들고 CI를 확인한 뒤 rebase merge로 반영한다. PR 생성과 반영은 각각 사용자 승인 뒤에 한다.
- [ ] T028 verification-before-completion과 speckit-converge로 SC-001~008을 대조한다. 남은 일은 tasks.md에 추가한다. 끝나면 finishing-a-development-branch로 worktree, 브랜치, 테스트 DB 컨테이너를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → Phase 3(US1) → Phase 4(US2) → Phase 5(US3) → Phase 7. Phase 6(US4)은 Phase 1 뒤 언제든 할 수 있다
- T002는 T006·T011의 전제다. T003은 T008·T013·T018의 전제다. T004는 T005의 전제이고, T005는 T010·T016·T019의 전제다
- 스토리 안에서는 저장소 테스트 → 저장소 → API 테스트 → API → 화면 순서다
- T015는 T004 뒤면 T011~T014와 병렬로 할 수 있다. T016은 T014·T015 뒤, T017은 T016 뒤다
- T018은 T009·T014 뒤, T019는 T010·T016 뒤다
- T022~T025는 T001~T021 뒤, T027은 T022~T026 뒤, T028은 마지막이다

## Parallel Opportunities

- T004(웹앱 형식·클라이언트)는 T002·T003(서버)과 파일이 겹치지 않는다
- T015(순수 함수)는 서버 태스크 T011~T014와 파일이 겹치지 않는다
- T020(`/칭찬` 확인)은 임시 브랜치에서 하므로 다른 태스크와 독립이다
- 실행은 executing-plans로 순서대로 하므로(plan 프로젝트 검토) 실제 동시 편집은 하지 않는다

## Implementation Strategy

- **MVP**: Phase 1~3(US1). 팀 설정 저장과 관리 화면 틀이 동작한다
- **증분**: US2 회사 가치 → US3 권한 경계 확인 → US4 명령 확인 → 다국어·게이트·브라우저 확인·UI 검토·독립 리뷰 → PR·반영
- 운영 서버 업로드는 이 기능에 포함하지 않는다. 1단계 기능을 마친 뒤 0-6 T016으로 한다
