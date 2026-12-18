# Research: 감사 기록과 잔액 조정

Technical Context에 NEEDS CLARIFICATION은 없다. 아래는 설계 문서(`docs/superpowers/specs/2026-12-18-audit-and-adjustment-design.md`)를 코드에 맞춘 결정이다.

## R1. 감사 기록 표

- Decision: 새 표 `rr_audit_log`를 마이그레이션 `000012_audit`로 만든다. 열은 [data-model.md](data-model.md)에 있다. 02-design 7절의 `rr_audit_log`(actor_id, action, entity_type, entity_id, before, after)를 잇되, 문의 대응 필터를 위해 `subject_id`(대상 사람)와 `category`를 더하고 이전·새 값은 JSONB 한 열 `detail`에 담는다.
- Rationale: 사람 필터가 한 사람(actor)과 대상 사람(subject) 두 열만 보면 되고, 종류 필터는 `category`로 한다. 바뀐 항목은 종류마다 달라 고정 열보다 JSONB가 맞다. 화면 문구는 읽을 때 웹앱이 i18n으로 만든다(저장 값이 언어에 매이지 않음, spec Edge Cases).
- Alternatives: 종류별 이력 표(신청 이력, 설정 이력)는 필터와 목록 하나로 묶기 어렵다. 문구를 저장하면 언어를 바꿀 수 없다.

## R2. 추가만 하기

- Decision: 코드에 `rr_audit_log` UPDATE·DELETE를 두지 않는다. 017 장부와 같은 방식이다. 저장소 시험에 "감사 표를 바꾸는 SQL이 저장소 코드에 없다"는 검사(소스 문자열 검사)를 더한다.
- Rationale: 017 장부와 같은 수준의 보장이고, DB 트리거는 시험 DB 정리(TRUNCATE)와 down 마이그레이션을 복잡하게 만든다.
- Alternatives: 트리거로 UPDATE·DELETE 거부. 이 플러그인의 다른 표가 쓰지 않는 방식이라 뺀다.

## R3. 같은 트랜잭션에 쓰기

- Decision: `sqlstore`에 `addAuditLines(tx, lines...)` 도우미를 두고, 아래 저장 경로가 자기 트랜잭션 안에서 부른다. 감사 줄을 쓰지 못하면 트랜잭션 전체가 되돌아간다(FR-012, US4/AC1).

| 경로 | 바꾸는 점 |
|---|---|
| `SaveTeamRecognitionSettingsWithLeaders` | 같은 트랜잭션에서 저장 전 포인트 설정과 리워드 담당자 목록을 `FOR UPDATE`로 읽고, 바뀐 항목만 줄로 쓴다. 한 사람은 `settings.UpdatedBy` |
| `SaveTeamRecognitionSettings` | 포인트 설정을 함께 저장하는 경로이므로 같은 비교를 한다(공통 함수) |
| `CreateReward`, `UpdateReward`, `PutRewardImage`, `DeleteRewardImage` | 한 사람 ID를 인자로 받는다. 수정은 잠근 행의 이전 값과 비교해 바뀐 항목만 쓴다 |
| `RequestRedemption` | 새 신청일 때만(같은 요청 키의 재전송은 쓰지 않음) |
| `ChangeRedemption` | 승인·반려·지급 완료·취소마다 |
| `MarkRecognitionPostMissing` | R6 |
| 새 `AdjustPoints` | R4 |

- 메모리 저장소(테스트용)도 같은 줄을 남겨, 핸들러 시험이 감사 줄을 단언할 수 있게 한다.
- Rationale: 기록과 변경이 어긋날 수 없다는 반목표를 트랜잭션으로 지킨다. 핸들러에서 따로 쓰면 한쪽만 남을 수 있다.
- Alternatives: 핸들러가 저장 뒤 기록. 실패 때 한쪽만 남아 뺀다.

## R4. 잔액 조정 저장

- Decision: `AdjustPoints(AdjustmentRequest{TeamID, UserID, ActorID, Delta, Reason, RequestKey, RecentWindow})`.
  1. 대상의 잔액 행을 `lockPointBalances`로 만들고 잠근다(잠금 하나라 017·018 경로와 교착이 없다).
  2. 같은 팀·같은 한 사람·같은 요청 키의 조정 감사 줄이 있으면 그 결과를 돌려주고 아무것도 쓰지 않는다(`rr_audit_log`의 부분 유일 인덱스, R1).
  3. 줄이기면 DB 시계(`dbNowMillis`)로 교환할 수 있는 포인트(018 `RedeemablePoints`와 같은 계산)를 구해 `-Delta`가 넘으면 `ErrAdjustmentExceedsRedeemable`.
  4. 장부 `addPointLine(kind=adjustment, ref_type=adjustment, ref_id=조정 ID, actor, memo=사유)`, 잔액 갱신, 감사 줄(category `adjustment`, subject=대상)을 쓴다.
- `addPointLine`에 memo 인자를 더한다(기존 호출은 빈 값). 멱등 키는 기존 형식 `adjustment:조정ID:사용자ID`이고, 요청 키 중복은 2번이 막는다.
- Rationale: 018 신청과 같은 규칙(잠근 뒤 DB 시계)이라 조정 뒤 칭찬 취소로 음수가 되지 않는다(spec FR-006, SC-004). 칭찬 취소는 칭찬 행 → 잔액 행 순서로 잠그므로 잔액 행 하나만 잠그는 조정과 교착하지 않는다.
- Alternatives: 잔액 0 이상만 검사. 15분 안 칭찬 취소 뒤 음수가 돼 뺀다.

## R5. 장부 거래 종류

- Decision: `000012_audit`에서 `rr_point_ledger_kind_check`를 지우고 `adjustment`를 더해 다시 만든다(018 `000011`과 같은 방식). 상수 `PointKindAdjustment`, 참조 종류 `pointRefAdjustment`.
- 017 매일 대조는 종류와 무관하게 합계를 비교하므로 바꿀 것이 없다(FR-020). 이번 달 지급 양은 칭찬 행으로 세므로 조정이 한도에 영향을 주지 않는다(FR-008).

## R6. 칭찬 숨김 기록

- Decision: `MarkRecognitionPostMissing(id, at)`를 트랜잭션으로 바꾼다. `UPDATE … SET post_missing_at = $1 WHERE id = $2 AND post_missing_at IS NULL RETURNING team_id`. 바뀐 행이 없으면 칭찬이 있는지만 확인해 `nil` 또는 `ErrRecognitionNotFound`를 돌려주고 감사 줄은 쓰지 않는다(이미 숨김, FR-014). 바뀌면 받는 사람마다 category `recognition` 줄을 쓴다.
- 한 사람은 늘 비운다. 호스트의 `MessageHasBeenDeleted` 훅은 지운 사람을 주지 않는다(spec "알 수 있으면").
- 감사 메시지는 카드가 지워져도 숨기지 않는다(`recognition_card_hooks.go`는 공개 카드만 숨김). 그래서 숨김 줄은 공개 칭찬뿐이고, 줄에 보낸 사람 ID는 넣지 않는다(FR-015는 구조로 지켜진다).
- 잠금을 얻지 못한 경로(`hideRecognitionOfDeletedCard`)도 같은 저장 메서드를 써서 기록된다.

## R7. 한 사람의 내역 API와 비공개

- Decision: `ListPointEntries`가 칭찬 공개 범위와 장부 memo를 함께 읽게 넓힌다(`LEFT JOIN rr_recognitions`). 관리자용 응답은 핸들러가 감사 메시지 줄의 `actor_id`, `recognition_id`, `permalink`를 지우고 `private: true`만 남긴다(FR-004). 본인용 `/points/me`는 지금처럼 보낸 사람을 보인다(받은 사람 본인이라 비공개 원칙과 맞음).
- 공개 칭찬의 링크는 지금 `/points/me`처럼 요청자가 볼 수 있을 때만 만든다(채널 권한 검사 재사용).
- 조정 줄은 `actor_id`와 `memo`(사유)를 보인다. 본인용·관리자용 모두(사용자 결정 2026-12-18).
- Rationale: 화면에서만 숨기면 응답에 남는다. spec이 "응답에도 넣지 않는다"를 요구한다.

## R8. 권한

- Decision: 새 API는 `recognitionAccessFor(...).admin`(팀 관리자·시스템 관리자, `manage_team`)만 허용한다. 리워드 담당자는 `rewardAccess.manage`이지만 `admin`이 아니면 거부한다(FR-017).
- 조정 대상: 그 팀의 활성 구성원이고 봇·게스트가 아니다(`activeUser` + 팀 멤버십). 자기 자신은 `rr.adjust.self`로 거부한다.
- 사람 검색은 웹앱의 016·018 사람 검색(`people_field.ts`의 `usePeopleSearch`)을 쓴다. 서버는 조정·내역 요청에서 대상을 다시 검사한다.

## R9. 감사 기록 읽기

- Decision: `ListAuditLines(teamID, filter{category, userID}, before cursor, limit)`. 사람 필터는 `actor_id = $u OR subject_id = $u`, 정렬은 `created_at DESC, id DESC`, 페이지 50줄. 인덱스 `(team_id, created_at DESC, id DESC)`, `(team_id, actor_id, created_at DESC)`, `(team_id, subject_id, created_at DESC)`.
- 응답은 사람 ID와 구조화된 `detail`이다. 이름은 웹앱이 `use_fetched_users`로 읽고, 문구는 `rr.audit.*` 키로 만든다.
- Rationale: 파일럿 규모(팀당 하루 수십 줄)에서 OR 조건과 두 인덱스로 충분하다.

## R10. 설정 변경 비교

- Decision: 비교 대상은 포인트 설정 다섯 항목(`enabled`, `monthly_allowance`, `per_recipient_max`, `won_per_point`, `show_on_card`)과 리워드 담당자 집합이다. 요청에 포인트나 담당자가 없으면(저장 값 유지) 비교하지 않는다. 바뀐 항목이 없으면 줄을 쓰지 않는다(FR-014).
- 포인트 설정 변경은 한 줄에 바뀐 항목들을 담는다(`detail.changes`). 담당자는 더한·뺀 사람마다 한 줄이고 subject가 그 사람이다(spec FR-012).

## R11. 리워드 항목 변경 비교

- Decision: `UpdateReward`가 잠근 이전 행과 패치를 비교해 실제로 바뀐 항목만 `detail.changes`에 담는다. `active`만 바뀌면 동작을 `reward_hidden`·`reward_shown`으로 따로 쓰고, 다른 항목과 함께 바뀌면 `reward_updated` 한 줄에 `active`를 포함한다. 이미지 올리기·지우기는 `reward_image_set`·`reward_image_removed`.
- 018 핸들러가 이미 계산하는 시각은 그대로 쓰고, 한 사람 ID만 새로 넘긴다.

## R12. DM과 로그

- Decision: 조정 DM은 018 `redemptionDM`과 같은 방식(봇 DM, 개인 알림 설정과 하루 상한 무시)이다. 실패하면 `"Failed to send an adjustment DM", "user_id", "kind"`만 로그에 남긴다. 금액·잔액은 로그와 오류 문구에 쓰지 않는다(FR-019).

## R13. 화면

- Decision: 칭찬 관리에 탭 `points`("포인트 관리")를 `redemptions` 뒤에 더한다. 팀 관리자·시스템 관리자에게만 보인다(설정 응답의 `can_manage`). 포인트가 꺼져도 보인다. 배치와 문구는 [contracts/ui.md](contracts/ui.md).
- 패널 포인트 탭(`points_tab.tsx`)에 `adjustment` 줄을 더한다.
