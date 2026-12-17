# Research: 감사 포인트 기반

Technical Context에 남은 NEEDS CLARIFICATION은 없다. 아래는 코드 조사로 정한 기술 결정이다.

## R1. 장부와 잔액을 칭찬 트랜잭션 안에서 기록한다

- **결정:** `sqlstore.CreateRecognition`의 트랜잭션 안에서 포인트를 처리한다. 순서: 보낸 사람·받는 사람의 잔액 행을 만들고(없으면 0) 사용자 ID 순서로 `SELECT … FOR UPDATE` → 보낸 사람의 이번 달 쓴 양 계산·한도 검사 → 칭찬·받는 사람(`points` 포함)·가치 저장 → 받는 사람마다 장부 `recognition` 줄 추가 → 잔액 갱신. 한도를 넘으면 `PointsAllowanceError{Remaining}`을 돌려주고 롤백한다.
- **근거:** 칭찬 저장이 이미 한 트랜잭션이다(`recognition_store.go` `CreateRecognition`). 같은 트랜잭션이면 칭찬과 포인트가 함께 성공·실패한다(FR-008). 잠금을 ID 순서로 잡으면 A↔B 동시 칭찬에도 교착이 없다(US5 AC2).
- **대안:** 칭찬 저장 뒤 별도 트랜잭션으로 포인트 기록 → 중간 실패 시 한쪽만 남는다(SC-003 위반). 보낸 사람만 잠그기 → 받는 사람 잔액 갱신이 겹칠 때 행 잠금 순서가 달라 교착 가능.

## R2. 이번 달 쓴 양은 살아 있는 칭찬에서 계산한다

- **결정:** 쓴 양 = `SUM(rr_recognition_recipients.points)` (보낸 사람·팀이 같고 `rr_recognitions.created_at >= 이번 달 시작`). 이번 달 시작은 앱 계층이 팀 시간대(`teamLocation`)로 계산해 넘긴다. 별도 한도 표를 두지 않는다. `rr_recognitions(team_id, sender_id, created_at)` 인덱스를 더한다.
- **근거:** 취소·되돌림은 칭찬 행을 지우므로(`CancelRecognition`, `DeleteRecognition`) 한도가 자동으로 그 칭찬이 보내진 달로 돌아간다(FR-010, US2 AC5). 잠금은 보낸 사람의 잔액 행으로 직렬화한다.
- **대안:** 장부의 주체(`actor_id`)별 합계 → 되돌림 줄의 달 귀속 규칙이 따로 필요하다. 한도 캐시 표 → 대조할 대상이 하나 더 생긴다.

## R3. 취소와 되돌림은 같은 저장소 함수로 환불한다

- **결정:** `CancelRecognition`(보낸 사람 취소, 15분 안 카드 삭제)과 `DeleteRecognition`(게시 실패 되돌림)이 칭찬 행을 지우기 전에 같은 트랜잭션에서 받는 사람의 포인트를 읽고, 포인트가 있는 받는 사람마다 장부 `recognition_cancel` 줄(-N)을 추가하고 잔액을 내린다. 잠금은 R1과 같은 순서다. `DeleteRecognition`도 트랜잭션으로 바꾼다.
- **근거:** 지금 두 경로 모두 칭찬 행을 지운다. 칭찬 행이 지워지면 받은 포인트를 다시 계산할 근거가 사라지므로 지우기 전에 환불해야 한다(FR-011, US1 AC9). 포인트를 끈 팀도 똑같이 처리한다(US2 AC4).
- **대안:** 앱 계층에서 환불 후 삭제 → 둘 사이 실패로 한쪽만 남는다.

## R4. 멱등 키는 자연 키다

- **결정:** `rr_point_ledger.idempotency_key` UNIQUE. 키는 `recognition:<recognition_id>:<user_id>`, `recognition_cancel:<recognition_id>:<user_id>`. 삽입은 `ON CONFLICT (idempotency_key) DO NOTHING`이고 삽입된 줄이 있을 때만 잔액을 바꾼다.
- **근거:** 칭찬 ID가 서버에서 만들어지므로 요청 키를 따로 받을 필요가 없다. 같은 취소가 두 번 처리돼도 한 줄만 남는다(FR-014, SC-002). 두 번째 취소는 칭찬 행이 이미 없어 `ErrRecognitionNotFound`가 먼저 난다. 키는 그 위의 안전망이다.

## R5. 장부와 잔액은 음수를 막지 않는다

- **결정:** 잔액 열에 CHECK 제약을 두지 않는다.
- **근거:** 017에는 쓰는 곳이 없어 음수가 생기지 않는다. 018 교환 뒤 취소가 오면 음수가 될 수 있으며 그 규칙은 018이 정한다(설계 "취소와 삭제"). 제약을 지금 두면 018 결정 전에 취소가 실패한다.

## R6. 팀 설정은 `rr_team_settings` 열로 둔다

- **결정:** `points_enabled BOOLEAN NOT NULL DEFAULT FALSE`, `points_monthly_allowance INT NOT NULL DEFAULT 100`, `points_per_recipient_max INT NOT NULL DEFAULT 30`, `points_krw_value INT NULL`, `points_show_on_card BOOLEAN NOT NULL DEFAULT TRUE`. Go 쪽은 014~016처럼 `WeeklySettings`에 `Points *PointSettings` 묶음을 더하고, 설정 PUT의 `points` 객체를 빼면 그대로 둔다(`applyWeeklyRequest` 방식). 객체를 보내면 다섯 필드가 모두 있어야 한다.
- **근거:** 설정 저장·읽기 경로(`saveTeamRecognitionSettings`, `GetTeamRecognitionSettings`)와 "빼면 유지" 규칙이 이미 있다(FR-002).

## R7. 다이얼로그의 포인트 칸은 숫자 글 칸이다

- **결정:** 포인트가 켜진 팀에서만 `Type:"text", SubType:"number", Optional:true` 칸 `points`를 더한다. 도움말에 "이번 달 남은 한도 60P · 1인당 최대 30P"를 넣는다(남은 한도는 다이얼로그를 열 때 계산). 빈 칸은 0이다. 서버가 정수·범위를 다시 검사하고 틀리면 그 칸 오류로 돌려준다.
- **근거:** 호스트 기본 대화상자는 동적 갱신이 없다. 숫자 subtype이면 모바일 키패드도 숫자로 뜬다. 선택 목록은 30개 이상이면 쓰기 어렵다.
- **대안:** 선택 목록(0, 5, 10, …) → 팀이 1인당 최대를 바꾸면 단계가 맞지 않는다.

## R8. 한 줄 명령은 `+N` 토큰 하나를 받는다

- **결정:** `parseOneLine`이 `@` 묶음 뒤, `#` 묶음 앞이나 뒤에 나오는 `+` 뒤 숫자만 있는 토큰 하나를 `points`로 읽는다(`oneLine.points *int`). 둘 이상이면 "포인트는 한 번만" 오류, 숫자가 아닌 `+abc`는 지금처럼 메시지 시작으로 본다. 포인트가 꺼진 팀에서 `points != nil`이면 `badges.server.rr.send.points_disabled`로 거부한다.
- **근거:** 지금 `+10`은 `#` 반복을 멈추고 그 뒤 전체가 메시지가 된다. 02-design 5.2 예시(`@민지 @준호 +10 #주도성 …`)와 맞춘다. 메시지가 `+1 동의합니다`로 시작하는 드문 경우는 포인트로 읽힌다(포인트 꺼진 팀에서는 거부되어 사용자가 알 수 있다). 이 동작 변경은 spec Assumptions에 적었다.

## R9. 표시는 서버가 지금 설정으로 정한다

- **결정:** 카드 상태 API의 `recipients[].points`는 팀이 포인트를 켜고 카드 표시를 켰을 때만 채우고 아니면 `null`이다. 웹 카드는 값이 있을 때만 `+10P` 칩을 그린다. 게시물 `Message`(대체 문구), 받는 사람 DM, 보낸 사람 사본은 보낼 때의 설정으로 한 줄을 넣고 다시 쓰지 않는다.
- **근거:** 숨김 규칙을 서버 한 곳에 둔다(FR-017). 지난 글을 고치지 않는 결정은 설계 판단이다(FR-018).

## R10. 패널 "포인트" 탭과 `GET /points/me`

- **결정:** 새 API `GET /points/me?team_id=&cursor=`가 `{enabled, balance, allowance, used, remaining, per_recipient_max, entries[], next_cursor}`를 준다. 포인트가 꺼진 팀은 `{enabled:false}`만 준다. 패널은 열 때 커서 없이 한 번 불러 `enabled`로 탭을 보이고, 탭을 열면 내역을 그린다. 내역 줄의 링크는 서버가 보는 사람 기준으로 볼 수 있는 칭찬일 때만 `permalink`를 채운다(010 보기 판정 재사용). 커서는 `(created_at, id)` 내림차순.
- **근거:** 본인 것만 돌려주므로 다른 사람 조회 경로가 없다(FR-020). 010 패널의 커서·20개 묶음 방식을 따른다. 칭찬 목록 API(`GET /recognitions?tab=`)와 섞지 않는다.

## R11. 매일 대조는 013 실행기의 일이다

- **결정:** 일 `points_reconcile`, 일정 `Daily{3,0}`(팀 시각). 실행은 `SELECT user_id, balance, SUM(delta)`로 장부가 있는 팀의 어긋난 사람을 찾아 `LogWarn("Point balances do not match the ledger", team_id, count, user_ids)`를 남기고 nil을 돌려준다. 고치지 않는다. 웹앱 알림 종류 목록(`kinds.ts`)에는 넣지 않는다(채널·운영 일).
- **근거:** 실행기는 이미 팀마다 하루 회차와 한 서버 실행을 보장한다(016 `celebrationsJob`과 같은 형태). 019에서 관리자 화면에 연결한다.

## R12. 바뀌지 않는 경로

- 함께 칭찬(`changeCosign`), 15분 수정(`dialogRecognitionEdit`), 주간 감사 타임·개인 요약(`weekly_store.go`), 리더 독려, 축하는 포인트를 읽지 않는다. 다른 플러그인용 API(8.2)에도 넣지 않는다.
- 받는 사람 규칙(`checkRecipients`), 칭찬별 뮤텍스, 저장 순서는 그대로다.
