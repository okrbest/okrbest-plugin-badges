# 계약: 감사 타임 게시물과 개인 주간 요약 DM

문구 키는 `server/i18n/{ko,en}.json`에 함께 더한다. 서버 카탈로그는 `fmt.Sprintf` 형식이고 복수형이 없다. 그래서 인자는 위치 지정(`%[1]d`)으로 쓰고, 영어는 수에 따라 단어가 바뀌지 않는 문장으로 쓴다. 표의 문구는 기준이며, 구현 때 기존 카드 문구의 말투(해요체, 짧은 문장)에 맞춰 다듬을 수 있다. 다듬으면 이 표를 같이 고친다.

## 감사 타임 게시물(칭찬 채널, 서버 기본 언어, 봇)

| 단계 | 키(인자) | ko | en |
|---|---|---|---|
| 시작 | `badges.server.rr.thanks.start`(마감 `HH:MM`) | 🙌 주간 감사 타임이에요. 이번 주 고마웠던 동료에게 `/칭찬`(또는 `/kudos`)으로 칭찬을 보내 보세요. %[1]s에 이번 주 요약을 올릴게요. | 🙌 It's thanks time. Send recognition to a teammate who helped you this week with `/kudos`. The weekly summary comes at %[1]s. |
| 중간 | `badges.server.rr.thanks.progress`(참여 수, 칭찬 수, 마감) | 지금까지 감사 타임에 %[1]d명이 칭찬 %[2]d건을 나눴어요. %[3]s에 마감해요. | Thanks time so far: %[2]d recognitions, %[1]d people taking part. It ends at %[3]s. |
| 마감 | `badges.server.rr.thanks.close`(칭찬 수, 참여 수) | 이번 주 칭찬 요약: 칭찬 %[1]d건, 참여한 사람 %[2]d명 | This week in recognition: %[1]d recognitions, %[2]d people taking part |
| 마감 가치 | `badges.server.rr.thanks.close_values`(가치 목록) | 많이 나온 가치: %[1]s | Values mentioned most: %[1]s |

- 시각은 마감 시각 `HH:MM`(24시간제, 팀 시각)이다.
- 가치 줄은 가치가 있을 때만 다음 줄에 붙인다. 가치는 `, `로 잇는다.
- 사람 이름·순위는 넣지 않는다.
- 게시물은 서버 기본 언어 하나로 쓰이므로 한국어 문구에는 두 명령을 함께 적는다. 영어 문구는 `/kudos`만 적는다. 둘 다 같은 명령이다.

## 개인 주간 요약 DM(봇, 받는 사람 언어, 013 관문)

```text
지난주 받은 칭찬 3건이에요.
많이 받은 가치: 협업, 고객 중심

- @kim: 발표 준비를 도와줘서 고마워요
- @lee 외 2명: 장애 대응 정말 빨랐어요…
모든 칭찬은 칭찬 패널에서 볼 수 있어요.

이 알림은 설정 > 칭찬에서 끌 수 있어요.     ← 관문이 붙임(013)
```

| 키(인자) | ko | en |
|---|---|---|
| `badges.server.rr.summary.title`(수) | 지난주 받은 칭찬 %[1]d건이에요. | Recognitions you received last week: %[1]d |
| `badges.server.rr.summary.values`(가치 목록) | 많이 받은 가치: %[1]s | Values you were recognized for: %[1]s |
| `badges.server.rr.summary.item`(보낸 사람 이름, 본문) | - %[1]s: %[2]s | - %[1]s: %[2]s |
| `badges.server.rr.summary.item_with_others`(보낸 사람 이름, 함께한 수, 본문) | - %[1]s 외 %[2]d명: %[3]s | - %[1]s and %[2]d more: %[3]s |
| `badges.server.rr.summary.more`(남은 수) | 그 밖에 %[1]d건은 칭찬 패널에서 볼 수 있어요. | See %[1]d more in the recognition panel. |
| `badges.server.rr.summary.all` | 모든 칭찬은 칭찬 패널에서 볼 수 있어요. | See them all in the recognition panel. |
| `badges.server.rr.summary.unknown_sender` | 알 수 없는 사람 | someone |

- 최근 5건까지 보인다. 6건 이상이면 `more`, 5건 이하면 `all`을 붙인다.
- 본문은 첫 줄을 80자(룬)에서 자르고 `…`을 붙인다.
- 보낸 사람 이름은 `@username`이다. 계정을 읽을 수 없으면 `@` 없이 `unknown_sender` 문구를 쓴다. 그래서 항목 키는 `@`를 붙이지 않고 이름 전체를 받는다.
- 가치가 없으면 가치 줄을 뺀다.
