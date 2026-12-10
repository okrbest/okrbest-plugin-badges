# Contract: 스타일 규칙 검사

`webapp/src/styles/design_rules.ts`의 `checkScss(source: string, file: string): Violation[]`.

```ts
type Violation = {file: string; line: number; rule: RuleName; text: string};
```

- `line`은 선언이 시작한 줄(1부터).
- `text`는 선언 원문(앞뒤 공백 제거).
- 실패 메시지는 `파일:줄 규칙 선언` 한 줄씩이다.

## 선언 읽기

- 블록 주석 `/* */`는 지운다. 줄 주석 `//`는 표시로만 읽는다.
- `이름: 값`으로 시작하는 줄부터 `;`가 나올 때까지를 선언 하나로 본다.
  - 이름은 `-`와 영소문자로 된 CSS 속성이다.
  - SCSS 변수 `$x:`, 중첩 선택자, `@media`·`@include` 줄은 선언이 아니다.
- 마지막 선언에 `;`가 없으면 `}`에서 끝낸다.
- 표시는 선언 첫 줄 `//` 주석의 첫 단어다. `icon`, `pill`, `grid-exception`이 있다. 표시 뒤에 이유를 이어 쓸 수 있다(`// grid-exception: 메뉴 행`).

## 규칙

| 규칙 이름 | 대상 속성 | 위반 |
|---|---|---|
| `no-hex` | 모든 값 | `#` 뒤 hex 3~8자리 |
| `no-important` | 모든 값 | `!important` |
| `no-uppercase` | `text-transform` | `uppercase` |
| `no-letter-spacing` | `letter-spacing` | `0`·`normal` 밖 값 |
| `font-size` | `font-size` | 아래 "글자 크기" 참고 |
| `font-weight` | `font-weight` | 400·500·600·700·`inherit` 밖 값 |
| `line-height` | `line-height` | 아래 "줄 높이" 참고 |
| `radius` | `border-radius`, `border-*-radius` | 아래 "모서리" 참고 |
| `spacing` | `margin*`, `padding*`, `gap`, `row-gap`, `column-gap` | 아래 "간격" 참고 |
| `token-fallback` | 모든 값 | 아래 "토큰 대체 값" 참고 |
| `theme-rgb` | 모든 값 | 아래 "테마 색" 참고 |
| `border-opacity` | `border*`, `outline*` | `rgba(var(--center-channel-color-rgb), x)`의 x가 0.08·0.12·0.16 밖 |
| `shadow-hairline` | `box-shadow` | `none`·`inherit`이 아닌데 `0 0 0 1px rgba(var(--center-channel-color-rgb), 0.13)`이 없음 |
| `transition` | `transition*`, `animation*` | 아래 "전환" 참고 |

### 글자 크기

- 통과하는 값:
  - 12·13·15·18·22·28px
  - `inherit`
  - `// icon` 표시가 있을 때 14·16·20·24px
- 그 밖의 값은 모두 위반이다(`em`, `rem`, `%` 포함).

### 줄 높이

- 통과하는 값:
  - 16·18·20·22·24·28·30px(24는 18px subtitle의 행간 비율 1.25 이상, DESIGN 4.2)
  - 단위 없는 수
  - `normal`, `inherit`
  - `// icon` 표시가 있을 때 14·16·20·24px

### 모서리

- 값을 공백으로 나눠 낱낱이 본다. 통과하는 낱값:
  - 0, 2·4·6·8·12·16px
  - 50%, 9999px
  - `var(--radius-xs|s|m|l|xl|full …)`, `var(--okr-radius-ms …)`
- `// pill` 표시가 있으면 어떤 px 값도 통과한다.

### 간격

- 값의 px 수를 낱낱이 절댓값으로 본다. 통과하는 수:
  - 0, 1, 2
  - 4의 배수
  - `// grid-exception` 표시가 있을 때 6·10·14
- 그 밖의 수(3, 5, 7, …)는 표시가 있어도 위반이다.
- `var(--okr-space-n, …)`는 대체 값을 `token-fallback` 규칙이 본다.
- `auto`, `%`, `calc()` 안의 값은 보지 않는다.

### 토큰 대체 값

| 토큰 | 대체 값 |
|---|---|
| `--okr-space-1` … `--okr-space-7` | 4·8·12·16·20·24·32px |
| `--okr-radius-ms` | 6px |
| `--radius-xs` · `s` · `m` · `l` · `xl` | 2·4·8·12·16px |
| `--okr-anim-fast` · `--okr-anim-base` | 80ms · 160ms |

- 대체 값이 있으면 이 표와 같아야 한다.
- `--okr-*` 토큰은 대체 값이 반드시 있어야 한다(FR-013).

### 테마 색

`rgb(var(--x)…)`와 `rgba(var(--x)…)`에서 `--x`는 다음 중 하나여야 한다.

- `-rgb`로 끝나는 이름. 단 `--link-color-rgb`는 제외한다(DESIGN 2.3 함정).
- `--semantic-color-`로 시작하는 이름(전 테마 공유 트리플).

### 전환

- 시간 값은 80ms, 160ms, `var(--okr-anim-fast …)`, `var(--okr-anim-base …)`만 쓴다.
- `transition: none`은 통과한다.
- 속성 이름 `all`은 위반이다.
- `transition`·`animation`과 그 세부 속성(`-property`, `-duration`, `-delay`, `-timing-function` 등)을 모두 본다.

### 읽기

- `//` 주석은 문자열과 괄호 밖에서만 주석이다. `url(//cdn/…)`과 `url(http://…)`은 값이다.
- 문자열 안의 `;`는 선언을 끝내지 않는다. 한 줄에 쓴 `@include x;`, `$v: …;` 뒤의 선언도 읽는다.
- 다른 `var()`의 대체 값 안에 든 `var(--okr-…)`도 `token-fallback`이 본다.
- 헤어라인과 대체 값은 쉼표 뒤 공백을 맞춘 뒤 비교한다.

## 검사 대상

- `webapp/src` 아래 모든 `.scss`. `design_scan.test.ts`가 읽는다.
- 제외 목록(research R4) 7개 파일은 검사하지 않는다.
- 제외 목록의 파일이 하나라도 없으면 테스트가 실패한다. 없어진 파일은 목록에서 지운다.
