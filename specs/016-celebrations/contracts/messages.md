# 계약: 축하 카드 문구

카드는 봇이 서버 언어(`p.serverT()`)로 올린다. 게시물 `Message`에 아래 문구 전체를 넣고, 웹앱 카드는 속성으로 같은 내용을 사용자 언어로 그린다. 사용자 이름은 `@username`이다(멘션 알림이 간다).

## 서버 문구 `server/i18n/{ko,en}.json`

| ID | ko | en |
|---|---|---|
| `badges.server.rr.celebrate.birthday_today` | 오늘은 @%[1]s 님의 생일이에요! 모두 함께 축하해 주세요. | Today is @%[1]s's birthday! Let's celebrate together. |
| `badges.server.rr.celebrate.birthday_ahead` | 이번 %[2]s은 @%[1]s 님의 생일이에요! 미리 축하해 주세요. | This %[2]s is @%[1]s's birthday! Let's celebrate early. |
| `badges.server.rr.celebrate.anniversary_today` | 오늘은 @%[1]s 님의 입사 %[2]s주년이에요! 함께해 줘서 고마워요. | Today marks @%[1]s's %[2]s work anniversary! Thanks for being with us. |
| `badges.server.rr.celebrate.anniversary_ahead` | 이번 %[3]s은 @%[1]s 님의 입사 %[2]s주년이에요! 함께해 줘서 고마워요. | This %[3]s marks @%[1]s's %[2]s work anniversary! Thanks for being with us. |
| `badges.server.rr.celebrate.saturday` | 토요일 | Saturday |
| `badges.server.rr.celebrate.sunday` | 일요일 | Sunday |
| `badges.server.rr.celebrate.years_style` | plain | ordinal |

- 기념일 문구의 인자: `%[1]s` 사용자 이름, `%[2]s` 연차 표기, `%[3]s` 요일 이름. 서버 카탈로그 검사가 언어마다 같은 인자·순서를 요구하므로 연차는 표기 하나로 넘긴다.
- 연차 표기는 `years_style`이 정한다. `plain`이면 숫자(`3`), `ordinal`이면 영어 서수(`1st`, `2nd`, `3rd`, `11th`, `21st` …). 지원하지 않는 언어는 영어 카탈로그로 대체된다. 서수 만들기는 서버 함수 하나로 하고 테스트한다.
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
