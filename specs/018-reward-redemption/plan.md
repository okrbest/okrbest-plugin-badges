# Implementation Plan: 리워드 교환

**Branch**: `018-reward-redemption` | **Date**: 2026-12-17 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/018-reward-redemption/spec.md`

## Summary

017 장부 위에 리워드 카탈로그와 교환 신청을 더한다.

- **데이터:** 마이그레이션 `000011_rewards`로 담당자·항목·이미지·신청 표를 만들고 장부 종류 CHECK를 넓힌다(research R13, [data-model.md](data-model.md)).
- **신청:** 항목 행 → 신청자 잔액 행 순서로 잠그고, DB 시계로 교환할 수 있는 포인트(15분 안 포인트 제외)·재고·기간 한도·가격을 확인한 뒤 신청·재고·장부·잔액을 한 트랜잭션에 쓴다(R1·R2·R3·R5·R6·R7).
- **처리:** 신청 행을 잠가 상태 전환을 검사하고, 반려·취소는 같은 트랜잭션에서 환불·재고를 되돌린다(R4).
- **017 변경:** 포인트가 있는 칭찬의 취소·15분 안 삭제는 잔액 잠금 뒤 DB 시계로 15분을 다시 판정한다(R2, spec FR-025).
- **권한:** 016 인사 담당자 방식으로 `rr_reward_managers`와 `rewardAccessFor`를 둔다(R8). 처리할 사람과 알림 대상은 R9.
- **이미지:** multipart 업로드, 내용으로 형식 확인, DB 저장, 버전 주소로 전송(R10).
- **화면:** 패널 "리워드" 탭, 관리 "리워드"·"교환 신청" 탭, 설정 "리워드 담당자" 칸, 포인트 탭 내역 줄([contracts/ui.md](contracts/ui.md)).
- **알림:** 신청자 다섯 단계와 담당자 새 신청 DM(R11, [contracts/messages.md](contracts/messages.md)).

기술 결정은 [research.md](research.md), 계약은 [contracts/api.md](contracts/api.md)·[contracts/messages.md](contracts/messages.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx, lib/pq, go-i18n 카탈로그, react-intl. 이미지 확인은 표준 라이브러리 `image/png`·`image/jpeg`. 새 의존성 없음.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000011_rewards`: `rr_reward_managers`, `rr_rewards`, `rr_reward_images`(BYTEA), `rr_redemptions`, `rr_point_ledger_kind_check` 재작성

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`, 이 기능의 테스트 DB 컨테이너), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 패널·관리 화면은 웹·데스크톱, DM은 모든 클라이언트

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**:
- 신청 트랜잭션: 행 잠금 2개, 15분 합계 1회(`idx_rr_recognition_recipients_user` + 칭찬 PK), 기간 한도 수 1회(인덱스), 삽입 2개, 갱신 2개.
- 카탈로그 목록: 이미지 테이블을 읽지 않는다. 팀당 항목은 수십 개 규모로 페이지 없이 한 번에 읽는다.
- 이미지 전송: 버전 주소에 1년 캐시라 같은 이미지를 다시 받지 않는다.

**Constraints**:
- 배포한 `000001`~`000010`을 고치지 않는다.
- 원본 소유 파일 `server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `components/rhs/`, `components/user_popover/`는 바꾸지 않는다. `server/api.go`에는 `initializeRewardsAPI(apiRouter)` 등록 한 줄만 더한다.
- 017 파일 `sqlstore/points_store.go`, `sqlstore/recognition_card_store.go`, `sqlstore/recognition_store.go`, `recognition_card_api.go`, `recognition_card_hooks.go`를 FR-025 범위만 바꾼다. 포인트 없는 칭찬과 포인트 꺼진 팀의 동작은 그대로다(기존 테스트가 회귀 검사).
- 잔액·가격 값을 로그와 오류 문자열에 쓰지 않는다.
- 모든 문자열 ko·en(원칙 VIII).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명, 항목 수십 개, 신청은 월 수백 건 규모.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `018-reward-redemption` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 마이그레이션 `000011`. 저장은 `sqlstore/`(트랜잭션 패턴), 권한은 016 `celebration_access.go` 방식, 장부는 017 도우미 재사용. 원본 소유 파일은 `api.go` 등록 한 줄뿐 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`, 스타일 규칙 검사 |
| IV. 증거로 설명 | 통과 | SC-001·002·005·006은 실제 DB·서버 테스트, SC-003·004는 로컬 브라우저, SC-007은 게이트로 확인해 `verification.md`에 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계(빌더 점검 포함) → spec → 이 plan → tasks → (analyze) → implement(worktree, TDD, 리뷰, 검증, converge, finishing). clarify는 설계 단계에서 질문을 마쳐 건너뛴다 |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `badges.server.rr.reward.dm.*`와 API 오류 문구, 웹앱 `rr.rewards.*`·`rr.redemptions.*`·`rr.panel.tab_rewards`·`rr.admin.tab_rewards*`·`rr.settings.reward_managers*` ko·en |
| IX. OKR.BEST 디자인 | 통과 | 패널 탭은 010·017 공식, 관리 탭과 모달은 값 탭 공식, 담당자 칸은 016 공식. 새 값은 `spec-docs/design.md` "쓰는 값"에서만 고르고 규칙 검사를 돌린다 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/018-reward-redemption/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api.md           # 카탈로그·이미지·신청·처리 API, 설정·/points/me 확장
│   ├── messages.md      # DM과 오류 문구
│   └── ui.md            # 패널 리워드 탭, 관리 탭 두 개, 담당자 칸
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000011_rewards.{up,down}.sql
│   ├── points_store.go                 # addPointLine 참조 종류, 교환 종류 상수, DB 시계, refund의 15분 재판정
│   ├── recognition_card_store.go       # CancelRecognition: 15분 창을 받아 넘김
│   ├── recognition_store.go            # DeleteRecognition: 같음
│   ├── reward_store.go                 # 담당자, 항목, 이미지
│   ├── redemption_store.go             # 신청, 전환, 목록, 교환할 수 있는 포인트
│   └── *_test.go                       # 동시 시험 포함
├── reward_store.go                     # RewardStore 인터페이스(RecognitionStore에 포함)
├── reward_access.go                    # rewardAccessFor, 담당자 검사, 처리할 사람·알림 대상
├── rewards.go                          # 기간 시작, 항목 검증, 이미지 검사
├── rewards_api.go                      # /rewards, /rewards/{id}/image, /redemptions
├── rewards_notify.go                   # DM
├── recognition_api.go                  # 설정 reward_managers, can_manage_rewards
├── recognition_card_api.go             # 취소 409 매핑
├── recognition_card_hooks.go           # 15분 경계 삭제 처리
├── points_api.go                       # redeemable, pending_recent, open_redemptions, reward_name
├── api.go                              # initializeRewardsAPI 등록 한 줄
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts                   # rewards·redemptions·image 호출
    ├── types/recognition.ts            # Reward, Redemption, MyPoints 확장
    ├── types/general.ts                # PanelTab 'rewards'
    ├── components/recognition_panel/
    │   ├── panel_tabs.tsx, panel.tsx   # 리워드 탭 노출
    │   ├── rewards_tab.tsx             # 요약·카탈로그·내 신청
    │   ├── redeem_dialog.tsx           # 확인 창
    │   ├── points_tab.tsx              # 교환·환불 줄
    │   └── *.test.tsx
    └── components/recognition_admin/
        ├── tabs.ts, index.tsx, admin_view.tsx   # 탭 두 개
        ├── rewards_tab.tsx, reward_modal.tsx    # 카탈로그 관리
        ├── redemptions_tab.tsx                  # 신청 처리
        ├── reward_manager_fields.tsx            # 설정 담당자 칸
        └── *.test.tsx
```

**Structure Decision**: 008~017처럼 기능 파일을 따로 둔다.
- 차감·환불·재고·한도·15분 규칙은 저장소 트랜잭션 안에 두고 실제 DB로 시험한다(동시 시험 포함). 앱 계층은 기간 시작·입력 검증·이미지 검사를 순수 함수로 둔다.
- 017 경로 변경은 기존 테스트 파일에 사례를 더하고, 포인트 없는 칭찬 사례가 그대로 통과해야 한다.
- 권한·담당자 시험은 016 `celebration_*_test.go` 방식을 잇는다.

## 화면 설계

frontend-design 스킬의 규칙을 적용했다. 기존 패널·관리 화면 공식 안에 탭과 모달을 더하는 일이라 새 시각 방향(색·글꼴)은 정하지 않는다. 배치·문구·원칙은 [contracts/ui.md](contracts/ui.md) 1~6절에 있다.

- 카탈로그는 상점처럼 보이지 않게 한다. 이미지 썸네일만 눈에 띄고, 가격 강조색·할인 띠·재고 경고색은 없다.
- 안 되는 이유는 비활성 단추가 아니라 문장으로 말한다.
- 담당자 화면은 처리할 일(대기)이 먼저다. 칭찬·잔액 정보는 없다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: "nothing missing"(2026-12-17). Claude·Codex·Cursor 모두 세 스킬이 있다.
- frontend-design: 이 절과 contracts/ui.md 6절에 썼다. 기존 공식의 확장이라 팔레트·글꼴 선택 단계는 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. 목록·모달·확인 창은 기존 공식과 `spec-docs/design.md`가 정한다. 구현 중 근거가 더 필요하면 관련 검색만 돌린다.
- web-design-guidelines: 구현 뒤 패널 리워드 탭, 관리 탭 두 개, 모달, 담당자 칸의 변경 파일을 검토한다. 브라우저 확인과 동작 테스트는 따로 적는다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `018-reward-redemption`, `master` `b79eb59` 위 명세 커밋 `1470afb`
- 관련 지침과 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, constitution, `.specify/implementation-discipline.md`, `spec-docs/design.md`. using-git-worktrees, executing-plans, test-driven-development, requesting/receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch, frontend-design, web-design-guidelines
- 영역별 변경 순서: 마이그레이션 → 장부 도우미 확장 → 017 15분 재판정 → 담당자·항목·이미지 저장 → 신청·전환 저장 → 동시 시험 → 권한·설정 API → 카탈로그·이미지 API → 신청·처리 API·DM → `/points/me` 확장 → 웹앱 클라이언트·타입 → 패널 리워드 탭 → 포인트 탭 줄 → 관리 리워드 탭 → 교환 신청 탭 → 담당자 칸 → 문서(HANDOFF, 03-roadmap, 02-design 5.5)
- worktree: 계획 산출물을 커밋한 뒤 `.worktrees/018-reward-redemption`을 만든다. `.specify/feature.json`은 git이 무시하므로 worktree에서 `specs/018-reward-redemption`을 가리키게 다시 쓴다. 테스트 DB 컨테이너는 `badges-test-pg-018`
- 실행 방식: executing-plans(순차, TDD). tasks.md의 ID를 원장 `.superpowers/sdd/tasks/progress.md`에 쓴다
- 리뷰: 구현 뒤 독립 서브에이전트(Opus) 한 번. Review Focus: 트랜잭션 원자성(신청·재고·장부·잔액), 잠금 순서와 교착, DB 시계 15분 판정의 부등호와 017 경로 변경, 상태 전환 경쟁, 요청 키 멱등, 권한(본인 처리 금지, 해제된 담당자, 다른 팀 ID), 이미지 검사와 전송 헤더, 담당자에게 보이는 정보 범위, 로그의 금액 노출, 포인트 꺼진 팀의 무변경
- 원본 충돌: `server/api.go` 등록 한 줄. 나머지는 포크 파일
- 기준선·게이트: 구현 전 `make test`(DB 있음) 기준선, 끝에 `go vet`, `make check-style`, `make test`, `make dist`, `npx jest src/styles`, quickstart 1~5
- 재현: 저장소 상대 경로와 quickstart의 명령만 쓴다. DB 연결 값은 명령줄 환경 변수로만 준다
