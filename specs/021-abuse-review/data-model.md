# Data Model: 상호 지급 검토 목록

마이그레이션 `000014_mutual_reviews`. 배포한 `000001`~`000013`은 고치지 않는다.

## MutualReview (`rr_mutual_reviews`)

| 필드 | 형 | 규칙 |
|---|---|---|
| team_id | VARCHAR(26) | NOT NULL, PK |
| user_a | VARCHAR(26) | NOT NULL, PK. 두 ID 가운데 작은 쪽 |
| user_b | VARCHAR(26) | NOT NULL, PK. `user_a < user_b`(COLLATE "C") |
| through_at | BIGINT | NOT NULL. 확인한 마지막 칭찬의 시각. 뒤로만 간다 |

## MutualPair (계산, 저장하지 않음)

| 필드 | 뜻 |
|---|---|
| UserA, UserB | 정렬한 두 사람 |
| CountAB, PointsAB | A가 B에게 보낸 횟수와 포인트 합 |
| CountBA, PointsBA | B가 A에게 보낸 횟수와 포인트 합 |
| LastAt | 센 칭찬 가운데 마지막 시각 |

기준: 공개, points > 0, `created_at >= now - 30일`, `created_at > through_at`. `CountAB + CountBA >= 5`이고 각각 2 이상.

## 감사 줄

`rr_audit_log`의 category CHECK에 `review`, action CHECK에 `mutual_reviewed`를 더한다(19종).

| 필드 | 값 |
|---|---|
| actor_id | 확인한 관리자 |
| subject_id / entity_type / entity_id | user_a / `user` / user_b |
| detail | `count_ab`, `points_ab`, `count_ba`, `points_ba`, `through_at`, `note`(있을 때만) |

- `note`: 앞뒤 공백을 없애고 500자(유니코드 문자)까지. 비면 넣지 않는다.

down은 개발용이다. `review` 줄과 새 표를 지우고 000013의 CHECK로 되돌린다.
