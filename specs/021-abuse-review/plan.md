# Implementation Plan: 상호 지급 검토 목록

**Branch**: `021-abuse-review` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/021-abuse-review/spec.md`

## Summary

019 포인트 관리 탭에 최근 30일 동안 포인트를 자주 주고받은 두 사람의 목록과 확인 처리를 더한다.

- **계산:** 저장하지 않고 공개 칭찬에서 그때그때 센다(research R1·R2).
- **확인:** 짝마다 어디까지 확인했는지 한 행을 두고, 누가 왜 확인했는지는 감사 줄에 같은 트랜잭션으로 남긴다(R3~R5, [data-model.md](data-model.md)).
- **API:** `GET /points/reviews`, `GET /points/reviews/recognitions`, `POST /points/reviews`([contracts/api.md](contracts/api.md)).
- **화면:** 포인트 관리 탭의 새 구획과 확인 대화상자([contracts/ui.md](contracts/ui.md), [contracts/messages.md](contracts/messages.md)).

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public, sqlx, lib/pq, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL. 새 마이그레이션 `000014_mutual_reviews`

**Testing**: `go test -race`(PostgreSQL 15 컨테이너 `badges-test-pg-021`, `BADGES_TEST_REQUIRE_DB=true`), jest, golangci-lint v2, 로컬 서버

**Target Platform**: OKR.BEST 서버 플러그인. 화면은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 1,000명, 30일 칭찬 10,000건에서 목록 2초 안(SC-004)

**Constraints**:
- 배포한 `000001`~`000013`과 원본 소유 파일을 고치지 않는다. 라우트는 `initializePointsAdminAPI`에 더하므로 `server/api.go`도 바뀌지 않는다.
- 칭찬 보내기, 장부, 교환, 알림 경로를 바꾸지 않는다(FR-013).
- 두 사람을 짝지은 정보를 로그에 쓰지 않는다(FR-014).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `021-abuse-review` 브랜치와 worktree, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 번호 마이그레이션, `sqlstore/` 트랜잭션, `addAuditLines`, `webapp/src/client/`. `badgesmodel/` 변경 없음 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. Makefile 게이트 |
| IV. 증거로 설명 | 통과 | SC-001·002·004·005는 실제 DB·API 시험, SC-003은 로컬 브라우저, SC-006은 게이트 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 설계 판단을 맡겨 brainstorming과 clarify를 짧게 끝냈다(spec Clarifications) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어 |
| VIII. 다국어 | 통과 | 서버·웹앱 문구 ko·en |
| IX. OKR.BEST 디자인 | 통과 | 기존 목록·대화상자 공식. 새 색 없음 |

위반 없음.

## Project Structure

### Documentation (this feature)

```text
specs/021-abuse-review/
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
│   ├── migrations/000014_mutual_reviews.{up,down}.sql
│   ├── mutual_review_store.go, mutual_review_store_test.go
│   └── audit_store.go                  # 새 종류·동작, 사람 거르기
├── mutual_review_store.go              # 인터페이스·어댑터
├── mutual_review_api.go, mutual_review_api_test.go
├── points_admin_api.go                 # 라우트 등록
├── recognition_store.go                # 인터페이스 끼우기
├── recognition.go                      # 오류 ID와 i18n 키 연결
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts, types/recognition.ts
    └── components/recognition_admin/
        ├── mutual_review_section.tsx, mutual_review_section.test.tsx
        ├── mutual_review_dialog.tsx
        ├── points_admin_tab.tsx        # 구획 끼우기, 감사 종류
        ├── audit_lines.ts
        └── recognition_admin.scss
```

**Structure Decision**: 기능 파일을 따로 두고 기존 파일에는 연결만 더한다.

## 화면 설계

frontend-design을 적용했다. 기존 화면의 구획 하나라 팔레트·글꼴 단계는 건너뛴다. 원칙은 하나다. 단서를 판정처럼 보이지 않게 한다. 그래서 경고색, 점수, 순위, 탭의 건수 배지를 쓰지 않고 세는 기준과 한계를 목록 위에 글로 적는다.

**UI 스킬 사용 기록**: `check-ui-skills.mjs` "nothing missing"(2026-12-20, 같은 세션). ui-ux-pro-max는 기존 공식을 쓰므로 검색하지 않는다. web-design-guidelines는 구현 뒤 변경 파일을 검토한다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 기준: `master` `52a9cdc`, 명세 커밋 `1878425`. worktree `.worktrees/021-abuse-review`
- 순서: 마이그레이션·감사 → 목록 저장소·API·구획 → 근거 → 확인 저장소·API·대화상자 → 무변경 확인 → 게이트·리뷰 → 문서
- 실행 방식: executing-plans(순차, TDD). 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 감사 메시지 정보가 새는 길, 기준 경계, 확인 뒤 다시 세기와 동시 확인, 자기 줄 거부, 감사 원자성과 사람 거르기, 로그, 기존 경로 무변경
- 기준선: Go 1,026, jest 526(020 최종)
- 승인이 필요한 일: 로컬 서버 배포, 로컬 DB SQL, push, PR, `master` 반영을 각각 묻는다
- 문서: HANDOFF·로드맵(020 반영 상태 포함), 02-design 5.5·6·7절
