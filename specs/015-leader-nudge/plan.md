# Implementation Plan: 리더 독려

**Branch**: `015-leader-nudge` | **Date**: 2026-12-11 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/015-leader-nudge/spec.md`

## Summary

013 정기 실행기와 012 조직 정보 위에 정기 알림 종류 하나를 더한다.

- **격주 일정:** `EvenWeeks`가 014 `Weekly{SameDay}`를 감싸 짝수 ISO 주에만 때로 본다. 꺼진 팀은 `WhenEnabled`로 거른다(research R1).
- **리더 독려 일:** 일 `leader_nudge`가 팀마다 팀원·조직 정보·30일 받은 사람 집합을 한 번씩 읽고 리더별 목록을 메모리에서 나눈다. 목록이 있는 리더마다 013 관문으로 DM을 보낸다(R4~R8).
- **하루 상한 예외:** 013 관문과 `ClaimNotification`에 "상한에 세지 않는 종류"를 더하고 `leader_nudge`에만 쓴다(R2).
- **팀 관리자 설정:** 마이그레이션 `000008_leader_nudge`로 켜기 열 하나를 더하고, 설정 API와 칭찬 관리 설정 탭에 칸을 더한다(R3, R9).

기술 결정은 [research.md](research.md), 데이터는 [data-model.md](data-model.md), 계약은 [contracts/schedule.md](contracts/schedule.md)·[contracts/api.md](contracts/api.md)·[contracts/messages.md](contracts/messages.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx, lib/pq, go-i18n 카탈로그(`fmt.Sprintf` 형식), react-intl. 새 의존성 없음.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000008_leader_nudge`: `rr_team_settings.leader_nudge_enabled`
- 코어 표 `teammembers`·`users`·`bots`와 조직 표는 SELECT만
- 실행 기록은 013 `rr_notification_runs`·`rr_notification_log`를 그대로 쓴다

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`, 컨테이너 `badges-test-pg-015`), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. DM은 모든 클라이언트, 설정 탭과 개인 설정 칸은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 정한 팀 시각부터 10분 안 발송(SC-001, 실행기 5분 간격). 팀마다 읽기는 팀원 1회, 조직 정보 4회, 받은 사람 1회. 리더별 계산은 범위 부서 집합을 리더마다 한 번 만들어 팀원 수 × 리더 수 집합 조회로 끝낸다(팀 5,000명·리더 300명 기준 메모리 계산).

**Constraints**:
- 배포한 `000001`~`000007`을 고치지 않는다.
- 원본 소유 파일(`server/plugin.go`, `server/api.go`, `server/store.go`, `webapp/src/index.tsx`)은 바꾸지 않는다.
- 배지 화면 원본(`components/rhs/`, `components/user_popover/`)과 칭찬 보내기·카드 경로(`recognition_send.go`, `recognition_card.go`, `utils.go`)는 바꾸지 않는다.
- 013 관문 계약이 바뀌므로 `specs/013-notification-foundation/contracts/notification.md` 상한 절, `spec-docs/recognition/02-design.md` 5.9, `spec-docs/recognition/HANDOFF.md`를 함께 고친다.
- 모든 문자열 ko·en(원칙 VIII). DM·화면은 사용자 언어.
- 목록에 받은 수·순위를 넣지 않는다.

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명. 리더당 2주에 DM 1건 이하.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `015-leader-nudge` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 마이그레이션 `000008`. 저장은 `sqlstore/`, 일정·일은 `server/notification_*.go`·`server/leader_nudge*.go`, API는 기존 포크 파일. 원본 소유 파일 변경 없음 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`, 스타일 규칙 검사 |
| IV. 증거로 설명 | 통과 | SC-001~SC-004는 일정·목록·저장소 테스트로, SC-005·SC-007은 로컬 브라우저로, SC-006은 게이트로 확인해 `verification.md`에 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → clarify → 이 plan → tasks → analyze → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `badges.server.rr.nudge.*`, 웹앱 `rr.settings.nudge.*`·`rr.notify.leader_nudge.*` ko·en |
| IX. OKR.BEST 디자인 | 통과 | 설정 탭은 기존 `RecognitionAdmin__*` 공식과 014 체크박스 칸을 쓴다. 새 값이 필요하면 `spec-docs/design.md` "쓰는 값"에서만 고르고 규칙 검사를 돌린다 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/015-leader-nudge/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── schedule.md      # EvenWeeks, leader_nudge 일, 관문 상한 예외
│   ├── api.md           # 설정 API leader_nudge
│   ├── messages.md      # DM 문구
│   └── ui.md            # 설정 탭, 개인 설정 칸
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000008_leader_nudge.{up,down}.sql
│   ├── recognition_store.go            # WeeklySettings.LeaderNudgeEnabled 읽기·저장
│   ├── notification_store.go           # NotificationClaim.Uncapped·UncountedKinds
│   ├── notification_store_test.go
│   ├── nudge_store.go                  # NudgeMembers
│   └── nudge_store_test.go
├── notification_schedule.go            # EvenWeeks
├── notification_schedule_test.go
├── notification_gate.go                # 예외 종류를 Claim에 넘김
├── notification_kinds.go               # leader_nudge 일, uncappedNotificationKinds
├── leader_nudge.go                     # 목록 계산, 일, DM 문구
├── leader_nudge_test.go
├── weekly_store.go                     # NudgeMembers 저장소 인터페이스 위임
├── recognition_api.go                  # leader_nudge 읽기·저장
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── types/recognition.ts            # leader_nudge
    ├── notifications/kinds.ts          # leader_nudge
    └── components/recognition_admin/
        ├── weekly_fields.tsx           # 리더 독려 묶음, 구성원 줄
        ├── settings_tab.tsx            # 저장 본문, 안내 조건
        └── settings_tab.test.tsx
```

**Structure Decision**: 008~014처럼 기능 파일을 따로 둔다.
- 리더별 목록 계산은 입력(팀원, 조직 정보, 받은 사람 집합, 지금)을 받는 순수 함수로 두고 표 테스트로 시험한다.
- 저장소 조회는 실제 DB로 시험한다. 목록은 저장하지 않는다.
- 일은 013 `notificationJobs`에 등록한다. 실행기·관문 테스트 방식(메모리 저장소, `gateEnv`)을 이어 쓴다.

## 화면 설계

frontend-design 스킬의 규칙을 적용했다. 기존 설정 탭에 014와 같은 체크박스 묶음 하나를 더하는 일이라 새 시각 방향을 정하지 않는다. 배치와 문구는 [contracts/ui.md](contracts/ui.md)에 있다.

```text
칭찬 관리 > 설정
├ 칭찬 채널 / 시간대 / 리더 직책          (기존)
├ 주간 감사 타임 / 개인 주간 요약         (014)
├ 리더 독려                               (fieldset, 새)
│   [✓] 격주 월요일 오전 10시에 ... 알려 주기 + 도움말
│   (리더 직책이 없을 때 안내)
├ 마지막 변경                             (기존)
└ [저장]                                  (기존, 하나)
```

- 문구는 사용자가 하는 일로 쓴다("알려 주기").
- 리더 직책이 없을 때의 안내는 저장을 막지 않는다. 리더 직책 칸이 같은 화면 위쪽에 있어 바로 고칠 수 있다.
- DM은 굵은 글씨나 구분선 없이 짧은 문장과 목록으로 쓴다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: Cursor용 세 스킬이 없다(`missing` 3). 사용자가 설치하지 않기로 해(2026-12-07) 다시 묻지 않고 프로젝트 사본(`.claude/skills`)으로 진행한다.
- frontend-design: 이 절에 썼다. 미적 방향 단계는 기존 화면 확장이라 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. 기존 폼 공식과 디자인 참조가 형식을 정한다.
- web-design-guidelines: 구현 뒤 설정 탭 변경 파일과 DM·설정 문구를 검토한다. 브라우저 확인과 동작 테스트는 따로 적는다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `015-leader-nudge`, `master` `5aac7d6` 위 명세 커밋 `14f1358`·`d0e737a`
- 관련 지침과 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, constitution, `.specify/implementation-discipline.md`, `spec-docs/design.md`. using-git-worktrees, executing-plans, test-driven-development, requesting/receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch, frontend-design, web-design-guidelines
- 영역별 변경: 마이그레이션·설정 저장 → 관문 상한 예외 → 팀원 조회 → 격주 일정 → 목록 계산·일·DM → 설정 API → 설정 탭·설정 칸 → 문서(013 계약, 02-design, HANDOFF)
- worktree: 계획 산출물을 커밋한 뒤 `.worktrees/015-leader-nudge`를 만든다. `.specify/feature.json`은 git이 무시하므로 worktree에서 `specs/015-leader-nudge`를 가리키게 다시 쓴다
- 실행 방식: executing-plans(순차, TDD). tasks.md의 ID를 원장 `.superpowers/sdd/tasks/progress.md`에 쓴다
- 리뷰: 구현 뒤 독립 서브에이전트(Opus) 한 번. Review Focus: 상한 예외가 다른 종류의 상한을 느슨하게 하지 않는지, 짝수 주·그날 기한 경계, 범위 계산(본부·공동 리더·리더 본인·부서 없음), 20명 자르기와 첫 줄 인원, 부분 실패 재시도, 설정 PUT의 값 유지
- 원본 충돌: 원본 소유 파일 변경 없음. `server/notification_*.go`는 포크 파일
- 기준선·게이트: 구현 전 `make test`(DB 있음) 기준선, 끝에 `go vet`, `make check-style`, `make test`, `make dist`, `npx jest src/styles`, quickstart 1~5
- 재현: 저장소 상대 경로와 quickstart의 명령만 쓴다. DB 연결 값은 명령줄 환경 변수로만 준다
