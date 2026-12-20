# Implementation Plan: 시상 프로그램(추천과 위원 선정)

**Branch**: `023-award-programs` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/023-award-programs/spec.md`

## Summary

시상 프로그램, 회차, 추천, 위원 선정, 공개 수상 카드를 더한다.

- **일정:** 기준 추천 기간과 회차 번호로 날짜를 계산하고, 매일 9시 작업과 저장이 같은 함수로 회차를 연다(research R1·R2·R5).
- **한 번만 보내기:** 회차의 시각 칸을 먼저 차지하고 보낸다(R4).
- **수상 카드:** 봇이 보낸 기존 공개 칭찬이다. id를 확정 때 만들어 실패해도 이어 간다(R7·R8).
- **API와 화면:** [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md), [contracts/messages.md](contracts/messages.md).

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public, sqlx, lib/pq, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL. 새 마이그레이션 `000016_awards`. 호스트 표는 읽기만 한다.

**Testing**: `go test -race`(PostgreSQL 15 컨테이너 `badges-test-pg-023`, `BADGES_TEST_REQUIRE_DB=true`), jest, golangci-lint v2, 로컬 서버

**Target Platform**: OKR.BEST 서버 플러그인. 화면은 웹·데스크톱. 모바일은 게시물 글

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 추천 1,000건 목록 2초 안(SC-007)

**Constraints**:
- 배포한 `000001`~`000015`, 원본 소유 파일, `badgesmodel/`을 고치지 않는다. `server/api.go`도 고치지 않고 라우트는 `initializeCelebrationAPI`에서 이어 등록한다.
- 시상을 쓰지 않는 팀의 기존 응답이 그대로다(FR-018).
- 추천 사유와 추천 관계를 로그와 오류 문자열에 쓰지 않는다(FR-019).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `023-award-programs` 브랜치와 worktree, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 번호 마이그레이션, 기존 실행기·칭찬·배지 경로 재사용 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. Makefile 게이트 |
| IV. 증거로 설명 | 통과 | SC-003~007은 실제 DB·API 시험, SC-001·002는 로컬 브라우저, SC-008은 게이트 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 설계 판단을 맡겨 brainstorming과 clarify를 짧게 끝냈다(spec Clarifications) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어 |
| VIII. 다국어 | 통과 | 서버·웹앱 문구 ko·en |
| IX. OKR.BEST 디자인 | 통과 | 기존 탭·카드·대화상자 공식. 새 색 없음 |

위반 없음.

## Project Structure

### Documentation (this feature)

```text
specs/023-award-programs/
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
│   ├── migrations/000016_awards.{up,down}.sql
│   ├── award_store.go, award_store_test.go
│   └── weekly_store.go               # 수상 카드를 통계에서 빼기, 요약의 시상 이름
├── award_store.go                    # 인터페이스·어댑터
├── award_schedule.go                 # 회차 날짜(순수 함수)
├── award_job.go                      # 열기, 안내, 독려, 마감, 다시 올리기
├── award_publish.go                  # 수상 카드
├── award_access.go                   # 대상과 위원
├── award_programs_api.go             # 관리자
├── awards_api.go                     # 구성원·위원
├── celebration_api.go                # 라우트 연결
├── recognition_store.go, recognition.go, recognition_card.go, notification_kinds.go, weekly_summary.go
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts, types/{recognition,general}.ts
    └── components/
        ├── awards/                   # 추천 대화상자, 선정 대화상자, 안내 카드
        ├── recognition_admin/        # awards_tab.tsx, award_modal.tsx, tabs.ts, admin_view.tsx, index.tsx
        ├── recognition_panel/        # awards_tab.tsx, panel_tabs.tsx, panel.tsx, index.tsx
        └── recognition_card/         # 제목, 카드 등록
```

**Structure Decision**: 기능 파일을 따로 두고 기존 파일에는 연결만 더한다.

## 화면 설계

frontend-design의 원칙 가운데 기존 화면에 맞는 것만 쓴다. 팔레트·글꼴 단계는 건너뛴다. 기억에 남을 자리는 수상 카드 하나이고, 주인공은 장식이 아니라 동료들이 쓴 추천 사유다. 조심할 곳은 되돌릴 수 없는 확정과 공개되는 사유다. 그래서 확정은 한 번 더 묻고, 추천 화면은 공개 범위를 먼저 알린다.

**UI 스킬 사용 기록**: `check-ui-skills.mjs` "nothing missing"(2026-12-20). ui-ux-pro-max는 기존 공식을 쓰므로 검색하지 않는다. web-design-guidelines는 구현 뒤 변경 파일을 검토한다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 기준: `master` `320937a`. worktree `.worktrees/023-award-programs`
- 순서: 마이그레이션·저장소 → 일정·작업 → 관리자 → 추천 → 선정·카드 → 패널 → 무변경 확인 → 게이트·리뷰 → 문서
- 실행 방식: executing-plans(순차, TDD). 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 회차 날짜의 경계(말일, 시간대, 꺼졌던 기간), 안내·DM·카드의 중복과 누락, 동시 확정, 위원이 아닌 사람에게 추천이 새는 길, 팀을 떠난 시스템 관리자, 대상 부서를 읽지 못할 때, 배지 권한 우회, 봇이 보낸 칭찬이 통계·카드·취소에 주는 영향, 사유가 로그에 남는 길, 기존 응답 무변경
- 기준선: Go 1,120, jest 570(이 worktree에서 확인)
- 승인이 필요한 일: 로컬 서버 배포, 로컬 DB SQL, push, PR, `master` 반영을 각각 묻는다
- 문서: HANDOFF·로드맵(022 반영 상태와 단계 순서 포함), 02-design 5.6·6·7절
