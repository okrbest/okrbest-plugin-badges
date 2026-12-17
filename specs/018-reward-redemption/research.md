# Research: 리워드 교환

설계 문서와 spec에서 정하지 않은 기술 선택을 정한다. 근거 코드는 저장소 상대 경로로 적는다.

## R1. 예약 차감과 장부

- **Decision:** 신청할 때 장부에 `redemption`(−가격)을 쓰고 잔액을 내린다. 반려·취소 때 `redemption_refund`(+가격)를 쓴다. 지급 완료는 장부를 건드리지 않는다. 017 `addPointLine`(`server/sqlstore/points_store.go`)을 참조 종류를 받게 넓혀 그대로 쓴다. 멱등 키는 `redemption:<신청ID>:<사용자ID>`, `redemption_refund:<신청ID>:<사용자ID>`다.
- **Rationale:** 사용자 결정(설계 접근 방식 A). 017의 장부·잔액 캐시·매일 대조(`PointMismatches`)가 바뀌지 않는다. 신청마다 한 번만 차감·환불되는 것을 키가 보장한다.
- **Alternatives considered:** 잔액에 예약 칸을 두고 지급 때 기록(잔액이 두 숫자로 나뉨, 사용자가 고르지 않음).

## R2. 교환할 수 있는 포인트와 15분 경계

- **Decision:**
  - 신청 트랜잭션은 신청자 잔액 행을 잠근 뒤 DB 시계(`clock_timestamp()`, 밀리초)로 `now`를 읽는다. 교환할 수 있는 포인트 = 잔액 − Σ(`rr_recognition_recipients.points`, 받는 사람 = 신청자, 같은 팀, `rr_recognitions.created_at > now − 15분`). 취소된 칭찬은 행이 지워지므로 자연히 빠진다.
  - 017 `refundRecognitionPoints`는 받는 사람들의 잔액 행을 잠근 뒤 같은 DB 시계로 `now`를 읽고, `created_at + 15분 < now`이면 새 오류 `ErrEditWindowClosed`를 돌려준다(아무것도 바꾸지 않음). 포인트가 없는 칭찬은 잔액을 잠그지 않으므로 지금처럼 앱 계층 판정만 쓴다.
  - `CancelRecognition`은 이 오류를 그대로 돌려주고, 카드 API는 기존 `rrErrEditWindowClosed`(409)로 답한다. 삭제 훅(`server/recognition_card_hooks.go`)은 이 오류를 받으면 17의 "15분 뒤 삭제"(`MarkRecognitionPostMissing`)로 넘어간다.
  - 15분은 `withinEditWindow`(`server/recognition_card.go`)와 같은 상수를 저장소에 넘긴다.
- **Rationale:** 두 트랜잭션이 같은 잔액 행에서 줄을 서고, 같은 DB 시계가 단조롭게 늘기 때문에 다음이 성립한다. 신청이 먼저 커밋되면 뒤의 취소의 `now`가 신청의 `now`보다 크거나 같다. 취소가 허용되려면 `created_at ≥ now_취소 − 15분 ≥ now_신청 − 15분`이고, 그 포인트는 신청 계산에서 이미 빠졌다. 그래서 환불이 잔액을 0 아래로 내리지 못한다. 서버가 여러 대여도 시계는 DB 하나뿐이다.
- **경계:** `created_at`은 앱 시계로 저장된다. 앱과 DB 시계 차이만큼 15분 경계가 앞뒤로 움직이지만, 두 경로가 같은 비교식과 같은 DB 시계를 쓰므로 음수 불가 성질은 그대로다.
- **Alternatives considered:** 신청 쪽 여유 시간(빈틈이 0이 아님, 사용자가 고르지 않음), 앱 시계(서버 여러 대에서 순서가 보장되지 않음).

## R3. 잠금 순서

- **Decision:** 모든 경로가 "업무 행 → 잔액 행(사용자 ID 순서)"을 지킨다.
  - 신청: 항목 행(`rr_rewards … FOR UPDATE`) → 신청자 잔액
  - 반려·취소: 신청 행 → 항목 행 → 신청자 잔액
  - 승인·지급: 신청 행만
  - 017 칭찬 저장: 잔액들. 칭찬 취소·삭제: 칭찬 행 → 잔액들
  - 항목 수정(재고·가격): 항목 행만
- **Rationale:** 항목·신청 행을 잠그는 경로와 칭찬 행을 잠그는 경로는 서로의 업무 행을 잠그지 않는다. 잔액 행은 늘 마지막이고 ID 순서다. 그래서 순환 대기가 없다. 017 `runTogether`(30초 넘으면 교착 실패)로 시험한다.

## R4. 상태 전환과 동시 처리

- **Decision:** 상태 바꾸기는 `SELECT … FROM rr_redemptions WHERE id = $1 FOR UPDATE`로 신청 행을 잠그고 지금 상태가 허용된 전환의 출발 상태인지 확인한다. 아니면 `ErrRedemptionDecided`(409 `rr.redemptions.already_decided`)를 돌려준다. 허용: requested→approved·rejected·cancelled, approved→fulfilled·rejected.
- **Rationale:** 두 담당자의 동시 반려, 신청자 취소와 담당자 승인의 겹침이 한 번만 반영된다. 환불의 멱등 키가 두 번째 방어선이다.

## R5. 중복 신청 방지

- **Decision:** 웹앱이 확인 창을 열 때 요청 키(`crypto.randomUUID()`의 26자 이하 표현이나 `model.NewId` 형식)를 만들어 `POST /redemptions`에 보낸다. `rr_redemptions(team_id, user_id, request_key)` 유일 제약에 걸리면 서버는 기존 신청을 200으로 돌려준다(새로 차감하지 않음).
- **Rationale:** 두 번 클릭과 재시도에 같은 결과를 준다(FR-013). 키가 신청 행에 있으므로 별도 저장이 필요 없다.

## R6. 가격 확인

- **Decision:** 요청에 `expected_price`를 받는다. 잠근 항목의 가격과 다르면 409 `rr.redemptions.price_changed`와 `existing_value`(지금 가격)로 거부한다.
- **Rationale:** spec FR-011. 017 설정 PUT의 `existing_value` 오류 형식을 이어 쓴다.

## R7. 1인당 기간 한도

- **Decision:** 기간 시작은 팀 시간대 달력으로 앱 계층에서 계산한다(월: 1일 0시, 분기: 1·4·7·10월 1일 0시, 연: 1월 1일 0시). 017 `pointsMonthStart`(`server/points.go`) 옆에 `rewardPeriodStart(period, now, loc)`를 둔다. 저장소는 항목 행을 잠근 뒤 `status IN ('requested','approved','fulfilled') AND requested_at >= start`인 신청 수를 센다.
- **Rationale:** 항목 행 잠금이 같은 항목의 동시 신청을 줄 세우므로 한도 검사가 경쟁하지 않는다. 시간대 처리는 017과 같다.

## R8. 리워드 담당자와 권한

- **Decision:** 016 인사 담당자 방식(`server/celebration_access.go`)을 그대로 따른다.
  - `rr_reward_managers(team_id, user_id)`, 최대 20명, 설정 PUT의 `reward_managers`(빼면 유지), 지정 조건은 `activeCelebrationMember`와 같은 규칙(활성 팀 멤버, 봇·게스트 제외). 이미 지정된 사람이 떠나면 목록에 남되 권한은 없다.
  - `rewardAccessFor(userID, teamID)`: `member`, `admin`(manage_team), `manage`(admin 또는 활성인 지정 담당자).
  - 설정 GET 응답에 `can_manage_rewards`를 더하고, 팀 관리자에게만 `reward_managers` 목록(이름 포함)을 준다.
  - 웹앱 `adminTabs`에 `rewards`·`redemptions` 탭을 `can_manage_rewards`일 때 더한다. 다른 탭은 지금처럼 구성원 읽기 전용이다.
- **Rationale:** 같은 문제를 이미 푼 패턴이 있다. 화면 진입 방식과 권한 검사, 시험 방식이 같아진다.

## R9. 처리할 사람과 담당자 알림

- **Decision:**
  - 처리 가능 확인: 지정 담당자 중 활성이고 신청자가 아닌 사람이 있으면 된다. 없으면 팀 관리자를 찾는다. 팀 관리자는 `p.API.GetTeamMembers`를 페이지로 읽어 `SchemeAdmin`인 활성 사용자에서 신청자를 뺀다. 둘 다 없으면 409 `rr.redemptions.no_handler`.
  - 알림 대상: 지정 담당자(신청자 제외)가 있으면 그들, 없으면 위에서 찾은 팀 관리자. 시스템 관리자는 넣지 않는다.
  - 확인은 신청 트랜잭션 앞에서 한다. 그 사이 담당자가 바뀌는 경우는 드물고, 처리 화면에서 팀 관리자가 언제나 처리할 수 있으므로 받아들인다.
- **Rationale:** 팀 관리자 목록을 읽는 비용은 지정 담당자가 없을 때만 생긴다(고객사 하나, 최대 5,000명).

## R10. 이미지 저장과 전송

- **Decision:**
  - `PUT /rewards/{id}/image`는 `multipart/form-data`의 `image` 한 파일을 받는다. 본문은 `http.MaxBytesReader`로 1MB + 여유(폼 경계)까지 읽고, 파일 자체가 1,048,576바이트를 넘으면 413 `rr.rewards.image_too_large`.
  - 형식은 `http.DetectContentType`로 `image/png`·`image/jpeg`만 받고, `image.DecodeConfig`(표준 `image/png`·`image/jpeg`)로 실제로 열리는지 확인한다. 가로·세로 4,096px을 넘으면 거부한다(압축 폭탄 방지). 아니면 415 `rr.rewards.image_type`.
  - `rr_reward_images(reward_id, content_type, data BYTEA, updated_at)`에 덮어쓴다. `rr_rewards.image_updated_at`을 같이 바꿔 주소의 버전으로 쓴다.
  - `GET /rewards/{id}/image?v=<image_updated_at>`: 그 팀의 활성 멤버만(게스트 포함 여부는 카탈로그 읽기와 같게 게스트 제외). `Content-Type`은 저장한 값, `X-Content-Type-Options: nosniff`, `Content-Security-Policy: default-src 'none'`, `Cache-Control: private, max-age=31536000, immutable`(버전 주소이므로).
  - 웹앱은 `<img>`로 플러그인 주소를 쓴다. 호스트 세션 쿠키로 인증된다.
- **Rationale:** 플러그인 API에는 채널과 상관없는 파일 저장소가 없다(사용자 결정). 형식을 내용으로 확인하고 nosniff를 붙여 업로드 파일이 다른 형식으로 해석되지 않게 한다. 목록 조회에서는 이미지 테이블을 읽지 않는다.
- **Alternatives considered:** 크기 조정(새 의존성 없이 표준 라이브러리로 가능하지만 범위 밖, CSS `object-fit`으로 충분).

## R11. 알림

- **Decision:** 교환 DM은 기존 봇 DM 도우미로 보낸다. 013 발송 관문(`notification_gate.go`)과 하루 상한은 거치지 않는다(spec FR-023). 문구는 받는 사람의 언어로 서버 i18n 키를 쓴다. 실패는 `LogWarn`에 신청 ID·종류만 남긴다(가격·잔액 없음). 담당자 DM에는 칭찬 관리 화면의 `?tab=redemptions` 주소를 넣는다.
- **Rationale:** 본인이 시작한 거래의 상태 알림이며 놓치면 처리가 늦어진다.

## R12. 포인트 탭과 패널

- **Decision:**
  - `GET /points/me`에 `redeemable`(교환할 수 있는 포인트), `pending_recent`(15분이 지나지 않은 포인트), `open_redemptions`(끝나지 않은 신청 수)를 더한다. 꺼진 팀에서도 `open_redemptions`를 준다.
  - 내역 줄에 `kind`가 `redemption`·`redemption_refund`이면 `reward_name`(신청에 저장한 이름)을 준다. 링크는 없다.
  - 패널은 `enabled || open_redemptions > 0`이면 "리워드" 탭을 보인다. 리워드 탭은 `GET /rewards`(활성만)와 `GET /redemptions?mine=1`을 읽는다. 꺼진 팀에서는 카탈로그를 읽지 않는다.
- **Rationale:** 패널을 열 때 이미 읽는 `/points/me` 하나로 탭 노출을 정한다(017 패턴).

## R13. 마이그레이션 `000011_rewards`

- **Decision:** `rr_point_ledger_kind_check`를 `DROP CONSTRAINT IF EXISTS` 뒤 네 종류로 다시 만든다. 새 테이블 네 개와 인덱스를 만든다. down은 새 테이블을 지우고, 교환 종류 장부 줄을 지운 뒤 CHECK를 017 목록으로 되돌린다(down은 개발용이며, 교환 줄을 지우면 잔액이 어긋나므로 down 전에 데이터가 없어야 한다는 주석을 둔다).
- **Rationale:** HANDOFF 4-3의 방법. 배포한 `000010`은 고치지 않는다.

## R14. 화면 위치와 재사용

- **Decision:** 패널 리워드 탭은 `webapp/src/components/recognition_panel/`의 탭 공식(`panel_tabs.tsx`, `points_tab.tsx`)을 잇는다. 관리 화면은 `recognition_admin/`의 값 탭·모달 공식(`values_tab.tsx`, `value_modal.tsx`)을 잇는다. 담당자 선택은 016 `celebration_fields.tsx`의 사용자 선택을 재사용한다. 이모지 칸은 값 모달의 이모지 입력을 재사용한다.
- **Rationale:** 새 시각 공식을 만들지 않는다(원칙 IX).
