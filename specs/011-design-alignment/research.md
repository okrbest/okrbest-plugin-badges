# Research: OKR.BEST 디자인 정렬

기준 문서: OKR.BEST `DESIGN.md` `9aa6b4e280d62a41203a84bc2d31afbb88c1bbfc`(2026-11-09). 아래에서 "DESIGN n.m"은 그 판의 절이다.

## R1 원본 배지 화면은 덮어쓰기 층으로 맞춘다

- **Decision**: `webapp/src/styles/okrbest_overrides.scss` 한 파일에 원본 배지 화면(`components/rhs/`)과 프로필 팝오버 배지 목록(`components/user_popover/`)의 마감 규칙을 모은다. 원본 `.scss`·`.tsx`는 고치지 않는다. 이 파일은 `components/recognition_panel/register.tsx`가 불러온다. 이 모듈은 배지 화면을 "배지" 탭에 넣는 플러그인 소유 등록 모듈이고 `webapp/src/index.tsx`가 처음부터 호출한다.
- **특이도**: 원본 선택자보다 한 단계 높게 쓴다. 클래스는 같은 클래스를 겹쳐 쓴다(`.AllBadgesRow.AllBadgesRow .granted-by` 0,3,0 > 원본 `.AllBadgesRow .granted-by` 0,2,0). ID는 같은 ID를 겹쳐 쓴다(`#badgePlugin#badgePlugin #showMoreButton` 3,0,0 > 원본 2,0,0). 불러오는 순서와 무관하게 이기고 `!important`를 쓰지 않는다(DESIGN 10.2).
- **Rationale**: 원본 동기화 때 원본 파일은 그대로 받을 수 있다. OKR.BEST가 upstream 파일 대신 `sass/okrbest/_overrides.scss`에서 마감하는 방식과 같다.
- **Alternatives**: 원본 `.scss` 직접 수정. 화면은 같지만 원본 동기화마다 충돌한다(010 research R8에서 피한 이유). 원본 `.tsx`에 클래스 추가. 마크업 변경이라 FR-014에 어긋난다.
- **위험**: 원본이 클래스 이름을 바꾸면 덮어쓰기가 조용히 빠진다. `spec-docs/design.md`에 동기화 때 확인할 선택자 목록을 적는다.

## R2 원본 화면의 제목은 `> div > b`로 고른다

- **Decision**: 배지 화면과 팝오버의 제목은 클래스 없이 `<div><b>제목</b></div>`다. 덮어쓰기는 `.AllBadges.AllBadges > div > b`처럼 화면 루트의 직계 `div`의 직계 `b`를 고른다. 행은 더 깊은 곳에 있어 걸리지 않는다. `b`를 `display: block`으로 두고 글자와 아래 여백을 준다.
- **Alternatives**: `:has()`로 부모 `div` 선택. 같은 결과지만 선택자가 길고 이점이 없다.

## R3 규칙 검사는 jest 테스트로 둔다

- **Decision**: 규칙 함수 `webapp/src/styles/design_rules.ts`(SCSS 글을 받아 위반 목록을 돌려줌)와 두 테스트를 둔다.
  - `design_rules.test.ts`: 규칙마다 위반·통과 예를 확인한다(SC-003).
  - `design_scan.test.ts`: `webapp/src` 아래 모든 `.scss`를 읽어 위반 0을 확인한다(SC-001). 고정 제외 목록(R4)을 쓴다.
- **Rationale**: `make test`가 이미 jest를 돌리므로 Makefile·CI·`package.json`(원본 소유)을 고치지 않고 모든 작업에서 저절로 돈다. 실패 메시지에 `파일:줄 규칙` 목록을 낸다.
- **Alternatives**: stylelint 도입. 새 의존성과 설정이 들고(원칙 III), 아이콘·알약·예외 표시 같은 DESIGN 고유 규칙은 어차피 사용자 규칙으로 써야 한다. OKR.BEST의 `check-layout-tokens.sh`를 가져오기. 길이 리터럴만 보고 다른 규칙이 없다.
- **파싱**: 블록 주석을 지우고, 줄 단위로 `속성:`에서 `;`까지를 선언 하나로 모은다(여러 줄 `box-shadow` 포함). 표시는 선언 첫 줄 끝의 `//` 주석에서 읽는다. 선택자 줄의 `#id`는 값이 아니므로 hex 규칙에 걸리지 않는다.

## R4 검사 제외는 원본 배지 스타일 7개 파일뿐이다

- **Decision**: `components/rhs/{all_badges,all_badges_row,badge_details,user_badge_row,user_badges,user_row}.scss`, `components/user_popover/badge_list.scss`. 제외 목록은 `design_scan.test.ts` 안의 상수이고, 목록의 파일이 실제로 있는지도 확인한다(없어지면 목록을 줄이게).
- **Rationale**: 원본 값은 덮어쓰기 층이 고치고, 덮어쓰기 층 자체는 검사 대상이다.

## R5 표시(마커)는 세 가지다

- `// icon`: 아이콘 글리프 크기(14·16·20·24px)의 `font-size`, 아이콘 줄 높이(DESIGN 3.2·7장).
- `// pill`: 알약 모서리(높이의 절반, 예: 28 → 14). DESIGN 2.5 "알약 형태는 높이의 절반".
- `// grid-exception`: DESIGN 3.1 예외 표의 6·10·14px 여백(탭 내부 패딩, 탭 좌우 패딩, 메뉴 행 상하 6 등). 5px는 레거시라 받지 않는다.
- **Rationale**: 허용 값이 쓰임새에 묶여 있어 값만 보고 판정할 수 없다. 표시는 작성자가 쓰임새를 밝히게 하고 리뷰에서 보인다.

## R6 배지 화면 값

DESIGN 4.2(6단), 4.3(굵기), 3.1(간격), 2.5(모서리·테두리), 6.6(스레드 목록 행·프로필 팝오버), 8장(상태)에서 고른다.

| 요소 | 값 | 근거 |
|---|---|---|
| 화면 바깥 여백 | 16 | 3.1 `--okr-space-4` 섹션 내부 |
| 화면 제목 | 15/22, 700, 아래 12 | 4.2 base, 4.3 제목 |
| 배지 행 | 패딩 8 12, 행 사이 8, 이미지↔글 12, 테두리 0.12, 모서리 6 | 3.1, 2.5 `--border-default`, `--okr-radius-ms` 목록 행 |
| 배지·사용자 이름 | 15/22, 700 | 6.6 스레드 목록 작성자 15/700 |
| 설명 | 13/20, 문단 여백 0 | 4.2 caption, 10.3 클램프 함정 처방 |
| 보조 정보 | 12/16, 투명도 0.72 | 4.2 micro, 4.4 극소 크기 금지 |
| 사유 | 12/16, 기울임 없음, 0.72 | 4.4 한글 장식 걷어냄(기울임은 한글 합성 사체) |
| 행 동작(지우기·상태로 쓰기·부여 취소) | 13/20, 600 | 4.2 caption, 4.3 라벨 |
| 호버 | 배경 0.08, 80ms linear, 움직임 줄이기 때 없음 | 8장 본문 영역 버튼, 5장 |

팝오버는 6.6 프로필 팝오버(캡션 12/16), 3.3 타깃 24, 7장 아이콘 16, 2.3 아이콘 불투명도 0.64·0.8을 쓴다.

## R7 칭찬 관리의 떠 있는 목록

- **Decision**: 채널 고르기 목록의 `border`를 지우고 6.1 중형 마감(`0 0 0 1px rgba(var(--center-channel-color-rgb), 0.13), 0 8px 24px rgba(0, 0, 0, 0.12)`)으로 바꾼다. 목록 행 글자 14px → 15/22(6.6 팝업 메뉴 본문).
- 칭찬 카드·패널·관리의 나머지는 이미 기준 값이다. 쓰임새 표시(R5)만 더하고 모양은 바꾸지 않는다.

## R8 토큰 대체 값

- **Decision**: `var(--okr-space-n, Npx)`처럼 OKR.BEST 길이 토큰에는 늘 기준 값을 대체로 적는다. 검사는 `--okr-space-1..7`, `--okr-radius-ms`, `--radius-*`의 대체 값이 기준표와 같은지도 본다.
- **Rationale**: 토큰이 없는 Mattermost에서도 같은 값이 되고(spec 엣지 케이스), 대체 값이 틀리면 두 호스트에서 모양이 갈린다.

## R9 기준을 지키는 문서

- **Decision**: `spec-docs/design.md`(플러그인 디자인 참조)를 새로 둔다. 고정한 판, 플러그인 화면에 쓰는 값·공식 요약과 DESIGN 절 링크, 덮어쓰기 층 규칙과 선택자 목록, 검사 규칙·표시법·실행 명령, 판 올리기 절차를 담는다.
- `spec-docs/workflow.md` "UI 작업", `CLAUDE.md`·`AGENTS.md` "UI 작업"에 참조 문서와 검사를 한 줄씩 더한다. constitution IX는 이미 `DESIGN.md`를 정본으로 정했으므로 바꾸지 않는다.
- **Alternatives**: `DESIGN.md` 사본을 저장소에 두기. 두 사본이 갈라진다. 고정한 판의 링크와 플러그인에 필요한 요약만 둔다.

## R10 확인 방법

- 단위: 규칙 테스트(규칙별 RED→GREEN), 저장소 스캔 테스트(위반 0).
- 브라우저: 로컬 12.2 서버에서 배지 탭 세 화면과 팝오버의 모든 보이는 글자 요소의 계산된 `font-size`를 모아 12px 미만 0개, 6단 밖 0개(SC-002), 팝오버 "더 보기" 호버 전후 계산된 배경색 비교(SC-004). 스크립트와 계정은 저장소 밖에 두고 끝나면 지운다.
- 원본 파일 diff 0줄: `git diff --stat master -- webapp/src/components/rhs webapp/src/components/user_popover`(SC-005).
