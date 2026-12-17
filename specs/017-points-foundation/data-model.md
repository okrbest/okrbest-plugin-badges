# Data Model: 감사 포인트 기반

마이그레이션 `000010_points`(up·down). 시간은 Unix 밀리초, ID는 26자.

## 팀 포인트 설정 — `rr_team_settings`에 열 추가

| 열 | 형식 | 기본 | 규칙 |
|---|---|---|---|
| `points_enabled` | BOOLEAN NOT NULL | FALSE | |
| `points_monthly_allowance` | INT NOT NULL | 100 | 1~10,000 |
| `points_per_recipient_max` | INT NOT NULL | 30 | 1~10,000, `≤ points_monthly_allowance` |
| `points_krw_value` | INT NULL | NULL | NULL 또는 1~1,000,000 |
| `points_show_on_card` | BOOLEAN NOT NULL | TRUE | |

- 범위 검사는 서버(설정 PUT)가 한다. 저장된 적 없는 팀은 기본값으로 읽는다.
- Go: `sqlstore.PointSettings{Enabled, MonthlyAllowance, PerRecipientMax, KRWValue *int, ShowOnCard}`. `WeeklySettings.Points`가 nil인 저장은 이 열들을 건드리지 않는다.

## 받는 사람 포인트 — `rr_recognition_recipients.points`

| 열 | 형식 | 기본 |
|---|---|---|
| `points` | INT NOT NULL | 0 |

- 한 칭찬의 받는 사람은 모두 같은 값이다. 함께 칭찬(`rr_cosigns`)에는 열을 더하지 않는다.
- 새 인덱스 `rr_recognitions(team_id, sender_id, created_at)`: 이번 달 쓴 양 계산.

## 포인트 거래 — `rr_point_ledger` (새 표, 추가만)

| 열 | 형식 | 설명 |
|---|---|---|
| `id` | VARCHAR(26) PK | |
| `team_id` | VARCHAR(26) NOT NULL | |
| `user_id` | VARCHAR(26) NOT NULL | 잔액이 바뀐 사람 |
| `kind` | VARCHAR(32) NOT NULL | 017: `recognition`, `recognition_cancel` |
| `delta` | INT NOT NULL | 0이 아님 |
| `ref_type` | VARCHAR(32) NULL | 017: `recognition` |
| `ref_id` | VARCHAR(26) NULL | 칭찬 ID(칭찬이 지워져도 남음, FK 없음) |
| `actor_id` | VARCHAR(26) NULL | 보낸 사람 |
| `memo` | TEXT NULL | 017은 비움(019 조정 사유) |
| `idempotency_key` | VARCHAR(128) NOT NULL UNIQUE | research R4 |
| `created_at` | BIGINT NOT NULL | |

- 인덱스: `(team_id, user_id, created_at DESC, id DESC)` — 내 내역 커서, 대조 합계.
- UPDATE·DELETE를 하지 않는다. down 마이그레이션만 표를 지운다.

## 잔액 — `rr_point_balances` (새 표, 캐시)

| 열 | 형식 | 설명 |
|---|---|---|
| `team_id` | VARCHAR(26) | PK(team_id, user_id) |
| `user_id` | VARCHAR(26) | |
| `balance` | INT NOT NULL DEFAULT 0 | 장부 `SUM(delta)`와 같아야 한다. CHECK 없음(research R5) |
| `updated_at` | BIGINT NOT NULL | |

- 보낸 사람 잠금에도 이 행을 쓴다. 없으면 `INSERT … ON CONFLICT DO NOTHING`으로 0 행을 만든 뒤 `FOR UPDATE`로 잠근다.

## 상태 변화

```text
칭찬 보내기(points N>0, 받는 사람 k명)
  → 장부 recognition +N × k줄, 받는 사람 잔액 +N, 보낸 사람 이번 달 쓴 양 +N·k
15분 안 취소 / 카드 삭제 / 게시 실패 되돌림
  → 장부 recognition_cancel -N × k줄, 받는 사람 잔액 -N, 칭찬 행 삭제(쓴 양은 그 달로 복원)
15분 뒤 카드 삭제(post_missing)
  → 변화 없음
```

## 저장소 함수(새·변경)

| 함수 | 변경 |
|---|---|
| `CreateRecognition(r, recipientIDs, valueIDs)` | `r.Points`, `r.PointsLimit{MonthStart, Allowance, PerRecipientMax}`가 있으면 R1 순서로 처리. 한도 초과 `*PointsAllowanceError` |
| `CancelRecognition(id)`, `DeleteRecognition(id)` | 지우기 전에 환불(R3). `DeleteRecognition`은 트랜잭션으로 |
| `PointsSummary(teamID, userID, monthStart)` | 잔액, 이번 달 쓴 양 |
| `ListPointEntries(teamID, userID, cursor, limit)` | 내 내역(최근부터) |
| `PointMismatches(teamID)` | 장부 합계 ≠ 잔액인 사람 |
| `GetTeamRecognitionSettings` / `saveTeamRecognitionSettings` | 포인트 열 읽기·쓰기 |
