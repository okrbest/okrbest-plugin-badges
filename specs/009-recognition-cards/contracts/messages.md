# Contract: 게시물·DM 문구

008 계약(`specs/008-recognition-send/contracts/messages.md`)에 더하거나 바꾸는 것만 적는다. 예시는 한국어다.

## 공개 칭찬 카드 게시물

- 008 게시물에서 `Type`만 `custom_rr_recognition`으로 바뀐다. `message`, `props`, 보낸 사람 명의는 그대로다.
- 배지를 붙였으면 `message` 끝에 한 줄을 더한다: `🏅 배지: :rescue: 위기 해결사` (`badges.server.rr.post.badge`, 서버 기본 언어). 모바일 대체 문구에도 배지가 보이게 하기 위해서다.
- 수정하면 같은 규칙으로 `message`를 다시 만든다.

## 감사 카드 DM과 보낸 사람 사본

- 받는 사람 DM: 008 감사 DM과 같은 글(받는 사람의 언어)이고 `Type`이 `custom_rr_recognition`, `props`에 `from_plugin`, `rr_recognition_id`가 있다.
- 보낸 사람 사본(보낸 사람의 언어, 봇 DM):

```text
민지님, 준호님에게 감사 메시지를 보냈어요(받는 사람에게만 보여요)
> 배포 장애를 밤새 막아 줘서 고마워요
:fire: 주도성
↪ 원본 메시지: <퍼머링크>
```

  - 키 `badges.server.rr.dm.private_copy`. 받는 사람은 표시 이름, `@` 없음(멘션 알림을 만들지 않는다).
- 008의 보낸 사람 확인 임시 메시지는 그대로 보낸다.

## 함께 칭찬 DM (받는 사람의 언어, 봇)

| 동참자 수 | 문구 | 키 |
|---|---|---|
| 1 | "지훈님이 함께 칭찬했어요: <카드 퍼머링크>" | `badges.server.rr.dm.cosign_one` |
| 2 이상 | "지훈님 외 {n}명이 함께 칭찬했어요: <카드 퍼머링크>" | `badges.server.rr.dm.cosign_many` |

- "지훈님"은 가장 최근 동참자다(research R6). `{n}`은 그 밖의 동참자 수다.
- 받는 사람마다 하나이고, 이후에는 고쳐 쓴다(FR-007). 동참자가 0이 되면 지운다.

## 배지 구독 채널 알림

- 기존 `notifyGrant`의 채널 게시물과 같은 첨부·문구(`badges.server.notify.channel.*`, 서버 기본 언어)를 받는 사람마다 만든다. 받는 사람 DM(`badges.server.notify.grant_dm.*`)은 만들지 않는다(FR-019).
- 만든 게시물은 `badge_notice`로 기록한다.

## 바뀌지 않는 것

- 공개 칭찬의 받는 사람 알림 DM, 원본 스레드 답글: 형식·문구 그대로(일반 게시물). 각각 `notice_dm`, `reply`로 기록만 더한다.
- 수정은 이 둘을 고치지 않는다(FR-012).
