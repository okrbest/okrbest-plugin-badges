# Implementation Plan: 감사 기록과 잔액 조정

**Branch**: `019-audit-adjustment` | **Date**: 2026-12-18 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/019-audit-adjustment/spec.md`

## Summary

017 장부와 018 리워드 위에 추가만 하는 감사 기록과 관리자 잔액 조정을 더한다.

- **데이터:** 마이그레이션 `000012_audit`로 `rr_audit_log`를 만들고 장부 종류 CHECK에 `adjustment`를 더한다(research R1·R5, [data-model.md](data-model.md)).
- **기록:** 설정 저장, 리워드 항목 저장·이미지, 교환 신청·처리, 15분 뒤 카드 숨김이 자기 트랜잭션 안에서 `addAuditLines`로 감사 줄을 쓴다. 쓰지 못하면 변경도 되돌아간다(R3·R6·R10·R11).
- **조정:** 대상 잔액 행을 잠그고 DB 시계로 교환할 수 있는 포인트를 구해 줄이기 한도를 검사한 뒤 장부·잔액·감사 줄을 한 트랜잭션에 쓴다. 요청 키로 한 번만 반영한다(R4).
- **읽기:** 관리자용 한 사람의 내역(감사 메시지 줄은 응답에서 보낸 사람 제거)과 감사 기록 목록(종류·사람 필터)(R7·R9).
- **권한:** 팀 관리자·시스템 관리자(`manage_team`)만(R8).
- **화면:** 칭찬 관리 "포인트 관리" 탭(사람 찾기, 내역, 조정 대화상자, 감사 기록), 패널 포인트 탭의 조정 줄([contracts/ui.md](contracts/ui.md)).
- **알림:** 조정 DM(R12, [contracts/messages.md](contracts/messages.md)).

기술 결정은 [research.md](research.md), 계약은 [contracts/api.md](contracts/api.md)·[contracts/messages.md](contracts/messages.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx, lib/pq, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000012_audit`: `rr_audit_log`(JSONB `detail`), `rr_point_ledger_kind_check` 재작성

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`, 테스트 DB 컨테이너 `badges-test-pg-019`), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 포인트 관리 화면은 웹·데스크톱, 조정 DM은 모든 클라이언트

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**:
- 감사 줄 쓰기: 기존 트랜잭션에 INSERT 1~N개(담당자·숨김은 사람 수만큼). 설정 저장은 이전 값을 읽는 SELECT가 하나 더 든다.
- 조정 트랜잭션: 잔액 행 잠금 1개, 15분 합계 1회, 요청 키 조회 1회, 삽입 2개, 갱신 1개.
- 감사 목록: 인덱스 세 개로 팀·한 사람·대상 사람 조건을 읽는다. 50줄씩.

**Constraints**:
- 배포한 `000001`~`000011`을 고치지 않는다.
- 원본 소유 파일 `server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `components/rhs/`, `components/user_popover/`는 바꾸지 않는다. `server/api.go`에는 새 라우트 등록 한 줄만 더한다.
- 017·018 저장 경로는 감사 줄을 더하고 한 사람 ID 인자를 받는 범위만 바꾼다. 기존 동작과 응답은 그대로다(기존 시험이 회귀 검사).
- 잔액·조정 금액을 로그와 오류 문자열에 쓰지 않는다.
- 감사 메시지의 보낸 사람은 관리자용 응답에 넣지 않는다.
- 모든 문자열 ko·en(원칙 VIII).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명. 감사 줄은 팀당 하루 수십 줄, 조정은 월 수십 건 규모.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `019-audit-adjustment` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 마이그레이션 `000012`. 저장은 `sqlstore/` 트랜잭션 패턴, 장부는 017 도우미(`addPointLine`, `lockPointBalances`, `dbNowMillis`) 재사용, 권한은 `recognitionAccessFor`. 원본 소유 파일은 `api.go` 등록 한 줄뿐 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`, 스타일 규칙 검사 |
| IV. 증거로 설명 | 통과 | SC-003·004·005는 실제 DB·서버 시험, SC-001·002는 로컬 브라우저, SC-006은 게이트로 확인해 `verification.md`에 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계(빌더 점검 포함) → spec → clarify(1문항) → 이 plan → tasks → (analyze) → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `badges.server.rr.adjust.*`와 API 오류 문구, 웹앱 `rr.admin.tab.points`·`rr.points_admin.*`·`rr.adjust.*`·`rr.audit.*`·`rr.points.entry.adjustment` ko·en |
| IX. OKR.BEST 디자인 | 통과 | 관리 탭은 값·리워드 탭 공식, 대화상자는 018 확인 창 공식, 사람 검색은 016·018 칸 공식. 새 값은 `spec-docs/design.md` "쓰는 값"에서만 고르고 규칙 검사를 돌린다 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/019-audit-adjustment/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api.md           # 한 사람의 내역, 조정, 감사 기록, /points/me 변경
│   ├── messages.md      # 조정 DM과 오류 문구
│   └── ui.md            # 포인트 관리 탭, 조정 대화상자, 패널 조정 줄
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000012_audit.{up,down}.sql
│   ├── audit_store.go                  # AuditLine, addAuditLines, ListAuditLines
│   ├── adjustment_store.go             # AdjustPoints
│   ├── points_store.go                 # PointKindAdjustment, addPointLine memo, ListPointEntries 공개 범위·memo
│   ├── org_store.go, recognition_store.go   # 설정 저장 비교·감사(포인트 설정, 담당자)
│   ├── reward_store.go                 # 항목·이미지 저장에 한 사람 ID와 감사
│   ├── redemption_store.go             # 신청·전환 감사
│   ├── recognition_card_store.go       # MarkRecognitionPostMissing 트랜잭션·감사
│   └── *_test.go                       # 동시 시험 포함
├── recognition_store.go, reward_store.go    # 인터페이스·어댑터 시그니처
├── points_admin.go                     # 조정 입력 검증(금액·사유·요청 키)
├── points_admin_api.go                 # GET /points/people/{id}, POST /points/adjustments
├── audit_api.go                        # GET /audit
├── points_admin_notify.go              # 조정 DM
├── points_api.go                       # /points/me 조정 줄
├── rewards_api.go                      # 저장 호출에 한 사람 ID 넘기기
├── recognition.go                      # 오류 ID와 i18n 키 연결
├── api.go                              # 새 라우트 등록 한 줄
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts                   # 내역·조정·감사 호출
    ├── types/recognition.ts            # PersonPoints, AuditLine, PointEntry 확장
    ├── components/recognition_panel/points_tab.tsx   # 조정 줄
    └── components/recognition_admin/
        ├── tabs.ts, index.tsx, admin_view.tsx         # points 탭
        ├── points_admin_tab.tsx                       # 사람 찾기·내역·감사 기록
        ├── adjust_dialog.tsx                          # 조정 대화상자
        ├── audit_lines.ts                             # 감사 줄 문구 만들기(순수 함수)
        └── *.test.tsx
```

**Structure Decision**: 008~018처럼 기능 파일을 따로 둔다.
- 감사 줄과 조정 규칙은 저장소 트랜잭션 안에 두고 실제 DB로 시험한다(동시 시험 포함).
- 017·018 저장 경로 변경은 기존 시험 파일에 감사 줄 단언을 더하고, 기존 사례가 그대로 통과해야 한다.
- 감사 줄 문구는 웹앱 순수 함수(`audit_lines.ts`)로 만들어 단위 시험한다.

## 화면 설계

frontend-design 스킬의 규칙을 적용했다. 기존 칭찬 관리 화면 공식 안에 탭과 대화상자를 더하는 일이라 새 시각 방향(색·글꼴)은 정하지 않는다. 배치·문구·원칙은 [contracts/ui.md](contracts/ui.md) 1~4절에 있다.

- 감시 도구처럼 보이지 않게 한다. 사람을 먼저 찾아야 내역이 보이고, 순위·합계 요약은 없다.
- 감사 기록은 색 강조 없이 문장으로 말한다.
- 조정은 누르기 전에 결과와 당사자에게 보이는 것을 보여 준다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: "nothing missing"(2026-12-18).
- frontend-design: 이 절과 contracts/ui.md 4절에 썼다. 기존 공식의 확장이라 팔레트·글꼴 선택 단계는 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. 목록·필터 칩·대화상자는 기존 공식과 `spec-docs/design.md`가 정한다. 구현 중 근거가 더 필요하면 관련 검색만 돌린다.
- web-design-guidelines: 구현 뒤 포인트 관리 탭, 조정 대화상자, 패널 포인트 탭 변경 파일을 검토한다. 브라우저 확인과 동작 테스트는 따로 적는다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `019-audit-adjustment`, `master` `238c969` 위 명세 커밋 `77173f5`·`64d0312`
- 관련 지침과 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, constitution, `.specify/implementation-discipline.md`, `spec-docs/design.md`. using-git-worktrees, executing-plans, test-driven-development, requesting/receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch, frontend-design, web-design-guidelines
- 영역별 변경 순서: 마이그레이션 → 감사 도우미·읽기 → 장부 종류·memo → 조정 저장·동시 시험 → 설정 저장 감사 → 리워드 항목 감사 → 교환 신청 감사 → 카드 숨김 감사 → 내역·조정·감사 API와 DM → `/points/me` 조정 줄 → 웹앱 클라이언트·타입 → 감사 줄 문구 → 포인트 관리 탭 → 조정 대화상자 → 패널 조정 줄 → 문서(HANDOFF, 03-roadmap, 02-design 5.5·7)
- worktree: 계획 산출물을 커밋한 뒤 `.worktrees/019-audit-adjustment`를 만든다. `.specify/feature.json`은 git이 무시하므로 worktree에서 `specs/019-audit-adjustment`를 가리키게 다시 쓴다. 테스트 DB 컨테이너는 `badges-test-pg-019`
- 실행 방식: executing-plans(순차, TDD). tasks.md의 ID를 원장 `.superpowers/sdd/tasks/progress.md`에 쓴다
- 리뷰: 구현 뒤 독립 서브에이전트(Opus) 한 번. Review Focus: 감사 줄과 변경의 원자성(경로마다), 바뀐 값 비교와 0줄 조건, 조정의 잠금·DB 시계·줄이기 한도·요청 키, 조정과 교환·칭찬 취소의 교착, 관리자 응답의 비공개(감사 메시지 보낸 사람), 권한(담당자 거부, 자기 조정, 대상 검사, 다른 팀 ID), 로그의 금액 노출, 017 대조와 018 동작 무변경
- 원본 충돌: `server/api.go` 등록 한 줄. 나머지는 포크 파일
- 기준선·게이트: 구현 전 `make test`(DB 있음) 기준선, 끝에 `go vet`, `make check-style`, `make test`, `make dist`, `npx jest src/styles`, quickstart 1~4
- 재현: 저장소 상대 경로와 quickstart의 명령만 쓴다. DB 연결 값은 명령줄 환경 변수로만 준다
