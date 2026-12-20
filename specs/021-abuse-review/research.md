# Research: 상호 지급 검토 목록

## R1. 장부가 아니라 칭찬 표에서 센다

- **Decision**: `rr_recognitions`(공개)와 `rr_recognition_recipients`(points > 0)를 합쳐 센다.
- **Rationale**: 취소와 15분 안 삭제는 행을 지우므로 빠지고, 15분 뒤 숨김은 `post_missing_at`만 채우므로 남는다. FR-003이 조건 없이 맞는다. 장부에는 공개 여부가 없어 어차피 이 표를 읽어야 한다.
- **Alternatives considered**: `rr_point_ledger`에서 세기(취소 줄을 짝지어 빼야 한다).

## R2. 짝은 저장하지 않고 조회할 때 계산한다

- **Decision**: 두 사람을 작은 ID(`user_a`)와 큰 ID(`user_b`)로 정렬해 묶고 `HAVING`으로 기준을 건다. 정렬은 `COLLATE "C"`로 고정해 Go의 문자열 비교와 같게 한다. 최근 30일은 요청 시각에서 30×24시간을 뺀 시각부터다.
- **Rationale**: 30일 칭찬 만 건 규모에서는 기존 인덱스 `idx_rr_recognitions_team_created`로 충분하다(SC-004를 시험으로 확인). 작업과 동기화할 상태가 늘지 않는다.
- **Alternatives considered**: 매일 작업으로 목록 만들기, 보낼 때 세기(보내기 경로가 바뀐다).

## R3. 확인은 짝마다 한 행, 이력은 감사 기록

- **Decision**: `rr_mutual_reviews`(team_id, user_a, user_b, through_at)에 어디까지 확인했는지만 둔다. 확인한 사람·횟수·메모는 감사 줄에 둔다.
- **Rationale**: 계산에 필요한 값은 `through_at` 하나다. 감사 표의 JSON을 읽어 업무 판정을 하지 않는다.
- **Alternatives considered**: 감사 줄에서 마지막 확인 찾기, 확인 이력 표를 따로 두기(같은 내용을 두 번 저장).

## R4. 동시 확인

- **Decision**: 한 트랜잭션에서 행을 `through_at = 0`으로 만들고(`ON CONFLICT DO NOTHING`) `FOR UPDATE`로 잠근 뒤 센다. 요청한 `through_at` 이하만 세어 기준을 넘으면 실제로 센 마지막 칭찬 시각을 저장하고 감사 줄을 쓴다. 이미 그 시각까지 확인됐으면 `ErrMutualAlreadyReviewed`, 기준 아래면 `ErrMutualNotListed`이고 모두 되돌린다.
- **Rationale**: 늦은 요청은 앞선 확인을 본 뒤 센다. 요청 값이 미래여도 센 칭찬까지만 저장되므로 앞으로의 칭찬을 미리 확인할 수 없다. 응답을 잃고 다시 보내도 줄이 늘지 않아 요청 키가 필요 없다.
- **한계**: 같은 밀리초의 칭찬은 함께 확인된다.

## R5. 감사 줄에 두 사람을 담는다

- **Decision**: 종류 `review`, 동작 `mutual_reviewed`, `subject_id = user_a`, `entity_type = 'user'`, `entity_id = user_b`. 사람으로 거를 때 `review` 줄은 `entity_id`도 본다.
- **Rationale**: 한 줄로 남고 두 사람 누구로 걸러도 나온다(FR-011). 감사 표의 열을 바꾸지 않는다.
- **Alternatives considered**: 사람마다 한 줄씩 두 줄, 둘째 사람을 detail에 넣고 JSON으로 거르기.

## R6. 근거는 펼칠 때 따로 읽는다

- **Decision**: 목록 응답에는 합계만 있고, 펼치면 20건씩 읽는다. 목록에 있는 짝만 답하고 목록의 `last_at`까지만 보인다. 링크는 `pointEntryLink`로 만든다.
- **Rationale**: 링크마다 게시물을 읽으므로 목록에서 모두 만들면 느리다. 아무 두 사람이나 조회하는 용도로 쓰이지 않는다. `through_at`으로 화면 줄, 근거, 확인이 같은 칭찬을 가리킨다.

## R7. 목록 나눠 읽기

- **Decision**: 50건씩, 커서는 `<last_at>_<user_a>_<user_b>`이다. 읽은 뒤 새로 주고받은 짝은 맨 위로 옮겨 가므로 다음 쪽에서 빠질 수 있다. 다시 열면 보인다. 웹앱은 같은 짝이 겹치면 한 번만 보인다.

## R8. 권한과 자기 줄

- **Decision**: 세 호출 모두 019의 `adminAccess`를 쓴다. 자기가 포함된 확인은 403 `rr.reviews.self`다. 목록에는 `can_review`를 준다. 시스템 관리자도 예외가 없다.

## R9. 로그

- **Decision**: 오류는 기존 내부 오류 로그를 쓰고 오류 문자열에 사용자 ID를 넣지 않는다.
