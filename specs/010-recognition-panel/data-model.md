# Data Model: 칭찬 패널

새 테이블·열·색인은 없다(research R5). 008·009의 표를 읽기만 한다.

## 읽는 표

| 표 | 쓰는 열 | 쓰임 |
|---|---|---|
| `rr_recognitions` | `id`, `team_id`, `sender_id`, `visibility`, `channel_id`, `post_id`, `post_missing_at`, `created_at` 외 상태 열 | 팀·탭 조건, 숨김 규칙, 순서 |
| `rr_recognition_recipients` | `recognition_id`, `user_id` | 받은 칭찬 탭 조건, 항목의 받는 사람 |
| `rr_recognition_values` | `recognition_id`, `value_id` | 항목의 가치 |
| `rr_recognition_cosigns` | `recognition_id`, `user_id` | 함께 칭찬 수, 내 동참 여부(009 메서드) |
| `rr_recognition_posts` | `recognition_id`, `kind`, `user_id`, `post_id` | 감사 메시지의 내 쪽 게시물(`private_card`·`sender_copy`) |

## 목록 조회: `ListRecognitionPage`

```go
type RecognitionPageFilter struct {
    TeamID string
    Tab    string // "all" | "received" | "sent"
    UserID string // received·sent의 기준 사용자
    Before *RecognitionCursor // nil이면 처음부터
    Limit  int
}

type RecognitionCursor struct {
    CreatedAt int64
    ID        string
}

// ListRecognitionPage는 조건에 맞는 칭찬을 (created_at DESC, id DESC)로 Limit개까지 돌려준다.
// RecipientIDs와 ValueIDs도 채운다.
func (s *SQLStore) ListRecognitionPage(f RecognitionPageFilter) ([]*Recognition, error)
```

공통 조건:

- `team_id = f.TeamID`
- 숨김 규칙: `(visibility = 'private') OR (post_id IS NOT NULL AND post_id <> '' AND post_missing_at IS NULL)`. 009 `recognitionVisible`과 같다(FR-010). 취소한 칭찬은 행이 없다.
- `f.Before`가 있으면 `(created_at, id) < (f.Before.CreatedAt, f.Before.ID)`.
- `ORDER BY created_at DESC, id DESC LIMIT f.Limit`.

탭 조건:

| 탭 | 조건 |
|---|---|
| `all` | `visibility = 'public'` |
| `received` | `EXISTS (SELECT 1 FROM rr_recognition_recipients rr WHERE rr.recognition_id = id AND rr.user_id = f.UserID)` |
| `sent` | `sender_id = f.UserID` |

받는 사람과 가치는 결과 ID로 `WHERE recognition_id = ANY($1)`를 한 번씩 읽어 채운다. 정렬은 `GetRecognition`과 같다(`user_id`, `value_id`).

검사:

- `Tab`이 세 값이 아니거나 `Limit`이 1~100 밖이면 오류다. 서버가 50으로 부른다(research R4).
- `received`·`sent`는 `UserID`가 필요하다.

## 커서 (API 경계)

- 문자열 `"<created_at>_<id>"`. `created_at`은 10진 정수, `id`는 26자 Mattermost ID.
- 서버만 만들고 해석한다. 형식·ID가 틀리면 `400 rr.request.invalid`.
- 마지막으로 **살펴본** 후보를 가리킨다. 걸러진 후보도 포함한다(research R4).

## 패널 항목 (저장하지 않음)

009 상태 응답(`recognitionStateResponse`)에 다음을 더한다.

| 필드 | 값 |
|---|---|
| `channel` | 공개 칭찬: `{id, name, display_name}`. 감사 메시지: `null` |
| `post_link` | 공개 칭찬: 카드 게시물 퍼머링크. 감사 메시지: 보는 사람 쪽 게시물(받는 사람 `private_card`, 보낸 사람 `sender_copy`)의 퍼머링크. 없으면 빈 문자열 |

## 웹앱 상태 (플러그인 리듀서)

| 키 | 값 | 바뀌는 때 |
|---|---|---|
| `panelTab` | `'all' \| 'received' \| 'sent' \| 'badges'`, 처음 `'all'` | `PANEL_TAB_SELECTED` → 그 탭. `RECEIVED_RHS_VIEW` → `'badges'` (research R8) |
| `recognitionRefresh` | 009 그대로 | `RECOGNITION_CHANGED` |

목록 항목·커서·불러오기 상태는 패널 컴포넌트의 지역 상태에 둔다. 패널을 닫으면 버린다(FR-018).
