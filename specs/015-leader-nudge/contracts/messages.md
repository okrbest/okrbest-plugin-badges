# 계약: 리더 독려 DM

문구 키는 `server/i18n/{ko,en}.json`에 함께 더한다. 서버 카탈로그는 `fmt.Sprintf` 형식이고 복수형이 없다. 인자는 위치 지정(`%[1]d`)으로 쓰고, 영어는 수에 따라 단어가 바뀌지 않는 문장으로 쓴다. 표의 문구는 기준이며 구현 때 기존 DM 말투에 맞춰 다듬을 수 있다. 다듬으면 이 표를 같이 고친다.

## DM(봇, 리더 언어, 013 관문)

```text
지난 30일 동안 칭찬을 받지 못한 팀원이 3명 있어요.
- @minji (개발1팀)
- @junho (개발2팀, 합류 12일)
- @sora (개발1팀)
이번 주에 이분들의 일을 살펴보고 `/칭찬`(또는 `/kudos`)으로 알아봐 주세요.

이 알림은 설정 > 칭찬에서 끌 수 있어요.     ← 관문이 붙임(013)
```

| 키(인자) | ko | en |
|---|---|---|
| `badges.server.rr.nudge.title`(인원) | 지난 30일 동안 칭찬을 받지 못한 팀원이 %[1]d명 있어요. | Teammates with no recognition in the last 30 days: %[1]d |
| `badges.server.rr.nudge.item`(이름, 부서) | - %[1]s (%[2]s) | - %[1]s (%[2]s) |
| `badges.server.rr.nudge.item_new`(이름, 부서, 합류 일수) | - %[1]s (%[2]s, 합류 %[3]d일) | - %[1]s (%[2]s, joined %[3]d days ago) |
| `badges.server.rr.nudge.more`(남은 인원) | 외 %[1]d명 | and %[1]d more |
| `badges.server.rr.nudge.closing` | 이번 주에 이분들의 일을 살펴보고 `/칭찬`(또는 `/kudos`)으로 알아봐 주세요. | Take a look at their work this week and recognize them with `/kudos`. |

- 마무리 문장의 명령 표기는 감사 타임 게시물(`badges.server.rr.thanks.start`)과 같이 한국어에서 `/칭찬`(또는 `/kudos`)로 쓴다.
- 이름은 `@username`이다. 부서는 그 사람의 주 부서 이름이다.
- 합류 일수는 `floor((지금 - 합류 시각) / 24h)`이고, 30일 미만이고 합류 시각이 있을 때만 `item_new`를 쓴다.
- 20명까지 보인다. 넘으면 `more` 줄을 붙인다. 첫 줄의 인원은 전체 인원이다.
- 정렬은 부서 이름, 그다음 사용자 이름 순이다.
- 받은 칭찬 수나 순위는 넣지 않는다.
