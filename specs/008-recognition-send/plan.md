# Implementation Plan: 칭찬 보내기(명령·한 줄 명령·메시지 메뉴·프로필 버튼, 공개 칭찬과 감사 메시지)

**Branch**: `008-recognition-send` | **Date**: 2026-12-09 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/008-recognition-send/spec.md`

## Summary

구성원이 `/칭찬`·`/kudos` 명령, 한 줄 명령, 메시지 메뉴, 프로필 팝오버에서 호스트 기본 다이얼로그로 칭찬을 보낸다.

- 저장소: 새 마이그레이션 `000003`으로 `rr_recognitions`, `rr_recognition_recipients`, `rr_recognition_values`를 만든다.
- 서버: 명령 두 개 등록, 한 줄 명령 파서, 다이얼로그 정의·제출, 받는 사람 검색, 검사, 게시 위치 결정, 게시물·스레드 답글(보낸 사람 명의)·DM(봇)·확인 메시지.
- 웹앱: 메시지 메뉴 항목과 프로필 팝오버 버튼. 둘 다 명령을 대신 실행해 다이얼로그를 연다.

기술 결정은 [research.md](research.md), 데이터는 [data-model.md](data-model.md), 계약은 [contracts/command.md](contracts/command.md)·[contracts/messages.md](contracts/messages.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx·squirrel, morph 마이그레이션, gorilla/mux, go-i18n(서버), react-intl(웹앱). 새 의존성은 없다.

**Storage**: PostgreSQL(호스트 DB). 새 테이블 3개

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`), plugintest mock(명령·다이얼로그·게시·DM), jest(`renderToStaticMarkup`), golangci-lint v2, 로컬 12.2 서버 확인(브라우저 자동화 가능)

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 명령·다이얼로그·DM은 웹·데스크톱·모바일, 메시지 메뉴·팝오버 버튼은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 칭찬 하나에 받는 사람 최대 10명. 보내기 처리는 사용자가 기다림을 느끼지 않는 수준(DM 최대 10건 포함). 별도 수치 목표는 두지 않는다

**Constraints**:
- 배포한 마이그레이션 `000001`·`000002`를 고치지 않는다.
- `badgesmodel/` 공개 모델을 바꾸지 않는다.
- 모든 문자열은 ko·en(원칙 VIII).
- 로컬 서버 정보는 기록하지 않는다(원칙 VI).

**Scale/Scope**: 고객사 하나 = 팀 하나. 하루 칭찬 수십~수백 건.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `008-recognition-send` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 스키마는 `000003`으로만 추가. 새 기능은 `server/recognition_send*.go`, 웹앱 `components/recognition_send/`. 원본 소유 파일(`server/plugin.go`, `server/command.go`, `server/api.go`, `webapp/src/index.tsx`)에는 등록·분기 몇 줄만 더한다. 생성 파일은 바꾸지 않는다 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `make check-style`, `make test`, `make dist`, `go vet`. 기준선 대비 새 실패 0 |
| IV. 증거로 설명 | 통과 | 저장소·서버 규칙·웹앱 테스트 RED→GREEN, quickstart 실행, SC별 결과와 미검증 항목을 `verification.md`에 기록 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `server/i18n/{ko,en}.json`(`badges.server.rr.*`), 웹앱 `webapp/i18n/{ko,en}.json`(`rr.send.*`). 키 일치 테스트 |
| IX. OKR.BEST 디자인 | 통과 | 새 화면 없음. 팝오버 버튼은 호스트 버튼 클래스·compass 아이콘을 쓴다([contracts/ui.md](contracts/ui.md)) |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/008-recognition-send/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── command.md       # 명령 문법, 다이얼로그, 검색, 오류 키
│   ├── messages.md      # 게시물·DM·답글·확인 문구
│   └── ui.md            # 메시지 메뉴·팝오버 버튼
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000003_recognitions.up.sql / .down.sql
│   ├── recognition_store.go            # Create/SetPost/Delete/GetRecognition 추가
│   └── recognition_store_test.go       # 실제 PostgreSQL 테스트 추가
├── recognition_send_parse.go           # 한 줄 명령 파서(순수 함수)
├── recognition_send_parse_test.go
├── recognition_send.go                 # 검사, 게시 위치 결정, 알림 대상, 보내기 흐름
├── recognition_send_test.go            # plugintest mock
├── recognition_send_dialog.go          # 다이얼로그 정의·제출, 받는 사람 검색
├── recognition_send_dialog_test.go
├── recognition_send_messages.go        # 게시물·DM·답글·확인 문구 조립
├── command.go                          # ExecuteCommand에서 트리거 분기 몇 줄
├── plugin.go                           # 명령 2개 등록 몇 줄
├── api.go                              # 다이얼로그·검색 경로 등록 몇 줄
├── store.go                            # Store 인터페이스·어댑터에 메서드 추가
└── i18n/{en,ko}.json                   # badges.server.rr.* 키

webapp/
├── i18n/{en,ko}.json                   # rr.send.* 키
└── src/
    ├── index.tsx                       # 메시지 메뉴·팝오버 등록 몇 줄
    ├── types/mattermost-webapp/index.d.ts   # 등록 함수 형식
    └── components/recognition_send/
        ├── post_menu.ts                # filter·action
        ├── profile_button.tsx          # 팝오버 버튼
        └── *.test.ts(x)
```

**Structure Decision**: 007처럼 칭찬 기능을 별도 파일로 모아 원본 소유 파일에는 등록만 더한다. 파서·문구 조립·결정 규칙은 순수 함수로 두어 plugintest 없이 테스트한다. 호스트 호출(사용자·채널·게시물·DM)은 `recognition_send.go`에 모은다.

## 화면 설계

- 새 화면이 없다. 다이얼로그는 호스트 기본 다이얼로그(사용자 결정)이고, 웹앱은 메뉴 항목 하나와 팝오버 버튼 하나다. frontend-design으로 새 시각 설계를 만들지 않고 호스트 양식을 따른다(research R13).
- 문구: 동작 이름을 "칭찬하기"로 통일하고, 결과 문구를 "칭찬을 보냈어요"로 맞춘다. 오류는 무엇이 잘못됐고 어떻게 고치는지 말한다(contracts/command.md 오류 키).
- **UI 스킬 사용 기록**: `node .specify/scripts/check-ui-skills.mjs` 결과 Claude·Codex용은 모두 있고 Cursor용 3개가 없다. 사용자는 Cursor 스킬을 설치하지 않기로 했다(2026-12-07). frontend-design·ui-ux-pro-max는 새 화면이 없어 쓰지 않는다. web-design-guidelines는 구현 뒤 두 컴포넌트 검토에 쓴다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- **시작 브랜치와 기준 커밋**: `008-recognition-send`, `master`의 `ea5ef21` 위. 설계 커밋 `3cb5288`, 명세 커밋 `353f297`. 계획도 이 브랜치에 커밋한다.
- **관련 프로젝트 지침과 필요한 스킬**:
  - 지침: `CLAUDE.md`, `spec-docs/workflow.md`, `.specify/implementation-discipline.md`, `spec-docs/recognition/02-design.md`, `spec-docs/recognition/HANDOFF.md`, okrbest `DESIGN.md`.
  - 구현 스킬: using-git-worktrees, executing-plans, test-driven-development, systematic-debugging, requesting-code-review·receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch.
  - UI 스킬: web-design-guidelines(구현 뒤 검토).
- **영역별 변경을 나눌 방법**: 커밋을 다음 순서로 나눈다.
  1. 마이그레이션 + 저장소 메서드 + 저장소 테스트
  2. 한 줄 명령 파서 + 테스트
  3. 검사·게시 위치·알림 대상 규칙 + 문구 조립 + 서버 i18n + 테스트
  4. 보내기 흐름(저장·게시·보상 삭제·DM·답글·확인) + 테스트
  5. 다이얼로그 정의·제출·검색 + 명령 등록·분기 + 테스트
  6. 웹앱 메뉴·팝오버 + i18n + 테스트
  7. 문서(verification, HANDOFF, 로드맵)
- **worktree 준비·재사용 방법과 전달할 명세 커밋**:
  - 계획을 커밋한 뒤 메인 체크아웃을 `master`로 돌리고 `.worktrees/008-recognition-send`에 이 브랜치를 체크아웃한다.
  - `.specify/feature.json`은 worktree에서 다시 만든다.
  - `npm ci`를 실행하고 테스트 DB 컨테이너를 띄운다.
- **Superpowers 실행 방식**: executing-plans로 tasks.md를 순서대로 직접 실행한다. 저장소 → 규칙 → 흐름 → 다이얼로그 → 웹앱이 앞 단계를 그대로 소비하므로 병렬 위임의 이득이 작다.
- **명세 준수·코드 품질 리뷰 방법과 독립 리뷰 지원 여부**: 구현을 마친 뒤 requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 준다. 중점은 다음과 같다.
  - 감사 메시지 비공개(SC-003): 어떤 경로로도 채널·스레드·다른 받는 사람에게 내용이 가지 않는지
  - 다이얼로그 `state`·숨은 인자(`--post`)를 믿지 않고 다시 검사하는지(팀 멤버십, 원본 읽기 권한)
  - 게스트·봇·다른 팀 차단(FR-003·006·017)과 검색 결과 필터
  - 저장·게시 원자성(보상 삭제)과 알림 1건 규칙(SC-002)
  - 보낸 사람 명의 게시물이 보낸 사람이 쓸 수 있는 채널에만 올라가는지
- **원본 충돌 가능성과 포크가 수정한 원본 소유 파일에 대한 영향**:
  - `server/plugin.go`(명령 등록), `server/command.go`(트리거 분기), `server/api.go`(경로 등록), `server/store.go`, `webapp/src/index.tsx`는 원본 소유 파일이다. 등록·분기 몇 줄만 더한다.
  - 마이그레이션은 포크 전용 경로다.
- **기준선·품질 게이트·종단 검증 명령**:
  - 기준선: 구현 시작 때 worktree에서 `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`를 잰다.
  - 종단 검증은 [quickstart.md](quickstart.md)를 따른다.
  - PR·병합은 사용자 승인 뒤에 한다.
- **멈춤 조건**:
  - 로컬 12.2에서 플러그인이 만든 보낸 사람 명의 게시물의 멘션이 알림을 만들지 않으면 멈추고 알림 규칙을 다시 정한다(research R6).
  - `dynamic` 다중 선택 기본값이 웹에서 채워지지 않으면 멈추고 미리 채우기 방식을 다시 정한다(research R1).
  - 정적 `values` 다중 선택 기본값(한 줄 명령에서 읽은 가치)이 채워지지 않아도 멈추고 같은 방식으로 다시 정한다(analyze C2).
  - 호스트가 플러그인의 `칭찬` 명령 등록을 거부하면(007과 다른 결과) 멈추고 사용자에게 알린다.
  - 보낸 사람을 조직 칭찬 채널에 추가하는 것이 실패하는 경우가 흔하면(예: 채널 가입 정책) 멈추고 게시 방법을 다시 정한다(research R7).
- **다른 체크아웃에서 재현할 방법**: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, golangci-lint v2.15.0, PostgreSQL 15 컨테이너(004 quickstart), 로컬 12.2 서버(`spec-docs/deploy.md`의 로컬 확인 절차).
