# Data Model: 칭찬 보내기

마이그레이션: `server/sqlstore/migrations/000003_recognitions.up.sql` / `.down.sql`. 시간은 Unix 밀리초, ID는 26자 Mattermost ID. 설계 7절의 칭찬 테이블 중 008이 쓰는 열만 만든다. 수정 시각·숨김·배지(009), 조직 관계(2단계), 포인트(3단계)는 그 기능이 새 마이그레이션으로 더한다.

## rr_recognitions — 칭찬

| 열 | 형식 | 제약 | 설명 |
|---|---|---|---|
| id | VARCHAR(26) | PK | |
| team_id | VARCHAR(26) | NOT NULL | 칭찬이 속한 팀 |
| sender_id | VARCHAR(26) | NOT NULL | 보낸 사람 |
| message | TEXT | NOT NULL | 앞뒤 공백을 자른 메시지, 10~1000자 |
| visibility | VARCHAR(16) | NOT NULL, CHECK IN ('public','private') | 공개 칭찬 / 감사 메시지 |
| channel_id | VARCHAR(26) | NULL | 공개 칭찬이 올라간 채널. 감사 메시지는 NULL |
| post_id | VARCHAR(26) | NULL | 공개 칭찬 게시물. 게시 성공 뒤 채운다. 감사 메시지는 NULL |
| source_post_id | VARCHAR(26) | NULL | 원본 메시지(메시지 메뉴에서 시작했을 때) |
| created_at | BIGINT | NOT NULL | 보낸 시각 |

인덱스

- `idx_rr_recognitions_team_created` ON (team_id, created_at DESC): 010 목록·이후 집계용.
- `idx_rr_recognitions_sender` ON (sender_id, created_at DESC): "보낸 칭찬" 탭(010).
- `idx_rr_recognitions_post` ON (post_id) WHERE post_id IS NOT NULL: 009가 게시물에서 칭찬을 찾을 때.

검증(저장 전, 서버)

- `message`: 앞뒤 공백을 자른 뒤 글자(rune) 수 10~1000.
- `visibility`: 두 값 중 하나.
- 공개 칭찬은 게시 성공 뒤 `channel_id`와 `post_id`가 함께 채워진다. 게시가 실패한 칭찬은 남지 않는다(research R8).
- `channel_id`로 공개 범위를 판단한다. 비공개 채널·DM·그룹에 올라간 공개 칭찬도 `public`이다(사용자 결정). 이후 화면은 그 채널을 읽을 수 있는 사람에게만 내용을 보여 준다.

## rr_recognition_recipients — 받는 사람

| 열 | 형식 | 제약 | 설명 |
|---|---|---|---|
| recognition_id | VARCHAR(26) | NOT NULL, FK → rr_recognitions(id) ON DELETE CASCADE | |
| user_id | VARCHAR(26) | NOT NULL | |

- PK(recognition_id, user_id): 같은 사람을 두 번 넣지 않는다.
- 인덱스 `idx_rr_recognition_recipients_user` ON (user_id): "받은 칭찬" 탭(010).
- 칭찬 하나에 1~10행. 개수와 자격(팀 멤버, 게스트·봇·보낸 사람 아님)은 저장 전에 서버가 검사한다(research R9).

## rr_recognition_values — 칭찬에 붙은 가치

| 열 | 형식 | 제약 | 설명 |
|---|---|---|---|
| recognition_id | VARCHAR(26) | NOT NULL, FK → rr_recognitions(id) ON DELETE CASCADE | |
| value_id | VARCHAR(26) | NOT NULL, FK → rr_values(id) | 가치는 지우지 않으므로(007) 참조가 끊기지 않는다 |

- PK(recognition_id, value_id).
- 칭찬 하나에 0~3행. 저장 트랜잭션 안에서 각 가치가 같은 팀이고 사용 중인지 다시 확인한다(`FOR SHARE`).
- 가치의 이름·이모지는 표시할 때 `rr_values`에서 읽는다. 나중에 이름이 바뀌면 지난 칭찬에도 새 이름이 보인다. 사용 안 함이 되어도 연결은 남는다(FR-020).

## 상태 전이

```text
(검사 통과) → 저장(트랜잭션: 칭찬 + 받는 사람 + 가치)
  ├ 공개: 게시물 생성 ─ 성공 → post_id·channel_id 채움 → 스레드 답글(원본 있을 때) → 채널 밖 받는 사람 DM → 보낸 사람 확인
  │                    └ 실패 → 칭찬 삭제(CASCADE) → 보낸 사람에게 실패 안내
  └ 감사: 받는 사람마다 DM(일부 실패는 로그) → 보낸 사람 확인
```

008에는 수정·취소·숨김 상태가 없다(009).

## 저장소 메서드(`server/sqlstore/recognition_store.go`에 추가)

| 메서드 | 동작 |
|---|---|
| `CreateRecognition(r Recognition, recipientIDs, valueIDs []string) error` | 한 트랜잭션. 가치 검사 실패 시 `ErrValueNotUsable`(어느 가치인지 포함) |
| `SetRecognitionPost(id, channelID, postID string) error` | 공개 칭찬 게시 성공 뒤 |
| `DeleteRecognition(id string) error` | 게시 실패 보상용 |
| `GetRecognition(id string) (*Recognition, error)` | 테스트와 009 대비. 받는 사람·가치 ID 포함 |

`down` 마이그레이션은 세 테이블을 역순으로 지운다.
