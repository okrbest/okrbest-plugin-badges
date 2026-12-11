# Data Model: 조직 어댑터

## 새 마이그레이션 `000005_org_adapter`

### `rr_recognition_recipients` 열 추가

| 열 | 형식 | 규칙 |
|---|---|---|
| `relation` | `VARCHAR(16) NOT NULL DEFAULT 'unknown'` | `CHECK (relation IN ('up', 'down', 'peer', 'unknown'))`. 보낸 사람에서 받는 사람을 본 방향: `up`은 받는 사람이 상위 |
| `same_unit` | `BOOLEAN NULL` | 두 사람의 주 소속 부서가 같으면 참, 다르면 거짓, 하나라도 없으면 NULL |
| `sender_unit_id` | `VARCHAR(26) NULL` | 칭찬 당시 보낸 사람의 주 소속 부서 |
| `recipient_unit_id` | `VARCHAR(26) NULL` | 칭찬 당시 받는 사람의 주 소속 부서 |

- 기존 행은 `relation = 'unknown'`, 나머지 NULL이 된다(012 이전 칭찬).
- 한 번 쓴 뒤 바꾸지 않는다(FR-011). 칭찬 수정(`UpdateRecognitionContent`)은 받는 사람 행을 건드리지 않는다.
- 색인
  - `idx_rr_recognition_recipients_recipient_unit ON (recipient_unit_id) WHERE recipient_unit_id IS NOT NULL`
  - `idx_rr_recognition_recipients_sender_unit ON (sender_unit_id) WHERE sender_unit_id IS NOT NULL`

### `rr_leader_duties`

| 열 | 형식 | 규칙 |
|---|---|---|
| `team_id` | `VARCHAR(26) NOT NULL` | |
| `duty_id` | `VARCHAR(26) NOT NULL` | 코어 `positiondefinitions.id`(`kind = 'duty'`). 외래 키는 두지 않는다(코어 표) |

- `PRIMARY KEY (team_id, duty_id)`
- 설정 저장 때 팀의 행을 모두 지우고 새로 넣는다(같은 트랜잭션).

### down

색인 두 개, `rr_leader_duties`, 네 열을 지운다. `000004` 상태로 돌아간다.

## 코어 표(읽기 전용, research R1)

| 표 | 쓰는 열 |
|---|---|
| `orgunits` | `id`, `teamid`, `name`, `type`(`division`이면 본부), `parentid`, `active` |
| `positiondefinitions` | `id`, `teamid`, `name`, `rank`, `active`, `kind`(`position`·`duty`) |
| `userorgprofiles` | `teamid`, `userid`, `primaryorgunitid`, `primarypositionid`, `primarydutyid`, `effectiveto` |

## 메모리 형식(서버)

- `OrgProfile{UserID, UnitID, PositionID, DutyID}`: 유효한 프로필. 비활성·다른 팀 정의는 빈 값이다(research R3).
- `OrgUnit{ID, Name, Type, ParentID}`: 팀의 활성 부서
- `OrgPosition{ID, Name, Rank, Kind}`: 팀의 활성 직급·직책
- `OrgSnapshot`: 위 셋과 리더 직책 집합, 서로 다른 직급 rank 수. 분류와 범위 계산의 입력이다.
- `RecipientOrg{Relation, SameUnit *bool, SenderUnitID *string, RecipientUnitID *string}`: 받는 사람 하나의 기록. `Recognition.RecipientOrg map[string]RecipientOrg`(`db:"-"`)로 `CreateRecognition`에 넘긴다. 없으면 `unknown`·NULL이다.
