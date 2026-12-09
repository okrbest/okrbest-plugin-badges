# Contract: 웹앱 진입점

새 화면은 없다. 호스트 메뉴 항목과 팝오버 버튼 양식을 그대로 따른다(원칙 IX, `DESIGN.md`). 문구는 `webapp/i18n/{ko,en}.json`의 `rr.send.*` 키다.

## 메시지 메뉴 "칭찬하기"

- 등록: `registerPostDropdownMenuAction(text, action, filter)`.
- 문구: `rr.send.post_menu` — ko "칭찬하기", en "Recognize".
- 보이는 조건(`filter(postId)`): 게시물이 있고, 시스템 메시지(`type`이 `system_`으로 시작)가 아니고, 임시 게시물이 아니며, 현재 사용자가 게스트가 아님. 자기 메시지에도 보인다(다이얼로그는 받는 사람이 빈 채로 열림).
- 동작: `/kudos --post <postId>`를 원본 게시물의 채널에서 실행한다.

## 프로필 팝오버 "칭찬하기"

- 등록: `registerPopoverUserActionsComponent(Component)`. 호스트가 `user`, `hide`를 넘긴다.
- 그리지 않는 경우: 대상이 현재 사용자 자신, 봇(`is_bot`), 게스트(`roles`에 `system_guest`), 현재 사용자가 게스트.
- 모양: 호스트 팝오버의 다른 동작 버튼과 같은 버튼 클래스(구현 때 호스트 `profile_popover`의 버튼 클래스를 읽어 맞춘다). 아이콘은 compass 아이콘 중 칭찬에 맞는 것(예: `hand-heart-outline` 계열, 없으면 `star-outline`), 아이콘 옆에 글자. 새 색·간격 리터럴을 만들지 않는다.
- 문구: `rr.send.profile_button` — ko "칭찬하기", en "Recognize". 접근 이름은 `rr.send.profile_button_label` — ko "{name}님 칭찬하기", en "Recognize {name}".
- 동작: `hide()` 뒤 `/kudos @<username>`를 현재 채널에서 실행한다.
- 키보드: 일반 `<button>`이므로 Tab으로 닿고 Enter·Space로 누른다. 팝오버가 닫히면 포커스는 호스트가 정한 곳으로 돌아간다.

## 상태

- 두 진입점 모두 누른 즉시 다이얼로그가 뜨거나, 서버가 임시 메시지로 이유를 알린다. 별도 로딩·오류 표시를 두지 않는다(명령 실행 결과가 그 역할).
- 모바일 앱은 두 진입점을 그리지 않는다. 모바일 경로는 명령과 한 줄 명령이다.
