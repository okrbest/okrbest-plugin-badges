# Verification: 감사 포인트 기반

DB 연결 값, 로컬 서버 주소·계정·토큰은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 분류와 실행 방식

- 분류: 전체 결합 흐름(새 기능, 새 표·API·화면, 칭찬 저장 트랜잭션 변경)
- 단계: brainstorming → specify → plan → tasks → analyze(상위 4건 반영, `873e2fa`) → implement. clarify는 설계 단계에서 질문을 마쳐 건너뛰었다
- 전제: 로드맵 2단계 완료 기준(파일럿 참여율)은 확인하지 않고 사용자 요청으로 3단계를 시작했다(2026-12-17)
- 격리: `.worktrees/017-points-foundation`(브랜치 `017-points-foundation`). `.specify/feature.json`은 `specs/017-points-foundation`
- 실행: executing-plans(순차, 이 세션이 직접 실행), test-driven-development. 태스크별 서브에이전트는 쓰지 않는다. 최종 리뷰는 독립 서브에이전트로 받는다
- 테스트 DB: 컨테이너 `badges-test-pg-017`(PostgreSQL 15)
- UI 스킬: `check-ui-skills.mjs` "nothing missing"(2026-12-17)

## T001 기준선(구현 전, 커밋 `873e2fa`)

| 검사 | 결과 |
|---|---|
| `go vet ./server/... ./badgesmodel/...` | 종료 0 |
| `make check-style` | 0 issues, 종료 0 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | Go ok(server, i18n, sqlstore), PASS 678줄, jest 35 suites / 329 tests, 종료 0 |
| `make dist` | 종료 0 |
| `cd webapp && npx jest src/styles` | 26 tests, 종료 0 |

- 웹앱 의존성은 `npm ci --ignore-scripts --legacy-peer-deps`(Node 24.13.1)로 설치했다.

## 태스크 기록

### T002 마이그레이션

- RED: `TestPointsMigrationRoundTrip`·`TestPointLedgerRules`가 `rr_point_ledger` 없음(42P01)으로 실패
- GREEN: `000010_points.{up,down}.sql`. 팀 설정 열 다섯, `rr_recognition_recipients.points`(기본 0), 장부(kind CHECK 두 값, delta ≠ 0, 멱등 키 UNIQUE, 내역 인덱스), 잔액 표, 보낸 사람 인덱스. 왕복과 기존 칭찬의 0점 확인. sqlstore 패키지 전체 ok
- Ruling: 장부 `kind`에 CHECK를 두고 제약 이름을 `rr_point_ledger_kind_check`로 고정했다 — 018·019가 종류를 더할 때 이름으로 바꿀 수 있게 — 틀리면 018 마이그레이션에서 제약을 다시 만들면 된다

### T003 포인트 설정 읽기·쓰기

- RED: `TestPointSettingsDefaultsAndSave`가 `PointSettings`·`DefaultPointSettings`·`TeamRecognitionSettings.Points` 없음으로 컴파일 실패
- GREEN: 읽기는 늘 `Points`를 채운다(행이 없으면 기본값). 저장은 기존 upsert 뒤 `Points`가 있을 때만 포인트 열을 UPDATE한다. `SaveTeamRecognitionSettingsWithLeaders`도 같은 함수를 거친다. 기존 설정 비교 테스트 둘에 기본 `Points`를 더했다. `go vet` 종료 0, `go test ./server/...`(DB) 모두 ok
- Ruling: 포인트 설정을 `WeeklySettings.Points`가 아니라 `TeamRecognitionSettings.Points`에 두었다(research R6·data-model과 다름) — 주간 설정 구조체를 통째로 비교하는 기존 테스트와 저장 분기를 건드리지 않으려고 — 틀리면 구조체 위치만 옮기면 된다

### T004 저장소 인터페이스

- 테스트 없음(연결만): `server/points_store.go`에 `PointsStore`를 만들고 `RecognitionStore`에 넣었다. `go build ./...`, `go vet ./server/` 종료 0
- Ruling: 지금은 메서드 없는 인터페이스로 연결만 하고, `PointsSummary`·`ListPointEntries`는 T016, `PointMismatches`는 T023에서 sqlstore 함수와 함께 더한다 — 이 시점에 sqlstore 구현이 없어 어댑터가 컴파일되지 않으므로 — 틀려도 비용 없음(메서드 추가 시점만 다르다)

### T005 이번 달 시작과 남은 한도

- RED: `TestPointsMonthStart`·`TestPointsRemaining`이 `pointsMonthStart`·`pointsRemaining` 없음으로 컴파일 실패
- GREEN: `server/points.go`. 표 9개(1월 31일 23:59 → 2월 1일 00:00, 같은 순간 서울은 3월·UTC와 하와이는 2월, 한도를 쓴 양 아래로 줄이면 0) 통과. `go test ./server/...`(DB) ok, `golangci-lint` 0 issues

### T006 칭찬 저장에 포인트

- RED: 새 테스트 셋(`TestCreateRecognitionWithPoints`, `...WithoutPointsLeavesNoLedger`, `...StaysWithinTheAllowance`)이 `Recognition.Points` 없음으로 컴파일 실패
- GREEN: `server/sqlstore/points_store.go`(잔액 행 만들기·ID 순서 `FOR UPDATE`, 이번 달 쓴 양, `PointsAllowanceError{Remaining}`, `ErrPointsOverMax`, 멱등 장부 줄+잔액). `CreateRecognition`이 가치 검사 뒤 포인트를 검사하고 받는 사람마다 `points`와 장부 줄을 남긴다. `GetRecognition`이 `Points`를 돌려준다. 지난달 칭찬과 다른 팀은 한도에 안 들어감, 남은 한도와 같으면 통과, 넘으면 칭찬·장부 모두 없음 확인. `go test ./server/...`(DB) ok, lint 0 issues
- Ruling: 1인 최대 초과도 저장소에서 `ErrPointsOverMax`로 막는다(앱 검사 T009와 이중) — 설정이 다이얼로그를 연 뒤 바뀌어도 넘지 않게 — 비용 없음

### T007 되돌림 환불

- RED: `TestDeleteRecognitionGivesPointsBack`이 잔액 15(기대 5)로 실패 — 지우기만 하고 환불하지 않음
- GREEN: `refundRecognitionPoints`(칭찬 행 `FOR UPDATE` → 포인트 받은 사람 → R1 순서 잠금 → `recognition_cancel` -N 줄·잔액 감소). `DeleteRecognition`을 트랜잭션으로 바꿨다. 원래 줄은 남고, 쓴 양이 돌아오고, 다시 지워도 줄이 늘지 않음. `go test ./server/...`(DB) ok, lint 0 issues
- SC-003(중간 실패 시 한쪽만 남지 않음)은 환불과 삭제가 한 트랜잭션이라는 구조로 보장한다. 실패 주입 테스트는 두지 않았다

### T008 한 줄 명령 `+N`

- RED: 새 사례 12개가 `oneLine.points`·`pointsTwice` 없음으로 컴파일 실패. 구현 뒤 `+ 고마워요`가 빈 숫자를 포인트로 읽어 한 번 더 실패해 고쳤다
- GREEN: `readPoints`가 `@` 묶음 뒤와 `#` 묶음 뒤에서 `+숫자` 토큰을 읽는다. 두 번째는 `pointsTwice`, `+abc`·`+`·`+10점`·메시지 안의 `+10`은 메시지. 기존 14개 사례 그대로 통과(26개). `go test ./server/` ok, lint 0 issues
- Ruling: 셀 수 없이 큰 숫자(`+999…`)는 `math.MaxInt`로 읽는다 — 1인 최대 초과 오류(`points_over_max`)로 안내되게 — 틀리면 `points_invalid`로 바꾸는 한 줄

### T009 보내기 검사와 저장 연결

- RED: `server/points_send_test.go`의 새 테스트 4개(사례 8개)가 실패 — 포인트를 무시하고 저장함, 꺼진 팀·최대 초과·두 번·한도 초과에도 칭찬이 남음
- GREEN: `checkPoints`(`server/points.go`)가 팀 설정으로 꺼짐(`points_disabled`, `+0`도), 두 번, 0 미만, 최대 초과를 검사하고 켜진 팀이면 `PointsLimit{팀 시간대 이번 달 시작, 한도, 최대}`를 만든다. 한 줄 명령은 다른 입력 오류와 함께 사용법을 붙여 보여준다. `storeRecognition`이 `PointsAllowanceError`를 `points_over_allowance(남은 한도, 필요한 양)`으로, `ErrPointsOverMax`를 `points_over_max`로 바꾼다. 메모리 저장소 둘이 포인트 설정 읽기·유지와 한도 검사를 SQL 저장소처럼 흉내 낸다. 보내기 오류 키 다섯 개를 `server/i18n/{ko,en}.json`에 넣었다(나머지 네 키는 코드가 쓰는 T010·T011에서 넣는다. 카탈로그 검사가 쓰이지 않는 키를 막음). `go test ./server/...`(DB) ok, lint 0 issues
- Ruling: 한도 검사는 앱에서 미리 하지 않고 저장 트랜잭션의 `PointsAllowanceError`만 쓴다 — 잠금 안에서 한 번만 세야 동시 보내기에도 정확하므로 — 한 줄 명령에서 한도 초과는 사용법 없이 단독 안내된다

### T010 다이얼로그 포인트 칸

- RED: `TestPointsSummary`가 `SQLStore.PointsSummary` 없음으로 컴파일 실패. 다이얼로그 테스트 4개는 기능을 끈 채로 돌려 12건 실패를 확인한 뒤 되돌렸다
- GREEN: 켜진 팀만 공개 범위 앞에 숫자 칸 `points`(선택, 자리표시 `0`, 도움말에 남은 한도·최대). `submissionPoints`가 글·숫자 값을 읽어 빈 값·0은 없음, 정수가 아니거나 음수는 `points_invalid`, 너무 큰 값은 `points_over_max`. 꺼진 팀에서 열어 둔 다이얼로그의 `0`은 그대로 보내짐, `10`은 `points_disabled`. 오류는 `points` 칸에 붙는다. `go test ./server/...`(DB) ok, lint 0 issues
- Ruling: `PointsSummary`(sqlstore·`PointsStore`·어댑터)를 T016에서 당겨 여기서 만들었다 — 도움말의 남은 한도에 필요해서 — T016은 내역 목록만 남는다

### T011 게시물·DM 문구

- RED: `TestMessagesWithPoints`가 빌더 인자 수 불일치로 컴파일 실패. 흐름 테스트 2개(사례 4개)는 `pointsShown`을 끈 채로 돌려 4건 실패를 확인한 뒤 되돌렸다
- GREEN: 네 빌더가 `points`를 받는다. 공개 게시물은 가치 줄 다음 `post.points`, 비멤버 DM과 감사 카드는 인용 다음 `dm.points`, 보낸 사람 사본은 가치 줄 다음 `post.points`. `pointsShown`이 게시물은 포인트·카드 표시가 모두 켜졌을 때, DM·사본은 포인트가 켜졌을 때 값을 준다(FR-018). 문구 키 두 개를 넣었다. `go test ./server/...`(DB) ok, lint 0 issues
- Ruling: 15분 안 수정이 카드·게시물 글을 다시 쓸 때도 같은 규칙을 지금 설정으로 적용한다 — 보낸 때 설정을 따로 저장하지 않으므로, 수정 창 안에서는 지금 설정이 보낸 때 설정과 거의 같다 — 그 15분 안에 팀이 설정을 바꾸면 수정한 글의 포인트 줄이 보낸 때와 달라질 수 있다
- 자동완성 힌트에 `[+N]`을 더하는 일(contracts/messages.md의 빌더 판단)은 하지 않았다. 원래 힌트를 그대로 둔다

### T012 칭찬 상태 API `recipients[].points`

- RED: `TestRecognitionStatePoints`가 `Points` 필드 없음으로 컴파일 실패, `TestListRecognitionPageGivesPoints`가 목록의 포인트 0(기대 10)으로 실패
- GREEN: 받는 사람은 `recognitionStateRecipient{사용자, points}`로 바뀌고 `points`는 켜짐·카드 표시 켜짐·포인트 > 0일 때만 숫자, 아니면 `null`(요청 시점 설정, 팀별로 한 번 읽음). 보낸 사람에는 필드가 없다. `ListRecognitionPage`가 포인트를 채워 패널 목록 항목도 같은 값을 준다. `go test ./server/...`(DB) ok, lint 0 issues

### T013 웹 카드 포인트 칩

- RED: `card_view.test.tsx`의 새 테스트가 칩 없음으로 실패(13개 중 1개)
- GREEN: `PointsChip`이 가치·배지 칩 뒤에 같은 모양 칩 하나를 둔다. 한 명이면 `+10P`, 여럿이면 `+10P 한 사람에게`, 화면 읽기 프로그램에는 "포인트 10P, 한 사람에게". 값이 `null`이거나 없으면 칩도 없다. 가치·배지가 없어도 포인트만으로 칩 줄이 생긴다. jest 35 suites / 330 tests, `tsc --noEmit`·eslint 종료 0
- Ruling: 접근 이름용 키 `rr.card.points_one_label`·`rr.card.points_each_label`을 더했다(tasks의 두 키 외) — 보이는 글은 `aria-hidden`, 읽는 글은 `sr-only`로 나눠야 contracts/ui.md의 접근 이름을 낼 수 있어서 — 비용 없음
- Ruling: `RecognitionCardRecipient.points`를 선택 필드(`number | null`, 생략 가능)로 두었다 — 기존 테스트 자료가 필드 없이 받는 사람을 만들므로 — 서버는 늘 보낸다
- 웹앱 i18n 파일을 다시 쓸 때 `\u00a0` 이스케이프가 글자로 바뀌어 되돌렸다(차이는 새 키 네 줄뿐)

### T014 취소 환불

- RED: `TestCancelRecognitionGivesPointsBack`(잔액 10, 기대 0), `TestCancelAcrossTheMonthLeavesThisMonthAlone`(쓴 양 50, 기대 20) 실패
- GREEN: `CancelRecognition`이 같은 트랜잭션에서 `refundRecognitionPoints`를 먼저 부르고, 칭찬이 없으면 `ErrRecognitionNotFound`. 두 사람 환불, 포인트를 끈 뒤에도 환불, 지난달 칭찬 취소는 이번 달 쓴 양을 바꾸지 않음, 두 번째 취소는 `ErrRecognitionNotFound`이고 되돌림 줄이 늘지 않음. `go test ./server/...`(DB) ok, lint 0 issues

### T015 취소 경로 확인

- 코드 변경 없음. 보낸 사람 취소(`DELETE /recognitions/{id}`)와 15분 안 카드 삭제(누가 지웠든, 훅 `recognitionMessageHasBeenDeleted`)는 모두 `takeBackRecognition` → `CancelRecognition`(T014에서 환불)을 탄다. 15분 뒤 삭제는 `MarkRecognitionPostMissing`만 부른다
- 고정 테스트: `TestCardDeletionAndPoints`(15분 안·뒤), `TestCancelRecognitionWithPointsUsesTheRefundingCancel`. 바뀐 동작이 없어 처음부터 통과한다(RED 없음). 환불 자체는 T014의 DB 테스트가 검증한다. `go test ./server/` ok, lint 0 issues

### T016 요약·내역 저장소

- `PointsSummary`는 T010에서 먼저 만들었다(`TestPointsSummary`)
- RED: `TestListPointEntries`가 `ListPointEntries` 없음으로 컴파일 실패
- GREEN: 내 팀의 장부 줄만 `(created_at, id)` 내림차순, `PointCursor` 다음부터, 없으면 빈 목록. 취소 줄이 가장 최근, 다른 팀·다른 사람 줄 없음, 커서가 이어짐. `PointsStore`·어댑터에 더했다. sqlstore·server 테스트 ok, lint 0 issues

### T017 `GET /points/me`

- RED: `server/points_api_test.go`의 테스트 5개가 경로 없음으로 실패
- GREEN: `server/points_api.go`, `server/api.go`에 `initializePointsAPI(apiRouter)` 한 줄(원본 소유 파일 변경은 이것뿐). 잘못된 팀·커서 400, 비멤버·게스트 403, 꺼진 팀 `{"enabled":false}`, 켜진 팀은 요약과 20개 내역·다음 커서(마지막이면 `""`), 다음 페이지에도 요약. `permalink`는 칭찬이 남아 있고 본인이 볼 수 있을 때만(공개는 카드, 감사 메시지는 본인 사본), 사라졌거나 못 보는 칭찬은 `null`. 메모리 저장소에 테스트용 장부를 더했다. `go test ./server/...`(DB) ok, lint 0 issues
- Ruling: 커서는 패널 목록과 같은 `생성시각_ID` 형식을 쓴다(contracts/api.md 예시는 base64) — 서버만 해석하는 불투명 값이고 같은 복호기를 재사용한다 — 형식을 바꿔도 클라이언트 변경 없음

### T018 웹앱 클라이언트와 형식

- RED: `api.test.ts`의 `getMyPoints` 테스트 2개가 메서드 없음으로 실패
- GREEN: `getMyPoints(teamID, cursor)`, `PointEntry`·`MyPoints`(꺼진 팀은 `{enabled:false}`만), `PanelTab`에 `points`. 탭 화면은 T019에서 붙이므로 그 사이 패널 목록이 `points`를 목록 탭으로 넘기지 않게 막았다. jest 35 suites / 332 tests, `tsc --noEmit`·eslint 종료 0

### T019 패널 "포인트" 탭

- RED: `points_tab.test.tsx` 7개(요약·내역·링크 줄·더 보기·빈 화면·오류·다시 시도)가 컴포넌트 없음으로 실패. `panel_tabs.test.tsx`의 탭 순서 테스트, `connected_panel.test.tsx`의 켜진 팀에만 탭·다시 읽기·꺼진 팀으로 옮기면 전체 탭 테스트가 실패
- GREEN: `PointsTab`, 탭 목록의 `points`(배지 앞), 패널의 `usePointsEnabled`(부서 탭과 같은 규칙: 고른 탭이면 답이 올 때까지 두고, 꺼졌다는 답이 오면 전체 탭으로). 보낸 사람 이름은 호스트의 표시 설정을 따르고, 호스트에 없는 사람은 `Client4.getProfilesByIds`로 읽는다. jest 36 suites / 343 tests, `tsc --noEmit`·eslint 오류 0, `npx jest src/styles` 26/26
- frontend-design 판단: 새 시각 언어를 만들지 않고 기존 패널 토큰(여백 16·20px, 13px 글, 보조색 0.72, 구분선 0.12)을 그대로 쓴다. 강조는 잔액 숫자 하나(22px/28px, 700, `tabular-nums`)에만 둔다. 늘고 준 것은 부호(U+2212)와 문구로만 구분하고 색·진행 막대·장식은 넣지 않는다
- Ruling: 이름 읽기에 `mattermost-redux/actions/users`를 쓰지 않음 — 이 모듈이 ESM 전용 의존성을 끌어와 jest가 패널 테스트를 읽지 못한다. 축하 카드와 같은 `Client4` 직접 호출로 바꿨다 — 틀렸을 때 비용: 읽은 사람이 호스트 저장소에 들어가지 않아 다른 화면과 공유되지 않음
- 패널 i18n 계약 테스트(`recognition_admin/i18n.test.ts`)의 키 목록에 `rr.panel.tab_points`를 더했다

### T020 설정 API의 `points`

- RED: `recognition_api_test.go`의 `TestSettingsPointsDefaultAndSave`, `TestPutSettingsKeepsPointsWhenNotSent`, `TestPutSettingsRejectsBadPoints`(14개 중 필드 누락·범위 12개)가 실패. 타입이 틀린 2개와 구성원 403 테스트는 기존 요청 해석·권한 검사로 이미 통과(기존 동작을 지키는 테스트로 둔다)
- GREEN: GET은 늘 `points`(저장 안 한 팀은 기본값). PUT은 빼거나 `null`이면 그대로 두고, 보내면 다섯 필드가 모두 있어야 한다. `krw_value`는 빠짐과 `null`을 가르려고 `optionalInt`로 읽는다. 범위·`per_recipient_max > monthly_allowance`는 400 `rr.request.invalid`(field `points`). `go test ./server/...`(DB) ok, golangci-lint 0 issues

### T021 관리 설정 탭의 "포인트" 묶음

- RED: `recognition_admin/points_fields.test.tsx` 9개가 모듈 없음으로 실패
- GREEN: `points_fields.tsx`(`PointsFields`, `PointsValue`, `readPoints`), 설정 탭 연결, `PointSettings` 형식, `rr.settings.points.*` 17개(ko·en). 숫자 칸은 `type="text"`·`inputmode="numeric"`이고, 포인트가 꺼져 있어도 편집할 수 있다. 바뀐 경우에만 `points`를 보내고, 범위를 어기면 저장하지 않고 칸 아래 오류와 `aria-invalid`를 둔 뒤 첫 오류 칸으로 초점을 옮긴다. jest 37 suites / 352 tests, `tsc --noEmit` 0, eslint 오류 0(경고 14는 기존), `npx jest src/styles` 통과
- frontend-design 판단: 새 묶음은 축하·감사 타임 묶음과 같은 모양(legend, 체크, 도움말)을 그대로 쓰고, 숫자 칸만 단위를 붙인 좁은 칸(96px, 오른쪽 정렬, `tabular-nums`)으로 둔다. 장식은 넣지 않는다
- Ruling: 범위 검사는 입력 중이 아니라 저장할 때 한다 — 입력 도중 오류가 깜박이지 않게 한다. 고치면 오류가 사라진다 — 틀렸을 때 비용: 저장 전까지 오류를 모름
- Ruling: 서버가 `field: points`로 거절하면 월 지급 한도 칸 아래에 보인다 — 서버는 어느 칸인지 알려 주지 않는다. 앱 검사를 통과한 값이 서버에서 거절되는 일은 범위가 바뀐 경우뿐이다 — 틀렸을 때 비용: 오류 위치가 다른 칸일 수 있음
- Ruling: 구성원 줄은 다른 묶음처럼 라벨 한 줄("감사 포인트")과 값 한 줄로 둔다(계약 스케치는 한 줄) — 다른 묶음과 같은 모양을 지킨다 — 틀렸을 때 비용: 없음

### T022 동시 시험(실제 DB)

- 시험: `TestConcurrentSendsStayWithinTheAllowance`(남은 30P에 10P 다섯 건 동시 → 3건 성공·2건 한도 초과, 사용량 100), `TestCrossSendsDoNotDeadlock`(a→b·c와 b→c·a를 20번씩 동시), `TestGrantsAndCancelsOverlap`(같은 칭찬을 취소와 삭제, 또는 삭제 두 번으로 동시에 되돌리면서 새 칭찬 지급). 모두 끝에 사람마다 `SUM(delta) = balance`를 확인한다
- 결과: `-race -count=3`으로 모두 통과. T006·T014의 구현은 고칠 곳이 없었다
- 시험이 잡아내는지 확인(구현을 잠시 바꾼 뒤 원본으로 되돌림): 보낸 사람을 잠금에서 빼면 한도 시험이 5건 성공으로 실패하고, 잠금 순서 정렬을 없애면 교착 시험이 `pq: deadlock detected (40P01)`로 실패한다. 겹침 시험은 칭찬 행 잠금과 멱등 키 두 겹으로 막혀 있어 따로 깨 보지 않았다
- `go test ./server/...`(DB) ok, golangci-lint 0 issues

### T023 매일 대조

- RED: `TestPointMismatches`(DB)와 `points_reconcile_test.go` 4개가 메서드 없음으로 빌드 실패
- GREEN: `SQLStore.PointMismatches(teamID)`(잔액과 장부 합계를 FULL OUTER JOIN으로 비교, 정렬한 사용자 ID만 돌려줌, 고치지 않음), `PointsStore`에 더함, 일 `points_reconcile`(`Daily{Hour: 3}`)을 실행기에 등록. 어긋나면 `LogWarn("Point balances do not match the ledger", team_id, count, user_ids)` 한 줄을 남기고 nil, 읽기 실패는 오류를 돌려 다음 회차에 다시 한다. 로그에 잔액 값은 없다. `go test ./server/...`(DB) ok, golangci-lint 0 issues
- Ruling: 포인트를 끈 팀도 대조한다(`WhenEnabled`로 감싸지 않음) — 끈 팀도 장부와 잔액이 남는다 — 틀렸을 때 비용: 장부 없는 팀마다 하루 한 번 빈 조회

### T024 기존 동작 확인

- 꺼진 팀: 기존 보내기 시험(다이얼로그·한 줄 명령·메시지 메뉴·팝오버)이 기대값을 바꾸지 않고 통과한다. 기존 시험 파일에서 바뀐 것은 문구 함수의 `points` 인자(0)와 설정 비교의 기본 `Points`뿐이고 출력 기대값은 그대로다. `+N` 거부와 다이얼로그 칸 없음은 `TestOneLinePointIssues`·`TestRecognitionDialogPointsField`가 확인한다
- 켜진 팀: `TestCosignAndEditLeavePointsAlone`(DB)를 더했다. 함께 칭찬 추가·취소와 내용 수정 뒤 장부 줄 수·잔액·사용량·칭찬의 `Points`가 그대로다. 처음부터 통과했다(고칠 곳 없음)
- 바뀌지 않는 경로: `master` 대비 `weekly_store.go`·`leader_nudge.go`·`celebration.go`·`weekly_summary.go` 변경 없음. `api.go`의 변경은 `initializePointsAPI` 한 줄이고 다른 플러그인용 API(`handleGetBadgeCount` 등)는 그대로다
- `go test ./server/...`(DB) ok, golangci-lint 0 issues

### T025 i18n 확인

- 웹앱 `i18n/{ko,en}.json`: 키 집합 같음, en의 자리표시자가 모두 ko에 있음. 패널 키 계약 시험(`recognition_admin/i18n.test.ts`) 4/4 통과
- 서버 `server/i18n/{ko,en}.json`: `TestCatalogsHaveSameKeys`·`TestCodeKeysMatchCatalog` 등 i18n 패키지 시험 통과

### T026 품질 게이트(커밋 `4b4eda4` 기준)

| 검사 | 결과 | 기준선(T001) |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 종료 0 | 종료 0 |
| `make check-style` | 0 issues, 종료 0 | 0 issues |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | Go ok(server, i18n, sqlstore), `--- PASS` 786줄(`PASS` 포함 줄 826), FAIL 0, jest 37 suites / 352 tests, 종료 0 | Go ok 3개, PASS 678줄, jest 35 / 329 |
| `make dist` | 종료 0, `dist/com.okrbest.badges-0.3.0.tar.gz` | 종료 0 |
| `cd webapp && npx jest src/styles` | 26/26 | 26/26 |

- 기준선 대비 새 실패 0(SC-007). 기준선의 PASS 줄 수를 어떤 방식으로 셌는지 기록이 없어 두 방식으로 함께 적었다. 어느 쪽이든 늘었고 FAIL은 없다

### T027 독립 코드 리뷰(Opus 서브에이전트, `7a75dff..496f23b`)

- 판정: 병합 가능. Critical 0, Important 0, Minor 8. 원자성, 잠금 순서, 월 경계, 멱등 키, 환불 세 경로, 접근 범위, 설정 PUT의 값 유지, 로그에 값 없음을 모두 확인했다는 의견
- 사용자가 겪는 영향으로 다시 등급을 매겼다:
  - 고침(Important로 올림) — 수정 때 DM의 포인트 줄이 지금 설정을 따라 사라짐(FR-018과 어긋남): `TestEditKeepsPointsInThankYouMessages` RED→GREEN. DM은 칭찬에 저장된 `Points`를 그대로 쓴다. 게시물 쪽 `ShowOnCard`는 지금 설정을 쓰는 T011 판단을 유지한다
  - 고침(Important로 올림) — 내역 날짜에 연도가 없어 작년 항목이 올해처럼 보임: `an entry from another year shows its year` RED→GREEN
  - Ruling: 설정 저장의 비트랜잭션 지적은 PUT에 해당하지 않음 — PUT은 이미 트랜잭션인 `SaveTeamRecognitionSettingsWithLeaders`를 쓰고, 트랜잭션 없는 `SaveTeamRecognitionSettings`는 운영 코드에서 부르는 곳이 없다 — 틀렸을 때 비용: 나중에 누가 그 메서드를 쓰면 일부만 저장될 수 있음
  - Ruling: T006의 근거(저장소의 최대 검사가 다이얼로그 뒤 설정 변경을 막는다)는 틀렸다. 앱과 저장소가 같은 설정 사본을 쓴다. 검사 자체는 해가 없어 둔다 — 비용: 없음
- 미뤄 둔 Minor(이번에 고치지 않음):
  - 설정을 읽지 못하면 포인트 없는 보내기도 `post_failed`가 됨(DB 장애 때만, 그때는 저장도 실패한다)
  - 보내는 도중에 포인트를 끄면 그 한 건에는 포인트가 붙음(밀리초 창, 처리 시점 판단과 맞음)
  - 패널을 열 때마다 `/points/me`를 두 번 읽음(018 전에 가벼운 켜짐 확인을 둔다)
  - 요약을 읽지 못하면 다이얼로그 도움말이 남은 한도를 크게 보여 줌(저장소가 한도를 지킨다)
  - 삭제 훅이 15분 안에 칭찬 잠금을 못 얻으면 카드만 숨기고 포인트는 남음(기존 동작, 드묾)
- 리뷰어가 판단에서 뺀 항목(공개 카드의 포인트 노출, `+1 동의합니다`의 해석, 두 번 제출, 018·019로 미룬 것, 잔액 CHECK 없음, 월 경계 밀리초, 대조 로그의 사용자 ID, SC-003 장애 주입 시험 없음)은 모두 명세·research의 결정과 같아 그대로 둔다

### T028 web-design-guidelines 검토(스냅샷 `434b7f9`)

- 범위: `recognition_card/card_view.tsx`(칩), `recognition_panel/points_tab.tsx`·`panel_tabs.tsx`·`index.tsx`·`recognition_panel.scss`, `recognition_admin/points_fields.tsx`·`settings_tab.tsx`·`recognition_admin.scss`, 관련 i18n 문구
- 지적과 처리(모두 RED→GREEN): 칩 숫자에 천 단위 구분이 없음 → `intl.formatNumber`. 숫자 칸에 `name` 없음 → `points_monthly_allowance` 등. 1인당 최대 오류가 문제만 말함 → "월 지급 한도 이하의 숫자를 입력하세요."
- 통과: 내역 줄은 `<a href>`이고 보조 키 클릭은 브라우저에 맡김, hover와 `:focus-visible`, 오류 `role="alert"`와 다시 시도, `aria-busy`, 빈 화면의 다음 행동, `tabular-nums`, 긴 글 말줄임, 동작 줄이기, 날짜·숫자는 `Intl`, 탭은 기존 WAI-ARIA 탭 목록, 설정 칸은 `htmlFor`·`inputmode`·`autocomplete="off"`·`aria-invalid`·첫 오류로 초점
- 뺀 항목: `type="number"`(계약이 text+`inputmode`를 택함), 탭의 URL 상태(플러그인 RHS는 redux에 둔다), Title Case(프로젝트 문구는 문장형), 저장 안 한 변경 경고(설정 탭 전체에 없음, 017 범위 밖)
- 결과: jest 37 suites / 354 tests, `tsc --noEmit` 0, eslint 오류 0, `npx jest src/styles` 26/26, `go test ./server/...`(DB) ok, golangci-lint 0 issues
- 미검증: 브라우저 확인은 아직 하지 않았다. T029 로컬 서버 확인에서 따로 적는다

### T029 로컬 12.2 서버

워크트리 `a2b02ac`에서 `make deploy`(로컬 소켓)로 올린 플러그인으로 quickstart 5절을 실행했다. 서버 주소·소켓·계정·토큰은 적지 않는다. 시험 계정 비밀번호는 작업 중 임시 파일에만 두었고 끝난 뒤 지웠다. 브라우저 조작은 Playwright(헤드리스 Chromium, `ko-KR`, 1280×900)로 했다.

| 단계 | 결과 |
|---|---|
| 1 스키마 | `badges_schema_migrations` 최대 10. `rr_team_settings`의 포인트 열 5개 기본값(`points_enabled` false, 월 한도 100, 1인당 최대 30, 원화 가치 NULL, 카드 표시 true). `rr_point_ledger`·`rr_point_balances` 표 |
| 2 팀 관리자 | 시험 팀과 계정 4개(관리자·구성원 셋), 공개 채널 "칭찬". 관리자는 시스템 관리자 역할(015·016과 같은 이유). 설정 탭에서 포인트를 켜고 월 한도 50으로 저장("저장했어요"). 1인당 최대 60을 넣자 저장되지 않고 초점이 그 칸으로 가며 "월 지급 한도 이하의 숫자를 입력하세요." |
| 3 보내기(SC-004) | A의 다이얼로그에 "한 사람에게 줄 포인트예요. 이번 달 남은 한도 50P, 1인당 최대 30P". B·C에게 10P → 카드 칩 "+10P 한 사람에게", 화면 낭독용 "포인트 10P, 한 사람에게". 같은 사람·같은 서버에서 다이얼로그 열기부터 카드가 보일 때까지: 포인트 없이 4.572·2.553·2.563초(중앙값 2.563), 1P 붙여 2.527·2.593·2.574초(중앙값 2.574). 차이 0.011초 |
| 4 B의 패널(SC-005) | 앱 바 단추부터 잔액이 보일 때까지 1.106초(다시 재어 0.988·1.054초). 탭 순서 전체·받은 칭찬·보낸 칭찬·포인트·배지. 요약 "내 잔액 10P / 이번 달 남은 한도 50P / 50P", 내역 "…님의 칭찬 12월 17일 +10P". 포인트 탭에서 오른쪽 화살표로 배지 탭 이동 |
| 5 취소 | 3단계 카드는 15분이 지나 있어 새 카드(A→B 10P)로 했다. 카드의 취소 → "칭찬 취소"로 카드가 사라졌다. B: 잔액 20P → 10P, 내역 맨 위에 "…님의 칭찬 취소 12월 17일 −10P". A: 남은 한도 27P → (보내기) → 27P로 원상. quickstart의 "0P·50P"는 이 새 카드 기준이 아니라서 숫자가 다르다(측정용 1P 세 건과 3단계 20P가 남아 있음) |
| 6 한 줄 한도 | `+28`(남은 한도 27P) → "이번 달 남은 한도는 27P예요. 이 칭찬에는 28P가 필요해요.", 카드 없음. quickstart의 `+60`은 1인당 최대 30P에 먼저 걸려 "한 사람에게 30P까지 줄 수 있어요."가 나온다. 아래 "관찰"의 밑줄 문제 때문에 이 단계는 브라우저가 보내는 명령 본문의 `\_`만 `_`로 되돌려 실행했다 |
| 7 카드 표시 | "칭찬 카드에 포인트 보이기"를 끄자 지난 카드 칩 0개, 다시 켜자 "+10P 한 사람에게"·"+1P" 칩이 돌아왔다 |
| 8 끄기 | 포인트를 끄자 B의 패널 탭이 전체·받은 칭찬·보낸 칭찬·배지 넷. `+10` 한 줄 명령은 "이 팀은 포인트를 쓰지 않아요. 포인트 없이 다시 보내 주세요."로 거부 |
| 9 테마 | 밝은 테마와 Onyx에서 포인트 탭·카드 칩·설정 묶음을 봤다. 글자·테두리·칩이 테마 변수를 따르고 읽기 어려운 곳은 없었다 |
| 10 정리 | 시험 사용자 4명과 팀을 로컬 소켓 API로 영구 삭제했다(모두 200). 플러그인 표에 남은 이 팀 행은 사용자 승인 뒤 한 트랜잭션으로 지웠다(`rr_point_ledger` 7, `rr_point_balances` 3, `rr_recognitions` 8과 딸린 받는 사람 9·게시물 행, `rr_notification_runs` 2, `rr_team_settings` 1). 이 팀 ID의 행은 `team_id` 열이 있는 모든 `rr_` 표와 칭찬 자식 표에서 0이다. 다른 팀의 행은 건드리지 않았다 |

관찰:

- 한 줄 명령의 밑줄(017 이전부터 있던 문제, 017 범위 밖): 호스트의 Lexical 입력창이 마크다운으로 바꿀 때 `_`를 `\_`로 바꾸고 URL 안에서만 되돌린다. 그래서 `/칭찬 @a_b …`가 `@a\_b`로 서버에 가고 "@a_b 님은 칭찬할 수 없어요"로 거부된다. `fill`과 키 입력 모두 같았다. 사용자 결정으로 017에서는 고치지 않고 병합 뒤 국소 버그 수정으로 따로 다룬다
- 페이지 오류 한 건이 패널을 열 때마다 났다. 호스트의 성능 측정 코드(`utils/performance_telemetry/reporter.ts`의 web-vitals 처리)가 숫자로 시작하는 게시물 id로 CSS 선택자를 만들다 실패한 것이다. 플러그인 코드는 이 선택자를 만들지 않는다. 화면 위에 호스트의 "JavaScript error" 띠가 보였다
- 설정 묶음의 원화 가치 도움말이 칸 폭(최대 280px) 때문에 "써/요"처럼 끝 한 글자가 다음 줄로 넘어간다. 동작에는 영향이 없는 작은 시각 문제다

미확인: 일반 데스크톱 브라우저와 모바일 앱에서의 카드 칩·패널 표시는 보지 않았다. 매일 대조(T023)는 실제 서버의 3시 회차를 기다리지 않았다(서버 테스트로 대신).

### T030 수렴 확인

speckit-converge 절차로 spec의 FR-001~FR-022, SC-001~SC-007, US1~US6 수용 시나리오, Edge Cases, plan 결정(마이그레이션 10, `Daily{3,0}` 대조, 원본 소유 파일, `server/api.go` 한 줄), constitution 원칙 I~IX를 현재 코드와 대조했다. 결과는 `tasks_appended`다. 코드 차이는 없고, 검증 안내의 예시 하나(contradicts 1, LOW)를 `tasks.md` Phase 10에 T033으로 더했다.

| ID | 유형 | 심각도 | 출처 | 근거 | 남은 일 |
|---|---|---|---|---|---|
| F1 | contradicts | LOW | FR-006 | quickstart 5절 6단계 `/칭찬 @B +60 고마워요`는 1인당 최대 30P와 메시지 10자 규칙에 먼저 걸려 "남은 한도 안내"를 볼 수 없다. T029에서 실제로 보였다 | T033 |

확인한 것(차이 없음):
- 원본 소유 파일(`server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `components/rhs/`, `components/user_popover/`)과 `000001`~`000009`는 `7a75dff` 대비 변경 없음. `server/api.go`는 `initializePointsAPI` 한 줄
- 장부: 코드에 `rr_point_ledger` UPDATE·DELETE 없음. `idempotency_key` UNIQUE와 `ON CONFLICT DO NOTHING`(FR-013·FR-014)
- 대조 일은 모든 팀(포인트 꺼진 팀 포함)에서 `Daily{Hour: 3}`로 돈다(FR-016)
- 15분 수정 다이얼로그에는 포인트 칸이 없다(`pointsDialogElement`는 보내기 다이얼로그에서만 쓴다)
- 다른 플러그인용 API(`badgesmodel`)와 분석에 포인트 없음(FR-022)
- 게시물·DM 문구는 보낼 때 설정으로 정하고(`pointsShown`), 카드 칩은 요청 시점 설정을 따른다(FR-017·FR-018)

| 성공 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 동시 요청 뒤 장부=잔액, 초과·멈춤 0 | 충족 | T022 실제 DB `TestConcurrentSendsStayWithinTheAllowance`(3 성공·2 거절), `TestCrossSendsDoNotDeadlock`, `TestGrantsAndCancelsOverlap`, `-race -count=3`. 잠금 변이 두 가지로 실패를 확인 |
| SC-002 중복 기록 0 | 충족 | `TestPointLedgerRules`(같은 키 두 번 거부), `TestCancelRecognitionGivesPointsBack`(두 번째 취소는 되돌림 줄 하나) |
| SC-003 칭찬·포인트 한쪽만 남음 0 | 충족 | `TestDeleteRecognitionGivesPointsBack`(게시 실패 되돌림), `TestCancelRecognitionGivesPointsBack`, T015 취소·15분 안 삭제·15분 뒤 삭제 테스트. 로컬에서 취소 뒤 잔액·한도 원상 |
| SC-004 보내기 시간 증가 10초 이하 | 충족 | T029 로컬: 중앙값 2.563초 → 2.574초(차이 0.011초) |
| SC-005 잔액·한도 확인 10초 안 | 충족 | T029 로컬: 앱 바부터 잔액까지 0.988~1.106초 |
| SC-006 본인 외 읽기 0 | 충족 | `TestMyPointsChecksTheRequest`(게스트·비멤버 403), `/points/me`는 요청자 ID만 읽음, 다른 사람을 고르는 매개변수 없음 |
| SC-007 기존 검사 새 실패 0 | 충족 | T026 게이트(`4b4eda4`), T027·T028 수정 뒤(`a2b02ac`) jest 37/354, tsc 0, eslint 오류 0, styles 26/26, go test(DB) ok, lint 0. 그 뒤 커밋은 문서뿐 |

범위 밖으로 기록한 것: 한 줄 명령의 밑줄 아이디 문제(호스트 입력창, 017 이전부터, 사용자 결정으로 병합 뒤 따로 수정), 원화 가치 도움말 줄바꿈(작은 시각 문제), T027의 미룬 Minor 5건.

### T033 quickstart 예시 수정

문서만 고쳤다(분류: 기존 작업 재개, 문서 수정이라 자동 테스트 대신 문구 대조). quickstart 5절 6단계를 `/칭찬 @B @C +30 회의록을 깔끔하게 정리해 줘서 고마워요`로 바꿨다. 1인당 최대 30P 안이고 두 사람 합 60P가 5단계 뒤 남은 한도 50P를 넘어서, 검사 순서(`checkPoints`의 최대 검사 → 저장소의 한도 검사)상 한도 안내가 나온다. 8단계 메시지도 10자 이상으로 바꿔 포인트 꺼짐 이유만 나오게 했다. 기대 문구는 `server/i18n/ko.json`의 `points_over_allowance`·`points_disabled`와 같다. 밑줄 아이디 주의를 6단계에 한 줄 더했다.

### T031 문서 갱신

- `spec-docs/recognition/02-design.md`: 5.2의 1인당 최대·카드 표시(지난 칭찬 포함)·함께 칭찬 포인트 없음, 5.5의 월 한도 초기화를 팀 시간대로, 한도 범위·0P 없음·쓴 양·환불 규칙, 장부를 [결정]으로(자연 멱등 키, 사용자 ID 순서 잠금, 매일 3시 대조)
- `spec-docs/recognition/03-roadmap.md`: 3단계 분할 결정(017→018→019)과 017 완료, 016을 PR #19 반영으로
- `spec-docs/recognition/HANDOFF.md`: 첫머리 현재 상태, 016 표 상태(PR #19), 새 4-3절(017 표, 018로 넘기는 사항: 장부 쓰는 함수, 거래 종류 CHECK 제약 바꾸는 법, 멱등 키, 잠금 순서, 음수 잔액, 표시 규칙, 포인트 끄기, 밑줄 문제, 로컬 흔적, 미룬 개선, 미검증)
- 넘기는 사항의 함수·제약 이름은 `server/sqlstore/points_store.go`와 `000010_points.up.sql`에서 확인했다
- 검사: `git diff --check` 0, `node .specify/scripts/check-workflow-wiring.mjs` OK. 문서만 바꿔 코드 검사는 다시 돌리지 않았다

### T032 마무리

- finishing-a-development-branch 1단계(마지막 커밋 `3a113f3`, 작업 트리 깨끗함): `make test`(DB) 종료 코드 0 — Go 3개 패키지 ok, `--- PASS` 787줄, jest 37 suites / 354 tests. `go test -count=1 ./server/sqlstore/...`(DB) ok. `go vet` 0, `make check-style` 0 issues, `make dist` 0, `npx jest src/styles` 26/26. 기준 `origin/master` `7a75dff` 위
- 사용자 선택: push와 PR 생성. 브랜치를 push하고 PR #20(`feat(017): 감사 포인트 기반`, base `master`)을 열었다
- CI `checks`(6분 8초)와 `Workflow wiring` 통과
- 사용자 승인(2026-12-17)으로 rebase merge한다. 병합 뒤 worktree, 브랜치, 테스트 DB 컨테이너 `badges-test-pg-017`, 실행 원장 `.superpowers/sdd/tasks`를 지운다(로컬 정리라 이 기록 뒤에 한다)
