# 플러그인 디자인 참조

이 플러그인의 웹 화면은 OKR.BEST 디자인 시스템을 따른다(constitution IX). 이 문서는 그 기준을 플러그인 화면에 적용하는 방법을 정한다. 값의 정본은 원본 `DESIGN.md`이고, 이 문서는 요약과 플러그인 고유 규칙만 둔다.

## 기준 판

| 항목 | 값 |
|---|---|
| 문서 | [okrbest/okrbest `DESIGN.md`](https://github.com/okrbest/okrbest/blob/9aa6b4e280d62a41203a84bc2d31afbb88c1bbfc/DESIGN.md) |
| 커밋 | `9aa6b4e280d62a41203a84bc2d31afbb88c1bbfc`(2026-11-09) |
| 맞춘 기능 | `specs/011-design-alignment/` |

아래 "DESIGN n.m"은 이 판의 절이다.

## 작업 순서

1. 화면을 만들거나 스타일을 고치기 전에 이 문서와 DESIGN의 해당 절을 읽는다.
2. 값은 아래 "쓰는 값"에서 고른다. 없는 값이 필요하면 새로 만들지 않는다. 가장 가까운 등록 공식을 쓰고 plan에 근거를 적는다. DESIGN에 단계를 더하는 일은 OKR.BEST 저장소의 절차(DESIGN 11장)다.
3. `cd webapp && npx jest src/styles`로 규칙 검사를 돌린다. `make test`도 같은 검사를 돈다. 위반은 `파일:줄 규칙 선언`으로 나온다.
4. 브라우저에서 계산된 값을 확인하고 verification.md에 적는다.

## 쓰는 값

| 종류 | 값 | DESIGN |
|---|---|---|
| 색 | 테마 변수만. 투명도는 `rgba(var(--x-rgb), a)`. `--link-color-rgb`는 쓰지 않는다(틴트는 `--button-bg-rgb`). 위험·성공 등은 `--semantic-color-*` 트리플 | 2.3, 2.4 |
| 글자 크기 | 12/16, 13/18~20, 15/22, 18/22+(줄 높이 24 허용), 22/30, 28 | 4.2 |
| 굵기 | 400 본문, 500~600 라벨, 700 제목·이름 | 4.3 |
| 한글 | 대문자 변환·자간 금지, 12px 미만 금지, 기울임 대신 흐린 색 | 4.4 |
| 간격 | 4·8·12·16·20·24·32. 예외 6·10·14는 등록된 쓰임새(탭 패딩, 메뉴 행)만 | 3.1 |
| 아이콘 | 14(글줄 안), 16(보조), 20(주요), 24(레일). 18 금지 | 3.2, 7 |
| 타깃 | 24(하한), 28(목록·헤더 안), 32(툴바). 인접 간격 8 이상 | 3.3, 9.1 |
| 모서리 | 2·4·6(목록 행)·8(버튼·메뉴)·12·16, 알약은 높이의 절반 | 2.5 |
| 테두리 | 1px, 불투명도 0.08·0.12·0.16 | 2.5 |
| 떠 있는 표면 | 테두리 없이 헤어라인 `0 0 0 1px rgba(var(--center-channel-color-rgb), 0.13)` + 드롭섀도, 불투명 배경 | 6.1 |
| 모션 | 배경 80ms linear, 레이아웃 160ms ease-out. transform·opacity만. 500ms 이하, 반복 장식 금지, 움직임 줄이기 존중 | 5 |
| 상태 | 호버 0.08, 선택 `--button-bg-rgb` 0.08(호버 0.12), 비활성 불투명도 0.38~0.5, 포커스 2px 링(`:focus-visible`) | 8 |
| 토큰 | `var(--okr-space-2, 8px)`처럼 늘 기준 값을 대체로 적는다. 토큰이 없는 Mattermost에서도 같은 값이 된다 | 3 |

## 플러그인 화면별 공식

| 화면 | 공식 | 파일 |
|---|---|---|
| 게시물 안 칭찬 카드 | 테두리 0.12, 모서리 8, 그림자 없음(떠 있지 않음). 제목 15/700, 칩 24 높이 알약, 함께 칭찬 28 알약 | `components/recognition_card/recognition_card.scss` |
| 오른쪽 패널(칭찬) | 필터 알약 탭(28, r14, 13/600), 구분선 행(패딩 16 20), 빈 화면 왼쪽 정렬 | `components/recognition_panel/recognition_panel.scss` |
| 팀 화면(칭찬 관리) | 알약 탭, 섹션 18/24, 떠 있는 목록은 6.1 중형 마감, 목록 행 15/22·패딩 6 16 | `components/recognition_admin/recognition_admin.scss` |
| 배지 화면(원본) | 화면 패딩 16, 제목 15/700, 행 테두리 0.12·r6·패딩 8 12, 이름 15/700, 설명 13/20, 보조 12/16·0.72, 이미지 링크만 호버 | `styles/okrbest_overrides.scss` |
| 프로필 팝오버 배지 목록(원본) | 제목 12/600, "더 보기" 24 타깃 r8 글리프 16, "배지 주기" 13/600/18 | `styles/okrbest_overrides.scss` |

## 원본 화면 덮어쓰기 층

원본 Badges의 배지 화면 파일(`components/rhs/`, `components/user_popover/`)은 원본 동기화를 위해 고치지 않는다. 대신 `webapp/src/styles/okrbest_overrides.scss`가 그 화면을 마감한다. 이 파일은 `components/recognition_panel/register.tsx`가 불러온다.

- 루트 선택자를 겹쳐 써서(`.AllBadgesRow.AllBadgesRow`, `#badgePlugin#badgePlugin`) 원본보다 특이도를 한 단계 높인다. 불러오는 순서와 무관하게 이기며 `!important`를 쓰지 않는다(DESIGN 10.2).
- 원본 동기화 때 아래 클래스·ID가 그대로인지 확인한다. 이름이 바뀌면 덮어쓰기가 조용히 빠진다.
  - 화면 루트: `.AllBadges`, `.UserBadges`, `.BadgeDetails`, `.badge-info`
  - 행: `.AllBadgesRow`, `.UserBadgesRow`, `.UserRow`
  - 행 안 요소: `.badge-icon`, `.user-badge-icon`, `.badge-name`, `.user-badge-name`, `.badge-user-username`, `.badge-description`, `.user-badge-description`, `.badge-type`, `.granted-by`, `.created-by`, `.user-badge-type`, `.user-badge-granted-by`, `.user-badge-granted-at`, `.badge-user-granted-by`, `.badge-user-granted-at`, `.badge-user-reason`, `.user-badge-set-status`, `.user-badge-remove`, `.badge-user-remove`
  - 팝오버: `#badgePlugin`, `#showMoreButton`, `#grantBadgeButton`, `.fa-plus-circle`
  - 제목 구조: `<div><b>`
- 원본 화면의 의미 구조(제목이 `<b>`, `href` 없는 링크, 이미지 `alt` 없음)는 스타일로 고칠 수 없다. 원본 파일을 고쳐야 하는 별도 작업이다.

## 규칙 검사

검사는 `webapp/src/styles/design_rules.ts`에 있다. `design_scan.test.ts`가 `webapp/src` 아래 모든 `.scss`에 이 검사를 돌린다. 자세한 계약은 `specs/011-design-alignment/contracts/style-rules.md`에 있다.

| 규칙 | 막는 것 |
|---|---|
| `no-hex`, `no-important` | hex 색, `!important` |
| `no-uppercase`, `no-letter-spacing` | 대문자 변환, 자간 |
| `font-size`, `line-height`, `font-weight` | 6단·등록 줄 높이·4단 굵기 밖 값 |
| `radius`, `spacing` | 등록 밖 모서리, 4의 배수가 아닌 여백 |
| `token-fallback` | OKR.BEST 토큰에 대체 값이 없거나 기준 값과 다름 |
| `theme-rgb` | 트리플이 아닌 테마 변수를 투명도 색에 씀 |
| `border-opacity`, `shadow-hairline` | 등록 밖 테두리 불투명도, 헤어라인 없는 그림자 |
| `transition` | 세부 속성까지 80·160ms·모션 토큰 밖 시간, 속성 `all` |

허용 값 중 쓰임새로만 판정할 수 있는 것은 그 줄 주석의 첫 단어로 표시한다. 표시 뒤에 이유를 쓸 수 있다.

```scss
font-size: 16px; // icon
border-radius: 14px; // pill: height 28
padding: 0 10px; // grid-exception: tab side padding (DESIGN.md 3.1)
```

- `icon`: 글리프 크기 14·16·20·24를 글자 크기·줄 높이에 쓸 때.
- `pill`: 높이의 절반인 모서리.
- `grid-exception`: DESIGN 3.1 예외표의 6·10·14px.

검사에서 빠지는 파일은 원본 배지 스타일 7개뿐이다. 목록은 `design_scan.test.ts` 안에 있다. 새 파일은 빠질 수 없다.

## 판 올리기

1. OKR.BEST `DESIGN.md`의 새 커밋과 바뀐 절을 확인한다.
2. 플러그인이 쓰는 값이 바뀌었으면 기능 하나로 진행한다(spec → plan → tasks). 단순 문구 갱신이면 단순 수정으로 한다.
3. 순서대로 고친다.
   - 이 문서의 "기준 판"과 "쓰는 값"
   - `design_rules.ts`의 기준 값과 그 테스트
   - 바뀐 화면의 스타일
4. `npx jest src/styles`와 브라우저 계산값으로 확인한다.

## 알려진 한계

- 다크 테마(Onyx 등)는 색이 테마 변수를 따른다. 032에서 Onyx를 쟀더니 호스트의 버튼색 조합(흰 글자와 버튼 바탕, 버튼색 글자와 화면 바탕)이 3.93~4.0:1로 4.5:1에 못 미쳤다. 플러그인이 정한 값에서 나온 미달은 없었다. OKR.BEST도 다크 정밀 설계 전이다(DESIGN 12.2).
- 플러그인 화면은 DESIGN 12.2에서 "플러그인 표면 보류"로 실측 공식이 없다. 가장 가까운 등록 공식(목록 행, 팝오버, 필터 알약, 메뉴 행)을 썼다.
- 접근성 하한(DESIGN 9장)을 어떻게 지키고 무엇을 쟀는지는 [접근성 점검](recognition/accessibility.md)에 있다. 포커스 테두리와 움직임 줄이기는 `webapp/src/a11y/styles.test.ts`가 지킨다.
