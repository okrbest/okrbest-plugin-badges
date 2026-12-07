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
