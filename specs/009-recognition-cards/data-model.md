# Data Model: 칭찬 카드 상호작용

마이그레이션 `server/sqlstore/migrations/000004_recognition_cards.{up,down}.sql`. 배포한 `000001`~`000003`은 고치지 않는다.

## Recognition (`rr_recognitions`, 008에 열 추가)

| 열 | 형식 | 규칙 |
|---|---|---|
| `badge_id` | `VARCHAR(26) NULL` | 칭찬에 붙인 배지. 공개 칭찬만 채운다(FR-017). 칭찬 하나에 하나 |
| `post_missing_at` | `BIGINT NULL` | 15분 뒤 공개 카드가 지워진 시각(FR-024). 채워진 칭찬은 상태 API와 이후 목록에서 찾을 수 없다(FR-005) |

- 보이는 칭찬: `visibility = 'public'`이면 `post_id IS NOT NULL AND post_missing_at IS NULL`, `private`이면 항상.
- 수정 가능: 보이는 칭찬이고 `now - created_at < 900000`(FR-009, research R11).
- 수정은 `message`와 칭찬 가치만 바꾼다(FR-011). `created_at`은 바뀌지 않는다.

## Cosign (`rr_recognition_cosigns`, 새 테이블)

| 열 | 형식 | 규칙 |
|---|---|---|
| `recognition_id` | `VARCHAR(26) NOT NULL REFERENCES rr_recognitions(id) ON DELETE CASCADE` | |
| `user_id` | `VARCHAR(26) NOT NULL` | 동참한 사람 |
| `created_at` | `BIGINT NOT NULL` | 동참 시각. 함께 칭찬 DM의 "가장 최근 동참자"를 고른다(research R6) |

- 기본 키 `(recognition_id, user_id)`: 한 사람은 한 번만 동참한다(FR-006). 같은 동참을 다시 저장하면 아무것도 바꾸지 않는다.
- 공개 칭찬에만 생긴다.

## RecognitionPost (`rr_recognition_posts`, 새 테이블)

| 열 | 형식 | 규칙 |
|---|---|---|
| `post_id` | `VARCHAR(26) PRIMARY KEY` | 칭찬이 만든 게시물 |
| `recognition_id` | `VARCHAR(26) NOT NULL REFERENCES rr_recognitions(id) ON DELETE CASCADE` | 색인 |
| `kind` | `VARCHAR(16) NOT NULL` | 아래 값 중 하나 |
| `user_id` | `VARCHAR(26) NULL` | DM이면 받는 사용자 |

`kind` 값(CHECK 제약):

| 값 | 게시물 | `user_id` |
|---|---|---|
| `card` | 공개 칭찬 카드(채널) | NULL |
| `reply` | 원본 스레드 답글 | NULL |
| `notice_dm` | 공개 칭찬의 받는 사람 알림 DM(채널 비멤버) | 받는 사람 |
| `cosign_dm` | 함께 칭찬 DM | 받는 사람 |
| `private_card` | 감사 메시지 카드 DM | 받는 사람 |
| `sender_copy` | 감사 메시지 보낸 사람 사본 | 보낸 사람 |
| `badge_notice` | 배지 구독 채널 알림 | NULL |

- `(recognition_id, kind, user_id)`로 함께 칭찬 DM과 감사 카드를 찾는다. `cosign_dm`은 받는 사람마다 최대 하나다(FR-007).
- 취소는 이 표의 모든 게시물을 지운다(FR-013). 공개 칭찬의 카드도 `card`로 기록하므로 목록 하나로 충분하다.

## Badge ownership (`badge_ownership`, 기존 테이블에 열 추가)

| 열 | 형식 | 규칙 |
|---|---|---|
| `recognition_id` | `VARCHAR(26) NULL` | 칭찬으로 받은 배지(FR-018). 부분 색인 `WHERE recognition_id IS NOT NULL` |

- 외래 키를 두지 않는다. 취소는 같은 트랜잭션에서 이 행을 명시적으로 지운다(research R7). 다른 경로로 받은 같은 배지는 `NULL`이라 지워지지 않는다.
- 기존 조회는 열 이름을 명시하므로 열이 늘어도 바뀌지 않는다. `badgesmodel/` 공개 모델은 바꾸지 않는다.

## 상태 전이

```text
(보내기) ─▶ 보임·수정 가능 ──15분──▶ 보임·수정 불가
               │  │                       │
       취소·카드 삭제  수정(message·가치)    카드 삭제
               ▼                          ▼
           (행 없음)                post_missing_at 채움(숨김)
```

- 동참·거두기는 상태를 바꾸지 않는다. 보이는 공개 칭찬이면 15분과 상관없이 된다.
- 게시물이 없거나 숨긴 칭찬에는 동참·수정·취소를 할 수 없다(FR-025).

## 저장소 메서드(새로 더함)

이름과 서명은 구현에서 정한다. 동작은 다음과 같다.

- 칭찬 저장에 `badge_id`를 받는다.
- 게시물 기록 추가·삭제, 칭찬의 게시물 목록, 받는 사람별 `cosign_dm`·`private_card` 찾기.
- 동참 추가(이미 있으면 그대로)·삭제, 동참 수, 보는 사람의 동참 여부, 가장 최근 동참자.
- 수정: 한 트랜잭션으로 `message`와 가치를 바꾼다. 새로 더하는 가치는 사용 중인지 `FOR SHARE`로 확인하고, 이미 붙어 있던 가치는 사용 안 함이어도 남긴다.
- 취소: 한 트랜잭션으로 `recognition_id` 배지 보유 행과 칭찬 행을 지운다.
- `post_missing_at` 채우기.
- 칭찬 배지 부여: 중복 불가 배지를 이미 가졌으면 건너뛰고, 아니면 `recognition_id`와 함께 보유 행을 넣는다.
