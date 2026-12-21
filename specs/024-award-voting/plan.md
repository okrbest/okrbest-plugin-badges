# Implementation Plan: 시상 투표와 보너스 포인트

**Branch**: `024-award-voting` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/024-award-voting/spec.md`

## Summary

023 시상에 선정 방식(위원 선정·투표)과 수상 보너스 포인트를 더한다.

- **회차:** 열 때 선정 방식·보너스·투표 마감을 복사한다. 투표 회차는 추천 마감 뒤 `voting` 상태를 거친다. 결정 가능한 시각은 한 곳에서 계산한다(research R1·R2).
- **투표:** 새 표 `rr_award_votes`. 회차를 잠근 트랜잭션에서 한 사람 한 표를 넣고 고친다(R4). 후보 API는 이름만, 득표수는 위원에게 투표 뒤에만(R5·R6).
- **보너스:** 확정 트랜잭션에서 장부 `award_bonus`, 잔액, 감사 줄을 함께 쓴다. 칭찬 포인트와 섞지 않는다(R7·R8).
- **API와 화면:** [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md), [contracts/messages.md](contracts/messages.md).

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public, sqlx, lib/pq, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL. 새 마이그레이션 `000017_award_votes`([data-model.md](data-model.md)). 호스트 표는 읽기만 한다.

**Testing**: `go test -race`(PostgreSQL 15 컨테이너, `BADGES_TEST_REQUIRE_DB=true`), jest, golangci-lint v2, 로컬 서버

**Target Platform**: OKR.BEST 서버 플러그인. 화면은 웹·데스크톱. 모바일은 게시물 글

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 투표 1,000건 회차의 위원 목록 2초 안(SC-007)

**Constraints**:
- 배포한 `000001`~`000016`, 원본 소유 파일(`server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `webapp/src/components/rhs/`, `webapp/src/components/user_popover/`), `server/api.go`, `badgesmodel/`을 고치지 않는다.
- 감사 표, 장부, `rr_departed_settlements`는 코드에서 UPDATE·DELETE하지 않는다. 호스트 표는 읽기만 한다.
- 023 위원 선정 회차와 포인트를 끈 팀의 동작이 그대로다(FR-020).
- 표, 추천 관계, 사람과 금액의 짝을 로그와 오류 문자열에 쓰지 않는다(FR-021).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `024-award-voting` 브랜치와 worktree, fast-forward 반영 |
| II. 기존 아키텍처 | 통과 | 새 번호 마이그레이션, 023 작업·결정 경로와 017 장부 함수 재사용 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. Makefile 게이트 |
| IV. 증거로 설명 | 통과 | SC-002~007은 실제 DB·API 시험, SC-001은 로컬 브라우저, SC-008은 게이트 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 설계 질문을 생략해 brainstorming을 짧게 끝냈고 clarify는 건너뛴다(spec Clarifications에 판단 기록) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어 |
| VIII. 다국어 | 통과 | 서버·웹앱 문구 ko·en |
| IX. OKR.BEST 디자인 | 통과 | 기존 라디오·숫자 칸·칩·대화상자 공식. 새 색 없음 |

위반 없음.

## Project Structure

### Documentation (this feature)

```text
specs/024-award-voting/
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
│   ├── migrations/000017_award_votes.{up,down}.sql
│   ├── award_store.go                # 프로그램·회차 새 열, 투표 안내 단계
│   ├── nomination_store.go           # 결정 가능 시각, 확정 때 보너스
│   ├── vote_store.go, vote_store_test.go   # 표 넣기·거두기, 내 표, 후보, 득표수
│   ├── points_store.go, audit_store.go     # 새 종류·동작 상수, 내역 줄의 시상 이름
│   └── recognition_card_store.go     # 카드의 award.bonus_points
├── award_store.go                    # 인터페이스·어댑터
├── award_schedule.go                 # 투표 마감, 기간 검사
├── award_job.go                      # 투표 안내, 투표 뒤 위원 DM
├── award_programs_api.go             # 선정 방식·투표 기간·보너스
├── awards_api.go                     # voting 상태, 후보·투표 API, 득표수
├── award_publish.go                  # 카드·DM의 보너스
├── points_api.go, points_admin_api.go, audit_api.go   # 내역·감사 줄
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts, types/recognition.ts
    └── components/
        ├── awards/                   # 투표 대화상자, 안내 카드, 선정 대화상자 득표수
        ├── recognition_admin/        # award_modal(선정 방식·보너스), awards_tab 요약, point_entry_row, audit_lines
        ├── recognition_panel/        # awards_tab 투표 상태, points_tab 줄
        └── recognition_card/         # +NP 칩
```

**Structure Decision**: 023 파일을 넓히고, 투표 저장소만 새 파일로 둔다.

## 화면 설계

frontend-design 원칙 가운데 기존 화면에 맞는 것만 쓴다. 팔레트·글꼴 단계는 건너뛴다. 이번 화면의 중심은 비밀 투표에 대한 믿음이다. 그래서 투표 대화상자는 장식 없이 후보 이름과 "아무도 볼 수 없어요" 한 줄만 보이고, 득표수는 위원 화면에만 나온다. 보너스는 이미 있는 포인트 칩과 내역 줄 공식으로 보인다. 설계는 [contracts/ui.md](contracts/ui.md)에 있다.

**UI 스킬 사용 기록**: `check-ui-skills.mjs` 결과는 verification.md T001 절에 적는다. ui-ux-pro-max는 기존 공식을 쓰므로 검색하지 않는다. web-design-guidelines는 구현 뒤 변경 파일을 검토한다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 기준: `master` `bdf3573`. worktree `.worktrees/024-award-voting`
- 순서: 마이그레이션·저장소 → 일정·작업 → 관리자 API → 투표 API → 확정·보너스 → 카드·내역·감사 → 웹앱 관리자 → 투표 화면 → 패널·선정·카드 → 무변경 확인 → 게이트·리뷰 → 로컬 확인 → 문서
- 실행 방식: executing-plans(순차, TDD). 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 투표 기간 경계(추천 마감 시각, 투표 마감 시각, 시간대), 투표 중 득표수·투표자가 새는 길(응답, 로그, 오류, 관리자 화면), 한 사람 두 표, 투표와 확정의 경합, 동시 확정에서 보너스 두 번, 확정은 남고 보너스가 빠지는 길, 포인트 꺼진 팀, 보너스가 15분 취소·월 사용량·남용 검토에 섞이는 길, 023 위원 선정 회차의 무변경, 다음 회차와 투표 기간 겹침, 끝낸 프로그램의 위원 바꾸기
- 기준선: Go 1,264, jest 641(이 worktree에서 다시 확인)
- 승인이 필요한 일: 로컬 서버 배포, 로컬 DB SQL, push, PR, `master` 반영을 각각 묻는다
- 문서: HANDOFF(023 반영 완료 표기 포함)·로드맵, 02-design 5.6·7절
