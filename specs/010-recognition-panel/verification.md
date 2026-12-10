# Verification: 칭찬 패널

로컬 서버 주소·소켓·계정·DSN은 이 문서에 쓰지 않는다. 테스트 DB 환경 변수(`BADGES_TEST_POSTGRES_DSN`, `BADGES_TEST_REQUIRE_DB=true`)는 명령줄에만 둔다.

## 실행 방식

- 분류: 전체 결합 흐름의 implement 단계(spec·plan·tasks 커밋 `ff57cba`·`31fda4b`·`ee82753`).
- 격리: using-git-worktrees. 메인 체크아웃을 `master`로 돌리고 `.worktrees/010-recognition-panel`에 `010-recognition-panel`을 체크아웃했다. `.specify/feature.json`은 worktree에서 다시 만들었다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다(plan "Superpowers 실행 방식"). TDD는 test-driven-development를 따른다.
- 체크리스트: `checklists/requirements.md` 16/16 통과.

## T001 기준선

환경: Node 24.13.1(`nvm use`), `npm ci --ignore-scripts --legacy-peer-deps`, PostgreSQL 15 컨테이너 `badges-test-pg-010`, golangci-lint v2.15.0(Go bin 경로를 `PATH`에 더해 실행). 기준 커밋 `ee82753`.

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues. Go bin 경로 없이 실행하면 golangci-lint를 찾지 못해 2로 끝난다(환경 문제) |
| `make test`(DB 있음) | 0 | `server`·`server/i18n`·`server/sqlstore` ok. jest 18 suites, 97 tests 통과 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` |

## T002~T004 009 공개 채널 보기 판정 (FR-001~004)

- RED: `TestCanReadRecognitionChannel`(판정 표 8건)과 `TestPublicChannelOutsiderSeesAndCosigns`를 쓰고, 지금 동작(`read_channel`만)을 옮긴 `canReadRecognitionChannel`로 실행했다. `go test -race -run 'TestCanReadRecognitionChannel|TestPublicChannelOutsiderSeesAndCosigns' ./server/` → 실패 2건: 상태 API `expected: 200, actual: 404`, 표의 "team member outside a public channel" `expected: true, actual: false`. 009 결함 그대로다.
- GREEN: 호스트 `HasPermissionToReadChannel` 규칙으로 구현(`read_channel` → 공개 채널이고 컴플라이언스가 꺼졌으면 팀 `read_public_channel`). 같은 명령 통과, `go test -race ./server/...` 통과, golangci-lint 0 issues. 커밋 `4630072`.
- 기존 테스트: 기대를 바꾼 009 테스트는 없다. 009 테스트의 `rrOutsider`는 다른 팀 사람이라 404가 여전히 맞다. `TestCardViewerFromHost`에는 그 사람의 팀 공개 채널 권한이 거짓이라는 mock만 더했다. 테스트 헬퍼 `readAccess`는 팀 공개 채널 권한을 거짓으로 기본 설정한다.
- 범위 밖으로 둔 것: 008 메시지 메뉴의 원본 메시지 읽기 검사(`recognition_send.go`의 `read_channel`)는 칭찬을 보는 판정이 아니라 보내는 사람의 원본 접근 검사이므로 바꾸지 않았다(FR-026).
- T004: `specs/009-recognition-cards/verification.md` T029의 상태 API 행 아래에 정정 행을 더했다(원래 행 유지). 커밋 `284a0aa`.

## T005~T018 구현 기록

태스크마다 실패 테스트를 먼저 보고(RED) 구현했다. 커밋 전에 서버는 `go test -race ./server/...`(테스트 DB 환경 변수는 명령줄)와 golangci-lint, 웹앱은 jest·`tsc --noEmit`·eslint를 실행했다.

| 태스크 | RED | 결과 | 커밋 |
|---|---|---|---|
| T005 저장소 목록 | 빈 결과를 돌려주는 자리 메서드로 실제 PostgreSQL 테스트 5건 실패 | 통과 | `89c9f88` |
| T006 묶음 조립 | 자리 구현으로 커서·거르기·상한 테스트 실패 | 통과 | `e9e16f9` |
| T007 목록 API | 경로가 없어 404(기대 400·200) | 통과, lint 0 | `1b6356b` |
| T008 탭 상태 | 탭 테스트 4건 실패 | 7/7 | `1a95fc2` |
| T009 클라이언트 | `listRecognitions` 없음 3건 실패 | 9/9 | `9ea0217` |
| T010 카드 항목 모양 | `variant`·`context` 2건 실패 | 기존 채널 카드 마크업 그대로, 28/28 | `ab1c9fc` |
| T011 패널 뼈대·등록 | 모듈 없음 | 탭·키보드·칭찬하기·등록 9건 통과 | `e60d2de` |
| T012 전체 탭 권한 표 | T006·T007 확인용이라 첫 실행부터 통과. 거르기를 끄는 변형으로 실패를 확인하고 되돌림 | 공개 채널 멤버·비멤버·비공개 채널 비멤버·게스트·다른 팀, 감사 메시지 제외 | `07f7e55` |
| T013 목록 | 모듈 없음 | 첫 묶음·자리 표시·더 보기·자동 읽기·늦은 응답 버림 6건 | `4ea74f7` |
| T014 항목 | 모듈 없음 | 맥락 줄·연도·링크 이동·함께 칭찬 실패 줄·수정 취소 없음 9건 | `cefe8fa` |
| T015 받은·보낸 탭 | 감사 메시지 `post_link`가 빈 문자열 | 나간 비공개 채널 제외, 제3자 제외, `channel: null`, 받는 사람·보낸 사람 사본 링크 | `ff4df04` |
| T016 감사 메시지 항목 | T013·T014 테스트가 이미 다룸(새 코드 없음) | — | — |
| T017 빈 화면·오류 | 6건 실패 | 탭별 빈 화면, 빈 묶음 이어 읽기, 처음·다음 묶음 실패와 다시 시도 | `a13e10c` |
| T018 배지 탭 | T011 연결로 첫 실행부터 통과. 배지 분기를 끄는 변형으로 2건 실패를 확인하고 되돌림 | 팝오버 경로(`setRHSView`) → 배지 탭, 토글 → 전체, 배지 탭 → 배지 목록 | `5cdbc11` |

- 원본 소유 폴더: `git diff --stat master -- webapp/src/components/rhs webapp/src/components/user_popover` 출력 없음(바뀌지 않음).
- `webapp/src/index.tsx`: RHS 등록·채널 헤더 버튼·앱바 등록을 `components/recognition_panel/register.tsx`로 옮기고 호출 한 줄을 남겼다. 쓰지 않게 된 import를 지웠다.
- 판단 기록(원장): 탭 키보드는 수동 활성화(화살표는 포커스만 옮김), `rr.panel.*` 키는 T011에서 한 번에 추가, "칭찬하기"의 `/kudos` 실행은 연결 컴포넌트 단위 테스트 대신 T025 브라우저 확인으로 검증한다.
| T019 취소·숨김 이벤트 | 취소·15분 안 삭제·15분 뒤 삭제(잠금 얻음·못 얻음)·감사 메시지 취소 테스트 5건이 이벤트 없음으로 실패 | 공개는 카드 채널, 감사 메시지는 보낸 사람·받는 사람에게 한 번. 다른 게시물 삭제는 이벤트 없음. 009 `TestCancelRecognition`의 "이벤트 없음" 기대를 R7에 따라 "한 번"으로 바꿨다 | 아래 커밋 |
| T020 항목 따라가기 | 다시 읽기·404 빼기·다른 오류 유지·늦은 응답·목록에서 빼기 5건 실패 | 채널·링크를 유지한 채 상태 교체, 404면 목록에서 빠짐, 동참 뒤 늦은 응답은 버림 | 아래 커밋 |

## T022 품질 게이트

기준 커밋 `1f5600e`. 기준선(T001)과 같은 환경·방식으로 실행했다.

| 명령 | 종료 코드 | 결과 | 기준선 대비 |
|---|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 | 같음 |
| `make check-style`(Go bin 경로 포함) | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues | 같음 |
| `make test`(DB 있음) | 0 | `server`·`server/i18n`·`server/sqlstore` ok, `--- FAIL` 0건. jest 24 suites, 147 tests 통과 | jest 18→24 suites, 97→147 tests. 새 실패 0 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` | 같음 |

quickstart:

- 1절 저장소: `go test -race -count=1 -run 'RecognitionPage' ./server/sqlstore/...`(DB 있음) → 5건 통과(탭별 조건, 숨김 규칙, 커서, 받는 사람·가치, 잘못된 필터).
- 2절 서버 규칙: `make test`의 서버 부분으로 확인. 판정 표(컴플라이언스 모드·게스트 포함), 전체 탭 권한 표(T012), 받은·보낸 탭과 감사 메시지(T015), 거르기 상한(T006), 커서·탭 오류 400(T007), 이벤트 범위(T019). 009 기대 변경은 두 가지(공개 채널 비멤버 판정 T002, 취소 뒤 이벤트 T019)이고 둘 다 명세에 따른 것이다.
- 3절 웹앱: `make check-style`(lint·check-types)와 jest로 확인. 리듀서, 등록 토글, 목록, 항목, 탭 키보드, i18n 키 일치.
- 4절: 위 표.

## T023 독립 코드 리뷰

- 방식: requesting-code-review. 새 문맥의 리뷰 서브에이전트(opus)에 `e0451a5..4ac36d6` diff, spec·plan·research·contracts·tasks, 원장의 판단 기록을 주고 페이지 경계·권한 누출·성능·웹앱 경쟁 상태·접근성·이벤트 범위를 따로 보게 했다. 리뷰어는 `go test ./server/...`와 jest를 직접 실행했다.
- 결론: Critical 없음, "With fixes". 서버의 커서·거르기·보기 판정은 누출 없이 맞다고 판단했다.
- 효과 기준으로 다시 매긴 뒤 고친 것(각각 실패 테스트 먼저):
  - Important: 빈 묶음 자동 이어 읽기에 한도가 없어 읽을 수 없는 칭찬이 많은 팀에서 요청이 끝없이 이어질 수 있음 → 아무것도 가져오지 못한 자동 읽기는 연속 3번에서 멈추고 "더 보기"로 넘긴다. 테스트 `stops reading empty pages by itself after three…`.
  - Important: 같은 커서를 두 번 읽을 수 있는 경쟁(렌더 시점 상태로 막음) → 동기 `inFlight` 참조. 테스트 `reads a cursor once even when two automatic reads start together`.
  - Minor→Important(효과: 탭을 바꿀 때마다 항목당 불필요한 재요청 최대 20개): 세션 동안 쌓인 변경 카운터 때문에 마운트 때 다시 읽음 → 목록에 들어온 뒤의 변경에만 반응. 테스트 `does not read again on mount…`.
  - Minor→Important(효과: 키보드 사용자가 위치를 잃음): "더 보기" 뒤 포커스가 `<body>`로 떨어질 수 있음 → 새 항목에 컨트롤이 없으면 "더 보기"에 남고, 읽는 동안 `disabled` 대신 `aria-disabled`를 써 포커스를 지킨다. 테스트 `keeps focus on the more button…`, `shows loading with an ellipsis`.
- 미룬 것(Minor): 항목당 `GetConfig`·`GetBadge`·`GetChannel` 반복 호출 캐시(T025에서 SC-005를 재고 기준을 넘으면 고친다), 동참 직후 404를 놓치는 경우(동참이 404를 받아 오류 줄을 보임), 핸들러의 커서 이중 해석.
- 리뷰어가 판단을 미룬 항목에 대한 결정:
  - 공개 채널 비멤버는 "전체" 탭 항목의 변경 이벤트를 받지 않는다(이벤트 범위는 카드 채널, FR-019가 범위를 넓히지 않음). 패널을 다시 열면 맞춰진다. 알려진 한계로 HANDOFF(T027)에 적는다.
  - 취소 뒤 009 카드가 잠시 게시물 글로 돌아가는 것은 R7·T019 판단대로 둔다.
  - 나머지(원본 메시지 링크 권한, 보관 채널, 하위 경로 설치, 팀이 없는 화면, 탭 수동 활성화, `/kudos` 연결)는 기존 결정·T025 브라우저 확인으로 둔다.

## T024 web-design-guidelines 검토

- 방식: 프로젝트 사본의 web-design-guidelines(`references/command.md`, 고정 커밋)로 `webapp/src/components/recognition_panel/`, `recognition_card/card_view.tsx`·`recognition_card.scss`, `utils/emoji.tsx`·`utils/badge_image.tsx`를 읽고 규칙별로 확인했다.
- 고친 것: 불러오는 중 문구에 말줄임표(`불러오는 중…`/`Loading…`), 칭찬하기 버튼 호버 상태, 탭·칭찬하기 `touch-action: manipulation`, 불러오는 중 버튼의 포커스 유지(T023과 같은 수정).
- 통과: 장식 아이콘 `aria-hidden`, 링크는 `<a href>`(보조 키 클릭은 브라우저 동작), `:focus-visible` 링, `prefers-reduced-motion`, `transition: all` 없음, 날짜·시각은 `Intl`, 긴 채널 이름 말줄임(`min-width: 0`), 빈 화면·오류에 다음 행동, 오류는 `role="alert"`.
- 해당 없음·판단: 탭 상태의 URL 반영(RHS 플러그인 패널이라 호스트 URL을 쓰지 않음), 50개 넘는 목록 가상화("더 보기"로 20개씩 늘고 패널을 닫으면 버림, 지금은 두지 않음), 빈 화면 제목의 `h3`(호스트 RHS 머리가 제목을 가짐).
- 기존 문제(010에서 바꾸지 않음): `utils/badge_image.tsx`의 `<img>`에 `alt`가 없다. 칩에서는 뒤따르는 `sr-only` "배지" 글과 이름이 뜻을 전한다. 원본 소유 공통 컴포넌트라 별도 작업으로 남긴다.
- 브라우저 확인은 T025에서 따로 기록한다.

## T025 로컬 서버 종단 확인 (quickstart 5절)

- 방식: HEAD `422f62a`를 `make deploy`(pluginctl, local mode 소켓)로 로컬 12.2 서버에 올렸다. 시험 팀 두 개(가·나)와 계정 다섯(보낸 사람, 받는 사람, 관찰자 = 칭찬 채널 비멤버, 영어 계정, 시스템 관리자)을 local mode API로 만들었다. 칭찬은 대화상자 API로 넣었다(칭찬 채널 공개 200개, 비공개 채널 4개, 감사 메시지 2개, 나 팀 1개). 확인 스크립트와 계정 정보는 저장소 밖 임시 폴더에 두었다. 브라우저는 Playwright 헤드리스 Chromium으로 계정마다 따로 띄웠다. 주소·비밀번호는 기록하지 않는다.
- 멈춤 조건(plan R1): 관찰자가 들어가지 않은 공개 채널의 칭찬이 "전체"에 보였다. 걸리지 않았다.

| 항목 | 결과 | 근거 |
|---|---|---|
| 1. 앱바 아이콘으로 열기·닫기, 이름 "칭찬", "전체" 탭 (US1 AC1, US4 AC5) | 통과 | 같은 버튼으로 다시 닫힘 |
| 2. 공개 채널 비멤버 (SC-001) | 통과 | 관찰자 "전체"에 칭찬 채널 항목, 함께 칭찬 성공, 채널 링크로 원래 카드 게시물이 열림 |
| 3. 게스트 (SC-001) | 미검증 | 로컬 서버에 게스트 라이선스가 없다. 서버 권한 표 테스트(`TestRecognitionPanelAllTabPermissions`)로만 확인 |
| 4. 감사 메시지 (SC-003) | 통과 | 받는 사람 받은 칭찬 96개 중 감사 메시지 2개(채널 없음, 자기 카드 링크). 보낸 사람 보낸 칭찬의 링크는 보낸 사람 사본. 제3자는 어느 탭에도 없음 |
| 5. 끝까지 내리기 (SC-004) | 통과 | 공개 199개(200개 중 하나 취소)를 스크롤만으로 끝까지, 중복·빠짐 없음. API 커서도 5쪽(20개씩) 중복 없음, 최신순 |
| 5. 첫 묶음 응답 시간 (SC-005, 2초 이내) | 통과 | 보이는 항목 199개 상태에서 첫 묶음 5회 322·324·333·349·360ms |
| 6. 패널 항목 함께 칭찬 (SC-006) | 통과 | 카드 함께 칭찬 수 1, 받는 사람에게 봇 DM "…님이 함께 칭찬했어요" 도착 |
| 7. 열린 패널 갱신 (SC-007, 3초 이내) | 통과 | 다른 계정의 함께 칭찬 60ms, 수정 64ms, 취소(항목 사라짐) 57ms. API 응답 뒤부터 잰 시간 |
| 8. 배지 탭·팝오버 (SC-008, US4 AC4) | 통과 | 배지 탭에 배지 화면. 프로필 팝오버의 배지를 누르면 패널이 "배지" 탭으로 열리고 그 배지가 보임. 앱바로 닫았다 열면 "전체" |
| 9. 한국어·영어 문구 (SC-009) | 통과 | 영어 계정: All, Received, Sent, Badges, Recognize |
| 10. 키보드 (SC-010) | 통과 | 화살표로 탭 이동, Enter로 선택, 포커스 링 solid 2px, Tab으로 탭 목록을 나가 칭찬하기로 이동. 빈 받은 칭찬 탭(칭찬하기 없음), 빈 보낸 칭찬 탭과 머리의 칭찬하기가 칭찬 대화상자를 엶 |
| 10. 어두운 테마 대비 | 미검증 | 밝은 테마만 봤다. 색은 호스트 테마 변수만 쓴다(T024) |
| 11. 팀 전환 (US1 AC10) | 통과(호스트 동작 포함) | 호스트가 팀이 바뀌면 RHS를 닫는다(`webapp/channels/src/components/sidebar_right/sidebar_right.tsx`의 "close when changing products or teams"). 나 팀에서 다시 열면 나 팀 칭찬 1개만 보임. 열린 채 팀 id가 바뀌면 다시 읽는 동작은 `recognition_list.test.tsx`가 확인 |
| 좁은 폭 | 통과 | 380px에서 패널 가로 넘침 0px |
| 12. 모바일 앱 | 미검증 | 확인 환경이 없다. 모바일 코드는 바꾸지 않았다 |

- 알려진 한계(설계대로): 칭찬 채널 비멤버의 열린 패널은 그 채널 항목의 함께 칭찬 변경을 바로 받지 않는다. 변경 이벤트가 채널 범위로 나가기 때문이다. 4초 동안 변화 없음을 확인했다. 패널을 다시 열거나 탭을 바꾸면 반영된다. HANDOFF에 적는다(T027).
- 스크립트 문제(제품 결함 아님): 처음 실행에서 두 항목이 실패했다. DM 확인은 조건이 뒤집혀 있었고, 봇이 보낸 게시물 중 누른 뒤 쓰이거나 고쳐진 것을 찾도록 고쳤다. 팀 전환은 호스트가 패널을 닫는다는 점을 반영해 다시 열고 확인하도록 고쳤다. 두 항목만 다시 실행해 통과했다.
- 정리: 시험 팀 두 개와 계정 다섯을 영구 삭제했고 조회 결과 없음을 확인했다. 배지 유형은 편집 대화상자의 삭제로 지웠다(그 유형의 배지도 함께 지워짐). 임시 폴더의 계정 정보 파일도 지웠다. 플러그인 테이블의 칭찬 행은 지운 팀을 가리킨 채 로컬 DB에 남는다. 삭제 API가 없고 로컬 DB에 직접 SQL을 쓰지 않았다.

## T026 수렴 점검 (speckit-converge)

- 방식: spec(FR-001~026, US1~US5 수용 기준, SC-001~011)·plan·tasks(T001~T025)를 지금 코드와 맞춰 봤다. 읽기만 했다. `.specify/extensions.yml`에 converge 훅은 없다.
- 결과: ✅ 수렴. 남은 일이 없어 tasks.md에 Convergence 단계를 더하지 않았다.
- 판단: US1 AC10(팀을 바꾸면 그 팀으로 다시 채움)은 호스트가 팀이 바뀔 때 RHS를 닫으므로 다시 열 때 충족된다. 열린 채 팀 id가 바뀌는 경우의 다시 읽기는 코드에 있고 테스트가 확인한다(FR-013, FR-018). 호스트를 바꾸지 않는 한 패널을 연 채로 둘 수 없다.
- 최신 품질 게이트(HEAD `412cd92`, T023·T024 수정 뒤): `go vet` 0, `make check-style` 0(golangci-lint 0 issues), `make test`(DB 있음) 0(`server`·`server/sqlstore` 같은 입력의 캐시 통과, `server/i18n` 실행 통과, jest 24 suites, 152 tests), `make dist` 0. 기준선 대비 새 실패 0.

| 성공 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 공개 채널 비멤버 보기·함께 칭찬, 게스트 제외 | 통과(게스트는 자동 검사만) | `TestCanReadRecognitionChannel`, `TestPublicChannelOutsiderSeesAndCosigns`, `TestRecognitionPanelAllTabPermissions`. T025 관찰자 확인. 게스트 브라우저 확인은 미검증 |
| SC-002 권한 표 | 통과 | `TestRecognitionPanelAllTabPermissions`, `TestRecognitionPanelReceivedAndSent`(나간 비공개 채널, 숨김, 게시물 없음, 다른 팀 403 포함) |
| SC-003 감사 메시지 제3자 0건 | 통과 | `TestRecognitionPanelReceivedAndSent`, T025 제3자 확인 |
| SC-004 끝까지 내리기 | 통과 | `TestRecognitionPanelAPIPage`(같은 시각 경계 포함), `recognition_list.test.tsx`, T025 199/199 |
| SC-005 첫 묶음 2초 이내 | 통과 | T025 322~360ms |
| SC-006 함께 칭찬 결과 | 통과 | `panel_item.test.tsx`, T025 카드 수·봇 DM |
| SC-007 3초 안에 반영 | 통과 | `TestCancelThankYouMessageTellsThoseInvolved` 등 이벤트 테스트, T025 57~64ms. 칭찬 채널 비멤버는 US5 AC4대로 다시 열 때 반영 |
| SC-008 배지 화면 | 통과 | `register.test.tsx`, `panel.test.tsx`, T025 배지 탭·팝오버 배지. 채널 헤더 버튼은 등록 테스트로만 확인했고 브라우저에서는 앱바 아이콘으로 확인했다 |
| SC-009 언어 | 통과 | i18n 키 일치 테스트(T021), T025 영어 계정 |
| SC-010 키보드 | 통과(밝은 테마) | `panel_tabs.test.tsx`, `recognition_list.test.tsx` 포커스 테스트, T025 키보드. 어두운 테마 대비는 미검증 |
| SC-011 기존 자동 검사 | 통과 | 위 최신 품질 게이트 |

## T028 브랜치 마무리

- finishing-a-development-branch: 사용자가 "push하고 PR"을 골랐다. `010-recognition-panel`을 push하고 master 대상 PR #13을 만들었다. 기준 master `e0451a5`, 그 위 선형 커밋.
- 남은 일: 사용자 승인 뒤 rebase merge, 그 뒤 테스트 컨테이너 `badges-test-pg-010`와 worktree 정리. 끝나면 T028을 완료로 표시한다.
