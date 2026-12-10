# Contract: 칭찬 상태 API와 웹소켓 이벤트

경로는 `/plugins/com.okrbest.badges/api/v1` 아래다. 인증은 기존 `extractUserMiddleWare`(호스트 세션의 `Mattermost-User-ID`)다. 오류 본문은 007의 형식(`{"id": "rr.…", "message": "…"}`, 메시지는 요청한 사람의 언어)이다.

## 공통: 칭찬을 찾을 수 있는가

다음 중 하나면 `404 rr.recognitions.not_found`로 답한다. 칭찬이 있는지도 드러내지 않는다(FR-005, SC-006).

- 칭찬이 없다.
- 공개 칭찬인데 `post_id`가 없거나 `post_missing_at`이 채워졌다.
- 공개 칭찬인데 요청한 사람이 칭찬의 `channel_id`에 `read_channel` 권한이 없다.
- 감사 메시지인데 요청한 사람이 보낸 사람도 받는 사람도 아니다.

## GET `/recognitions/{id}` — 카드 상태

`200`:

```json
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
  "badge": {"id": "…", "name": "위기 해결사", "image": "rescue", "image_type": "emoji"},
  "source_post_link": "/team/pl/…",
  "created_at": 1765350000000,
  "cosign_count": 3,
  "viewer": {
    "cosigned": false,
    "can_cosign": true,
    "editable_until": 0
  }
}
```

- `display_name`은 호스트 "이름 표시" 설정을 따른다(008 `displayName`).
- `values`는 지금 붙은 가치다. 사용 안 함이 된 가치도 포함한다(008 FR-020).
- `badge`는 칭찬에 배지가 없거나 배지가 지워졌으면 `null`.
- `source_post_link`는 원본이 없으면 빈 문자열.
- 감사 메시지는 `channel_id`·`post_id`가 빈 문자열이고 `cosign_count`는 0, `can_cosign`은 거짓이다.
- `viewer.can_cosign`: 공개 칭찬이고, 요청한 사람이 팀 활성 멤버이고, 게스트·봇·보낸 사람·받는 사람이 아니면 참(FR-006).
- `viewer.editable_until`: 요청한 사람이 보낸 사람이고 15분 안이면 `created_at + 900000`, 아니면 0(FR-009).

## POST `/recognitions/{id}/cosign` — 함께 칭찬

- 본문 없음. `200`은 GET과 같은 본문(바뀐 상태)이다.
- `403 rr.recognitions.cosign_not_allowed`: `can_cosign`이 거짓.
- 이미 동참했으면 아무것도 바꾸지 않고 `200`.
- 저장 뒤 함께 칭찬 DM을 맞추고(research R6) 이벤트를 보낸다.

## DELETE `/recognitions/{id}/cosign` — 동참 거두기

- `200`은 GET 본문. 동참하지 않았으면 아무것도 바꾸지 않고 `200`.
- 권한은 POST와 같다.

## DELETE `/recognitions/{id}` — 취소

- `204`: 취소했다(research R7). 일부 게시물을 지우지 못해도 `204`이고 서버 기록에 남긴다(FR-014).
- `403 rr.recognitions.not_sender`: 보낸 사람이 아니다.
- `409 rr.recognitions.edit_window_closed`: 15분이 지났다.

## 웹소켓 이벤트 `rr_recognition_changed`

- 웹앱에서 받는 이름: `custom_com.okrbest.badges_rr_recognition_changed`.
- 데이터: `{"recognition_id": "…"}`. 내용은 싣지 않는다.
- 보내는 때: 동참, 거두기, 수정 저장 뒤.
- 받는 사람: 공개 칭찬은 카드 채널(`ChannelId`), 감사 메시지는 보낸 사람과 받는 사람마다(`UserId`).
- 취소와 카드 삭제는 이벤트를 보내지 않는다. 호스트의 게시물 삭제 이벤트가 카드를 없앤다.

## 웹앱 클라이언트

`webapp/src/client/api.ts`에 다음을 더한다. 웹앱은 이 클라이언트로만 서버를 부른다(원칙 II).

- `getRecognition(id)`, `cosignRecognition(id)`, `uncosignRecognition(id)`, `cancelRecognition(id)`.
- 오류는 기존 `RecognitionApiError`로 던진다.
