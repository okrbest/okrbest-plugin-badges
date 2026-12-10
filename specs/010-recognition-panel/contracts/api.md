# Contract: 칭찬 목록 API, 보기 판정 변경, 변경 이벤트 확장

경로는 `/plugins/com.okrbest.badges/api/v1` 아래다. 인증과 오류 본문은 009 [contracts/api.md](../../009-recognition-cards/contracts/api.md)와 같다.

## 보기 판정 변경 (009 공통 규칙 수정, FR-001~003)

009 "칭찬을 찾을 수 있는가"의 세 번째 줄을 다음으로 바꾼다.

- 변경 전: 공개 칭찬인데 요청한 사람이 칭찬의 `channel_id`에 `read_channel` 권한이 없다.
- 변경 후: 공개 칭찬인데 요청한 사람이 그 채널을 읽을 수 없다. "읽을 수 있다"는 다음 중 하나다(research R1).
  - 채널에 `read_channel` 권한이 있다.
  - 채널이 공개 채널이고, 컴플라이언스 모드가 꺼져 있고, 채널의 팀에 `read_public_channel` 권한이 있다.

`GET /recognitions/{id}`, `POST`·`DELETE /recognitions/{id}/cosign`, 아래 목록 API가 이 판정을 함께 쓴다. `DELETE /recognitions/{id}`(취소)는 보낸 사람만 하므로 결과가 바뀌지 않는다.

## GET `/recognitions` — 패널 목록

질의 인자:

| 인자 | 필수 | 값 |
|---|---|---|
| `team_id` | 예 | 지금 보고 있는 팀 |
| `tab` | 예 | `all`, `received`, `sent` |
| `cursor` | 아니오 | 앞 응답의 `next_cursor`. 없으면 처음부터 |

`200`:

```json
{
  "items": [
    {
      "id": "…",
      "visibility": "public",
      "team_id": "…",
      "channel_id": "…",
      "post_id": "…",
      "sender": {"id": "…", "username": "jihoon", "display_name": "지훈"},
      "recipients": [{"id": "…", "username": "minji", "display_name": "민지"}],
      "message": "배포 장애를 밤새 막아 줘서 고마워요",
      "values": [{"id": "…", "name": "주도성", "emoji": "fire"}],
      "badge": null,
      "source_post_link": "",
      "created_at": 1765350000000,
      "cosign_count": 3,
      "viewer": {"cosigned": false, "can_cosign": true, "editable_until": 0},
      "channel": {"id": "…", "name": "kudos", "display_name": "칭찬"},
      "post_link": "https://…/team/pl/…"
    }
  ],
  "next_cursor": "1765349000000_abcdefghijklmnopqrstuvwxyz"
}
```

- 항목의 앞부분은 009 `GET /recognitions/{id}` 본문과 같다. 같은 보는 사람의 같은 칭찬이면 값도 같다.
- `channel`: 감사 메시지는 `null`. 채널을 읽지 못하면 `name`·`display_name`이 빈 문자열이다.
- `post_link`: 공개 칭찬은 카드 게시물, 감사 메시지는 보는 사람 쪽 게시물(받는 사람의 감사 카드, 보낸 사람의 사본)이다. 없으면 빈 문자열이다(research R6).
- `viewer.editable_until`은 009와 같이 계산하지만 패널은 쓰지 않는다(FR-017).
- 순서는 `created_at` 내림차순, 같으면 `id` 내림차순이다.
- `items`는 최대 20개다. 0개이면서 `next_cursor`가 있을 수 있다(권한으로 걸러짐, research R4).
- `next_cursor`가 빈 문자열이면 더 없다.

탭별 대상:

| 탭 | 대상 |
|---|---|
| `all` | 그 팀의 공개 칭찬 중 요청한 사람이 볼 수 있는 것 |
| `received` | 요청한 사람이 받는 사람인 공개 칭찬과 감사 메시지 중 볼 수 있는 것 |
| `sent` | 요청한 사람이 보낸 공개 칭찬과 감사 메시지 중 볼 수 있는 것 |

모든 탭에서 숨긴 칭찬(`post_missing_at`)과 게시물이 없는 공개 칭찬은 빠진다.

오류:

| 상태 | `id` | 때 |
|---|---|---|
| `400` | `rr.request.invalid` | `team_id`가 ID가 아님, `tab`이 세 값이 아님, `cursor` 형식이 틀림 |
| `403` | `rr.forbidden` | 요청한 사람이 그 팀의 활성 멤버가 아님 |
| `500` | `rr.internal` | 저장소·호스트 오류 |

## 웹소켓 이벤트 `rr_recognition_changed` (009 확장)

009 "보내는 때"에 다음을 더한다(research R7). 이름, 데이터(`{"recognition_id": "…"}`), 받는 사람의 범위는 그대로다.

- 취소한 뒤(카드의 "취소", 15분 안의 기본 삭제).
- 15분 뒤 기본 삭제로 "게시물 없음"을 표시한 뒤(잠금을 얻은 경로와 얻지 못한 경로 모두).

이벤트를 받은 클라이언트가 상태를 다시 읽으면 `404 rr.recognitions.not_found`를 받는다.

## 웹앱 클라이언트

`webapp/src/client/api.ts`에 더한다.

- `listRecognitions(teamId, tab, cursor?) : Promise<RecognitionPage>`
- 형식 `RecognitionPanelItem`(= `RecognitionCardState` + `channel` + `post_link`)과 `RecognitionPage`(`items`, `next_cursor`)는 `webapp/src/types/recognition.ts`에 둔다.
- 오류는 기존 `RecognitionApiError`로 던진다.
