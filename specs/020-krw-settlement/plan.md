# Implementation Plan: 원화 운영 화면(정산)

**Branch**: `020-krw-settlement` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/020-krw-settlement/spec.md`

## Summary

018 리워드 교환과 019 감사 기록 위에 월 마감용 정산 탭과 CSV를 더한다.

- **데이터:** 마이그레이션 `000013_settlement`로 정산 담당자 표, 신청의 원화 가치 열 둘, 지급 완료 조회 인덱스를 만들고 감사 동작 제약을 다시 만든다(research R3, [data-model.md](data-model.md)).
- **원화 고정:** 지급 완료 트랜잭션이 그때의 1P 원화 가치를 신청과 감사 줄에 쓴다(R1·R2).
- **권한:** 정산 담당자는 리워드 담당자와 같은 방식으로 지정한다. 정산 읽기는 팀 관리자·시스템 관리자·정산 담당자만 한다(R4·R5). 설정 탭 읽기 규칙은 바꾸지 않는다.
- **읽기:** `GET /settlement`가 한 시점의 잔액·지급 예정·달 합계·첫 쪽을 준다. 더 보기와 CSV는 따로 있다(R6~R10, [contracts/api.md](contracts/api.md)).
- **화면:** 칭찬 관리 "정산" 탭, 설정의 "정산 담당자" 칸, 감사 줄 문장, 포인트를 끈 팀의 읽기 전용 포인트 탭([contracts/ui.md](contracts/ui.md)).

기술 결정은 [research.md](research.md), 문구는 [contracts/messages.md](contracts/messages.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API `GetUsersByIds` 포함), sqlx, lib/pq, Go 표준 `encoding/csv`, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000013_settlement`: `rr_settlement_managers`, `rr_redemptions` 열 둘·제약·부분 인덱스, `rr_audit_log_action_check` 재작성

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`, 컨테이너 `badges-test-pg-020`), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 정산 탭은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**:
- 정산 첫 화면: 집계 조회 네댓 번과 50줄. 사람은 일괄 조회 한 번.
- CSV: 한 달 수백 줄을 메모리에서 만든다. 줄마다 사용자를 따로 읽지 않는다.
- 지급 완료: 설정 한 행을 읽는 SELECT 하나가 더 든다.

**Constraints**:
- 배포한 `000001`~`000012`를 고치지 않는다.
- 원본 소유 파일 `server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `components/rhs/`, `components/user_popover/`는 바꾸지 않는다. `server/api.go`에는 라우트 등록 한 줄만 더한다.
- 교환 처리의 응답·DM·장부·재고와 잠금 순서는 그대로다. 기존 시험을 고치지 않고 통과해야 한다.
- 금액·잔액을 로그와 오류 문자열에 쓰지 않는다. 이메일은 CSV에만 넣는다.
- 모든 문자열 ko·en(원칙 VIII).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명, 지급 완료 한 달 수백 건.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `020-krw-settlement` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 번호 마이그레이션. 저장은 `sqlstore/` 트랜잭션, 감사는 `addAuditLines`, 담당자는 018 방식. 웹앱은 `webapp/src/client/`로만 호출. 원본 소유 파일은 `api.go` 등록 한 줄뿐. `badgesmodel/` 변경 없음 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`, 스타일 규칙 검사 |
| IV. 증거로 설명 | 통과 | SC-002~005는 실제 DB·서버 시험, SC-001은 로컬 브라우저, SC-006은 게이트로 확인해 `verification.md`에 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | 설계(빌더 점검 포함) → spec → 이 plan → tasks → (analyze) → implement. clarify는 설계 단계에서 주요 결정을 마쳐 건너뛴다 |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 오류·CSV 머리글과 웹앱 문구 ko·en |
| IX. OKR.BEST 디자인 | 통과 | 기존 관리 탭·표·담당자 칸 공식을 쓴다. 값은 `spec-docs/design.md`에서만 고르고 규칙 검사를 돌린다 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/020-krw-settlement/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api.md           # 정산 API, 설정·/points/me 변경
│   ├── messages.md      # 오류 문구와 CSV 머리글
│   └── ui.md            # 정산 탭, 담당자 칸, 감사 줄, 끈 팀의 포인트 탭
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000013_settlement.{up,down}.sql
│   ├── settlement_store.go             # 담당자 목록, 정산 요약·줄·CSV 줄 읽기
│   ├── redemption_store.go             # 지급 완료 때 원화 가치와 감사 detail
│   ├── audit_store.go                  # 새 동작 상수
│   ├── recognition_store.go, org_store.go   # 설정 저장의 담당자 비교·교체·감사
│   ├── points_store.go                 # 변경 없음(읽기 재사용)
│   └── *_test.go
├── settlement_store.go                 # SettlementStore 인터페이스·어댑터
├── recognition_store.go                # 인터페이스에 SettlementStore 끼우기
├── settlement.go                       # 달 읽기·경계, 오류 ID
├── settlement_access.go                # 권한, 담당자 검증, 설정 응답
├── settlement_api.go                   # GET /settlement, /payouts, /payouts.csv
├── settlement_csv.go                   # CSV 만들기(순수 함수)
├── recognition_api.go                  # 설정 요청·응답 필드
├── recognition.go                      # 오류 ID와 i18n 키 연결
├── points_api.go                       # 끈 팀의 /points/me
├── api.go                              # 라우트 등록 한 줄
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts                   # 정산 호출, CSV 내려받기
    ├── types/recognition.ts            # Settlement 형, 설정·감사·MyPoints 확장
    ├── utils/download.ts               # Blob 저장
    ├── components/recognition_panel/
    │   ├── index.tsx, points_tab.tsx   # 끈 팀의 읽기 전용 탭
    │   └── recognition_panel.scss
    └── components/recognition_admin/
        ├── tabs.ts, index.tsx, admin_view.tsx   # settlement 탭
        ├── settlement_tab.tsx                   # 정산 탭
        ├── settlement_manager_fields.tsx        # 담당자 칸
        ├── settings_tab.tsx                     # 담당자 칸 저장
        ├── audit_lines.ts                       # 새 문장
        ├── recognition_admin.scss
        └── *.test.tsx
```

**Structure Decision**: 008~019처럼 기능 파일을 따로 둔다.
- 달 경계와 CSV는 순수 함수로 두어 단위 시험한다. 합계와 원화 고정은 실제 DB로 시험한다.
- 담당자 추가·제외의 감사 비교는 리워드 담당자와 공통 함수로 묶는다.

## 화면 설계

frontend-design 규칙을 적용했다. 기존 칭찬 관리 화면에 탭을 더하는 일이라 새 팔레트·글꼴은 정하지 않는다. 배치·문구·원칙은 [contracts/ui.md](contracts/ui.md)에 있다.

- 쓰는 사람은 한 달에 한 번 들어와 숫자를 확인하고 파일을 받는다. 달 고르기와 CSV 단추를 한 줄에 둔다.
- 지금 값과 고른 달의 값을 두 묶음으로 나눈다. 승인된 스케치는 "지급 예정"을 달 합계 아래에 두었지만, 달과 상관없는 값이라 미교환 잔액과 함께 윗묶음으로 옮겼다.
- 금액이 없는 까닭은 글로 보인다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: "nothing missing"(2026-12-20).
- frontend-design: 이 절과 contracts/ui.md 5절에 썼다. 기존 공식의 확장이라 팔레트·글꼴 단계는 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. 표·선택 칸·담당자 칸은 기존 공식이 정한다.
- web-design-guidelines: 구현 뒤 정산 탭, 담당자 칸, 패널 포인트 탭 변경 파일을 검토한다. 브라우저 확인과 동작 시험은 따로 적는다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `020-krw-settlement`, `master` `4ea0af3` 위 명세 커밋 `110e6e8`
- 관련 지침과 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, constitution, `.specify/implementation-discipline.md`, `spec-docs/design.md`. using-git-worktrees, executing-plans, test-driven-development, requesting/receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch, web-design-guidelines
- 영역별 변경 순서([tasks.md](tasks.md)와 같다): 마이그레이션·달 계산·권한 판정 → 정산 읽기 저장소·API·탭 → 원화 가치 저장·감사 → CSV·내려받기 → 담당자 저장·설정 API·담당자 칸 → 끈 팀의 `/points/me`·패널 포인트 탭 → 무변경 확인 → 문서(HANDOFF, 03-roadmap, 02-design 5.5·7)
- worktree: 계획 산출물을 커밋한 뒤 `.worktrees/020-krw-settlement`를 만든다. 지금 메인 체크아웃이 이 브랜치를 쓰므로 먼저 메인 체크아웃을 `master`로 돌린다. `.specify/feature.json`은 worktree에서 다시 쓴다
- 실행 방식: executing-plans(순차, TDD). tasks.md의 ID를 원장 `.superpowers/sdd/tasks/progress.md`에 쓴다
- 리뷰: 구현 뒤 독립 서브에이전트 한 번. Review Focus: 지급 트랜잭션의 원화 가치와 기존 동작 무변경, 달 경계·날짜 문자열, 합계와 줄의 일치, BIGINT 계산, 권한 표의 모든 칸, 응답의 정보 최소화(이메일·메모·처리한 사람), CSV 수식 막기와 사람 조회 실패, 담당자 감사의 원자성, 끈 팀 응답의 호환성, 로그의 금액 노출
- 원본 충돌: `server/api.go` 등록 한 줄. 나머지는 포크 파일
- 기준선·게이트: 구현 전 `make test`(DB 있음) 기준선, 끝에 `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`, `make dist`, `npx jest src/styles`, quickstart 1~4
- 승인이 필요한 일: 로컬 서버 배포, 로컬 DB에 SQL 쓰기(시험 줄 만들기·정리), push, PR, `master` 반영을 각각 묻는다
- 재현: 저장소 상대 경로와 quickstart의 명령만 쓴다. DB 연결 값은 명령줄 환경 변수로만 준다
