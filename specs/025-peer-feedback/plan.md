# Implementation Plan: 동료 피드백

**Branch**: `025-peer-feedback` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/025-peer-feedback/spec.md`

## Summary

동료끼리 짧은 실명 피드백을 요청하고, 응답하고, 먼저 준다. 좋았던 점은 준 사람이 동의하면 공개 칭찬이 된다.

- **저장:** 새 표 세 개(요청, 요청 대상, 피드백). 응답 한 번과 마감은 DB 시계로 잠근 트랜잭션에서 본다(research R1~R4).
- **알림:** 요청·응답·동의 DM은 바로 보낸다. 마감 알림과 닫기는 매일 9시 작업이 한 번씩 차지하고 보낸다(R5~R7).
- **공개:** 공개 상태를 조건부로 차지한 호출만 008의 공개 칭찬 경로로 칭찬을 올린다(R8~R10).
- **화면:** 패널 "피드백" 탭, 대화상자 셋, DM 카드 둘, 메시지 메뉴 하나. 주간 요약에 한 줄(R11~R14).
- **API와 화면:** [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md), [contracts/messages.md](contracts/messages.md).

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public, sqlx, lib/pq, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL. 새 마이그레이션 `000018_feedback`([data-model.md](data-model.md)). 호스트 표는 읽기만 한다.

**Testing**: `go test -race`(PostgreSQL 15 컨테이너, `BADGES_TEST_REQUIRE_DB=true`), 서버 패키지는 메모리 가짜 저장소, jest, golangci-lint v2, 로컬 서버

**Target Platform**: OKR.BEST 서버 플러그인. 화면은 웹·데스크톱. 모바일은 DM 글

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 피드백 1,000건인 사람의 탭 2초 안(SC-007)

**Constraints**:
- 배포한 `000001`~`000017`, 원본 소유 파일(`server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `webapp/src/components/rhs/`, `webapp/src/components/user_popover/`), `server/api.go`, `badgesmodel/`을 고치지 않는다. 라우트는 `initializeCelebrationAPI` 사슬, 저장소는 `RecognitionStore`에 끼운다.
- 감사 표, 장부, `rr_departed_settlements`는 코드에서 UPDATE·DELETE하지 않는다. 이번 기능은 이 표들을 쓰지 않는다.
- 피드백 내용과 사람 짝을 로그와 오류 문자열에 쓰지 않는다(FR-021).
- 기존 칭찬·시상·포인트·주간 요약 동작이 그대로다(FR-020). 기존 테스트는 가짜 저장소 메서드 추가와 목록 길이 값만 바꾼다.

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `025-peer-feedback` 브랜치와 worktree, fast-forward 반영 |
| II. 기존 아키텍처 | 통과 | 새 번호 마이그레이션, 023 작업 차지 방식, 008 공개 칭찬 경로, 014 주간 요약 재사용 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. Makefile 게이트 |
| IV. 증거로 설명 | 통과 | SC-002~007은 DB·API 시험, SC-001은 로컬 브라우저, SC-008은 게이트 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 판단을 맡겨 brainstorming을 짧게 끝냈고 clarify는 건너뛴다(spec Clarifications에 열세 판단 기록). analyze도 건너뛰고 수렴 확인에서 대조한다 |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어 |
| VIII. 다국어 | 통과 | 서버·웹앱 문구 ko·en |
| IX. OKR.BEST 디자인 | 통과 | 기존 패널·칩·대화상자·combobox 공식. 새 색 없음 |

위반 없음.

## Project Structure

### Documentation (this feature)

```text
specs/025-peer-feedback/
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
│   ├── migrations/000018_feedback.{up,down}.sql
│   ├── feedback_store.go, feedback_store_test.go   # 요청·응답·먼저 주기·공개 상태·목록·작업 차지
│   └── weekly_store.go               # 주간 요약 받는 사람과 피드백 수
├── feedback_store.go                 # FeedbackStore 인터페이스·어댑터(RecognitionStore에 끼움)
├── feedback_api.go                   # API(initializeCelebrationAPI 사슬에서 등록)
├── feedback_notify.go                # 요청·응답·먼저 주기·동의 DM
├── feedback_publish.go               # 동의 → sendPublicRecognition
├── feedback_job.go                   # 마감 알림·닫기(notificationJobs)
├── weekly_summary.go                 # 피드백 줄
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts, types/recognition.ts, types/general.ts, actions, reducers, constants
    └── components/
        ├── feedback/                 # 탭, 대화상자 셋, DM 카드 둘, 등록
        ├── recognition_panel/        # 탭 목록에 피드백
        ├── recognition_send/register.tsx   # 메시지 메뉴 "피드백 요청"
        └── recognition_card/register.tsx   # DM 카드 등록
```

**Structure Decision**: 피드백은 새 파일로 두고, 기존 파일은 등록·탭 목록·주간 요약만 넓힌다.

## 화면 설계

frontend-design을 읽었다. 팔레트·글꼴·배치는 OKR.BEST 디자인 시스템과 기존 패널을 따르므로 새로 정하지 않는다(설계 정본이 정한 축). 정할 것은 이 화면에서 무엇을 기억에 남길지다.

- **한 곳에만 힘을 쓴다:** 피드백 한 건의 "좋았던 점"과 "더 좋아질 점"을 다르게 보인다. 좋았던 점은 본문 색에 왼쪽 2px 강조선(기존 강조 토큰), 더 좋아질 점은 보조 글자색으로 그 아래에 둔다. 칭찬에서 온 기능이라 좋은 말이 먼저 눈에 들어오게 한다. 공개 칭찬이 되는 것도 이 칸뿐이라 강조선이 "공개될 수 있는 글"의 표시가 된다.
- **나머지는 조용히:** 목록은 기존 패널 항목 공식, 상태는 기존 칩, 단추는 기존 보조 단추. 장식, 번호, 새 아이콘은 없다.
- **글:** 버튼 이름과 결과 알림이 같은 동사를 쓴다(요청하기 → "요청을 보냈어요", 보내기 → "피드백을 보냈어요", 동의하고 올리기 → "올렸어요"). 빈 화면은 할 일 한 줄로 끝낸다.
- 검토: 위 배치를 다른 패널 탭에 그대로 옮겨도 같은가? 목록 골격은 같다(일관성을 위해 의도함). 다른 점은 두 칸의 위계와 공개 상태 글뿐이고, 이 기능에만 의미가 있다.

설계는 [contracts/ui.md](contracts/ui.md)에 있다.

**UI 스킬 사용 기록**: `check-ui-skills.mjs` 결과(모두 ok)는 verification.md T001 절에 적는다. ui-ux-pro-max는 기존 공식을 쓰므로 검색하지 않는다. web-design-guidelines는 구현 뒤 변경 파일을 검토한다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 기준: `master` `5fa67ee`. worktree `.worktrees/025-peer-feedback`
- 순서: 마이그레이션·저장소 → 요청 API·DM → 응답·먼저 주기 → 목록 API → 마감 작업 → 공개 → 주간 요약 → 웹앱 기반(클라이언트·상태·탭) → 대화상자 → DM 카드·메뉴 → 무변경 확인 → 게이트·리뷰 → 로컬 확인 → 수렴 → 문서 → 마무리
- 실행 방식: executing-plans(순차, TDD). 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 내용이 새는 길(목록·상세·카드 응답, 요청 대상끼리, 관리자, 로그·오류), 마감 경계(due_until, 시간대, 당일 요청 알림), 한 번 응답·동시 응답, 열린 요청 10개의 경합, 동의의 동시성·실패 뒤 되돌림·칭찬 두 개, 더 좋아질 점 공개, 떠난 사람(요청자·대상·준 사람), 칭찬 채널 없음, 공개 칭찬의 포인트·집계, 주간 요약 기존 동작
- 기준선: Go 1,330, jest 677(이 worktree에서 다시 확인)
- 승인이 필요한 일: 로컬 서버 배포, 로컬 DB SQL, push, PR, `master` 반영을 각각 묻는다
- 문서: HANDOFF·로드맵, 02-design 5.7·7절
