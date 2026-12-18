# Verification: 감사 기록과 잔액 조정

DB 연결 값과 로컬 서버 주소·계정은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 실행 방식

- 분류: 기존 작업 재개(전체 결합 흐름의 implement 단계).
- 격리: using-git-worktrees로 `.worktrees/019-audit-adjustment`를 만들었다. 메인 체크아웃은 `master`로 돌렸다(같은 브랜치를 두 곳에 체크아웃하지 않기 위해). `.specify/feature.json`은 `specs/019-audit-adjustment`.
- 실행: executing-plans(순차, TDD). 원장은 `.superpowers/sdd/tasks/progress.md`(git 무시).
- 테스트 DB: 컨테이너 `badges-test-pg-019`(postgres:15-alpine).

## T001 기준선 (2026-12-18, 커밋 `3ac38d0`)

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | golangci-lint 0 issues, 웹앱 lint·타입 통과 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0 | `=== RUN` 884, SKIP 0, FAIL 0. jest 42 suites / 447 tests |
| `make dist` | 0 | 배포판 생성 |
| `cd webapp && npx jest src/styles` | 0 | 26 tests |

## T002 마이그레이션 `000012_audit`

- RED: `audit_store_test.go`의 `TestAuditMigrationRoundTrip`(마이그레이션 파일 없음)과 `TestAuditTableRules`(`rr_audit_log` 없음)가 실패했다.
- GREEN: `go test -race ./server/sqlstore/`(DB 필수) → ok. up·down·up 왕복, 017·018 장부 줄 보존, 새 CHECK가 `adjustment`를 받고 다른 값은 거부, down 뒤 018 네 종류로 되돌아감, category·action CHECK, 같은 팀·한 사람의 요청 키 유일(키가 없는 줄은 겹치지 않음), `detail` 기본값 `{}`을 확인했다. 018 `TestRewardsMigrationRoundTrip`도 그대로 통과했다.

## T003 감사 도우미와 읽기

- RED: `TestAuditLinesWriteAndRead`가 컴파일되지 않았다(`AuditLine`·`addAuditLines`·`ListAuditLines` 없음).
- GREEN: `go test -race ./server/sqlstore/`(DB 필수) → ok. 빈 목록, 한 사람·대상 사람이 없으면 NULL로 저장하고 빈 값으로 읽음, 최근 것부터, 다른 팀 줄 제외, `detail` 왕복(없으면 `{}`), 종류·사람(한 사람 또는 대상 사람) 필터와 둘의 결합, 커서 이어 읽기를 확인했다.
- 판정: `AuditLine.Detail`은 쓸 때 JSON 객체가 되는 아무 값, 읽을 때 `json.RawMessage`다. API가 저장된 JSON을 그대로 내보낸다.
- `TestAuditLinesAreNeverChangedByStoreCode`(저장소 코드에 `rr_audit_log` UPDATE·DELETE·TRUNCATE가 없음)는 앞으로의 변경을 막는 지킴 시험이라 처음부터 통과한다. 위반(`UPDATE rr_audit_log` 주석이 든 임시 파일)을 넣으면 실패하고, 지우면 통과하는 것을 확인했다.

## T004 장부 확장

- RED: `TestListPointEntriesShowsPrivacyAndMemo`가 컴파일되지 않았다(`PointKindAdjustment`·`pointRefAdjustment` 없음, `addPointLine` 인자 수).
- GREEN: `go test -race ./server/...`(DB 필수) → ok. 조정 줄의 memo·한 사람·잔액 반영, 감사 메시지 줄의 `Private`, 공개 칭찬 줄은 `Private` 거짓을 확인했다. 기존 호출 4곳과 018 시험 3곳은 memo 인자(빈 값)만 더했다.
- 첫 GREEN 실행의 실패 1건은 시험의 기대 잔액 오기(17, 실제 10+5+7=22)였다. 기대값을 고쳤다.

## T005 저장소 인터페이스

- 판정: 018 T004와 같이 `AdjustPoints`는 구현하는 T011에서 인터페이스·어댑터에 함께 더한다. 메모리 저장소는 `Store`를 끼워 넣어 넓어진 인터페이스로도 컴파일되므로, 메모리 구현(조정, 감사 줄 모으기)은 그것을 쓰는 핸들러 태스크(T013, T020)에서 더한다.
- `server/audit_store.go`에 `AuditStore`(`ListAuditLines`)와 어댑터를 두고 `RecognitionStore`에 끼웠다. 동작 변경이 없는 전달 코드라 새 시험은 없다. `go vet ./server/...` 통과, `go test ./server/` → ok.

## T006 조정 입력 검증과 오류 ID

- RED: `points_admin_test.go`의 `TestValidateAdjustment`가 컴파일되지 않았다(`rrErrAdjustAmountInvalid`·`validateAdjustment` 없음). 오류 키 개수 시험을 56으로 올렸다.
- GREEN: `go test ./server/ ./server/i18n/` → ok. 금액 0·±1·±100,000·±100,001, 공백 사유, 500자(앞뒤 공백 제거 뒤 포함)·501자, 요청 키 없음·25·26·64·65자·공백 포함을 표 테스트로 확인했다. 새 오류 ID 6개가 ko·en 문구로 이어진다(`TestRecognitionErrorIDsAllTranslate`).
- 서버 i18n 파일은 정렬하지 않고 기존 `badges.server.rr.*` 키 뒤에 새 키만 넣었다(첫 시도의 정렬이 파일 전체 순서를 바꿔 되돌렸다).

## T007·T008 한 사람의 내역 API

- RED: `points_admin_api_test.go`의 `TestPersonPoints*` 6개가 모두 실패했다(라우트 없음).
- GREEN: `go test ./server/` → ok, `go vet ./server/...` 통과. 확인한 것:
  - 거부(403 `rr.forbidden`): 리워드 담당자, 구성원, 게스트, 팀 밖 사람, 떠난 사람, 다른 팀의 팀 관리자. 시스템 관리자는 팀 멤버가 아니어도 200.
  - 요청 오류(400): 잘못된 팀·커서·사용자 ID. 대상 404 `rr.points.person_not_found`: 봇, 게스트, 비활성, 팀 밖, 떠난 사람.
  - 감사 메시지 줄은 `actor_id`·`recognition_id`·`permalink`가 `null`이고 `private: true`이며, 응답 본문 어디에도 그 칭찬 ID가 없다(FR-004, SC-005).
  - 공개 칭찬 줄은 보낸 사람을 보이고, 링크는 관리자가 카드를 볼 수 있을 때만 있다. 교환 줄은 항목 이름, 조정 줄은 조정한 사람과 사유를 보인다.
  - 포인트가 꺼진 팀에서도 200. 20줄 페이지와 커서.
- 판정: 잔액은 `RedeemablePoints`가 함께 돌려주는 `Balance`를 쓴다(조회 한 번으로 잔액·교환할 수 있는 포인트·15분 안 포인트를 얻음).
- `server/api.go`는 `p.initializePointsAdminAPI(apiRouter)` 한 줄만 더했다. 감사 기록 라우트(T020)도 같은 함수에 둔다.

## T009 웹앱 클라이언트와 타입

- RED: `api.test.ts`의 `points admin client` 시험 3개가 실패했다(`getPersonPoints`·`adjustPoints`·`getAuditLines` 없음). 기존 `newRequestKey`가 조정 키 규칙(26~64자)에 맞는지도 확인한다(통과, 새 코드 없음).
- GREEN: `npx jest src/client` → 31/31, `npm run check-types` 통과, eslint 통과. 경로·필터·커서 이스케이프, 설정된 필터만 보냄, 조정 요청 본문을 확인했다.
- 판정: 감사 줄의 `actor_id`·`subject_id`는 비었으면 `null`로 보낸다(타입 `string | null`). T020 서버 응답이 이를 따른다.

## T010 포인트 관리 탭의 "한 사람의 포인트" 묶음

- RED: `tabs.test.ts`의 탭 시험 2개 실패(`points` 없음), `points_admin_tab.test.tsx`는 모듈이 없어 실패했다.
- GREEN: `npx jest src/styles src/components/recognition_admin` → 19 suites/265, 전체 `npx jest` → 43 suites/460, `npm run check-types` 통과. eslint는 오류 0이다. 경고 14개는 모두 원본 소유 파일(`rhs/`, `user_popover/`, `src/index.tsx` 등)의 기존 경고다.
- 첫 GREEN 시도에서 두 가지를 고쳤다. ① 이름이 보이지 않는 줄(교환·감사 메시지)의 행위자까지 이름을 불러왔다. 이름이 보이는 줄(조정, 공개 칭찬·취소)만 부르게 했다(FR-004). ② 요약 줄 글자 크기 14px가 디자인 규칙의 크기 단계에 없어 15px로 바꿨다.
- 스타일: `.PointsAdminTab`은 `.RedemptionsTab`과 같은 공식(토큰 간격, `--center-channel-color-rgb` 투명도)을 따른다. `npx jest src/styles` 통과.
- 미검증: 브라우저 확인은 T028에서 한다.

## T011 조정 저장

- RED: `adjustment_store_test.go` 5개 시험이 빌드 실패했다(`AdjustPoints`·`AdjustmentRequest`·`Adjustment`·`ErrAdjustmentExceedsRedeemable` 없음).
- GREEN: `go test -race ./server/sqlstore -run TestAdjustPoints` → 5/5. 전체 `go test -race ./server/...`(DB) 통과, `go vet` 통과.
- 확인한 것: 늘리기·줄이기의 장부 줄(kind·ref_type·ref_id=감사 줄 id·actor·memo·멱등 키), 잔액, 감사 줄 하나(subject, entity, detail delta·reason·balance_after, request_key), 잔액 기록이 없는 사람, 15분 안 포인트를 뺀 줄이기 한도(거절하면 감사 줄 없음, 같은 키로 다시 성공), 같은 키 두 번은 처음 결과(다른 관리자·다른 팀은 별개), 이번 달 지급 양·교환 기간 수·열린 신청 수 그대로(FR-008).
- 서버 `AuditStore` 인터페이스와 어댑터에 `AdjustPoints`를 더했다. 메모리 구현은 T013에서 한다.
- `golangci-lint`가 T003에서 들어온 3건(`cancelled` 철자 2건, 시험의 `os.ReadFile` gosec 1건)을 알려 기존 방식대로 `nolint` 주석을 달았다. 이제 0 issues다.

## T012 조정 동시 시험

- 시험(`adjustment_store_test.go`): `TestRaceLoweringAndRedemption`(60P에 40P 교환과 −40 조정 동시, 8팀), `TestRaceLoweringAtTheFifteenMinuteEdge`(15분 경계 칭찬 취소와 −60 조정 동시, 12팀), `TestRaceTheSameKeyTwice`(같은 키 동시 두 번, 8팀). 매번 음수 0, 장부 합계=잔액, `PointMismatches` 빈 목록, 30초 안에 끝남(멈춤 0)을 확인한다.
- 잠금은 T011에 이미 있어 처음부터 통과했다(`-race -count=3` 9/9). 시험이 잡는지 보려고 `AdjustPoints`에서 잔액 검사를 잠금 앞으로 옮기자 `TestRaceLoweringAndRedemption`이 두 번 모두 실패했다("60P cannot pay 40P twice"). 되돌린 뒤 diff가 없음을 확인했다. 이 변형에서 나머지 둘은 통과한다. 칭찬 취소는 칭찬 행을 따로 잠그고, 같은 키 중복은 유일 인덱스가 막기 때문이다.
- 전체 `go test -race ./server/...`(DB) 통과, `golangci-lint` 0 issues.

## T013 `POST /points/adjustments`와 조정 DM

- RED: `points_admin_api_test.go`의 새 시험 5개가 실패했다(경로가 없어 404).
- GREEN: `go test -race ./server -run TestAdjust` → 5/5. 전체 `go test -race ./server/...`(DB) 통과, `go vet` 통과, `golangci-lint` 0 issues.
- 확인한 것
  - 호출자: 리워드 담당자·구성원·게스트·팀 밖·탈퇴자·다른 팀 관리자는 403이고 아무것도 바뀌지 않는다(SC-005). 시스템 관리자는 된다.
  - 요청: 팀 ID, 본문, 대상 ID, 요청 키(없음·짧음)가 잘못되면 400 `rr.request.invalid`(field 없음).
  - 금액: 0, 소수, 문자열, 범위 밖, 없음은 `rr.adjust.amount_invalid`/`delta`.
  - 사유: 공백뿐이면 `reason_required`, 501자면 `reason_length`.
  - 자기 조정은 403 `rr.adjust.self`. 봇·게스트·비활성·팀 밖·탈퇴자 대상은 404.
  - 성공 응답: entry 모양, 잔액, 교환 가능 포인트. 사유는 앞뒤 공백을 뺀다.
  - 같은 키로 다시 보내면 같은 본문이고 DM은 보내지 않는다.
  - 줄이기 한도를 넘으면 409이고, 문구에 금액이 없고 DM도 없다.
  - 포인트가 꺼진 팀에서도 된다.
  - DM은 받는 사람의 언어로 보낸다(ko 늘리기, en 줄이기). 내용은 조정한 사람·양·사유 인용·지금 포인트다.
  - 알림을 꺼 둔 사람도 DM을 받고, 알림 설정은 읽지 않는다(FR-009).
  - DM이 실패해도 조정은 남는다. 로그에는 user_id와 kind만 있고 금액·사유는 없다(FR-019).
- 판정: 응답 `entry.id`가 내역 목록의 장부 줄 ID와 같도록 `sqlstore.Adjustment`에 `LineID`를 더했다. 같은 키 조회는 장부의 유일 멱등 키로 잇는다. 저장 시험에 `LineID` 단언을 먼저 넣어 빌드 실패(RED)를 본 뒤 고쳤다.

## T014 본인 포인트 탭의 조정 줄

- RED: `TestMyPointsShowAdjustments` 실패(`reason` 없음). `points_tab.test.tsx`의 조정 줄 시험 실패(조정한 사람 이름을 불러오지 않음).
- GREEN: `go test -race ./server -run TestMyPoints` 통과. `npx jest src/components/recognition_panel src/styles` → 10 suites/111. 전체 `npx jest` → 43 suites/461. `check-types`·eslint 종료 코드 0, `golangci-lint` 0 issues.
- 확인한 것: `/points/me`의 조정 줄에 `actor_id`·`reason`이 있고 다른 줄에는 `reason`이 없다(FR-010). 패널 줄은 "관리자 조정 · {이름}", 둘째 줄 "사유: …", 금액 −5P/+10P, 링크 없는 줄이다. 모르는 사람은 "알 수 없는 사용자"로 보인다. 조정한 사람 이름을 불러온다.
- 판정: 사유 줄 문구 키 `rr.points.entry.adjustment_reason`을 더했다(계약에는 `rr.points.entry.adjustment`만 적혀 있다). 금액 칸은 세 줄에 걸치도록 `grid-row: 1 / span 3`으로 바꿨다.
- 미검증: 브라우저 확인은 T028에서 한다.

## T015 조정 대화상자

- RED: `adjust_dialog.test.tsx`는 모듈이 없어 실패했다. `points_admin_tab.test.tsx`의 조정 흐름 시험은 [포인트 조정] 단추가 없어 실패했다.
- GREEN: 대화상자 시험 7개, 탭 시험 8개 통과. `npx jest src/styles src/components/recognition_admin` → 20 suites/273, 전체 `npx jest` → 44 suites/469. `check-types` 종료 코드 0, eslint 경고 0.
- 확인한 것
  - 늘리기(기본)·줄이기와 조정 뒤 포인트(70P·55P), 줄이기 도움말("지금 쓸 수 있는 포인트 40P까지…").
  - [조정] 활성 조건: 1~100,000 정수, 줄이기는 교환 가능 포인트 이하, 사유가 공백이 아님.
  - "사유와 조정한 사람 이름은 준호 님에게 보여요." 안내, 글자 수(0/500).
  - 보내는 본문: 사유는 앞뒤 공백을 빼고, delta는 부호가 붙고, 요청 키는 26자 이상이다.
  - 서버 `field` 오류는 해당 칸 아래(`aria-invalid`)에 보이고 초점이 그 칸으로 간다. 다시 시도해도 같은 요청 키를 쓴다. `field`가 없는 오류와 네트워크 오류는 `role="alert"` 문장으로 보인다.
  - Esc·[취소]로 닫는다. 탭에서는 닫으면 [포인트 조정] 단추로 초점이 돌아온다.
  - 성공하면 대화상자를 닫고, 내역 맨 위에 조정 줄이 생기고, 잔액 줄이 바뀌고, 상태 영역에 "준호 님의 포인트를 10P 늘렸어요."가 나온다.
- 판정
  - 글자 수는 앞뒤 공백을 포함한 입력 그대로 센다(`maxLength`와 같은 기준).
  - "감사 기록도 다시 읽는다"는 감사 기록 묶음을 만드는 T021에서 잇는다.
- 미검증: 실제 react-bootstrap 모달의 초점 가두기와 브라우저 동작은 T028에서 확인한다.

## T016 설정 저장 감사

- RED: `TestSaveSettingsAuditsPointChanges`(`recognition_store_test.go`)와 `TestSaveSettingsAuditsRewardManagers`(`org_store_test.go`)가 감사 줄 0개로 실패했다.
- GREEN: 두 시험 통과. 전체 `go test -race ./server/...`(DB) 통과, `golangci-lint` 0 issues.
- 구현: 두 저장 경로가 같은 트랜잭션에서 설정 행을 잠그고 이전 포인트 설정(행이 없으면 기본값)과, 담당자를 저장할 때는 이전 담당자를 읽는다. 저장 뒤 바뀐 포인트 항목을 `points_settings_changed` 한 줄로, 더하거나 뺀 담당자를 한 사람씩 한 줄로 쓴다. 한 사람은 `UpdatedBy`, 시각은 `UpdatedAt`이다. `SaveTeamRecognitionSettings`를 트랜잭션으로 바꿨다.
- 확인한 것: 포인트 없는 요청·같은 값은 0줄, 한도만 바꾸면 한 키, enabled와 원화 가치 함께 바꾸면 한 줄에 두 키, 원화 가치 NULL ↔ 500, 담당자 x 추가 뒤 [a,b]로 바꾸면 세 줄(a·b 추가, x 제외, 중복 ID는 한 번), 담당자 생략·같은 집합은 0줄, 포인트와 담당자를 함께 바꾸면 포인트 줄 하나와 담당자 줄.
- 판정: 한 번의 저장에서 나온 줄은 같은 시각이라 서로 간 순서를 정하지 않는다. 시험은 집합으로 비교한다.

## T017 리워드 항목 감사

- RED: 새 시험 `TestRewardChangesAreAudited`·`TestRewardUpdateAuditsEachField`(`reward_store_test.go`)가 빌드 실패했다(`CreateReward`가 한 사람 ID를 받지 않음).
- GREEN: 두 시험 통과. 전체 `go test -race ./server/...`(DB) 통과, `go vet` 통과, `golangci-lint` 0 issues. 018 리워드·교환 시험은 호출부 인자만 맞추고 그대로 통과한다.
- 구현
  - `CreateReward(r, actorID)`는 트랜잭션으로 바꿔 `reward_created` 줄을 쓴다(name·price·stock·limit).
  - `UpdateReward(…, at, actorID)`는 잠근 이전 행과 비교해 바뀐 항목만 `changes`에 담는다. active만 바뀌면 `reward_hidden`·`reward_shown`, 다른 항목과 함께면 `reward_updated` 한 줄이다.
  - `PutRewardImage(…, at, actorID)`는 `reward_image_set`, `DeleteRewardImage(teamID, id, at, actorID)`는 지운 이미지가 있을 때만 `reward_image_removed`를 쓴다.
  - 인터페이스·어댑터·핸들러(호출자 ID와 시각 전달)·메모리 저장소를 맞췄다. 호출부 변경은 sqlstore 시험 32곳과 API 시험 1곳이고, 인자만 더했다.
- 확인한 것: 추가 한 줄, 가격만 바꿈 → price만, 같은 값 → 0줄, 숨기기·다시 보이기, 숨기기와 가격·재고·한도 함께 → 한 줄, 모든 항목의 키 이름과 NULL 표기, 이미지 올리기·지우기, 없는 이미지 지우기·다른 팀 항목 → 줄 없음.
- 핸들러가 호출자 ID를 넘기는지 보는 `TestRewardChangesNameWhoMadeThem`을 더했다. 처음부터 통과해서, 수정 핸들러가 빈 ID를 넘기게 바꿔 실패하는 것을 확인하고 되돌렸다.
- 판정: 이미지 지우기는 시각을 받지 않았으므로 `at` 인자를 더했다(핸들러가 `model.GetMillis()`를 넘김).

## T018 교환 신청 감사

- RED: `TestRedemptionStepsAreAudited`가 감사 줄 0개로 실패했다.
- GREEN: 통과. 전체 `go test -race ./server/...`(DB) 통과, `golangci-lint` 0 issues.
- 구현: `RequestRedemption`은 새 신청을 넣은 트랜잭션에서만 `redemption_requested`를 쓴다(한 사람·대상 = 신청자). `ChangeRedemption`은 상태를 바꾼 트랜잭션에서 전환마다 한 줄을 쓴다(한 사람 = 처리한 사람, 대상 = 신청자). detail은 reward_name·price에, 승인·지급 메모는 `note`, 반려 사유는 `reason`이다. 메모가 없으면 키를 넣지 않는다.
- 확인한 것: 신청·승인·지급 완료 세 줄, 같은 요청 키 재전송과 이미 처리된 신청의 거부는 줄 없음, 승인 뒤 반려는 승인·반려 두 줄, 신청자의 취소 줄.

## T019 칭찬 숨김 감사

- RED: `TestHidingARecognitionIsAudited`가 감사 줄 0개로 실패했다.
- GREEN: 통과. 전체 `go test -race ./server/...`(DB) 통과, `golangci-lint` 0 issues.
- 구현: `MarkRecognitionPostMissing`을 트랜잭션으로 바꿨다. `post_missing_at IS NULL`일 때만 갱신하고 `RETURNING team_id`로 처음 숨긴 것인지 안다. 처음이면 받는 사람마다 `recognition_hidden` 줄을 쓴다(한 사람 비움, 대상 = 받는 사람, entity recognition/id, detail `{}`, 시각 = 삭제 시각). 이미 숨겨졌으면 줄 없이 nil, 없는 칭찬은 `ErrRecognitionNotFound`다.
- 확인한 것: 받는 사람 둘 → 두 줄, 두 번 숨김 → 추가 줄 없음, 첫 숨김 시각 유지, 없는 칭찬 → `ErrRecognitionNotFound`(기존 시험), 15분 안 취소(`CancelRecognition`) → 칭찬 감사 줄 없음.
- 훅: 잠금 경로와 잠금 실패 경로(`hideRecognitionOfDeletedCard`)는 모두 이 저장소 메서드를 부르므로 둘 다 기록된다. 기존 `TestHostDeletesCardLater`·`TestHostDeletesCardWhenItCannotLock`가 두 경로의 호출을 확인한다.
- 감사 메시지 카드: `TestHostDeletesThankYouCardLater`(잠금·잠금 실패 둘 다)를 더했다. 기존 동작이라 처음부터 통과했다. 훅의 공개 범위와 카드 id 검사를 함께 없애면 실패하는 것을 확인하고 되돌렸다. 공개 범위 검사만 없애면 통과한다. 감사 메시지는 카드 id가 없어 카드 id 검사도 막아 주기 때문이다.

## T020 `GET /audit`

- RED: `TestAuditChecksTheCaller`·`TestAuditChecksTheRequest`·`TestAuditLines`·`TestAuditPages`가 경로가 없어(404) 실패했다.
- GREEN: 통과. 전체 `go test -race ./server/...`(DB) 통과, `golangci-lint` 0 issues.
- 구현: `server/audit_api.go`의 `getAudit`. 경로 등록은 `initializePointsAdminAPI`에 한 줄을 더했다(`server/api.go`는 그대로). 검사 순서는 team id·category·user_id·cursor 400 `rr.request.invalid` → `adminAccess` 403. 50줄씩 최근 것부터, 51번째가 있으면 `next_cursor`. 빈 actor·subject는 null, 빈 detail은 `{}`. 요청 키는 응답에 넣지 않는다.
- 확인한 것: 담당자·구성원·게스트·팀 밖·떠난 사람·다른 팀 관리자 403, 팀 관리자·시스템 관리자 200, 잘못된 팀·종류·사람·커서 400, 종류 필터, 사람 필터(대상 사람·한 사람·종류와 함께), 다른 팀 줄 안 보임, 51줄 → 50 + 커서 → 1.
- 메모리 저장소에 SQL과 같은 규칙의 `ListAuditLines`를 시험 파일에 더했다.

## T021 감사 기록 묶음

- RED: `audit_lines.test.ts`는 모듈이 없어 실패했다. `points_admin_tab.test.tsx`의 감사 기록 시험 8개가 묶음이 없어 실패했다(기존 8개는 통과).
- GREEN: 두 파일 24개 통과. 전체 `npx jest` 45 suites/485 통과, `npm run check-types` 0, `npx eslint src` 오류 0(경고 14는 원본 소유 파일의 기존 경고), `npx jest src/styles` 통과.
- 구현
  - `audit_lines.ts`: `auditLineText`(action마다 `rr.audit.action.<action>` 문장, detail과 대상 이름으로 채움, 바뀐 값은 `rr.audit.change` "이전 → 새")와 `auditActorName`(한 사람 없음 → "시스템", 이름 모름 → "알 수 없는 사용자").
  - 값 표기: 포인트 `{n}P`, 원화 가치 `{n}원`·비면 "없음", 켜짐·꺼짐, 재고 `{n}개`·NULL "무제한", 한도는 018 `rr.rewards.limit_*`·없으면 "없음", 보임·숨김, 빈 글은 "없음".
  - `points_admin_tab.tsx`의 `AuditSection`: 종류 칩 6개(단일 선택, `aria-pressed`, `role=group`), 사람으로 거르기(사람 검색 칸, 고르면 "사람 거르기 지우기" 단추), 바꾸면 처음부터 다시 읽음, 더 보기, 읽기·더 읽기 실패와 다시 시도, 빈 목록, 끝에 늘 "019 이전 기록은 없어요." 조정이 성공하면 `auditReload`를 올려 다시 읽는다.
  - 이름은 탭의 `nameOf`·`loadNames`(칭찬 관리 화면이 `use_fetched_users`로 넘김)로 한 사람과 대상 사람을 함께 불러온다.
  - scss: 칩은 패널 필터 알약 공식(28, r14, 13/600, 선택은 `--button-bg-rgb` 0.08 틴트와 굵기), 인접 간격 8, 포커스 2px 링. 줄은 내역 줄과 같은 공식이다.
  - i18n: `rr.audit.*` 54개를 ko·en에 더했다.
- 기존 act() 경고(`people_field.ts` setFound)는 HEAD에서도 18번 나는 기존 경고다. 이 태스크에서 새로 생기지 않았다.
- 브라우저 확인은 T028에서 한다.

## T022 원자성 시험

- `TestAuditFailureKeepsEverythingAsItWas`(`server/sqlstore/audit_store_test.go`): 시험 스키마에 감사 표 INSERT를 거부하는 시험 전용 트리거를 걸고(끝나면 지우고, 스키마도 시험 끝에 지워진다) 설정 저장, 리워드 항목 수정, 교환 신청, 교환 반려, 조정, 칭찬 숨김을 차례로 부른다. 모두 오류를 돌려주고, 설정(시간대·갱신 시각 포함)·가격·신청 행·신청 상태·환불 줄·조정 줄·숨김 시각·장부 줄 수·잔액·재고·감사 줄 수가 그대로다. 장부와 잔액도 맞는다.
- 처음부터 통과했다(T011·T016~T019에서 같은 트랜잭션으로 구현함). 칭찬 숨김이 커밋한 뒤 따로 감사 줄을 쓰도록 바꾸면 `recognition_hiding`이 실패하는 것을 확인하고 되돌렸다.
- 전체 `go test -race ./server/...`(DB) 통과, `golangci-lint` 0 issues.

## T023 바뀌지 않는 것

- 기준: `master`와의 갈래점 `238c969`. 코드 변경은 없다.
- 기존 시험 파일 14개의 지운 줄을 모두 읽었다. 시그니처가 바뀐 호출부(`CreateReward`·`UpdateReward`·`PutRewardImage`·`DeleteRewardImage`에 행위자·시각 인자, `addPointLine`에 memo 인자, 메모리 저장소 메서드 시그니처)뿐이다. 예외 하나는 `TestRecognitionErrorIDsAllTranslate`의 오류 키 개수 50 → 56으로, T006에서 새 오류 ID 6개를 등록하며 올렸다(T006 기록). 기대 동작을 바꾼 기존 시험은 없다.
- 017·018 시험(`points_*`, `reward*`, `redemption*`)은 위 호출부 외에 덧붙이기만 했고 모두 통과한다(T022 전체 실행).
- 포인트를 켜지 않은 팀: `recognition_send_test.go`의 변경은 메모리 저장소 필드 한 줄 추가뿐이고, 패널 `points_tab.test.tsx`는 조정 줄 시험 추가뿐이다. 칭찬 보내기·패널 시험은 그대로 통과한다(T021 전체 jest, T022 전체 go test).
- `/papi/v1`: `server/api.go`의 `pluginAPIRouter`에는 ensure·grant·badge-count 세 경로뿐이고 019는 `initializePointsAdminAPI` 등록 한 줄만 더했다. 조정·감사 경로는 `/api/v1` 아래에만 있다(FR-018).
- 분석: 서버와 웹앱에 분석·텔레메트리 코드가 없다(`TrackEvent`·`analytics`·`telemetry` 검색 결과 없음). 조정·감사가 나갈 곳이 없다(FR-018).
- 원본 소유 파일(`server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `components/rhs/`, `components/user_popover/`)과 배포한 마이그레이션 000001~000011은 바뀌지 않았다.

## T024 i18n

- 웹앱 `webapp/i18n/{ko,en}.json`: 키 556개씩 같음. 019 새 키 90개(`rr.admin.tab.points`, `rr.points_admin.*`, `rr.adjust.*`, `rr.audit.*`, `rr.points.entry.adjustment*`). 한쪽에만 있는 키 0, 빈 값 0, 새 키의 자리표시자 차이 0, 영어가 한국어에 없는 자리표시자를 쓰는 키 0.
- 서버 `server/i18n/{ko,en}.json`: 키 317개씩 같음. 새 키 9개(조정 오류와 DM 문구). 같은 검사에서 차이 0.
- 검사 방법: 갈래점의 카탈로그와 비교하는 일회용 스크립트(스크래치), `src/components/recognition_admin/i18n.test.ts`(T021 전체 jest), `server/i18n` 시험(T022 전체 go test).
- 동적 키(`rr.audit.action.<action>`, `rr.audit.chip.<kind>`, `rr.audit.settings_field.*`, `rr.audit.reward_field.*`)는 `audit_lines.test.ts`와 탭 시험이 실제 한국어 문장으로 확인한다.

## T025 품질 게이트

| 명령 | 종료 코드 | 결과 | 기준선(T001) 대비 |
|---|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 | 같음 |
| `make check-style` | 0 | golangci-lint 0 issues, 웹앱 lint·타입 통과 | 같음 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0 | `=== RUN` 982, SKIP 0, FAIL 0. jest 45 suites / 485 tests | RUN 884 → 982, jest 42/447 → 45/485. 새 실패 0 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` | 같음 |
| `cd webapp && npx jest src/styles` | 0 | 26 tests | 같음 |

## T026 독립 코드 리뷰

- 리뷰어: 새 맥락의 Opus 서브에이전트(requesting-code-review 양식), 범위 `238c969..5ee08c3`, plan.md Review Focus 전달. 판정: "With fixes".
- 리뷰어가 확인한 강점: 경로마다 같은 트랜잭션의 감사 줄, 조정의 잠금·DB 시계·줄이기 한도·요청 키와 23505 경합 처리, 교착 없음(잔액 행 하나만 잠금), 0줄 조건, 권한, 로그의 금액 없음, 원본 소유 파일 무변경.
- Critical 1(고침): 감사 메시지를 취소하면 칭찬 행이 지워져 `ListPointEntries`의 LEFT JOIN이 NULL이 되고 `private`가 false가 되어, 관리자 응답에 보낸 사람(`actor_id`)이 나갔다(FR-004 위반).
  - RED: `TestCanceledRecognitionLinesArePrivate`(감사 메시지·공개 칭찬을 만들고 둘 다 취소 → 네 줄 모두 private)가 `recognition_cancel` 줄에서 실패했다.
  - 고침: 칭찬 줄은 칭찬이 남아 있고 공개일 때만 private가 아니다(`l.ref_type = 'recognition' AND COALESCE(r.visibility <> 'public', TRUE)`). 칭찬이 아닌 줄은 늘 false다.
  - GREEN: 통과. 전체 `go test -race ./server/...`(DB) 통과, `golangci-lint` 0 issues.
  - 대가: 취소된 공개 칭찬의 줄도 관리자 화면에서 이름 없이 "감사 메시지 받음/취소"로 보인다. 금액은 그대로다. 원장 판정으로 남겼다.
- Important: 없음.
- Minor(미룸, 고치지 않음)
  1. 조정 완료 알림이 서버 결과(`result.entry.delta`) 대신 입력값으로 문장을 만든다. 같은 키로 금액을 바꿔 다시 보내면 첫 조정이 돌아와도 새 금액을 알린다.
  2. 같은 키 재전송으로 돌아온 조정 줄이 이미 목록에 있으면 맨 위에 한 번 더 붙는다.
  3. 설정 행이 아직 없는 팀의 첫 저장 두 개가 동시에 오면 두 번째 감사 줄의 "이전 값"이 기본값으로 적힐 수 있다.
  4. 커밋된 조정을 대상이 팀을 떠난 뒤 다시 보내면 원래 결과 대신 404가 된다.
- 리뷰어가 판단하지 않은 항목과 판정: 원장의 `Final: Ruling:` 줄에 적었다(잠금 실패 경로의 숨김 감사, 감사 줄의 가격·재고, 조정 DM의 알림 상한 제외, down 마이그레이션, 화면·브라우저 확인은 T027·T028).

## T027 web-design-guidelines 검토

- 스킬: `web-design-guidelines`(프로젝트 사본, 고정 스냅샷 `references/command.md`)를 읽고 적용했다. `node .specify/scripts/check-ui-skills.mjs` 결과 빠진 스킬 없음.
- 범위: `recognition_admin/points_admin_tab.tsx`, `adjust_dialog.tsx`, `audit_lines.ts`, `tabs.ts`, `admin_view.tsx`, 공통 `combobox.tsx`·`people_field.ts`, `recognition_admin.scss`의 `.PointsAdminTab`·`.AdjustDialog`, `recognition_panel/points_tab.tsx`와 `recognition_panel.scss` 변경분.
- 지적과 처리
  - `adjust_dialog.tsx`: 보내는 동안 [조정] 단추가 비활성만 되고 진행 표시가 없었다 → 보내는 동안 "조정하는 중…"으로 바꿨다. 시험(`sends the adjustment…`)에 단언을 먼저 더해 실패를 확인하고 고쳤다. i18n `rr.adjust.sending`(ko·en).
  - 판정: [조정]은 금액·사유가 맞을 때만 활성이다. 지침("요청 시작 전까지 활성")과 다르지만 ui.md 2절 계약이 정한 동작이다. 칸 오류는 칸 아래에 보이고 초점이 그 칸으로 간다.
  - 판정: 감사 기록의 종류·사람 필터와 한 사람 선택은 URL에 남기지 않는다. 탭은 `readTab`으로 URL에 남는다. 필터는 문의 대응 중 잠깐 쓰는 상태이고 호스트 라우터를 바꾸지 않는다.
  - 판정: 목록은 50줄씩 더 보기로 늘어난다. 가상화는 하지 않는다(관리자가 직접 더 불러온 만큼만 그림).
  - 판정: 읽는 중 표시는 기존 칭찬 관리 탭들과 같은 `RecognitionAdmin__skeleton`(장식, `aria-hidden`)이다. 새 공통 동작은 만들지 않았다.
  - 판정: 대화상자 스크롤 동작(`overscroll-behavior`)은 호스트 `Modal`이 맡는다.
- 통과 항목: 칩 `aria-pressed`·`role=group`·이름, 호버·`:focus-visible` 2px 링·`touch-action`, 전환 속성 지정(80ms 배경), 입력 칸 라벨(`htmlFor`), 금액 `inputMode=numeric`·`autoComplete=off`, 시각 `Intl`(`formatDate`)·숫자 `formatNumber`, 시각·금액 `tabular-nums`, 긴 사유·문장 `overflow-wrap: anywhere`와 `min-width: 0`, 카드 링크는 `<a href>`(보조 키 클릭은 브라우저에 맡김), 알림 `role=status`·`aria-live=polite`, 오류 `role=alert`, 지우기 뒤 초점을 사람 칸으로 돌림.
- 검사: `npx jest src/components/recognition_admin` 263 통과, `eslint` 오류 0, `check-types` 0.
- 브라우저 확인은 T028에서 한다.

## T028 로컬 서버 확인 (2026-12-18)

- 승인: 배포와 SQL(시험 팀 칭찬 시각 앞당기기, 끝난 뒤 시험 팀 `rr_` 행 정리)을 사용자에게 받았다. 실제로 15분을 기다렸으므로 시각 앞당기기 SQL은 쓰지 않았다.
- 환경: 로컬 12.2 서버, 플러그인 0.3.0을 `make deploy`로 두 번 배포했다(두 번째는 아래 버그 수정 뒤). 시험 팀 하나에 A(팀 관리자), M(리워드 담당자), B·C(구성원)를 만들었다. 화면은 Playwright(쿠키 로그인, ko-KR, 1280×900)로 봤다.
- 찾아 고친 버그: 포인트 설정을 처음 저장하면 감사 줄에 "1P의 원화 가치 0원 → 없음"이 거짓으로 들어갔다. 원인은 행이 없을 때도 sqlx `Get`이 `*int` 칸을 미리 채운 것이다. 수정 `5b836c2`, 회귀 시험 `TestFirstSettingsSaveAuditsOnlyWhatChanged` RED→GREEN. 수정 전에 남은 거짓 줄 하나는 정리 SQL로 함께 지웠다.
- 단계별 결과
  1. 포인트를 켜고 C→B 공개 칭찬 30P, 감사 메시지 20P를 보냈다.
  2. 설정 변경(월 지급 한도 100→200, M을 담당자로 추가), M의 항목 생성·가격 변경(30P→40P)은 화면 대신 **API로** 했다. 감사 줄 5개가 생겼다. 교환 신청·승인·반려는 포인트가 15분 뒤에 쓸 수 있게 되므로 6단계 무렵에 했다. 한 신청을 승인하고 반려할 수는 없으므로 신청 두 건을 만들어 하나는 승인, 하나는 반려했다(반려 전에 A가 +40P 조정).
  3. 탭에서 B를 찾으면 내역이 보이고, 감사 메시지 줄에 보낸 사람 이름이 없다. 감사 문장이 맞고 "019 이전 기록은 없어요."가 보인다. **SC-001**: 페이지 로드→탭 6,962ms, 탭→내역 466ms(스크립트 입력). 30초 안.
  4. +10P 조정: 제목 "포인트 조정 · B 시험", 안내 문구, "조정 뒤 포인트 60P". **SC-002**: 대화상자 열기→완료 571ms(스크립트 입력). 1분 안. 알림 "B 시험 님의 포인트를 10P 늘렸어요.", 맨 위 조정 줄, 초점이 [포인트 조정]으로 돌아옴. B의 DM "A 시험 님이 포인트를 10P 늘렸어요. 지금 포인트는 60P예요. > 사유: 행사 상품 지급 누락". B의 패널 줄 "관리자 조정 · A 시험 | 사유: …".
  5. 지금 쓸 수 있는 포인트(10P, 새 칭찬 30P 대기 중)보다 많이 줄이면 409 `rr.adjust.not_enough_redeemable`. A의 자기 조정은 API 403 `rr.adjust.self`. 화면에서는 대화상자가 열리고, 보내면 "자기 포인트는 조정할 수 없어요."가 보이며 잔액은 그대로다. M의 조정·감사 읽기는 403 `rr.forbidden`.
  6. 칩 [교환 신청]은 신청 2·승인·반려 줄만, [칭찬 숨김]은 숨김 줄만, [잔액 조정]은 조정 2줄만 보인다(`aria-pressed=true`). 사람 M으로 거르면 M이 한 줄과 M이 대상인 담당자 추가 줄이 보이고, 지우면 전체 12줄로 돌아온다. 반려 줄에 사유가 붙는다. 반려 뒤 B는 잔액 90P, 지금 쓸 수 있는 포인트 60P다(환불 40P).
  7. 20:56 공개 카드 글을 지우니 "시스템 · 카드가 지워져 B 시험 님이 받은 칭찬을 숨겼어요" 줄이 생겼다(행위자 없음, 대상 B). 잔액은 그대로다.
  8. M의 관리 화면 탭은 설정·회사 가치·리워드·교환 신청, B는 설정·회사 가치다. 둘 다 `?tab=points`로 가도 포인트 관리 묶음이 없다. 포인트를 끄면 A에게 포인트 관리 탭이 남고 "포인트 사용 켜짐 → 꺼짐" 줄이 생긴다.
  9. 밝은 테마와 어두운 테마(onyx)에서 탭·대화상자·패널을 캡처해 봤다. 어두운 테마 계산값: 칩 28px·반지름 14px·13px, 선택 칩 글자 rgb(60,102,196)과 배경 8% 틴트, 줄 13/20px. 줄이기 도움말 "지금 쓸 수 있는 포인트 10P까지 줄일 수 있어요."
- 정리: 소켓 API로 시험 사용자 4명과 팀을 영구 삭제했다. 승인받은 SQL 한 트랜잭션으로 시험 팀의 `rr_` 행을 지웠다(칭찬 3·받는 사람 3·글 3, 장부 8, 잔액 2, 교환 2, 항목 1, 담당자 1, 감사 13, 회사 가치 2, 팀 설정 1). 남은 행 0. 임시 비밀번호·토큰 파일을 지웠다.
- 하지 못한 것: 테마 되돌리기는 로컬 소켓 API에 환경 설정 삭제 경로가 없어 404가 났다. 사용자를 영구 삭제하면서 환경 설정도 함께 지워졌다. 시간 측정은 스크립트 입력이라 사람의 입력 시간은 들어가지 않는다.

## T029 수렴 (speckit-converge)

- 방식: spec FR-001~021·SC-001~006, plan의 결정, tasks T001~T028을 현재 코드와 대조했다(읽기 전용). 결과는 **수렴**이다. tasks.md에 덧붙인 일은 없다.
- 확인한 근거
  - FR-012: 감사 동작 16종(`server/sqlstore/audit_store.go`의 상수)마다 쓰는 곳(조정·설정·담당자·항목·이미지·교환 다섯 동작·숨김)과 저장소 시험이 있다.
  - FR-019: 바뀐 서버 파일의 로그·오류 문자열에 잔액·금액 값이 없다(고정 문구뿐).
  - FR-020: 조정 시험이 끝날 때마다 `requireNoMismatch`로 매일 대조와 같은 조회가 비어 있음을 본다.
  - FR-001·FR-016·FR-009·FR-010: T028 로컬 확인(포인트를 끈 뒤 탭 유지, "019 이전" 안내, DM, 패널 줄).
- 성공 기준
  - SC-001: 통과. 탭→내역 466ms, 페이지 로드 포함 약 7.4초(T028, 스크립트 입력). 30초 안.
  - SC-002: 통과. 대화상자 열기→완료 571ms(T028, 스크립트 입력). 사람의 입력 시간은 재지 않았다.
  - SC-003: 통과. 경로별 줄 수 시험(T016~T019)과 쓰기 실패 시험 `TestAuditFailureKeepsEverythingAsItWas` 6개 경로(T022).
  - SC-004: 통과. `TestRaceLoweringAndRedemption`, `TestRaceLoweringAtTheFifteenMinuteEdge`, `TestRaceTheSameKeyTwice`(음수 잔액·중복 0, 장부 합계=잔액).
  - SC-005: 통과. 세 API의 담당자·구성원·게스트·다른 팀 관리자 거부 시험, 자기 조정 403, `TestPersonPointsHidesTheSenderOfThankYouMessages`, `TestCanceledRecognitionLinesArePrivate`. T028에서도 M 403, 자기 403을 봤다.
  - SC-006: 통과. 현재 HEAD(`ecbed86`)에서 `make check-style` 0, `make test` 0(Go RUN 984·FAIL 0, jest 45/485), `make dist` 0, `npx jest src/styles` 26 통과. T025(RUN 982) 대비 늘어난 2개는 T026·T028 회귀 시험이다.

## T030 문서

- `spec-docs/recognition/HANDOFF.md` 4-3절: 019~022 분할 결정, 019 상태 표, 020 이후로 넘기는 사항(끈 팀의 잔액 화면, 감사 줄을 남길 새 경로, 비활성 사용자 찾기, 15분 뒤 숨김의 지운 사람 미상, 미룬 작은 개선, 미검증).
- `spec-docs/recognition/03-roadmap.md` 3단계: 019~022 분할과 만료·보너스 미룸 결정, 019 완료.
- `spec-docs/recognition/02-design.md` 5.5 잔액 조정 [결정], 7절 `rr_audit_log` 실제 열(`000012_audit` 기준).
- 검사: `git diff --check` 문제 없음. 쪽수(20개씩·50줄씩)와 상수 이름은 코드와 대조했다.

## T031 마무리

- 사용자 승인(2026-12-18)을 받아 `019-audit-adjustment`를 push하고 PR #23(https://github.com/okrbest/okrbest-plugin-badges/pull/23)을 만들었다. 반영은 rebase merge로 한다.
- 병합 뒤 worktree와 테스트 DB 컨테이너 `badges-test-pg-019`를 정리한다.
