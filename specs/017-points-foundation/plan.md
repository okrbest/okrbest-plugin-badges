# Implementation Plan: 감사 포인트 기반

**Branch**: `017-points-foundation` | **Date**: 2026-12-17 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/017-points-foundation/spec.md`

## Summary

칭찬 저장 트랜잭션에 포인트 장부와 잔액 캐시를 더하고, 칭찬 보내기·카드·패널·설정 화면에 포인트를 연결한다.

- **데이터:** 마이그레이션 `000010_points`로 팀 설정 열 다섯, `rr_recognition_recipients.points`, 장부 `rr_point_ledger`(추가만), 잔액 `rr_point_balances`를 더한다(research R6, [data-model.md](data-model.md)).
- **지급:** `CreateRecognition` 트랜잭션 안에서 관련 잔액 행을 ID 순서로 잠그고, 이번 달 쓴 양(살아 있는 칭찬의 포인트 합)으로 한도를 검사한 뒤 장부와 잔액을 기록한다(R1·R2·R4).
- **환불:** `CancelRecognition`·`DeleteRecognition`이 칭찬 행을 지우기 전에 같은 트랜잭션에서 되돌림 줄을 남긴다(R3).
- **보내기 화면:** 다이얼로그 숫자 칸(R7), 한 줄 명령 `+N`(R8), 서버 문구 포인트 줄([contracts/messages.md](contracts/messages.md)).
- **표시:** 카드 상태 API `recipients[].points`(지금 설정으로 숨김, R9), 패널 "포인트" 탭과 `GET /points/me`(R10), 설정 탭 "포인트" 묶음.
- **대조:** 013 실행기에 `points_reconcile`(`Daily{3,0}`) 일을 더해 어긋난 사람을 경고 로그로 남긴다(R11).

기술 결정은 [research.md](research.md), 계약은 [contracts/api.md](contracts/api.md)·[contracts/messages.md](contracts/messages.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx, lib/pq, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000010_points`: `rr_team_settings` 포인트 열, `rr_recognition_recipients.points`, `rr_point_ledger`, `rr_point_balances`, `rr_recognitions(team_id, sender_id, created_at)` 인덱스
- 하루 실행 기록은 013 `rr_notification_runs`를 그대로 쓴다

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`, 이 기능의 테스트 DB 컨테이너), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 다이얼로그·한 줄 명령·게시물 문구는 모든 클라이언트, 카드 칩·패널 탭·관리 화면은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**:
- 칭찬 저장 트랜잭션에 더하는 일: 잔액 행 최대 11개 잠금, 쓴 양 합계 1회(인덱스), 장부 삽입 최대 10줄.
- `GET /points/me`: 요약 2회 조회 + 내역 20줄(인덱스 범위), 링크 판정은 칭찬 묶음 조회 1회.
- 대조: 팀마다 장부 GROUP BY 1회(5,000명 기준 한 번의 조회).

**Constraints**:
- 배포한 `000001`~`000009`를 고치지 않는다.
- 원본 소유 파일 `server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `components/rhs/`, `components/user_popover/`는 바꾸지 않는다. `server/api.go`에는 `initializePointsAPI(apiRouter)` 등록 한 줄만 더한다.
- 이번 기능은 칭찬 보내기·카드 경로(`recognition_send*.go`, `recognition_card*.go`, `sqlstore/recognition_store.go`, `sqlstore/recognition_card_store.go`)를 바꾼다. 모두 포크 파일이다. 포인트가 꺼진 팀의 동작은 그대로여야 한다(FR-022, 기존 테스트가 회귀 검사).
- 칭찬별 뮤텍스 `rr_recognition_<id>`와 저장 순서(저장 → 게시 → 연결 → 배지 → DM)를 지킨다.
- 잔액·내역은 본인만 본다. 로그에 잔액 값을 남기지 않는다(대조 로그는 사용자 ID와 수만).
- 모든 문자열 ko·en(원칙 VIII).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명. 칭찬 100만 건(6단계 목표)까지 쓴 양·내역 조회는 인덱스 범위.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `017-points-foundation` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 마이그레이션 `000010`. 저장은 `sqlstore/`(트랜잭션 패턴 `Beginx`·지연 Rollback), 저장소 인터페이스는 `server/points_store.go`(016 `celebration_store.go` 방식), 일정은 기존 `Daily`. 원본 소유 파일은 `api.go` 등록 한 줄뿐 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`, 스타일 규칙 검사 |
| IV. 증거로 설명 | 통과 | SC-001~003·006은 실제 DB·서버 테스트로, SC-004·005는 로컬 브라우저로, SC-007은 게이트로 확인해 `verification.md`에 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → (analyze) → implement(worktree, TDD, 리뷰, 검증, converge, finishing). clarify는 설계 단계에서 질문을 마쳐 건너뛴다 |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `badges.server.rr.post.points`·`rr.dm.points`·`rr.dialog.points*`·`rr.send.points_*`, 웹앱 `rr.settings.points.*`·`rr.panel.tab_points`·`rr.points.*`·`rr.card.points_*` ko·en |
| IX. OKR.BEST 디자인 | 통과 | 패널 탭은 010 패널 공식, 카드 칩은 009 칩 공식, 설정 묶음은 `RecognitionAdmin__*`. 새 값은 `spec-docs/design.md` "쓰는 값"에서만 고르고 규칙 검사를 돌린다 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/017-points-foundation/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api.md           # 설정 확장, /points/me, 상태 API, 보내기·취소 확장
│   ├── messages.md      # 서버 문구
│   └── ui.md            # 다이얼로그, 한 줄 문법, 카드 칩, 패널 탭, 설정 묶음
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000010_points.{up,down}.sql
│   ├── recognition_store.go            # PointSettings 읽기·쓰기, CreateRecognition 포인트, DeleteRecognition 트랜잭션·환불, GetRecognition points
│   ├── recognition_card_store.go       # CancelRecognition 환불
│   ├── points_store.go                 # 잠금·한도·장부·잔액 도우미, PointsSummary, ListPointEntries, PointMismatches
│   └── points_store_test.go            # 동시 시험 포함
├── points_store.go                     # PointsStore 인터페이스와 어댑터(RecognitionStore에 포함)
├── points.go                           # 이번 달 시작, 남은 한도, 포인트 검사, 대조 일
├── points_test.go
├── points_api.go                       # GET /points/me
├── points_api_test.go
├── recognition_send.go                 # 포인트 검사, storeRecognition 한도 오류 처리
├── recognition_send_dialog.go          # 포인트 칸
├── recognition_send_parse.go           # +N
├── recognition_send_command.go         # +N 검사
├── recognition_send_messages.go        # 포인트 줄
├── recognition_card.go                 # 상태 API recipients[].points
├── recognition_api.go                  # 설정 GET·PUT points
├── notification_kinds.go               # points_reconcile 일
├── api.go                              # initializePointsAPI 등록 한 줄
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts                   # getMyPoints, 설정 points
    ├── types/recognition.ts            # PointSettings, MyPoints, recipients[].points
    ├── types/general.ts                # PanelTab 'points'
    ├── components/recognition_card/card_view.tsx   # 포인트 칩
    ├── components/recognition_panel/
    │   ├── panel_tabs.tsx              # 포인트 탭(보일 때만)
    │   ├── panel.tsx                   # /points/me로 탭 노출, 탭 패널 연결
    │   ├── points_tab.tsx              # 요약·내역·더 보기
    │   └── *.test.tsx
    └── components/recognition_admin/
        ├── settings_tab.tsx            # 포인트 묶음 연결, 바뀐 경우만 전송
        ├── points_fields.tsx
        └── *.test.tsx
```

**Structure Decision**: 008~016처럼 기능 파일을 따로 둔다.
- 한도·잔액 규칙은 저장소 트랜잭션 안에 두고 실제 DB로 시험한다(동시 시험 포함). 앱 계층은 이번 달 시작 계산과 입력 검사를 순수 함수로 둔다.
- 다이얼로그·명령·카드 변경은 기존 테스트 파일에 사례를 더한다. 포인트가 꺼진 팀의 기존 테스트가 그대로 통과해야 한다.
- 대조 일은 013 `notificationJobs`에 등록하고 016 `celebrationsJob`의 테스트 방식을 이어 쓴다.

## 화면 설계

frontend-design 스킬의 규칙을 적용했다. 칭찬 패널·카드·관리 화면의 기존 공식 안에 탭·칩·설정 묶음을 더하는 일이라 새 시각 방향(색·글꼴)은 정하지 않는다. 배치와 문구는 [contracts/ui.md](contracts/ui.md)에 있다.

- **포인트는 칭찬의 주인공이 아니다.** 카드에서 포인트는 가치·배지와 같은 모양의 칩 하나이고 강조색을 쓰지 않는다. 칭찬 문장이 여전히 카드의 중심이다(반목표: 감사보다 거래).
- **탭의 일은 "얼마 있나, 얼마 줄 수 있나, 어디서 왔나"다.** 잔액 하나만 한 단계 큰 글자로 두고, 남은 한도는 문장 한 줄이다. 큰 숫자 카드, 진행 막대, 그라데이션은 쓰지 않는다. 진행 막대는 소진 압박과 경쟁을 부를 수 있어 뺐다.
- **내역은 사람 이름이 앞이다.** "민지 님의 칭찬 +10P"처럼 누가 준 감사인지가 먼저 읽힌다. 늘어남·줄어듦은 부호와 문구로 구분하고 색에 기대지 않는다(색각 이상, 경쟁 신호 회피). 숫자는 `tabular-nums`로 오른쪽 정렬한다.
- **설정 묶음은 기존 묶음과 같다.** 체크박스 아래 설명 한 줄, 숫자 칸마다 단위와 결과를 말하는 도움말("매월 1일 0시(팀 시간대)에 다시 채워져요").
- 빈 내역은 다음 행동을 알려 준다. 움직임은 없다. 성공·실패 알림은 `aria-live="polite"`로 읽힌다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: "nothing missing"(2026-12-17). Claude·Codex·Cursor 모두 세 스킬이 있다.
- frontend-design: 이 절에 썼다. 기존 화면 공식의 확장이라 팔레트·글꼴 선택 단계는 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. 탭·칩·폼은 기존 공식과 `spec-docs/design.md`가 정한다. 구현 중 숫자 정렬·빈 화면 근거가 더 필요하면 관련 검색만 돌린다.
- web-design-guidelines: 구현 뒤 카드 칩·패널 탭·설정 묶음 변경 파일과 문구를 검토한다. 브라우저 확인과 동작 테스트는 따로 적는다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `017-points-foundation`, `master` `7a75dff` 위 명세 커밋 `773c6d4`
- 관련 지침과 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, constitution, `.specify/implementation-discipline.md`, `spec-docs/design.md`. using-git-worktrees, executing-plans, test-driven-development, requesting/receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch, frontend-design, web-design-guidelines
- 영역별 변경 순서: 마이그레이션·설정 저장 → 장부·잔액·한도(`CreateRecognition`) → 환불(`CancelRecognition`·`DeleteRecognition`) → 동시 시험 → 설정 API → 보내기(검사·다이얼로그·`+N`·문구) → 상태 API → `/points/me` → 대조 일 → 웹앱 카드 칩 → 패널 탭 → 설정 묶음 → 문서(HANDOFF, 03-roadmap, 02-design 5.5)
- worktree: 계획 산출물을 커밋한 뒤 `.worktrees/017-points-foundation`을 만든다. `.specify/feature.json`은 git이 무시하므로 worktree에서 `specs/017-points-foundation`을 가리키게 다시 쓴다. 테스트 DB 컨테이너는 `badges-test-pg-017`
- 실행 방식: executing-plans(순차, TDD). tasks.md의 ID를 원장 `.superpowers/sdd/tasks/progress.md`에 쓴다
- 리뷰: 구현 뒤 독립 서브에이전트(Opus) 한 번. Review Focus: 트랜잭션 원자성(칭찬·장부·잔액), 잠금 순서와 교착, 이번 달 시작(팀 시간대·월 경계·시간대 변경), 멱등 키, 환불 경로 세 가지(취소·15분 안 삭제·게시 실패), 포인트 꺼진 팀의 무변경, `+N` 파서 경계, 잔액·내역 노출 범위, 설정 PUT의 값 유지
- 원본 충돌: `server/api.go` 등록 한 줄. 나머지는 포크 파일
- 기준선·게이트: 구현 전 `make test`(DB 있음) 기준선, 끝에 `go vet`, `make check-style`, `make test`, `make dist`, `npx jest src/styles`, quickstart 1~5
- 재현: 저장소 상대 경로와 quickstart의 명령만 쓴다. DB 연결 값은 명령줄 환경 변수로만 준다
