# Contract: 칭찬 카드(웹앱)

시각 기준은 OKR.BEST `DESIGN.md`다. 설계 근거와 검토는 `plan.md`의 "화면 설계" 절에 있다.

## 등록

- `registry.registerPostTypeComponent('custom_rr_recognition', RecognitionCard)`.
- `registry.registerWebSocketEventHandler('custom_com.okrbest.badges_rr_recognition_changed', handler)`. 핸들러는 플러그인 리듀서에 그 칭찬의 "갱신 번호"를 올린다. 화면에 있는 카드만 상태를 다시 읽는다.
- `webapp/src/types/mattermost-webapp/index.d.ts`에 `registerWebSocketEventHandler` 형식을 더한다.
- 코드 위치: `webapp/src/components/recognition_card/`.

## 상태와 표시

| 상태 | 표시 |
|---|---|
| 읽는 중(처음) | 게시물 `message`를 호스트 기본 글처럼 보인다. 빈 자리 깜빡임을 만들지 않는다 |
| 읽기 성공 | 카드 |
| 읽기 실패(404 포함) | 게시물 `message`를 그대로 보인다(FR-003) |
| 다시 읽는 중(이벤트) | 지금 카드를 유지하고 끝나면 바꾼다 |

## 카드 내용(위에서 아래)

1. 머리줄: `icon-star-outline`(16, 008 "칭찬하기"와 같은 글리프) + "지훈님이 민지님, 준호님을 칭찬했어요"(공개) / "지훈님이 감사 메시지를 보냈어요"(감사, 받는 사람이 볼 때) / "민지님, 준호님에게 감사 메시지를 보냈어요"(감사, 보낸 사람 사본).
2. 메시지: 사용자가 쓴 글. 줄바꿈 유지, 마크다운 해석 안 함(링크 자동 인식 안 함).
3. 칩 줄: 가치(이모지 + 이름)와 배지(배지 이미지 + 이름). 둘 다 없으면 줄이 없다.
4. 원본 줄: "원본 메시지 보기" 링크(원본이 있을 때). 같은 창에서 퍼머링크로 이동한다.
5. 아래줄: 왼쪽 함께 칭찬, 오른쪽 수정·취소(보낸 사람, 15분 안)와 보낸 시각.

## 함께 칭찬 (공개 칭찬만)

- `viewer.can_cosign`이 참: 토글 버튼. `aria-pressed`는 `viewer.cosigned`. 글은 "함께 칭찬 3"(수 0이면 "함께 칭찬"). 누르면 바로 눌린 모양과 수를 바꾸고(낙관적 갱신) 요청이 실패하면 되돌리고 카드 아래에 오류 한 줄을 보인다.
- 거짓: 버튼이 아닌 글 "함께 칭찬 3"(수 0이면 줄 없음). 누를 수 없는 버튼을 두지 않는다.
- 요청 중에는 같은 버튼의 두 번째 누름을 무시한다.

## 수정·취소 (보낸 사람, `editable_until` 전)

- "수정": `/kudos --edit <id>`를 008 `runCommand`로 실행한다. 다이얼로그는 서버가 연다.
- "취소": 카드 안에 확인 줄을 연다. "이 칭찬을 취소할까요? 카드와 알림, 배지가 모두 사라져요." + "칭찬 취소"(위험 동작) + "그대로 두기". 포커스는 "그대로 두기"로 간다. Esc는 "그대로 두기"와 같다.
- "칭찬 취소" 요청이 성공하면 아무것도 하지 않는다. 호스트의 게시물 삭제가 카드를 없앤다. 실패하면 확인 줄 안에 이유를 보인다(`409`면 "15분이 지나 취소할 수 없어요").
- `editable_until`에 타이머로 두 버튼과 확인 줄을 숨긴다.

## 문구 키 (`webapp/i18n/{ko,en}.json`, `rr.card.*`)

`rr.card.headline_public`, `rr.card.headline_private_received`, `rr.card.headline_private_sent`, `rr.card.source`, `rr.card.cosign`, `rr.card.cosign_count`, `rr.card.cosign_error`, `rr.card.edit`, `rr.card.cancel`, `rr.card.cancel_confirm`, `rr.card.cancel_do`, `rr.card.cancel_keep`, `rr.card.cancel_closed`, `rr.card.cancel_error`, `rr.card.badge_label`(스크린 리더용 "배지"), `rr.card.name`(이름 뒤 호칭: ko "{name}님", en "{name}").

## 접근성

- 카드는 `article`이고 `aria-label`은 머리줄 글이다.
- 모든 버튼은 `button` 요소, 타깃 높이 28 이상, 인접 간격 8 이상.
- 눌림 상태는 색만이 아니라 `aria-pressed`와 아이콘 채움으로도 구별한다.
- 포커스 링은 호스트 `a11y--focused` 규칙을 따른다.
- 이벤트로 수가 바뀔 때 화면 읽기 알림을 만들지 않는다(잦은 방해). 자기 동작의 결과는 버튼 상태가 알린다.
