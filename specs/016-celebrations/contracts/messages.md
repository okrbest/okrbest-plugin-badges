# 계약: 축하 카드 문구

카드는 봇이 서버 언어(`p.serverT()`)로 올린다. 게시물 `Message`에 아래 문구 전체를 넣고, 웹앱 카드는 속성으로 같은 내용을 사용자 언어로 그린다. 사용자 이름은 `@username`이다(멘션 알림이 간다).

## 서버 문구 `server/i18n/{ko,en}.json`

| ID | ko | en |
|---|---|---|
| `badges.server.rr.celebrate.birthday_today` | 오늘은 @%[1]s 님의 생일이에요! 모두 함께 축하해 주세요. | Today is @%[1]s's birthday! Let's celebrate together. |
| `badges.server.rr.celebrate.birthday_ahead` | 이번 %[2]s은 @%[1]s 님의 생일이에요! 미리 축하해 주세요. | This %[2]s is @%[1]s's birthday! Let's celebrate early. |
| `badges.server.rr.celebrate.anniversary_today` | 오늘은 @%[1]s 님의 입사 %[2]d주년이에요! 함께해 줘서 고마워요. | Today marks @%[1]s's %[4]s work anniversary! Thanks for being with us. |
| `badges.server.rr.celebrate.anniversary_ahead` | 이번 %[3]s은 @%[1]s 님의 입사 %[2]d주년이에요! 함께해 줘서 고마워요. | This %[3]s marks @%[1]s's %[4]s work anniversary! Thanks for being with us. |
| `badges.server.rr.celebrate.saturday` | 토요일 | Saturday |
| `badges.server.rr.celebrate.sunday` | 일요일 | Sunday |

- 인자는 모든 기념일 문구에서 같다: `%[1]s` 사용자 이름, `%[2]d` 연차, `%[3]s` 요일 이름, `%[4]s` 영어 서수(`1st`, `2nd`, `3rd`, `11th`, `21st` …). 한국어는 `%[2]d`, 영어는 `%[4]s`를 쓴다. 서수 만들기는 서버 함수 하나로 하고 테스트한다.
- 생일 문구의 인자는 `%[1]s` 사용자 이름, `%[2]s` 요일 이름이다.
- 이모지는 웹앱 카드가 그린다(생일 🎂, 기념일 🎉). `Message`에는 넣지 않는다.

## 웹앱 카드 문구 `webapp/i18n/{ko,en}.json`

| 키 | ko | en |
|---|---|---|
| `rr.celebrate.card.birthday_today` | 오늘은 {name} 님의 생일이에요! | Today is {name}'s birthday! |
| `rr.celebrate.card.birthday_ahead` | 이번 {weekday}은 {name} 님의 생일이에요! | This {weekday} is {name}'s birthday! |
| `rr.celebrate.card.anniversary_today` | 오늘은 {name} 님의 입사 {years}주년이에요! | Today marks {name}'s {years, selectordinal, one {#st} two {#nd} few {#rd} other {#th}} work anniversary! |
| `rr.celebrate.card.anniversary_ahead` | 이번 {weekday}은 {name} 님의 입사 {years}주년이에요! | This {weekday} marks {name}'s {years, selectordinal, one {#st} two {#nd} few {#rd} other {#th}} work anniversary! |
| `rr.celebrate.card.birthday_sub` | 모두 함께 축하해 주세요. | Let's celebrate together. |
| `rr.celebrate.card.anniversary_sub` | 함께해 줘서 고마워요. | Thanks for being with us. |
| `rr.celebrate.card.cheer` | 축하하기 | Celebrate |
| `rr.celebrate.card.count` | {count, plural, other {#명이 축하했어요}} | {count, plural, one {# person celebrated} other {# people celebrated}} |

- 요일 이름은 `Intl.DateTimeFormat`으로 사용자 언어에 맞춰 만든다.
