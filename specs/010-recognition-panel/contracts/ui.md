# Contract: 칭찬 패널(웹앱)

시각 값은 [plan.md](../plan.md) "화면 설계"를 따른다.

## 등록 (`webapp/src/index.tsx`)

- `registerRightHandSidebarComponent(RecognitionPanel, intl('rr.panel.title'))`. 기존 `RHS` 대신 패널을 등록한다. 등록은 하나다.
- `setShowRHSAction`은 지금처럼 `showRHSPlugin`을 저장한다. 팝오버는 그대로 이 패널을 연다.
- `toggleRHS`: `selectPanelTab('all')`을 보낸 뒤 `toggleRHSPlugin`을 보낸다. `setRHSView`는 부르지 않는다.
- 채널 헤더 버튼: 아이콘은 `ChannelHeaderButton` 그대로, 이름 `rr.panel.title`, 설명 `rr.panel.open`.
- 앱바: 아이콘 `public/app-bar-icon.png` 그대로, 설명 `rr.panel.open`.

## 탭 (`panelTab`, research R8)

| 탭 | 문구 키 | 내용 |
|---|---|---|
| 전체 | `rr.panel.tab_all` | 목록 `tab=all` |
| 받은 칭찬 | `rr.panel.tab_received` | 목록 `tab=received` |
| 보낸 칭찬 | `rr.panel.tab_sent` | 목록 `tab=sent` |
| 배지 | `rr.panel.tab_badges` | 기존 `components/rhs`의 `RHS`를 그대로 렌더링 |

- 탭을 누르면 `selectPanelTab(tab)`. "배지"는 `setRHSView(RHS_STATE_ALL)`을 보낸다(리듀서가 탭을 `badges`로 바꾼다).
- 이미 고른 탭을 다시 눌러도 다시 읽지 않는다.
- `RECEIVED_RHS_VIEW`가 오면 탭이 `badges`가 된다(팝오버·배지 화면 안의 이동).

## 머리줄

- 탭 목록과 "칭찬하기" 버튼(`rr.panel.compose`)이 한 줄에 있다. 버튼은 지금 채널에서 `/kudos`를 실행한다(빈 다이얼로그).
- "배지" 탭에서도 머리줄은 그대로 보인다.

## 목록 (전체·받은 칭찬·보낸 칭찬)

상태:

| 상태 | 표시 |
|---|---|
| 처음 읽는 중 | 자리 표시 세 줄(움직임 없음), `aria-busy="true"` |
| 항목 있음 | 항목 목록 + 끝의 "더 보기"(`next_cursor`가 있을 때) |
| 비었음 (`items` 0, `next_cursor` 없음) | 탭별 빈 화면 |
| 처음 읽기 실패 | 이유 + "다시 시도" |
| 다음 묶음 읽는 중 | "더 보기" 자리에 "불러오는 중"(`rr.panel.loading`), 버튼 비활성 |
| 다음 묶음 실패 | 이미 보인 항목 유지, 끝에 이유 + "다시 시도" |

다시 읽는 때: 패널이 열릴 때(마운트), 탭이 바뀔 때, 팀이 바뀔 때. 이전 요청의 늦은 응답은 버린다.

"더 보기"(`rr.panel.more`): 화면에 들어오면 스스로 다음 묶음을 읽는다. 누르면 같은 동작이다. `items`가 0이고 `next_cursor`가 있으면 곧바로 다음 묶음을 읽는다. 아무것도 가져오지 못한 자동 읽기가 연속 3번이면 멈추고 "더 보기"만 남긴다. 읽는 동안 "더 보기"는 `aria-disabled`이고 포커스를 잃지 않는다.

빈 화면:

| 탭 | 제목 키 | 설명 키 | 버튼 |
|---|---|---|---|
| 전체 | `rr.panel.empty_all` "아직 칭찬이 없어요" | `rr.panel.empty_all_hint` "동료의 좋은 일을 처음으로 칭찬해 보세요." | "칭찬하기" |
| 받은 칭찬 | `rr.panel.empty_received` "아직 받은 칭찬이 없어요" | `rr.panel.empty_received_hint` "동료가 칭찬하면 여기에 모여요." | 없음 |
| 보낸 칭찬 | `rr.panel.empty_sent` "아직 보낸 칭찬이 없어요" | `rr.panel.empty_sent_hint` "고마운 동료가 있다면 칭찬을 보내 보세요." | "칭찬하기" |

오류 문구: `rr.panel.load_failed` "칭찬을 불러오지 못했어요." 다음에 서버가 준 이유(`message`, 있으면)를 붙이고, 버튼 `rr.panel.retry` "다시 시도"를 둔다. `role="alert"`.

## 항목

- `CardView`를 `variant="item"`으로 쓴다(테두리 없음, 구분선으로 나눔).
- 머리줄 위 맥락 줄(`context` 속성):
  - 공개 칭찬: 채널 링크 `~display_name`(없으면 `rr.panel.unknown_channel`), `post_link`로 이동.
  - 감사 메시지: `rr.panel.thank_you` "감사 메시지" 링크(`post_link`가 없으면 링크 아닌 글).
  - 오른쪽에 날짜와 시각 `<time>`. 올해면 "12월 9일 21:14", 다른 해면 "2025년 12월 9일 21:14"(`Intl` 형식, 보는 사람의 언어).
- 링크 이동은 호스트 퍼머링크 경로(`post_link`)를 웹앱 안에서 연다(`navigateTo`로 사이트 경로만 넘김).
- 공개 칭찬: 아래줄에 009 `CosignButton`. 감사 메시지: 없음.
- 수정·취소 버튼은 없다(`onEdit`·`onCancel`을 넘기지 않음).
- 아래줄의 시각은 `variant="item"`에서 숨긴다(맥락 줄에 있음).
- 항목은 `getRecognitionRefresh(id)`가 바뀌면 `getRecognition(id)`를 다시 읽는다. 성공하면 `channel`·`post_link`를 유지하고 나머지를 바꾼다. `404`면 목록에서 뺀다. 다른 오류는 그대로 둔다.
- 함께 칭찬 오류는 009와 같이 항목 아래 `role="alert"` 줄이다.

## 문구 키 (`webapp/i18n/{ko,en}.json`, `rr.panel.*`)

`title`, `open`, `tabs_label`, `tab_all`, `tab_received`, `tab_sent`, `tab_badges`, `compose`, `more`, `loading`, `load_failed`, `retry`, `empty_all`, `empty_all_hint`, `empty_received`, `empty_received_hint`, `empty_sent`, `empty_sent_hint`, `thank_you`, `unknown_channel`, `list_label`. ko·en 키 일치 테스트에 포함한다.

## 접근성

- 탭은 `role="tablist"`(`aria-label`=`rr.panel.tabs_label`)와 `role="tab"`(`aria-selected`, `aria-controls`)이다. 왼쪽·오른쪽 화살표로 탭 사이를 옮기고, Home·End로 처음·끝으로 간다. 고른 탭만 `tabIndex=0`이다.
- 목록은 `role="tabpanel"` 안의 `<ul aria-label=…>`이고 항목은 `<li>` 안의 `<article>`이다(`CardView`).
- 탭이 바뀌면 포커스는 탭에 남는다. 다시 읽은 목록은 포커스를 빼앗지 않는다.
- "더 보기"를 눌러 새 항목이 오면 포커스는 새로 온 첫 항목의 첫 링크로 옮긴다. 자동으로 읽었을 때는 옮기지 않는다.
- 모든 링크·버튼에 `:focus-visible` 2px 링(009와 같음).
- 자리 표시와 빈 화면의 아이콘은 `aria-hidden`.
