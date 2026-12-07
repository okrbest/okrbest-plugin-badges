# Verification: 칭찬 기반

로컬 서버 주소·소켓·계정·DSN은 기록하지 않는다. 명령은 worktree `.worktrees/007-recognition-foundation`의 저장소 루트에서 실행했다.

## 실행 방식

- 분류: 전체 결합 흐름(새 데이터·API·화면).
- 격리: using-git-worktrees. 메인 체크아웃은 `master`, 구현은 `.worktrees/007-recognition-foundation`(브랜치 `007-recognition-foundation`).
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다(plan 프로젝트 검토). 서브에이전트 구현 위임은 쓰지 않는다.
- TDD: test-driven-development. 태스크별 RED 결과를 아래에 적는다.
- 리뷰: 마지막에 requesting-code-review로 독립 리뷰 서브에이전트를 쓴다(T025).
- UI 스킬: frontend-design(plan 단계), web-design-guidelines(T024). Cursor용 UI 스킬은 사용자 결정으로 설치하지 않았다.

## T001 기준선 (2026-12-07, 커밋 `b0fe41d`)

환경: Go 1.26.10 toolchain, Node 24.13.1, golangci-lint 2.15.0, PostgreSQL 15 컨테이너(`BADGES_TEST_REQUIRE_DB=true`).

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues |
| `make test` | 0 | Go `--- PASS` 61, `--- SKIP` 0. jest 2 suites, 3 tests 통과 |
| `make dist` | 0 | 배포판 생성 |

## 태스크별 TDD 기록

| 태스크 | RED(구현 전) | GREEN |
|---|---|---|
| T002 | `go test ./server/sqlstore/ -run TestRecognitionMigration`: `relation "rr_team_settings" does not exist`, down 파일 없음 | `go test ./server/sqlstore/` 통과 |
| T003 | `go test ./server/ -run 'TestRecognition\|TestWriteRecognition'`: 컴파일 실패(`recognitionAccessFor`, `writeRecognitionError`, `recognitionError` 없음) | `go test ./server/...` 통과. 카탈로그 테스트(키 일치·코드 키)도 통과 |
| T004 | 형식·클라이언트만 더함(동작 테스트 없음, tasks 기준) | `npm run check-types` 통과, 변경 파일 eslint 통과 |
| T005 | `npx jest src/components/recognition_admin`: `Cannot find module './admin_view'` | 7 tests 통과, `check-types` 통과, eslint 오류 0(기존 `src/index.tsx` 경고 4개는 그대로) |
| T006·T007 | `go test ./server/sqlstore/ -run TestTeamSettings`: 컴파일 실패(`GetTeamRecognitionSettings`, `TeamRecognitionSettings` 없음) | `go test ./server/...` 통과, golangci-lint 0 issues |
| T008·T009 | `go test ./server/ -run Settings`: 7개 실패(라우트 없음, 404 본문) | 7개 통과, `go test ./server/...` 통과, `go vet`·gofmt·golangci-lint 0 issues |
| T010 | `npx jest src/components/recognition_admin/settings_tab`: `Cannot find module './settings_tab'` | 11개 통과(전체 jest 21개), `check-types`·eslint 통과, `npm run build` 성공(기존 번들 크기 경고 3개) |
| T011·T012 | `go test ./server/sqlstore/`: 컴파일 실패(`CompanyValue`, `AddCompanyValue`, `ListCompanyValues` 없음) | 7개 새 테스트 포함 `go test ./server/...` 통과(동시 추가 2건 중 1건만 한도 오류), `go vet`·golangci-lint 0 issues |
| T013·T014 | `go test ./server/ -run Value`: 9개 실패(라우트 없음) | 9개 통과, `go test ./server/...` 통과, `go vet`·golangci-lint 0 issues |
| T015 | `npx jest …/examples …/value_order`: `Cannot find module` 2건 | 5개 통과(전체 jest 23개), eslint·`check-types` 통과 |
| T016 | `npx jest …/values_tab`: `Cannot find module './values_tab'` | 8개 통과(전체 jest 34개), eslint·`check-types` 통과, `npm run build` 성공. 추가·편집 버튼은 T017에서 모달에 연결 |
| T017 | `npx jest …/value_modal`: `Cannot find module './value_modal'` | 9개 통과(전체 jest 43개), eslint·`check-types` 통과, `npm run build` 성공 |
| T018 | 표 테스트 첫 실행에서 35칸 모두 통과(핸들러 수정 없음). 변이 확인: `include_inactive` 관리자 검사를 지우면 "member: read all values"가 실패함을 확인 후 원복 | `go test ./server/...` 통과, golangci-lint 0 issues |
| T019 | `npx jest src/components/recognition_admin`: 구성원 테스트 2개 실패(버튼·개수·예시가 보임) | 45개 통과, eslint·`check-types` 통과, `npm run build` 성공. 설정 탭 안내는 T010에서 이미 구현, 콤보박스 미노출 단언을 더함. 구성원은 `include_inactive=false`로 부름 |
| T021 | 검사 테스트(새 동작 없음). 변이 확인: en에서 `rr.values.edit`를 지우면 2개 실패, 원복 후 통과 | 3개 통과(키 집합 일치, 코드에서 쓰는 키 존재, en 자리표시자 ⊆ ko). 서버 카탈로그 테스트는 `go test ./server/i18n` 통과 |

## 전체 품질 게이트 (T022, quickstart 4, SC-007)

| 검사 | 기준선(T001) | 현재 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 0 |
| `make check-style` | 0, golangci 0 issues | 0, golangci 0 issues, eslint 오류 0 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | 0, Go PASS 61·SKIP 0, jest 2 suites 3 tests | 0, Go PASS 93·SKIP 0, jest 9 suites 48 tests |
| `make dist` | 0 | 0, `dist/com.okrbest.badges-0.3.0.tar.gz` |
| `node .specify/scripts/check-workflow-wiring.mjs` | — | 0, "Workflow wiring OK" |

새 실패 0개. 웹앱 빌드의 번들 크기 경고 3개는 기준선과 같다.

## UI 검토 (T024)

- 스킬: `web-design-guidelines`(프로젝트 사본 `.claude/skills/web-design-guidelines`, 규칙 스냅샷 `references/command.md`). 코드 정적 검토다. 브라우저 확인은 T023에서 따로 기록한다.
- 범위: `webapp/src/components/recognition_admin/`의 `admin_view.tsx`·`settings_tab.tsx`·`combobox.tsx`·`values_tab.tsx`·`value_modal.tsx`·`icons.tsx`·`recognition_admin.scss`, 공통 `components/utils/emoji.tsx`, 호스트 `btn` 클래스·react-bootstrap `Modal`.
- 고침:
  - 콤보박스: `name`, 빈 결과 항목 `role=option aria-disabled`, 채널 식별자 `translate="no"`, 목록 `overscroll-behavior: contain`.
  - 설정 탭·가치 모달: 서버 필드 오류 뒤 그 칸으로 포커스 이동. 모달 입력에 `name`, 이름 칸 `autoComplete=off`.
  - 가치 탭: 안내 문구(건너뛴 예시·실패)를 `role=status`로 알림. 개수에 `tabular-nums`.
- 고치지 않음(이유):
  - 변경 없을 때 [저장] 비활성: UI 계약(contracts/ui.md 설정 탭)이 정한 동작.
  - en 문구의 곧은 따옴표·문장형 대소문자: 호스트 Mattermost 문구 관례.
  - 모달 이름 칸 `autoFocus`: UI 계약이 정한 동작(열면 이름 칸 포커스).
- 미룸: 저장하지 않은 변경 경고(`beforeunload`)와 탭 전환 시 설정 초안 유지. 현재는 탭을 바꾸면 저장하지 않은 설정이 사라진다. 계약 범위 밖이라 후속 개선으로 남긴다.
- 재검사: eslint 0, `check-types` 0, jest 48개 통과.

## 독립 코드 리뷰 (T025)

- 스킬: `requesting-code-review`(일반 서브에이전트, 이 세션 기록 없이 diff·명세만 받음), `receiving-code-review`. 범위 `b8605f0..8cbf54f`. 리뷰어는 `go test ./server/ ./server/i18n/`와 jest 48개를 돌렸고 DB가 필요한 저장소 테스트는 돌리지 않았다.
- 판정: "With fixes". Critical 0, Important 2, Minor 10.
- 고침:
  - I1 "저장했어요" 글자가 밝은 테마에서 4.5:1 미만(`--online-indicator`): 글자는 흐린 본문색, 초록은 아이콘에만.
  - I2 콤보박스 강조 항목이 목록 밖으로 나감, 저장된 시간대가 첫 100개 밖에 있어 강조되지 않음: 강조 항목을 `scrollIntoView`, 선택한 시간대를 목록 맨 앞에. 회귀 테스트 추가(RED → GREEN).
  - M1 모달에 포커스 링·둥글기 8 적용(모달은 `.RecognitionAdmin` 밖에 그려짐).
  - M2 사용 안 함 행: 글자에 불투명도 0.5 대신 흐린 색(대비 유지), 이모지만 흐리게. `contracts/ui.md` 갱신.
  - M3 예시 추가 중 실패 문구가 건너뛴 이름 안내에 덮이던 문제: 둘 다 보임.
  - M4 관리 화면 설정 응답 순서 경합: 마지막 요청만 반영.
  - M5 무효 채널 이름이 구성원에게 드러남: 관리자가 아니면 이름을 비움. 서버 회귀 테스트 추가(RED → GREEN), `contracts/api.md` 갱신.
  - M6 `time/tzdata`를 넣어 호스트 이미지의 zoneinfo에 기대지 않음.
  - M8 en 건너뜀 문구를 복수에도 맞게 "Skipped {names}: already in the list."
  - M9 가치 탭 로딩에 `aria-busy`.
- 고치지 않음: M7 이름 칸 `maxLength`가 UTF-16 단위라 서버(글자 수)보다 엄격함(안전한 쪽), M10 빈 PATCH가 갱신 시각만 바꿈(영향 없음).
- 재검사: `go test ./server/...` 통과, golangci-lint 0 issues, eslint 0, `check-types` 0, jest 49개 통과, `npm run build` 성공.

## `/칭찬` 한글 트리거 확인 (T020, quickstart 6, FR-022, SC-008)

- 방법: 기능 브랜치(`8cbf54f`)에서 임시 브랜치 `spike/hangul-trigger`를 scratch worktree로 만들었다(커밋·푸시 없음). `server/plugin.go`에 `칭찬`·`kudos` 등록, `server/command.go`에 고정 응답("spike ok: …")을 넣고 `make dist` 후 `pluginctl deploy`로 로컬 12.2 서버에 올렸다.
- 서버: 플러그인이 `active`. 등록이 거부되면 `OnActivate`가 실패하므로 서버가 한글 트리거 `칭찬` 등록을 받아들였다.
- 웹(사용자 확인): `/칭` 입력 시 자동완성에 `칭찬` 표시 — 통과. `/칭찬` 실행 응답 — 통과. `/kudos` 실행 응답 — 통과.
- 모바일: 미검증(확인 환경 없음).
- 정리: scratch worktree와 `spike/hangul-trigger` 삭제. 기능 브랜치 빌드(`8cb4506`)를 다시 올려 `active` 확인. `git diff master... -- server/command.go server/plugin.go`에 `칭찬`·`kudos` 0건.
- **결론: 008은 `/칭찬`과 `/kudos`를 함께 등록한다.** 모바일 동작은 008 확인 항목으로 넘긴다.

## 로컬 12.2 서버 확인 (T023, quickstart 5)

- 0(스파이크 정리): 최종 빌드를 다시 올린 뒤 `/칭` 자동완성에 `칭찬`이 나오지 않음 — 사용자 확인 통과.
- 결함 1(사용자 스크린샷): 관리 화면이 왼쪽 좁은 열(약 120px)에 눌려 보임.
  - 분류: 국소 버그 수정(UI 계약의 "본문 최대 폭 720, 가운데"와 다름, 설계 변경 없음).
  - 원인: 호스트 `team_controller.tsx`가 needs-team 플러그인 경로를 `#root` 그리드에 그리면서 `css={{gridArea: 'center'}}` prop으로 자리를 알려 주는데, 화면 최상위 `<main>`이 이를 쓰지 않아 그리드 자동 배치로 `min-content` 열에 들어갔다.
  - 고침: `.RecognitionAdmin`에 `grid-area: center; min-width: 0`. 다시 빌드·배포해 `active` 확인. 브라우저 재확인 대기.
  - 자동 테스트로 잡지 못한 이유: jest 정적 렌더는 호스트 그리드와 CSS 배치를 재현하지 않는다. 브라우저 확인으로만 검증한다.
- 결함 1 재확인(사용자 스크린샷): 화면이 가운데에 최대 폭 720으로 보임 — 통과. 같은 화면에서 채널·시간대 저장, "마지막 변경: 어드민 · 12월 7일 오후 02:50", "저장했어요" 표시 확인.
- 결함 2(사용자 보고): 관리 화면에서 채널로 돌아갈 수 없음.
  - 원인: 호스트가 이 경로에서 채널 화면(채널 목록 포함)을 플러그인 화면으로 바꾸는데, UI 계약에 돌아가는 길이 없었다.
  - 고침: 제목 위에 "채널로 돌아가기" 링크(`<a href="/<팀 이름>">`, 일반 클릭은 호스트 라우터로 이동, 수정키 클릭은 브라우저에 맡김). `contracts/ui.md` 갱신. 테스트 추가(RED 2개 → jest 50개 통과), eslint·`check-types` 통과. 다시 빌드·배포해 `active` 확인. 브라우저 재확인 대기.
- 결함 2 재확인(사용자): "채널로 돌아가기"로 채널 화면에 돌아감 — 통과.
- 결함 3(브라우저 자동 확인): 시간대 칸에 `UTC`를 입력하면 모든 항목이 맞아(표시가 모두 `(UTC±hh:mm)`) 이미 고른 시간대가 맨 위에 남아, 키보드로 Enter를 누르면 바뀌지 않았다.
  - 고침: `matchTimezones`가 이름 일치(정확히 같음 → 마지막 부분 앞부분 일치 → 그 밖)를 오프셋만 맞는 항목보다 앞에 둔다. RED → GREEN, 커밋 `e24f778`.
- 결함 4(브라우저 자동 확인): 이 로컬 서버의 채널 자동완성 API가 500을 돌려준다(DB에 `pg_catalog.korean` 텍스트 검색 구성이 없음, 호스트 환경 문제). 채널 칸이 비어 보였다.
  - 고침: 첫 목록을 기억해 두고, 검색 요청이 실패하면 그 목록을 화면에서 걸러 보여 준다. 커밋 `a5869ed`.
- 결함 5(브라우저 자동 확인): 키보드로 설정을 저장하면 저장 버튼이 `disabled`가 되어 포커스가 페이지(body)로 떨어졌다.
  - 분류: 국소 버그 수정(SC-004 키보드 흐름, 설계 변경 없음).
  - 고침: 저장할 수 없을 때 `disabled` 대신 `aria-disabled="true"`와 `disabled` 클래스를 쓰고, 막는 일은 폼 제출 처리기가 한다. 회귀 테스트 RED 확인 → GREEN. jest 56개 통과, eslint 0, `check-types` 0.

### 브라우저 자동 확인 결과 (Playwright, 헤드리스 Chromium, 1280×900)

새 비공개 시험 팀과 계정(팀 관리자·구성원·팀 밖 사용자·팀 밖 시스템 관리자)을 만들어 quickstart 5의 1~8을 수행했다. 최종 실행 41개 항목 모두 통과, 실패 0. 스크립트는 저장소 밖의 일회용이다.

| 단계 | 결과 |
|------|------|
| 1 설정 저장 | 메인 메뉴로 진입, 본문 720px 가운데. 진입 후 동작 7번(메뉴 2·채널 2·시간대 2·저장 1), 자동화 기준 1.7초. 새로 고침 뒤 값 유지, 마지막 변경 표시. 사람 손 측정은 앞선 사용자 확인(결함 1 재확인)으로 대신하며 초 단위 기록은 없다. |
| 2 회사 가치 | 탭이 주소(`?tab=values`)에 반영. "예시 모두 추가" 한 번에 5개(가치 탭 진입 포함 2번 동작, SC-002). 편집 유지, 사용 안 함 표시와 개수 4/20, 순서 변경 안내("성장을 4번째로 옮겼어요")와 포커스 유지, 새로 고침 뒤 순서 유지. 같은 이름 오류 뒤 이름 칸 포커스, "다시 사용" 제안과 결과. |
| 3 키보드만 | 탭 화살표 이동, 가치 추가, 순서 변경(포커스 유지), Esc로 닫으면 연 버튼으로 포커스, 설정 저장(결함 3·5 고친 뒤), 저장 뒤 포커스 유지. 포커스 링: `.btn`은 호스트가 `outline: none !important`로 막고 자체 `a11y--focused` 링(링크 색 1px + 3px)을 그린다. 그 링이 보이는 것을 확인했다. |
| 4 대비 | 계산된 글자색·배경색으로 잰 값. 기본 라이트 테마 최소 5.11(사용 안 함 행), 다크(Onyx) 최소 5.12(돌아가기 링크). 모두 4.5 이상. 필드 오류 글자는 측정 시점에 화면에 없어 이번 실행에서 미측정. Slate 테마 자체는 미확인. |
| 5 로캘 | 영어·한국어 각각 설정·가치 탭 전체 글을 확인. 남은 다른 언어 글은 사용자 데이터(팀 이름, 가치 이름·설명)뿐. |
| 6 권한 | 구성원: 설정 안내, 입력 없음, 가치 읽기 전용. 팀 밖 사용자: API 403, 화면은 호스트의 "팀을 찾을 수 없습니다". 팀 밖 시스템 관리자: API 200, `can_manage=true`. |
| 7 보관 채널 | 보관한 칭찬 채널 안내 표시, 시간대만 바꿔 저장. |
| 8 기존 배지 | 채널로 돌아가기, `/badges` 응답, 앱 바 버튼으로 RHS "내 뱃지" 열림, 프로필 팝오버에 뱃지 영역 표시. 플러그인 관련 콘솔 오류 없음. "배지 만들기" 대화상자는 이번에 확인하지 않음(미검증). |

- 시험 중 바로잡은 스크립트 문제(제품 결함 아님): 공개 팀이라 팀 밖 사용자가 주소로 들어가며 자동 가입됨 → 비공개 팀으로 다시 만듦. 테마 초기화 요청 경로 오류 → `preferences/delete`로 고침.
- 미검증: 모바일 앱, Slate 테마, "배지 만들기" 대화상자, 필드 오류 글자 대비, 사람이 직접 잰 SC-001 시간.
- 로컬 서버에 시험 팀 `rrtest*`과 계정 `rr*`이 남아 있다. 마무리(T028) 때 정리 여부를 사용자에게 묻는다.

## 완료 확인과 수렴 검사 (T028)

- 반영: PR #9를 rebase merge로 `master`에 반영(`b4954c6`). `b8605f0..master`에 merge commit 0개, 커밋 30개, 기능 브랜치와 트리 동일. 반영 전 CI(`checks`, `Workflow wiring`) 통과.
- 반영된 트리에서 다시 실행: `go vet ./server/... ./badgesmodel/...` 0, `go test -race -count=1 ./server/...`(PostgreSQL 연결, `BADGES_TEST_REQUIRE_DB=true`) 94개 통과·실패 0·건너뜀 0, jest 56개 통과.
- T023에서 남긴 미검증 항목 추가 확인(로컬 12.2, 브라우저 자동 확인):
  - 필드 오류 글자 대비: 기본 라이트 6.15, 다크(Onyx) 5.21. 오류 아이콘과 잘못된 입력 칸 테두리도 같은 값. SC-005 기준 충족.
  - 기존 배지 화면: 메인 메뉴 "뱃지 만들기"는 유형이 없으면 기존 안내("뱃지를 만들 수 있는 유형이 없습니다"), 팀 관리자의 "뱃지 유형 만들기"는 기존 권한 안내를 돌려준다. 시스템 관리자로 "유형 만들기" 대화상자와, 유형을 만든 뒤 "뱃지 만들기" 대화상자가 열린다. 페이지 오류 0. SC-007 확인.
- `speckit-converge`: FR-001~022, SC-001~008, plan의 결정(설정 없이 동작, 웹 관리 화면과 전용 테이블, 새 마이그레이션 `000002`), constitution 원칙 I~IX를 코드·테스트·검증 기록과 대조했다. 남은 일 없음(tasks.md에 Convergence 단계 추가 없음). 계획에 없던 두 가지는 기록으로 정당화했다: "채널로 돌아가기" 링크(`contracts/ui.md` 반영), 채널 검색 실패 시 화면 안 필터(결함 4, 호스트 로컬 환경 대응).
- 남은 미검증: 모바일 앱(008 확인 항목으로 넘김), Slate 테마, 사람이 직접 잰 SC-001 초 단위 시간(자동화 기준 7번 동작·1.7초, 사용자 수동 저장 확인은 있음).
- 정리: worktree `.worktrees/007-recognition-foundation`과 로컬 브랜치 삭제, 시험 DB 컨테이너 `badges-test-pg-007` 정지·삭제. 원격 브랜치 `007-recognition-foundation`은 사용자 결정 대기. 로컬 12.2 서버의 시험 팀 `rrtest*`·계정 `rr*`도 사용자 결정 대기.
