# Verification: 리워드 교환

DB 연결 값과 로컬 서버 주소·계정은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 실행 방식

- 분류: 기존 작업 재개(전체 결합 흐름의 implement 단계).
- 격리: using-git-worktrees로 `.worktrees/018-reward-redemption`을 만들었다. 메인 체크아웃은 `master`로 돌렸다(같은 브랜치를 두 곳에 체크아웃하지 않기 위해). `.specify/feature.json`은 `specs/018-reward-redemption`.
- 실행: executing-plans(순차, TDD). 원장은 `.superpowers/sdd/tasks/progress.md`(git 무시).
- 테스트 DB: 컨테이너 `badges-test-pg-018`(postgres:15-alpine).

## T001 기준선 (2026-12-17, 커밋 `217574e`)

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | golangci-lint 0 issues, 웹앱 lint·타입 통과 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0 | Go 패키지 3개 ok(`server`, `server/i18n`, `server/sqlstore`), `=== RUN` 787, SKIP 0, FAIL 0. jest 37 suites / 354 tests |
| `make dist` | 0 | 배포판 생성 |
| `cd webapp && npx jest src/styles` | 0 | 2 suites / 26 tests |

## T002 마이그레이션 `000011_rewards`

- RED: `reward_store_test.go`의 `TestRewardsMigrationRoundTrip`(마이그레이션 파일 없음)과 `TestRewardTableRules`(`rr_rewards` 없음)가 실패했다.
- GREEN: `go test -race ./server/sqlstore/`(DB 필수) → ok. up·down·up 왕복, 017 장부 줄 보존, 새 CHECK가 `redemption`·`redemption_refund`를 받고 다른 값은 거부, down 뒤 017 두 종류로 되돌아감, 활성 이름의 대소문자 무시 유일, 가격·재고·한도 짝·기간 CHECK, 요청 키 유일, 상태 CHECK를 확인했다.

## T003 장부 도우미

- RED: `TestRedemptionLedgerLineIsKeyedByRedemption`·`TestDBNowMillisMovesWithinATransaction`이 컴파일되지 않았다(`pointRefRedemption`·`dbNowMillis` 없음, `addPointLine` 인자 수).
- GREEN: `go test -race ./server/sqlstore/`(DB 필수) → ok. 017 테스트를 고치지 않고 통과했다. `go vet ./server/...` 통과.
- 키 형식은 017부터 `<kind>:<ref_id>:<user_id>`였다. 바뀐 것은 참조 종류를 인자로 받는 것뿐이다.

## T005 순수 함수

- RED: `rewards_test.go`가 컴파일되지 않았다(`rewardInput`·`rewardPeriodStart`·`validateRedemptionNote` 없음).
- GREEN: `go test ./server/` → ok. 분기 경계(3월 31일 23:59 → 1월 1일, 4월 1일 00:00 → 4월 1일), 4분기, 연, 팀 시간대 차이(서울 4월 1일 03:00 = UTC 3월 31일), 이름 공백 제거, 빈 이모지, 한도 짝·범위·기간, 가격·재고·설명·안내 길이, 반려 사유 필수·메모 500자를 표 테스트로 확인했다.

## T004·T006 저장소 인터페이스와 리워드 권한

- 판정: T004의 `RewardStore`는 빈 인터페이스로 먼저 두지 않고, 메서드를 구현하는 태스크에서 인터페이스·어댑터에 함께 더한다. 테스트용 메모리 저장소는 `Store`를 끼워 넣고 있어 인터페이스가 넓어져도 컴파일된다. 첫 메서드 `RewardManagerIDs`를 T006에서 더했다.
- 판정: 담당자 저장(설정 PUT)은 T029 범위라서, T006 저장소 테스트는 담당자 행을 SQL로 직접 넣는다.
- RED: `TestRewardManagerIDs`, `TestRewardAccess`가 컴파일되지 않았다(`RewardManagerIDs`·`rewardAccessFor` 없음).
- GREEN: `go test ./server/` → ok, `go test -race ./server/sqlstore/ -run TestRewardManagerIDs`(DB 필수) → ok. 팀 관리자·시스템 관리자는 관리, 지정 담당자(활성)는 관리, 인사 담당자만인 사람·구성원은 관리 못 함, 게스트·떠난 사람·팀 밖 사람으로 지정된 경우는 관리 못 함을 확인했다.
- `make check-style` → 0(golangci 0 issues). 처음 실행에서 주석의 `fulfil` 철자 1건을 고쳤다.

## T007 항목 저장

- RED: `TestCreateAndGetReward`·`TestUpdateRewardChangesOnlyWhatIsSent`·`TestHiddenRewardNames`·`TestListRewards`가 컴파일되지 않았다(`Reward` 없음).
- GREEN: `go test -race ./server/sqlstore/ -run Reward`(DB 필수) → ok. 이름·가격만으로 만들면 무제한·한도 없음·이미지 없음·활성(AC1), 활성 이름 충돌은 대소문자 무시로 거부(AC4), 숨기면 구성원 목록에서 빠짐(AC5), 숨긴 항목 이름 재사용 허용·다시 보이게 할 때 충돌 거부, 보낸 필드만 바뀜, 재고·한도·이모지를 없음으로 되돌림, 다른 팀 ID는 찾지 못함, 정렬(활성 먼저, 가격, 이름)을 확인했다.
- AC6(가격을 바꿔도 이미 들어온 신청 가격 유지)은 신청이 필요해 T014에서 시험한다.
- 이름 충돌은 앱 검사 대신 부분 유일 인덱스 위반(23505, 인덱스 이름)으로 판정한다. 동시 저장에서도 한쪽만 성공한다.

## T006 보정: 게스트·비활성 사용자

- 발견: T007 뒤 research R10을 읽다가 `contracts/api.md`의 "게스트와 비활성 사용자는 모두 403"과 T006 테스트(게스트를 구성원으로 기대)가 어긋난 것을 찾았다.
- RED: 테스트를 계약대로 고치자(게스트·비활성 사용자는 member·manage 모두 false) `TestRewardAccess`가 실패했다(게스트 `member:true`).
- GREEN: 관리자가 아니면 활성·비게스트·비봇 팀 멤버만 구성원으로 본다. `go test ./server/` → ok.

## T008 이미지 검사

- RED: `TestCheckRewardImage`가 컴파일되지 않았다(`checkRewardImage` 없음).
- GREEN: `go test ./server/` → ok. 코드로 만든 PNG·JPEG 통과, 4,096px 헤더 통과, 1MB 초과 413, 빈 파일·텍스트·GIF·서명만 PNG인 깨진 파일·4,097px(가로·세로) 415를 확인했다.

## T009 이미지 저장

- RED: `TestRewardImages`가 컴파일되지 않았다(`GetRewardImage` 없음).
- GREEN: `go test -race ./server/sqlstore/`(DB 필수) → ok. 저장·덮어쓰기와 `image_updated_at` 갱신이 함께 일어남, 지우면 행이 없고 버전이 NULL, 이미지 없는 항목 지우기는 오류 아님, 다른 팀 ID로 읽기·쓰기·지우기는 찾지 못함을 확인했다.

## T010 카탈로그 API

- RED: `rewards_api_test.go`의 다섯 테스트가 실패했다(경로 없음).
- GREEN: `go test ./server/...` → ok, `golangci-lint run ./server/...` → 0 issues. 이름·가격만으로 만들기(AC1), 가격 0·이름 65자·같은 이름·한도 짝·잘못된 형(AC4), 담당자·팀 관리자·시스템 관리자만 쓰기(구성원·인사 담당자·게스트·떠난 사람·팀 밖 403), 다른 팀으로 쓰기 403(AC8), 잘못된 팀 ID 400, 포인트 꺼진 팀에서 구성원 빈 목록·담당자는 목록 유지, 활성만·가격순, 숨긴 항목은 담당자만(`include_inactive=1`), `krw_value` 값과 null(AC7), PATCH는 보낸 필드만·null로 재고·한도 해제·빈 이모지 해제·합친 결과 검증·다른 팀 항목 404를 확인했다.
- 오류 문구 13개를 `recognitionErrorKeys`와 `i18n/{ko,en}.json`에 더했다(contracts/messages.md). `TestRecognitionErrorIDsAllTranslate`의 개수 27 → 40.
- 시험 중 발견: 처음 실패 하나는 픽스처가 담당자의 다른 팀 권한 조회를 흉내 내지 않아 생긴 것이라 픽스처를 고쳤다(코드 변경 없음).

## T011 이미지 API

- RED: `TestRewardImageUploadAndServe`·`TestRewardImageRejects`가 실패했다(경로 없음, 404).
- GREEN: `go test ./server/` → ok, golangci 0 issues. PNG를 올리면 버전 주소를 돌려주고 카탈로그에 보임(AC2), 구성원·담당자·팀 관리자·시스템 관리자(팀 밖)는 같은 바이트와 저장한 Content-Type·nosniff·CSP·캐시 헤더를 받음, 팀 밖·게스트·떠난 사람 403(SC-006), 지우면 `{"image_url":null}`과 이후 404, 1MB 초과(파일만 넘음·본문 전체가 넘음) 413, 확장자만 바꾼 텍스트·GIF 415(AC3), 구성원의 올리기·지우기 403, 없는 항목 404, multipart가 아닌 본문 400을 확인했다.
- 린트: `file.Close` 반환값 무시를 명시했고, 이미지 바이트 쓰기의 gosec G705는 올릴 때 내용 검사·nosniff·CSP를 근거로 `nolint` 주석을 달았다.

## T012 웹앱 클라이언트·타입

- RED: `client/api.test.ts`의 리워드 사례 7개가 실패했다(`getRewards is not a function` 등).
- GREEN: `npx jest src/client` → 20/20, `npx tsc --noEmit`·`npx eslint src/client src/types` 출력 없음. 목록(숨김 포함 여부), 만들기, 보낸 필드만 PATCH(null로 해제), multipart 올리기(JSON Content-Type 없음, `image` 필드), 올리기 거부를 `RecognitionApiError`로, 이미지 지우기를 확인했다.
- 판정: "이미지 주소 만들기"는 서버가 버전이 붙은 `image_url`을 주므로 클라이언트에서 따로 만들지 않는다.
- `doJSON`의 요청·오류 처리를 `send`로 옮겨 multipart 올리기도 같은 오류 처리를 쓴다. 기존 13개 사례가 그대로 통과했다.

## T013 관리 "리워드" 탭

- 설계: R14대로 가치 탭·모달 공식(목록 줄, 모달, 필드 오류, 숨긴 묶음은 016 떠난 사람 `details`)을 그대로 썼다. 새 시각 요소는 40px 사각 썸네일(이미지 → 이모지 → 선물 아이콘)과 가격·재고·한도 한 줄뿐이다.
- RED: `tabs.test.ts`(리워드 탭 노출·주소), `reward_modal.test.tsx`(모듈 없음), `rewards_tab.test.tsx`(모듈 없음)가 실패했다.
- GREEN: `npx jest src/components/recognition_admin src/client` → 232/232, `npx tsc --noEmit` 출력 없음, `npx eslint`(자동 수정 뒤) 출력 없음, `npx jest src/styles` → 26/26.
- 확인한 동작: `can_manage_rewards`일 때만 탭(축하 다음), `?tab=rewards`, 목록의 가격·재고·한도 문구, 썸네일 대체 순서, 숨긴 리워드 묶음과 개수, 항목별 고치기 이름, 포인트 꺼짐 안내, 빈 목록 안내, 모달 필드 순서(이미지·이름·설명·이모지·가격·재고·한도·받는 방법), 새 항목은 저장 뒤 이미지 칸이 열림, 원화 미리보기(`5,000원 상당`), 무제한이면 재고 칸 끔, 기간이 없으면 횟수 칸 끔, 서버 필드 오류가 칸 아래와 `aria-invalid`, 1MB 초과 파일은 올리기 전에 막음, 이미지 올리면 모달에 보임, 고치기 저장 뒤 닫힘.
- 기존 `index.test.tsx`는 `?tab=rewards`를 모르는 탭의 예로 썼다. 이제 아는 탭이라 예를 `?tab=unknown`으로 바꿨다.
- 콘솔의 key 경고는 기존 `celebration_import.test.tsx`에서 나온다(리워드 테스트만 돌리면 경고 없음).
- 서버의 `can_manage_rewards`는 T029에서 준다. web-design-guidelines 검토와 브라우저 확인은 T035·T036에서 한다.

## T014 신청 저장

- RED: `redemption_store_test.go`가 컴파일되지 않았다(`undefined: Redemption`, `RequestRedemption` 없음).
- GREEN: `go test -race ./server/sqlstore/ -run 'Redemption|Recent|PriceChange|Concurrent'`(테스트 DB 필수) → ok, `go test -race ./server/...` → ok, `go vet`·golangci 0 issues.
- 확인한 동작: 신청하면 `requested`·신청 때 이름·가격·DB 시계 시각, 잔액 −가격, 재고 −1, 무제한 재고는 그대로, 장부와 잔액 일치(US1 AC1). 15분 안 포인트는 교환할 수 있는 포인트에서 빠짐(AC2). 부족하면 교환할 수 있는 포인트를 담은 오류, 품절, 가격 변경(지금 가격), 숨긴 항목·다른 팀은 없음으로 거부하고 아무것도 바뀌지 않음(AC3·AC4·AC7). 1인당 한도는 사람별, 반려·취소 제외, 새 기간에서 다시 셈(AC5). 같은 키는 한 번만 차감하고 기존 신청을 돌려줌, 같은 키 동시 두 번도 하나(AC6). 가격을 바꿔도 신청 가격은 그대로, 다른 팀은 없음(US4 AC6). 재고 1개에 두 명 동시 → 한 명 품절, 한 사람이 합계를 넘는 두 신청 동시 → 하나만, 잔액 음수 없음.
- 판정: 같은 키 확인을 항목 행 잠금 뒤에 한 번 더 한다. 앞선 신청이 커밋되며 잔액이 줄어 뒤 요청이 "부족"으로 거부되는 일을 막는다.
- 판정: 거부 순서는 숨김 → 가격 변경 → 품절 → 기간 한도 → 포인트 부족이다. 화면 값이 낡았으면 먼저 알려 주고, 포인트 계산은 잔액 잠금 뒤에 한다.
- 린트: `cancelled`는 DB CHECK·열 이름에 정해진 철자라 해당 줄에 `nolint:misspell`과 이유를 달았다.

## T015 처리할 사람

- RED: `TestRedemptionHandlers`가 컴파일되지 않았다(`redemptionHandlers`·`redemptionAdminPage` 없음).
- GREEN: `go test -race ./server/` → ok, golangci 0 issues.
- 확인한 동작: 활성인 지정 담당자(신청자 제외, 게스트·떠난 사람 제외)가 처리한다(US1 AC8). 지정 담당자가 신청자뿐이면 활성 팀 관리자(`SchemeAdmin`, 비활성·떠난 사람·게스트 제외)가 처리하고 시스템 관리자 역할만으로는 넣지 않는다. 신청자 말고 아무도 없으면 빈 목록(US2 AC9, API가 409 `no_handler`로 바꾼다). 200명 뒤 페이지의 팀 관리자도 찾는다.
- 리팩터링: `activeCelebrationMember`의 사용자 판정을 `activeUser`로 옮겨 같이 쓴다. 016 테스트가 그대로 통과했다.

## T016 신청 API

- RED: 저장소 `TestListMyRedemptions`·`TestMyRedemptionPeriodCounts`(메서드 없음)와 API `redemptions_api_test.go`(오류 상수·경로 없음)가 컴파일되지 않았다.
- GREEN: `go test -race ./server/...`(테스트 DB 필수) → ok, golangci 0 issues.
- 확인한 동작: `POST /redemptions`가 201과 신청(`mine: true`)·`redeemable`을 돌려주고, 저장소에 팀 시간대의 월·분기·연 시작과 15분(`recognitionEditWindow`)을 넘긴다. 같은 키는 200과 같은 신청(US1 AC6). 키 없음·65자·허용 밖 문자, 잘못된 `reward_id`는 400. 게스트·팀 밖·떠난 사람 403. 품절·한도 409, 포인트 부족·가격 변경 409와 `existing_value`(교환할 수 있는 포인트·지금 가격), 숨긴 항목 404. 처리할 사람이 없으면 409 `no_handler`(US1 AC8), 포인트가 꺼지면 409 `points_disabled`이고 아무것도 저장하지 않음.
- `GET /redemptions?mine=1`: 본인 것만, 최근 것부터 20개와 `next_cursor`, 담당자용 필드(`user`, `fulfilled_count`) 없음, 포인트가 꺼져도 볼 수 있음, 잘못된 커서 400, 게스트 403. 저장소는 같은 시각이면 ID로 순서를 정하고 다른 팀 신청을 섞지 않는다.
- `GET /rewards`의 `my_period_count`: 항목마다 자기 기간 시작부터 센 대기·승인·지급 신청 수(반려·취소·한도 없는 항목 제외). 만들기·고치기 응답에는 넣지 않는다.
- 오류 문구 6개(`points_disabled`·`sold_out`·`limit_reached`·`not_enough_points`·`price_changed`·`no_handler`)를 더했다. `TestRecognitionErrorIDsAllTranslate`의 개수 40 → 46.
- 판정: 신청 처리기는 `server/redemptions_api.go`에 두고 등록은 `initializeRewardAPI`에서 한다(`api.go`는 한 줄 그대로). `GET /redemptions`의 `status=` 목록은 T023에서 더하므로 지금은 `mine=1`이 아니면 400이다.

## T017 신청 DM

- RED: `rewards_notify_test.go`의 세 테스트가 실패했다(DM 0통, 경고 로그 없음).
- GREEN: `go test -race ./server/...` → ok, golangci 0 issues.
- 확인한 동작: 새 신청이면 신청자에게 `requested`(항목·가격·남은 포인트, 신청자 언어), 신청자를 뺀 지정 담당자마다 `new_request`(신청자 이름·항목·가격·`/<팀 이름>/<플러그인 ID>/admin?tab=redemptions` 링크, 받는 사람 언어 ko·en)를 보낸다(FR-021·FR-022). 지정 담당자가 없으면 팀 관리자에게 가고 시스템 관리자에게는 가지 않는다. 같은 키 재요청(200)은 DM을 보내지 않는다. DM이 실패해도 201이고, 경고 로그에는 신청 ID와 종류만 남고 항목 이름·가격·포인트는 없다(FR-023).
- 013 발송 관문과 하루 상한은 거치지 않는다(`p.mm.Post.DM` 직접 호출, research R11).
- 신청 API 픽스처에 DM 채널·글 기록과 팀 이름 모의를 더했다(`recordDMs`).
- 메모·사유·받는 방법 인용 줄과 나머지 DM 네 종류는 처리·취소 태스크(T022~T024)에서 더한다.

## T018 `GET /points/me` 확장

- RED: 저장소 `TestPointEntriesNameTheRedeemedItem`·`TestOpenRedemptionCount`가 컴파일되지 않았다(`RewardName`·`OpenRedemptionCount` 없음). API `TestMyPointsRedemptions`와 바꾼 `TestMyPointsWhenOff`도 같은 컴파일 실패로 RED였다.
- GREEN: `go test -race ./server/...`(테스트 DB 필수) → ok, golangci 0 issues.
- 확인한 동작: 켜진 팀 응답에 `redeemable`·`pending_recent`·`open_redemptions`(이 팀의 대기·승인 수). 꺼진 팀은 `{"enabled": false, "open_redemptions": n}`. 교환 줄은 `reward_name`(신청에 저장한 이름)을 주고 `recognition_id`·`permalink`는 null이다. 칭찬 줄에는 `reward_name`이 없다(017 응답 모양 그대로).
- 발견·수정: 017 `ListPointEntries`는 `ref_id`를 언제나 칭찬 ID로 읽었다. 교환 줄이 생기면 신청 ID로 칭찬을 찾다 경고 로그를 남기게 되므로, `ref_type`이 칭찬일 때만 칭찬 ID를 주고 교환 줄은 `rr_redemptions`에서 이름을 붙인다. 017 저장소·API 테스트가 그대로 통과했다.
- 017 계약 변경: 꺼진 팀 응답에 `open_redemptions`가 더해진다(contracts/api.md "017 확장"). `TestMyPointsWhenOff`의 기대값을 그에 맞췄다.

## T019 웹앱 클라이언트·타입

- RED: `client/api.test.ts`의 교환 사례 4개가 실패했다(`requestRedemption`·`getMyRedemptions`·`newRequestKey` 없음).
- GREEN: `npx jest src/client src/components/recognition_panel src/components/recognition_admin` → 301/301, `npx tsc --noEmit`·`npx eslint` 출력 없음.
- 확인한 동작: 신청은 `POST /redemptions?team_id=`에 `{reward_id, expected_price, request_key}`, 가격 변경 거부의 `existing_value`(지금 가격)를 `RecognitionApiError`로 전달, 내 신청은 `mine=1`과 이스케이프한 커서, `newRequestKey`는 서버 형식(`[A-Za-z0-9_-]{1,64}`)이고 매번 다르다.
- 타입: `Redemption`·`RedemptionRequest`·`RedemptionResult`·`RedemptionList`, 교환 오류 ID 6개, `existing_value`에 숫자, 장부 종류 두 개와 `reward_name`, `MyPoints`의 `redeemable`·`pending_recent`·`open_redemptions`(꺼진 팀에도 `open_redemptions`), `PanelTab`의 `'rewards'`.
- 넓힌 타입에 맞춘 곳: 가치 모달은 `existing_value`가 객체일 때만 겹치는 가치로 읽는다. 패널 목록은 `rewards` 탭에서 칭찬 목록을 그리지 않는다(탭 화면은 T020). 017 포인트 탭 테스트 픽스처에 새 필드를 채웠다.

## T020 패널 "리워드" 탭과 확인 창

- 설계: contracts/ui.md 1절 그대로. 요약은 017 포인트 탭과 같은 모양(라벨 13/20, 값 22/30), 카탈로그는 구분선 행(패딩 12 20)과 40px 정사각 썸네일(r4, `object-fit: cover`), 가격은 오른쪽 고정폭 숫자, 신청 단추는 28 높이 r8 틴트. 새 시각 요소는 없고 017 패널과 관리 화면 썸네일 공식을 이어 썼다.
- RED: `rewards_tab.test.tsx`(모듈 없음), `panel_tabs.test.tsx`의 리워드 탭 두 사례가 실패했다.
- GREEN: `npx jest`(웹앱 전체) → 41 스위트 421/421, `npx tsc --noEmit`·`npx eslint` 출력 없음, `npx jest src/styles` → 26/26.
- 확인한 동작: 탭은 포인트 다음, 배지 앞. `enabled || open_redemptions > 0`일 때 보이고, 답을 기다리는 동안 고른 탭은 유지하고 아니면 전체로 돌아간다. 요약은 교환할 수 있는 포인트와 `pending_recent > 0`일 때만 15분 안내를 보인다. 카탈로그 줄은 이미지(`alt`=항목 이름), 이모지·선물 아이콘(장식), 설명, 원화 상당·재고·한도, 가격을 보이고, 신청할 수 없으면 단추 대신 문구(품절 → 이번 기간에 신청했어요 → 포인트가 부족해요)를 보인다. 빈 카탈로그 안내, 빈 내 신청 숨김, 포인트가 꺼지면 내 신청만(카탈로그를 읽지 않음). 내 신청은 상태 문구 다섯 가지, 날짜, 반려 사유, 더 보기.
- 확인 창: 제목("{이름}을 교환할까요?", 받침에 맞는 조사)에 포커스, 가격·신청 뒤 남는 포인트·받는 방법·DM 안내. 요청 중에는 단추가 비활성이고 한 번만 보낸다. 실패하면 창 안에 서버 문구, 다시 보내면 같은 요청 키, 창을 새로 열면 새 키. `price_changed`면 새 가격으로 다시 그리고 다음 요청에 새 가격을 보낸다. Esc·취소로 닫으면 연 단추로 포커스가 돌아간다. 성공하면 창을 닫고 요약·카탈로그·내 신청을 다시 읽고 `aria-live="polite"`로 "신청했어요"를 알린다(포커스는 "내 신청" 제목으로).
- 패널 문구 계약 목록(`i18n.test.ts`)에 `rr.panel.tab_rewards`를 더했다. 017 연결 테스트는 포인트가 켜진 팀에 리워드 탭이 보이는 것으로 기대값을 바꾸고 "꺼짐 + 열린 신청" 사례를 더했다. 패널을 불러오는 테스트 두 곳에 `react-bootstrap` 가상 모의를 더했다(호스트 제공 모듈).
- 내 신청의 [취소]는 취소 API와 함께 T028에서 더한다. web-design-guidelines 검토와 브라우저 확인은 T035·T036에서 한다.

## T021 포인트 탭 교환 줄

- RED: `points_tab.test.tsx`의 새 사례가 실패했다(교환 줄이 "알 수 없는 사용자님의 칭찬"으로 보임).
- GREEN: `npx jest src/components/recognition_panel src/components/recognition_admin/i18n` → 84/84, `npx tsc --noEmit`·`npx eslint` 출력 없음.
- 확인한 동작: `redemption` 줄은 "리워드 교환: {항목}"과 −P, `redemption_refund` 줄은 "교환 환불: {항목}"과 +P, 둘 다 링크 없는 줄이다(contracts/ui.md 2절). 이름 조회는 칭찬 줄의 보낸 사람만 묻는다(교환 줄의 신청자·처리자는 묻지 않음). 요약은 바꾸지 않았다.

## T022 신청 상태 전환과 처리 목록 (저장소)

- RED: `redemption_store_test.go`에 승인·지급, 반려 환불, 신청자 취소, 본인 처리 금지, 목록 시험을 먼저 썼다. `go vet`이 `s.ChangeRedemption undefined`로 실패했다.
- GREEN: `ChangeRedemption`, `ListRedemptions`를 구현했다. 대상 시험과 `go test -race ./server/...`(DB 필수) 모두 ok, golangci 0 issues.
- 확인한 동작
  - 전환: requested → approved·rejected·cancelled, approved → fulfilled·rejected. 그 밖은 `ErrRedemptionDecided`.
  - 반려·취소는 신청 → 항목 → 잔액 순으로 잠그고 `redemption_refund` +가격 줄을 쓴다. 재고가 있는 항목만 +1 한다.
  - 처리자가 신청자면 `ErrRedemptionOwnRequest`, 신청자가 아닌 사람의 취소는 `ErrRedemptionNotRequester`, 다른 팀 ID는 `ErrRedemptionNotFound`.
  - 목록: open·approved는 오래된 순, closed는 최근 순. 커서 이어 읽기, 같은 사람·같은 항목의 지급 횟수(`fulfilled_count`).
- 판정: 처리 API용 인터페이스·어댑터 확장은 메모리 저장소와 함께 T023에서 한다.

## T023 처리 API와 처리 DM

- RED: `server/redemptions_handle_test.go`(처리·거부·담당자 목록·페이지)를 먼저 썼다. 경로가 없어 404로 실패했다.
- GREEN: `POST /redemptions/{id}/approve|reject|fulfill`, `GET /redemptions?status=open|approved|closed`, 처리 DM을 구현했다. 대상 시험, `go test -race ./server/...`(DB 필수) ok, golangci 0 issues.
- 확인한 동작
  - 승인·지급·반려 상태와 처리자 기록. 반려는 사유 필수(`reason_required`, `field: reason`), 메모 501자는 `note_length`.
  - 처리 DM은 신청자 언어로 간다. 메모·사유·받는 방법은 값이 있을 때만 인용 줄로 붙는다. 사유 안의 줄바꿈도 모두 인용된다.
  - 거부(SC-005, US2 AC6·AC8): 구성원·게스트·다른 팀·탈퇴자 403, 본인 신청 `own_request` 403(팀 관리자는 처리 가능), 처리된 신청 `already_decided` 409, 없는 ID·다른 팀 신청 `not_found` 404.
  - 담당자 목록(US2 AC7): 항목 키가 계약의 담당자용 필드와 정확히 같다. `user`에 부서 이름(조직 데이터 없으면 null), `fulfilled_count`. 칭찬·잔액 필드 없음. 구성원·게스트 403, 잘못된 status·커서·조건 없음 400. 20개씩 이어 읽기.
- 오류 키 3개(not_found·already_decided·own_request)와 DM 키 6개를 ko/en에 더했다. 오류 키 개수 시험 46 → 49.
- 판정: 사유가 500자를 넘으면 기존 검증 함수대로 `note_length`로 답한다(T00x에서 정한 동작 유지). 부서 이름 읽기에 실패하면 경고 로그만 남기고 목록은 보여 준다.

## T024 관리 "교환 신청" 탭

- UI 스킬 확인: `node .specify/scripts/check-ui-skills.mjs` → 빠진 것 없음. 화면 설계는 [contracts/ui.md](contracts/ui.md) 4절을 따랐고 새 시각 설계는 없다. web-design-guidelines 검토는 T035에서 한다.
- RED: `redemptions_tab.test.tsx`(11건), `tabs.test.ts`(2건), `client/api.test.ts`(2건)를 먼저 썼다. 모듈·메서드가 없어 5건이 실패했다.
- GREEN: 대상 41/41. 웹앱 전체 jest 42 스위트 436/436, `tsc --noEmit`·eslint 출력 없음, `jest src/styles` 26/26.
- 확인한 동작
  - 탭 순서 settings → values → celebrations → rewards → redemptions. `?tab=redemptions`로 연다. 리워드 담당자·팀 관리자에게만 보인다.
  - 묶음 탭(`role="tablist"`, 방향키 이동): 대기·승인됨에 첫 페이지 건수(다음 페이지가 있으면 `20+`), 끝남은 열 때 읽는다.
  - 대기 줄 [반려] [승인], 승인됨 줄 [반려] [지급 완료]. 단추 `aria-label`에 신청자와 항목 이름. `mine` 줄은 단추 없이 "내 신청이에요 · 다른 담당자가 처리해요".
  - 끝남 줄: 상태, 처리한 사람(이름 조회), 시각, 메모·사유. 취소는 "신청자가 취소".
  - 확인 창: 승인·지급은 선택 메모, 반려는 사유 필수(공백뿐이면 단추 비활성). 성공하면 목록을 다시 읽고 `aria-live`로 알리며 포커스를 제목으로 옮긴다. `already_decided`면 창을 닫고 "이미 처리된 신청이에요"를 `role=alert`로 보이며 다시 읽는다. 다른 오류는 창 안에 둔다.
  - 보이는 정보는 신청자 이름·부서, 항목, 가격, 시각, 상태, 지급 횟수뿐이다.
- 패널의 이름 조회 훅을 `webapp/src/components/use_fetched_users.ts`로 옮겨 관리 화면과 함께 쓴다(동작 같음, 패널 시험 통과).
- 판정: 건수는 서버 집계 대신 첫 페이지 길이로 보인다(계약에 건수 API가 없음). 20개를 넘으면 `20+`.
- 미검증: 실제 브라우저 확인은 T036(로컬 서버)에서 한다.

## T025 017 환불 경로의 15분 재판정

- RED: `points_store_test.go`에 `TestCancelRecognitionRefundsOnlyWithinTheWindow`, `TestCancelRecognitionWithoutPointsIgnoresTheWindow`를 먼저 썼다. `CancelRecognition`·`DeleteRecognition`이 창 인자를 받지 않아 컴파일이 실패했다.
- GREEN: `refundRecognitionPoints(tx, id, window, at)`가 잔액 행을 잠근 뒤 `dbNowMillis`로 판정한다. `go test -race ./server/...`(DB 필수) ok, golangci 0 issues.
- 확인한 동작(US6 AC3·AC4)
  - 16분 전 칭찬의 취소·삭제는 `ErrEditWindowClosed`. 잔액, 장부, 칭찬 행 모두 그대로다.
  - 14분 전 칭찬은 환불된다. 창 0은 판정하지 않는다(기존 시험이 쓰는 경로).
  - 포인트 없는 칭찬은 잔액을 잠그지 않으므로 창과 상관없이 지금처럼 취소된다.
- 서버 저장소 인터페이스와 호출부는 같은 상수 `recognitionEditWindow`를 넘긴다(`takeBackRecognition`, `undoRecognition`). 메모리 저장소 두 개의 서명도 맞췄다. 오류에 대한 호출부 처리는 T026에서 한다.
- 판정: 닫히는 조건을 research R2의 `created_at + 15분 < now`가 아니라 `created_at + 15분 <= now`로 했다. 교환할 수 있는 포인트 계산은 `created_at > now − 15분`인 포인트를 보류하므로, 같은 순간에 "쓸 수 있음"과 "환불할 수 있음"이 겹치지 않으려면 두 조건이 정확히 반대여야 한다.

## T026 호출부: 카드 취소 API와 삭제 훅

- RED: `TestCancelRecognitionClosedAtTheStore`(API), `TestCardDeletionAndPoints`의 "closed at the store" 사례(훅)를 먼저 썼다. API는 500, 훅은 숨김 처리를 하지 않아 실패했다.
- GREEN: `go test -race ./server/...`(DB 필수) ok, golangci 0 issues. 웹앱 jest 42 스위트 447/447, eslint 출력 없음.
- 확인한 동작
  - 앱 시계로는 15분 안이지만 저장소가 `ErrEditWindowClosed`를 주면, 카드 취소 API는 기존 409 `rr.recognitions.edit_window_closed`로 답한다. 칭찬과 게시물은 그대로다.
  - 삭제 훅은 같은 오류를 받으면 "15분 뒤 삭제" 처리(`MarkRecognitionPostMissing`, 포인트 그대로, 패널에 변경 알림)로 넘어간다.
  - 저장소에 넘기는 창은 `withinEditWindow`와 같은 `recognitionEditWindow`다.
- 전송 실패 되돌리기(`undoRecognition`)는 이 오류를 받으면 기존처럼 오류 로그만 남긴다. 전송 직후라 실제로는 일어나지 않는다.

## T027 동시 시험 (실제 DB)

- `redemption_store_test.go`에 `TestRace*` 6건을 더했다. 017 `runTogether`(30초 안에 끝나지 않으면 실패 = 교착 감지), `requireLedgerMatchesBalances`, 저장소 `PointMismatches`를 쓴다.
- 이미 구현한 동작의 검증 시험이라 처음부터 통과했다. 실제로 잡는지 보려고 변이 시험을 했다: `refundRecognitionPoints`의 15분 재판정을 끄자 경계 시험이 "the request and the refund cannot both happen"으로 실패했다. 원복 뒤 `git diff`로 변경 없음을 확인했다.
- 결과: `go test -race -count=3 -run TestRace` 3회 모두 통과, 전체 `go test -race ./server/...`(DB 필수) ok, golangci 0 issues.
- 확인한 동작
  - 100P에서 40P 신청 3개 동시 → 2개 성공, 1개 포인트 부족, 잔액 20P(US6 AC1).
  - 재고 1개에 5명 동시 → 1명 성공, 4명 품절, 재고 0(US6 AC2).
  - 같은 신청을 두 담당자가 동시에 반려 → 성공 1, `ErrRedemptionDecided` 1, 환불 줄 1(US2 AC5).
  - 취소와 승인 겹침(5회 반복) → 하나만 성공. 취소가 이기면 환불, 승인이 이기면 그대로(US6 AC5).
  - 같은 사람·같은 항목의 신청과 반려 겹침(잠금 순서가 다름) → 둘 다 성공, 교착 없음.
  - 15분 경계 ±120ms에서 새 포인트가 있어야 하는 60P 신청과 그 칭찬 취소 겹침(12회) → 둘이 함께 성공한 적 없음, 잔액 음수 0(US6 AC3·AC4, SC-001).
  - 모든 사례 끝에 `PointMismatches` 빈 목록(SC-002).

## T028 신청자 취소 API와 패널 [취소]

- RED: 서버 `TestCancelRedemptionAPI`(경로 없음 404로 실패), 웹앱 패널 취소 시험 4건과 클라이언트 시험 1건(5건 실패)을 먼저 썼다.
- GREEN: 서버 `go test -race ./server/...`(DB 필수) ok, golangci 0 issues. 웹앱 전체 jest 42 스위트 441/441(스타일 규칙 포함), tsc·eslint 출력 없음.
- 확인한 동작
  - `POST /redemptions/{id}/cancel`: 신청자만 대기 신청을 취소한다(US3 AC1). 담당자·팀 관리자·다른 구성원은 403 `rr.forbidden`(US3 AC3, SC-005). 승인된 신청은 409 `already_decided`(US3 AC2), 없는 ID는 404.
  - 취소 DM은 신청자에게만 가고 돌려받은 포인트를 적는다. 담당자에게는 가지 않는다.
  - 패널: 대기 신청 줄에만 [취소](`aria-label` "커피 쿠폰 신청 취소"). 누르면 "신청을 취소할까요? 50P를 돌려받아요."에 포커스, [그대로 두기]는 원래 단추로 포커스를 돌린다. [신청 취소]는 보내는 동안 비활성이라 한 번만 간다. 성공하면 다시 읽고 `aria-live`로 "커피 쿠폰 신청을 취소했어요. 50P를 돌려받았어요."를 알리며 포커스를 "내 신청" 제목으로 옮긴다.
  - 담당자가 먼저 처리했으면(`already_decided`) "이미 처리된 신청이에요"를 `role=alert`로 보이고 다시 읽는다(US3 AC4). 동시성 자체는 T027에서 실제 DB로 확인했다.
- 판정: 확인은 모달이 아니라 줄 안에서 묻는다. 패널 폭이 좁고, 단추 두 개와 한 문장이면 충분하다. 계약은 "확인" 문구만 정했다.

## T029 설정 API의 리워드 담당자

- RED: 저장소 `TestRewardManagersAreSavedWithTheSettings`(필드 없음으로 컴파일 실패), API `TestSettingsRewardManagers`(`can_manage_rewards` 없음)와 `TestPutSettingsRejectsUnusableRewardManagers`(400 대신 200)를 먼저 썼다.
- GREEN: `go test -race ./server/...`(DB 필수) ok, golangci 0 issues. 오류 키 개수 시험 49 → 50.
- 확인한 동작
  - GET: 구성원은 `can_manage_rewards: false`이고 `reward_managers` 키가 없다. 팀 관리자는 `true`와 `[]`(US5 AC1). 담당자로 지정된 사람은 `can_manage_rewards: true`, `can_manage: false`, 목록 키 없음(US5 AC2).
  - PUT `reward_managers: [HR2, HR1]` → 정렬된 `{id, username, display_name, active}` 목록. 필드를 빼거나 `null`이면 유지, `[]`면 비우고 그 사람은 바로 권한을 잃는다(US5 AC4·AC5). 담당자의 PUT은 403.
  - 21명, 중복, 게스트, 봇, 팀 밖, 탈퇴한 새 사람, 빈 ID → 400 `rr.settings.reward_managers_invalid`, field `reward_managers`, 목록 그대로(US5 AC3). 이미 지정된 사람이 탈퇴했으면 남겨 둘 수 있고 `active: false`로 보인다.
  - 저장소: 목록 통째 교체, 중복 제거·정렬, nil이면 유지, 다른 팀은 그대로, 잘못된 ID면 설정까지 롤백한다.
- 판정: 새 사람 검증은 016 인사 담당자 규칙과 같아 `validNamedPeople`로 함께 쓴다.

## T030 설정 탭 "리워드 담당자" 칸

- RED: `settings_tab.test.tsx`의 "settings tab: reward managers" 6건을 먼저 썼다. 칸이 없어 5건 실패, "보이지 않는다" 1건은 처음부터 통과(칸이 없으니 맞다).
- GREEN: 웹앱 전체 jest 42 스위트 447/447(스타일 규칙 포함), tsc·eslint 출력 없음.
- 확인한 동작(jsdom)
  - "포인트" 묶음 아래에 "리워드 담당자" 칸과 도움말 "리워드를 관리하고 교환 신청을 처리해요. 팀 관리자는 따로 고르지 않아도 처리할 수 있어요."를 보인다. 저장된 사람은 서버가 준 이름으로 "민지 김 (@minji)"처럼 보이고, 떠난 사람은 "팀을 떠났어요"로 표시한다. 프로필을 따로 읽지 않는다.
  - 검색은 이미 고른 사람·게스트·봇을 뺀다. 추가·제거한 목록만 `reward_managers`로 보낸다. 제거하면 포커스가 다음 사람으로 간다.
  - 바꾸지 않은 목록은 보내지 않아 떠난 담당자도 남는다(US5 AC5).
  - 거절(field `reward_managers`)은 칸 아래 오류로 보이고 `aria-describedby`로 잇고 검색 칸으로 포커스를 옮긴다.
  - 구성원, 지정된 담당자, 이전 서버(필드 없음)에게는 칸이 보이지 않는다(contracts/ui.md 5절).
- 판정: 016 `ManagersFields`를 ID·문구·최대 인원을 받는 `PeopleFields`로 일반화하고 두 칸이 감싼다. 검색 상태와 칸 연결은 `people_field.ts`로 옮겼다(설정 탭이 800줄을 넘어서). 016 시험 8건이 그대로 통과한다.
- 브라우저 확인은 T036에서 한다.

## T031 바뀐 상황에서도 끝까지 처리(US7)

- 성격: 확인 태스크. 새로 쓴 시험이 모두 기존 코드로 통과해 고칠 곳은 없었다.
- 새 시험
  - `TestRedemptionsFinishAfterPointsOffHiddenItemAndInactiveRequester`(API, 메모리 저장소): 신청 3건 뒤 포인트를 끄고 항목을 숨긴다. 신청자 취소 200, 담당자 목록에 남은 1건, 신청자를 비활성화한 뒤 반려 200·지급 200, 새 신청은 409 `points_disabled`(US7 AC1·AC3·AC4, FR-020).
  - `TestHiddenItemRequestsAreStillHandled`(실제 DB): 숨긴 항목의 취소·반려가 포인트와 재고를 돌려주고, 승인·지급도 된다. 장부와 잔액 일치. 변이 확인: 재고 복원 SQL에 `AND active`를 붙이면 "expected 4, actual 2"로 실패했고 원복했다.
  - 패널 `with points off shows only the viewer's requests`에 [취소] 단추 확인을 더했다(US7 AC1).
- 기존 시험으로 이미 덮인 것
  - 포인트를 끄면 새 신청 409: `TestRequestRedemptionAPI`. 끈 뒤에도 내 신청 목록: `TestListMyRedemptionsAPI`.
  - 패널 탭은 끝나지 않은 신청이 있을 때만 "리워드"(내 신청만): `connected_panel.test.tsx` "shows rewards alone with points off…"(US7 AC1·AC2, FR-029).
  - 관리 화면: 탭은 `can_manage_rewards`만 보고 포인트 설정과 무관하다(`tabs.ts adminTabs`, `index.tsx`). 포인트를 끈 리워드 탭은 안내와 함께 편집 가능(`recognition_admin/rewards_tab.test.tsx`)(US7 AC3).
- 코드로 확인한 것(FR-030): 다른 플러그인용 경로는 배지 ensure·grant·count 3개뿐이고 리워드를 다루지 않는다. 분석·통계 경로와 원격 측정 코드는 없다. 리워드 표를 읽는 곳은 리워드·교환 저장소와 본인 포인트 내역의 항목 이름(`points_store.go`)뿐이다.
- US7 AC5(포인트를 켜지 않은 팀의 기존 동작)는 기존 서버·웹앱 전체 시험이 그대로 통과하는 것으로 확인했다. 브라우저 확인은 T036에서 한다.
- GREEN: `go test -race ./server/...`(DB 필수) ok, golangci 0 issues. 웹앱 jest 42 스위트 447/447, eslint 출력 없음.

## T032 i18n 검사(FR-028)

- 웹앱 `webapp/i18n/{ko,en}.json`: 키 466개로 같고, 한쪽에만 있거나 빈 값인 키는 없다. 코드(시험 제외)가 쓰는 `rr.*` ID는 모두 카탈로그에 있다. 예외 `rr.internal`은 화면 문구가 아니라 `client/api.ts`가 만드는 오류 ID다.
- 자리표시자: ko와 en이 다른 키 10개는 모두 한국어 조사 자리표시자 `{eul}`만 더한 것이다(예: `rr.redeem.title` "{name}{eul} 교환할까요?" / "Redeem {name}?"). 기존 값 화면과 같은 방식이라 문제 아님.
- 서버 `server/i18n/{ko,en}.json`: 키 308개로 같고, 서버 코드가 쓰는 `badges.server.*` ID가 모두 있고, 자리표시자가 일치한다. `go test ./server/i18n/` ok(카탈로그 검사), 웹앱 `recognition_admin/i18n.test.ts` 4/4.
- 검사 방법: 위 비교는 일회성 Python 스크립트로 했다(저장소에 넣지 않음).

## T033 품질 게이트 (2026-12-17, 커밋 `20bb514`)

| 명령 | 종료 코드 | 결과 | 기준선(T001) 대비 |
|---|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 | 같음 |
| `make check-style` | 0 | golangci-lint 0 issues, 웹앱 lint·타입 통과 | 같음 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0 | Go 패키지 3개 ok, `=== RUN` 881, SKIP 0, FAIL 0. jest 42 suites / 447 tests | RUN 787 → 881, jest 37/354 → 42/447. 새 실패 0 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` 생성 | 같음 |
| `cd webapp && npx jest src/styles` | 0 | 2 suites / 26 tests | 같음 |

- SC-007(기준선 대비 새 실패 0) 충족.

## T034 독립 코드 리뷰

- 리뷰어: 독립 서브에이전트(Opus) 1회, 범위 `b79eb59..33727ec`(37커밋). plan.md "프로젝트 검토"의 Review Focus를 그대로 주었다. 리뷰어는 서버 store·API·권한을 모두 읽었다. 웹앱은 `redeem_dialog.tsx`, 패널·관리 `index.tsx`, `tabs.ts`를 읽었고 `redemptions_tab.tsx`·패널 `rewards_tab.tsx`는 주요 분기만 보았다. `reward_modal.tsx`, 관리 `rewards_tab.tsx`, scss, 시험 본문은 읽지 않았다(웹앱 화면은 T035에서 따로 검토).
- 결과: Critical 0, Important 0, Minor 5. "잠금 순서 순환 없음, 15분 판정의 여집합, 신청 원자성, 요청 키, 팀 ID 필터, 이미지 헤더, 담당자에게 보이는 범위, 로그"를 하나씩 확인했다고 적었다.
- 효과로 다시 매긴 등급과 처리

| # | 지적 | 다시 매긴 등급 | 처리 |
|---|---|---|---|
| 2 | 같은 키 재전송 사이에 포인트가 꺼지거나 처리할 사람이 없어지면, 이미 포인트가 빠진 신청 대신 409를 준다 | Important(포인트가 빠졌는데 실패로 보임) | 고침. 핸들러가 검사 전에 `RedemptionByKey`로 저장된 신청을 찾아 200으로 돌려준다. `TestRequestRedemptionRetryAfterPointsOff` RED(409 `points_disabled`) → GREEN, `TestRedemptionByKey`(실제 DB) 추가 |
| 1 | 재고가 상한(1,000,000)일 때 반려·취소의 재고 복원이 CHECK를 어겨 환불 전체가 500 | Important(일어나면 포인트가 묶이고 처리 불가) | 고침. `LEAST(stock + 1, 1000000)`. `TestRefundAtTheStockCeiling` RED(23514) → GREEN |
| 3 | 같은 키로 다른 항목을 보내도 첫 신청을 돌려준다 | Minor | 미룸. 웹앱은 대화상자마다 키를 새로 만든다 |
| 4 | 숨긴 항목의 이미지를 ID를 아는 구성원이 받을 수 있다 | Minor | 미룸. 팀 밖에는 막혀 있고 ID를 알아야 한다 |
| 5 | "끝남" 묶음이 처리 시각이 아니라 신청 시각 역순 | Minor | 미룸. 명세가 순서를 정하지 않았다 |

- 리뷰어가 판단을 미룬 항목에 대한 판정
  - 승인 뒤 반려가 결정 기록을 덮어씀: T038에서 019로 넘기는 항목으로 이미 적혀 있다. 유지.
  - 관리자가 0으로 줄인 재고를 반려·취소가 1로 올림: FR-017 되돌림 규칙대로다. 유지.
  - 기간 시작은 앱 시계, `requested_at`은 DB 시계: 월 경계에서 시계 차이(보통 1초 미만)만큼 어긋날 수 있다. 영향이 작아 유지.
  - 게시 실패 직후 되돌리기에도 15분 판정: 생성 몇 밀리초 뒤라 해당 없음. 유지.
  - 시스템 관리자가 알림·"처리할 사람 있음"에서 빠짐: FR-002·FR-022와 research R9의 결정. 유지.
  - DM의 항목 이름 마크다운: 관리자 입력이고 사용자 입력은 인용 처리. 유지.
- GREEN: `go test -race ./server/...`(DB 필수) ok, golangci 0 issues.

## T035 web-design-guidelines 검토

- 스킬: `web-design-guidelines`를 로드해 `.claude/skills/web-design-guidelines/references/command.md`(고정 커밋 434b7f9) 규칙으로 검토했다.
- 범위: 패널 `recognition_panel/rewards_tab.tsx`·`redeem_dialog.tsx`·`points_tab.tsx` 변경, 관리 `recognition_admin/rewards_tab.tsx`·`reward_modal.tsx`·`redemptions_tab.tsx`·`reward_manager_fields.tsx`·`people_field.ts`·`celebration_fields.tsx`(`PeopleFields`), 두 scss의 018 변경, 새 i18n 문구 123개(ko/en).
- 방법: 규칙별 grep(이미지, `div`/`span` onClick, autoFocus, `...`, 날짜·숫자 형식, 입력 속성, focus·transition·reduced-motion) 뒤 걸린 곳을 직접 읽었다.
- 고친 것
  - `<img>` 세 곳에 `width`·`height`가 없었다 → 목록 썸네일 40×40과 `loading="lazy"`, 모달 72×72. 시험 3곳에 단언을 더해 RED(3 실패) → GREEN.
  - `redemptions_tab.tsx` 메모 `textarea`에 `name='note'`.
- 통과로 본 것
  - 아이콘만 있는 단추 없음. 클릭 처리는 모두 `<button>`. 장식 아이콘은 `aria-hidden`. 알림·오류는 `role=alert`/`status`/`aria-live`(13곳).
  - 새 `transition`은 `background-color`만 쓰고 모두 `prefers-reduced-motion`에서 끈다. 포커스는 `:focus-visible` 외곽선.
  - 숫자는 모두 `intl.formatNumber`, 날짜는 `FormattedDate`. 금액 열에 `tabular-nums`. 긴 이름은 `overflow-wrap: anywhere`나 말줄임(부모 `min-width: 0`).
  - 파괴적 동작: 반려는 사유 모달, 신청 취소는 줄 안 확인. 항목은 지우지 않고 숨긴다.
  - 불러오기 실패 문구 옆에는 모두 [다시 시도] 단추가 있다.
- 판정(규칙과 다르게 둔 것)
  - `.RedemptionsTab h2:focus { outline: none }`: 처리 뒤 프로그램으로만 포커스를 옮기는 `tabIndex=-1` 제목이다. 조작 요소가 아니고, 016·017 화면과 같은 방식이다.
  - 리워드 추가 모달 이름 칸의 `autoFocus`: 모달의 첫 입력 하나에만 쓴다. 기존 값 모달과 같다.
  - 영어 패널 문구 "Rewards could not be loaded." 등 수동태: 기존 패널 문구(`rr.panel.load_failed`, `rr.points.load_failed`)와 맞췄다. Title Case 규칙은 OKR.BEST 디자인 시스템의 문장형 표기를 따른다.
  - URL 상태: 관리 탭은 `?tab=`으로 남는다. 교환 신청 탭 안쪽 묶음(대기·승인됨·끝남)과 패널 탭은 URL에 남기지 않는다. 기존 화면과 같다.
- GREEN: 웹앱 jest 42 스위트 447/447, tsc·eslint 출력 없음.
- 미확인: 브라우저에서 보는 확인과 실제 동작은 T036에서 한다. 이 검토는 코드만 읽었다.

## T036 로컬 12.2 서버 (quickstart 5절)

- 사용자 승인 뒤 워크트리 `0e8529f`를 `make deploy`(로컬 소켓)로 올렸다. 첫날은 메인 체크아웃의 호스트 웹앱이 실패 빌드(`root.html`이 `html-webpack-plugin` 설치보다 먼저 만들어짐)여서 멈췄다. 다음 날 호스트 웹앱이 다시 빌드된 상태에서 1단계부터 실행했다. 플러그인과는 무관했다.
- 준비: 시험 팀 1개, 계정 4개(A 팀 관리자·시스템 관리자, 담당자 M, 구성원 B·C), 공개 채널 "칭찬". 포인트를 켜고(월 100, 1인당 30, 원화 100) 칭찬으로 B·C·M에게 각 60P를 줬다. 헤드리스 Chromium(Playwright)으로 화면을 확인했다. 계정 정보와 토큰은 권한 600 임시 파일에만 두었다.

| 단계 | 확인한 것 | 결과 |
|---|---|---|
| 1 | A가 설정 탭에서 M을 리워드 담당자로 지정. M에게 리워드·교환 신청 탭이 보이고 설정은 읽기 전용(form 0개, 담당자 칸 없음), 축하 탭은 없음 | 통과 |
| 2 | 리워드 추가 뒤 모달이 고치기 모드로 바뀌고 이미지 칸이 열림. 1.2MB·텍스트 파일 거부 문구, PNG 업로드. API 값(커피 50/재고 2/월 1회/이미지, 간식 30/무제한/이모지) | 통과 |
| 3·4 | B 패널: 교환 가능 포인트, 15분 유예 안내, "포인트가 부족해요", 확인 대화상자(가격·남는 포인트·받는 방법). 신청 뒤 잔액·재고 감소, 포인트 탭 "리워드 교환" 줄, B·M DM과 교환 신청 링크 | 통과. **SC-003 0.582초** |
| 5 | M이 DM 링크로 교환 신청 탭을 열어 승인 → 지급 완료(메모). 끝남 묶음 표시, B DM에 메모와 받는 방법 | 통과. **SC-004 링크부터 승인까지 1.445초** |
| 6 | C 신청으로 재고 0 → B 행 "품절", API 409 `sold_out`. 반려 사유가 비면 [반려] 비활성. 반려 뒤 C 포인트·재고 복원, C DM에 사유. 복원 뒤 B 재신청은 409 `limit_reached` | 통과. **SC-003 1.599초** |
| 7 | M 자신의 신청은 M 화면에서 "내 신청이에요 · 다른 담당자가 처리해요"(단추 없음). A가 승인 | 통과 |
| 8 | 대기 신청이 있는 채로 포인트를 끔. 구성원 패널에 포인트 탭 없음, 리워드 탭은 내 신청만 보이고 [취소] 가능(30P 환불, 취소 DM). M 관리 탭은 유지되고 "포인트가 꺼져 있어…" 안내 | 통과 |
| 9 | 포인트를 다시 켜고 기본 테마와 Onyx(어두운 테마)에서 패널, 교환 대화상자, 관리 리워드 탭, 리워드 모달, 교환 신청 탭, 설정 탭 12장을 찍어 봄. 호스트 테마 색을 따르고 대비가 부족한 곳 없음. 테마 선호는 되돌림 | 통과 |

- 관찰: 헤드리스 Chromium에서 팀 이름·패널 머리말 같은 일부 굵은 한글이 네모로 나온다. 호스트 사이드바도 같아 실행 환경의 글꼴 문제로 본다. 실제 브라우저 확인은 하지 않았다.
- 측정은 각 1회다. 반복 측정이나 부하 상태 측정은 하지 않았다.
- 정리: 시험 사용자 4명과 팀을 로컬 API로 영구 삭제했고, 조회하면 없다고 나온다. 플러그인 표에 남은 이 팀의 행은 사용자 승인 뒤 한 트랜잭션으로 지웠다(`rr_point_ledger` 13, `rr_recognitions` 7과 딸린 받는 사람 7·게시물 7, `rr_redemptions` 4, `rr_point_balances` 4, `rr_notification_runs` 4, `rr_rewards` 2와 이미지 1, `rr_reward_managers` 1, `rr_team_settings` 1). 지운 뒤 `team_id` 열이 있는 모든 `rr_` 표와 칭찬·리워드 자식 표에서 이 팀 ID의 행은 0이다. 다른 팀의 행은 건드리지 않았다. 임시 비밀번호·토큰 파일은 지웠다.

## T037 수렴(speckit-converge, 커밋 `4b95ef6`)

- 방법: spec의 US1~US7 수용 시나리오, FR-001~FR-030, SC-001~SC-007을 브랜치 코드와 시험에 하나씩 대조했다. 체크 표시는 근거로 치지 않고 시험 이름과 코드를 직접 확인했다. 브랜치에 새 Go 시험 69개가 있다. 직접 다시 본 곳: 담당자 신청 목록 응답 필드(FR-004, 이름·부서·지급 횟수만), 새 신청 DM의 교환 신청 탭 링크(FR-022), DM 실패 로그(신청 ID와 종류만, FR-023), 카드 삭제의 15분 재판정(FR-025), 이미지 읽기 권한 시험(SC-005·SC-006), 숨긴 항목 묶음(FR-007), 기본 선물 아이콘(US4/AC1).
- 결과: 남은 일 0건. tasks.md에 수렴 단계를 덧붙이지 않았다. T034에서 미룬 Minor 3건(같은 키로 다른 항목, 숨긴 항목 이미지, 끝남 묶음 정렬)은 spec 요구를 어기지 않는다.

| 기준 | 근거 | 결과 |
|---|---|---|
| SC-001 | 실제 DB 경합 시험 6개(`TestRace…`): 같은 사람 동시 신청, 재고 1개에 다섯 명, 동시 반려, 취소와 승인, 반려 중 신청, 15분 경계. 장부 합계=잔액 단언 포함 | 통과 |
| SC-002 | 신청·반려·취소가 한 트랜잭션이고, 실패 경로에서 포인트·재고·상태가 그대로인지 단언(`TestRequestRedemptionRefusals`, `TestRejectGivesPointsAndStockBack`, `TestRefundAtTheStockCeiling`) | 통과 |
| SC-003 | T036 로컬 서버: 0.582초, 1.599초(각 1회) | 통과 |
| SC-004 | T036 로컬 서버: DM 링크부터 승인까지 1.445초(1회) | 통과 |
| SC-005 | `TestRewardWritesNeedAManager`, `TestCancelByTheRequesterOnly`, `TestNoOneHandlesTheirOwnRequest`, `TestHandleRedemptionAPIRefusals`, `TestRewardImageUploadAndServe`(다른 팀·게스트·나간 사람 403), 담당자 응답에 칭찬 본문·잔액 필드 없음 | 통과 |
| SC-006 | `TestCheckRewardImage`, `TestRewardImageRejects`(1MB 초과, 확장자만 바꾼 파일) | 통과 |
| SC-007 | 아래 게이트. 기준선(RUN 787, jest 37/354) 대비 새 실패 0 | 통과 |

- 게이트(2026-12-18, `4b95ef6`, 모두 종료 코드 0): `make check-style` 0 issues, `make test`(테스트 DB) RUN 884·FAIL 0·jest 42 묶음 447건, `make dist` → `com.okrbest.badges-0.3.0.tar.gz`. T033 뒤 T034·T035의 코드 변경을 포함한다.
- 이 수렴 평가는 구현자의 자체 대조다. 독립 리뷰는 T034다.

## T038 문서 갱신

- `spec-docs/recognition/HANDOFF.md` 4-3절: 018 행(상태 "구현·검증 완료, PR 반영 대기")과 019로 넘기는 사항(승인 뒤 반려가 승인 기록을 덮어씀, 감사 기록, 원화 부채 화면 쿼리, 동결·정산과 대기 신청, 잠금 순서, 미룬 Minor, 로컬 시험 흔적, 미검증). 017의 "음수 잔액" 항목에 018의 결정을 덧붙였다.
- `spec-docs/recognition/03-roadmap.md` 3단계: 018 완료 줄.
- `spec-docs/recognition/02-design.md` 5.5: 15분 규칙, 이미지, 담당자 범위, 처리할 사람 없음 [결정]. 6절: 담당자가 보는 정보를 구현대로 [결정]으로 바꿨다(잔액 충분 여부는 보이지 않음, 남용 검토 표시는 019).
- 잠금 순서·DB 시각 함수·끝남 묶음 정렬·장부 부호는 코드(`server/sqlstore/redemption_store.go`, `points_store.go`)를 읽고 맞췄다.

## T039 마무리

- finishing-a-development-branch: 사용자가 "push하고 PR 생성"을 골랐다. 2026-12-18 `018-reward-redemption`을 push하고 PR #22(`master` 대상)를 열었다. 게이트는 `4b95ef6`에서 통과했고 그 뒤는 문서만 바뀌었다.
- PR CI(`checks` 5분 9초, `Workflow wiring`)가 `ef6899b`에서 통과했다.
- 사용자 승인(2026-12-18)으로 PR #22를 rebase merge하고, 병합 뒤 worktree와 테스트 DB 컨테이너 `badges-test-pg-018`을 정리한다. 병합 커밋과 정리 결과는 PR과 응답에 남긴다.
