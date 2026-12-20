# Implementation Plan: 떠난 사람의 포인트 정산

**Branch**: `022-departed-points` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/022-departed-points/spec.md`

## Summary

포인트 관리 탭에 떠난 사람의 남은 포인트 목록과 정산을 더하고, 지급한 정산을 020 정산 자료에 합친다.

- **판정:** 저장하지 않고 호스트의 계정·팀 구성원 표를 읽는다(research R1·R2).
- **정산:** 정산 행, 장부 줄, 감사 줄을 한 트랜잭션에 쓴다(R3·R4, [data-model.md](data-model.md)).
- **정산 자료:** 지급 줄을 읽는 SQL 조각 하나를 합계·목록·CSV가 함께 쓴다(R6).
- **API와 화면:** [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md), [contracts/messages.md](contracts/messages.md).

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public, sqlx, lib/pq, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL. 새 마이그레이션 `000015_departed_settlements`. 호스트의 `users`·`teammembers`는 읽기만 한다.

**Testing**: `go test -race`(PostgreSQL 15 컨테이너 `badges-test-pg-022`, `BADGES_TEST_REQUIRE_DB=true`), jest, golangci-lint v2, 로컬 서버

**Target Platform**: OKR.BEST 서버 플러그인. 화면은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 1,000명 중 200명이 떠난 팀에서 목록 2초 안(SC-006)

**Constraints**:
- 배포한 `000001`~`000014`, 원본 소유 파일, `server/api.go`를 고치지 않는다.
- 떠난 사람의 포인트가 없으면 기존 응답이 그대로다(FR-015).
- 사람과 금액을 짝지어 로그에 쓰지 않는다(FR-016). 경로에 사용자 ID만 있고 금액은 본문에 있다.

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `022-departed-points` 브랜치와 worktree, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 번호 마이그레이션, `sqlstore/` 트랜잭션, `addPointLine`·`addAuditLines` 재사용. `badgesmodel/` 변경 없음 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. Makefile 게이트 |
| IV. 증거로 설명 | 통과 | SC-001·002·004·005·006은 실제 DB·API 시험, SC-003은 로컬 브라우저, SC-007은 게이트 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 설계 판단을 맡겨 brainstorming과 clarify를 짧게 끝냈다(spec Clarifications) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어 |
| VIII. 다국어 | 통과 | 서버·웹앱 문구 ko·en |
| IX. OKR.BEST 디자인 | 통과 | 기존 목록·대화상자 공식. 새 색 없음 |

위반 없음.

## Project Structure

### Documentation (this feature)

```text
specs/022-departed-points/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/{api,messages,ui}.md
├── checklists/requirements.md
├── tasks.md
└── verification.md
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000015_departed_settlements.{up,down}.sql
│   ├── departed_store.go, departed_store_test.go
│   ├── settlement_store.go             # 지급 줄에 정산 합치기
│   ├── points_store.go, audit_store.go # 새 종류
├── departed_store.go                   # 인터페이스·어댑터
├── departed_api.go, departed_api_test.go
├── points_admin_api.go                 # 라우트, 내역 본문 공용화
├── points_api.go                       # 본인 내역에서 처리자 숨김
├── settlement_api.go                   # departed 값, CSV 이름
├── recognition_store.go, recognition.go
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts, types/recognition.ts
    └── components/
        ├── recognition_admin/
        │   ├── departed_section.tsx, departed_section.test.tsx
        │   ├── departed_dialog.tsx
        │   ├── point_entry_row.tsx     # points_admin_tab에서 추출
        │   ├── points_admin_tab.tsx, audit_lines.ts, settlement_tab.tsx
        │   └── recognition_admin.scss
        └── recognition_panel/points_tab.tsx
```

**Structure Decision**: 기능 파일을 따로 두고 기존 파일에는 연결만 더한다.

## 화면 설계

frontend-design의 원칙 가운데 기존 화면에 맞는 것만 쓴다. 새 구획은 021 구획의 공식을 그대로 쓰고 팔레트·글꼴 단계는 건너뛴다. 조심할 곳은 되돌릴 수 없는 정산이다. 그래서 결과를 미리 고르지 않고, 두 결과가 정산 자료에 들어가는지 바로 아래에 적는다.

**UI 스킬 사용 기록**: `check-ui-skills.mjs` "nothing missing"(2026-12-20). ui-ux-pro-max는 기존 공식을 쓰므로 검색하지 않는다. web-design-guidelines는 구현 뒤 변경 파일을 검토한다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 기준: `master` `2355fa5`, 명세 커밋 `77872bd`. worktree `.worktrees/022-departed-points`
- 순서: 마이그레이션·종류 → 목록·내역 → 정산 → 정산 자료 → 무변경 확인 → 게이트·리뷰 → 문서
- 실행 방식: executing-plans(순차, TDD). 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 떠난 사람 판정의 경계, 잔액 잠금과 동시 정산, 환불 뒤 재정산, 15분 포인트, 메모가 본인에게 새는 길, 정산 합계·목록·CSV의 일치, 금액이 로그에 남는 길, 기존 응답 무변경
- 기준선: Go 1,068, jest 546(021 최종, 이 worktree에서 다시 확인)
- 승인이 필요한 일: 로컬 서버 배포, 로컬 DB SQL, push, PR, `master` 반영을 각각 묻는다
- 문서: HANDOFF·로드맵(021 반영 상태 포함), 02-design 5.5·6·7절
