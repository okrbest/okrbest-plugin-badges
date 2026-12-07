# Data Model: 칭찬 기반

마이그레이션: `server/sqlstore/migrations/000002_recognition_foundation.up.sql` / `.down.sql`. 시간은 Unix 밀리초, ID는 26자 Mattermost ID.

## rr_team_settings — 팀 칭찬 설정

| 열 | 형식 | 제약 | 설명 |
|---|---|---|---|
| team_id | VARCHAR(26) | PK | |
| recognition_channel_id | VARCHAR(26) | NULL | 조직 칭찬 채널. NULL이면 선택 안 함 |
| timezone | VARCHAR(64) | NOT NULL | IANA 시간대 이름 |
| updated_by | VARCHAR(26) | NOT NULL | 마지막 변경자. 한도 잠금용으로 시스템이 만든 행은 빈 문자열 |
| updated_at | BIGINT | NOT NULL | 마지막 변경 시각. 시스템이 만든 행은 0 |

- 행이 없으면 읽기 응답은 기본값(`recognition_channel_id = NULL`, `timezone = 'Asia/Seoul'`, `updated_at = 0`)이다.
- 가치 추가 때 한도 잠금이 필요하면 기본값 행을 먼저 만든다(`INSERT … ON CONFLICT DO NOTHING`, research R6). 이 행은 기본값과 같으므로 동작이 달라지지 않는다.

검증

- `recognition_channel_id`: NULL 또는 같은 팀의 보관되지 않은 공개 채널(저장된 값에서 바뀐 경우에만 검사, research R3).
- `timezone`: `time.LoadLocation` 성공, 빈 값·`Local` 거부.

## rr_values — 회사 가치

| 열 | 형식 | 제약 | 설명 |
|---|---|---|---|
| id | VARCHAR(26) | PK | |
| team_id | VARCHAR(26) | NOT NULL | |
| name | VARCHAR(64) | NOT NULL | 앞뒤 공백을 자른 이름, 1~30자 |
| description | VARCHAR(512) | NOT NULL DEFAULT '' | 200자 이하 |
| emoji | VARCHAR(64) | NOT NULL DEFAULT '' | 이모지 이름. 빈 값 허용 |
| sort_order | INT | NOT NULL | 팀 안에서 0부터 |
| active | BOOLEAN | NOT NULL DEFAULT TRUE | |
| created_by | VARCHAR(26) | NOT NULL | |
| created_at | BIGINT | NOT NULL | |
| updated_by | VARCHAR(26) | NOT NULL | |
| updated_at | BIGINT | NOT NULL | |

인덱스

- `idx_rr_values_team_name`: `UNIQUE (team_id, lower(btrim(name)))`
- `idx_rr_values_team_order`: `(team_id, sort_order)`

검증 규칙

| 규칙 | 근거 | 위반 시 |
|---|---|---|
| 이름 1~30자(공백 자른 뒤, 글자 수) | FR-006 | 400 `name_length` |
| 설명 200자 이하 | FR-006 | 400 `description_length` |
| 이모지 빈 값 또는 `^[a-z0-9_+-]{1,64}$` | research R10 | 400 `emoji_format` |
| 팀 안 이름 유일(대소문자·앞뒤 공백 무시, 비활성 포함) | FR-010 | 409 `name_taken` + 기존 가치 |
| 사용 중 20개 이하 | FR-011 | 409 `active_limit` |
| 전체 100개 이하 | FR-011 | 409 `total_limit` |

상태 변화

```text
추가 → 사용 중(active=true) ⇄ 사용 안 함(active=false)
```

- 삭제는 없다(FR-009).
- 사용 안 함 → 사용 중 전환은 사용 중 한도를 검사한다.
- 새 가치의 `sort_order`는 팀의 최댓값 + 1(없으면 0).
- 순서 저장은 팀 가치 id 전체 집합이 일치할 때만 0부터 다시 매긴다(research R7).

## 관계

- `rr_values.team_id`, `rr_team_settings.team_id` → 호스트 `Teams.Id`(외래 키 없음, 기존 스키마 관례).
- `rr_team_settings.recognition_channel_id` → 호스트 `Channels.Id`(외래 키 없음, 유효성은 읽을 때 계산).
- 008의 `rr_recognition_values.value_id`가 `rr_values.id`를 참조한다.
