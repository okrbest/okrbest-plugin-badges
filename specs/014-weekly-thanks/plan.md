# Implementation Plan: 주간 감사 타임과 개인 주간 요약

**Branch**: `014-weekly-thanks` | **Date**: 2026-12-11 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/014-weekly-thanks/spec.md`

## Summary

013 정기 실행기 위에 일 네 개를 더한다.

- **일정 확장:** 013 `NotificationSchedule.Due`가 팀 설정을 받는다. `Weekly`에 "그날 안" 기한(`SameDay`)을, 꺼진 팀을 거르는 `WhenEnabled`를 더한다(research R1).
- **주간 감사 타임:** 일 `thanks_time_start`·`thanks_time_progress`·`thanks_time_close`가 팀 설정의 요일·시작·마감 구간에서 칭찬 채널에 봇 게시물을 한 번씩 올린다. 수치는 공개 칭찬과 함께 칭찬으로 센다(R2~R4, R7).
- **개인 주간 요약:** 일 `weekly_summary`가 월요일 9시~그날 안에 지난주 칭찬을 받은 사람마다 013 관문으로 DM을 보낸다. 웹앱 설정 칸에 첫 종류로 나타난다(R4, R7, R8).
- **팀 관리자 설정:** 마이그레이션 `000007_weekly_thanks`로 `rr_team_settings`에 열 다섯 개를 더하고, 설정 API와 칭찬 관리 설정 탭에 칸을 더한다(R5, R6, R9).

기술 결정은 [research.md](research.md), 데이터는 [data-model.md](data-model.md), 계약은 [contracts/schedule.md](contracts/schedule.md)·[contracts/api.md](contracts/api.md)·[contracts/messages.md](contracts/messages.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx, lib/pq, squirrel, go-i18n 카탈로그(`fmt.Sprintf` 형식), react-intl. 새 의존성 없음.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000007_weekly_thanks`: `rr_team_settings`에 열 다섯 개와 CHECK
- 실행 기록은 013 `rr_notification_runs`·`rr_notification_log`를 그대로 쓴다

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`, 컨테이너 `badges-test-pg-014`), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 게시물·DM은 모든 클라이언트, 설정 탭과 개인 설정 칸은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 정한 팀 시각부터 10분 안 발송(SC-001, 실행기 5분 간격). 감사 타임 단계 하나는 통계 조회 하나와 게시 하나. 개인 요약은 받은 사람 목록 조회 하나와 사람마다 요약 조회·관문 한 번(팀 5,000명 기준 받은 사람 수만큼).

**Constraints**:
- 배포한 `000001`~`000006`을 고치지 않는다.
- 원본 소유 파일(`server/plugin.go`, `server/api.go`, `server/store.go`, `webapp/src/index.tsx`)은 이번에 바꾸지 않는다. 설정 API는 포크 파일 `server/recognition_api.go`에 있다.
- 배지 화면 원본(`components/rhs/`, `components/user_popover/`)은 고치지 않는다. 기존 사건 알림 경로(`recognition_send.go`, `recognition_card.go`, `utils.go`)는 바꾸지 않는다.
- 013 일정 계약을 바꾸므로 `specs/013-notification-foundation/contracts/notification.md` "일정"과 `spec-docs/recognition/HANDOFF.md`의 013 넘김 사항을 함께 고친다.
- 모든 문자열 ko·en(원칙 VIII). 게시물은 서버 기본 언어, DM·화면은 사용자 언어.
- 채널 요약에 이름·순위를 넣지 않는다(02-design 5.9).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명. 주 1회 게시 3건, 구성원당 주 1건 이하 DM.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `014-weekly-thanks` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 마이그레이션 `000007`. 저장은 `sqlstore/`, 일정·일은 `server/notification_*.go`·`server/weekly_*.go`, API는 기존 포크 파일. 원본 소유 파일 변경 없음 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`, 스타일 규칙 검사 |
| IV. 증거로 설명 | 통과 | SC-001~SC-004는 일정·저장소·일 테스트로, SC-005·SC-007은 로컬 브라우저로, SC-006은 게이트로 확인해 `verification.md`에 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → analyze → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `badges.server.rr.thanks.*`·`badges.server.rr.summary.*`·오류 문구, 웹앱 `rr.settings.thanks.*`·`rr.settings.summary.*`·`rr.notify.weekly_summary.*` ko·en |
| IX. OKR.BEST 디자인 | 통과 | 설정 탭은 기존 `RecognitionAdmin__*` 공식을 쓴다. 새 값은 `spec-docs/design.md` "쓰는 값"에서만 고르고 규칙 검사를 돌린다 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/014-weekly-thanks/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── schedule.md      # 013 일정 계약 변경, 일 목록
│   ├── api.md           # 설정 API 확장
│   ├── messages.md      # 게시물·DM 문구
│   └── ui.md            # 설정 탭, 개인 설정 칸
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000007_weekly_thanks.{up,down}.sql
│   ├── recognition_store.go            # TeamRecognitionSettings.Weekly, 읽기·저장
│   ├── weekly_store.go                 # ThanksTimeStats, WeeklySummaryRecipients, WeeklySummaryFor
│   └── weekly_store_test.go
├── notification_schedule.go            # Due(team, localNow), Weekly.SameDay, WhenEnabled
├── notification_schedule_test.go
├── notification_runner.go              # 팀 설정을 한 번 읽어 Due에 넘김
├── notification_kinds.go               # notificationJobs에 일 네 개
├── weekly_thanks.go                    # thanksTimeStage 일정, 감사 타임 일, 게시 문구
├── weekly_thanks_test.go
├── weekly_summary.go                   # 개인 요약 일, DM 문구
├── weekly_summary_test.go
├── weekly_store.go                     # 저장소 인터페이스·어댑터 위임
├── recognition_api.go                  # thanks_time·weekly_summary 읽기·저장·검사
├── recognition.go                      # 오류 ID와 문구 키
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── types/recognition.ts            # thanks_time, weekly_summary
    ├── notifications/kinds.ts          # weekly_summary
    └── components/recognition_admin/
        ├── settings_tab.tsx            # 두 fieldset, 구성원 읽기 전용 줄
        ├── weekly_fields.tsx           # 요일·시각 칸(필요하면 분리)
        ├── settings_tab.test.tsx
        └── recognition_admin.scss      # 필요할 때만
```

**Structure Decision**: 008~013처럼 기능 파일을 따로 둔다.
- 감사 타임 단계 판정은 순수 함수로 두고 표 테스트로 시험한다.
- 통계·요약은 저장소 조회로 계산하고 실제 DB로 시험한다. 결과를 저장하지 않는다.
- 일은 013 `notificationJobs`에 등록한다. 실행기·관문 테스트 방식(메모리 저장소, `gateEnv`)을 이어 쓴다.
- 설정 탭이 커지면 감사 타임 칸을 `weekly_fields.tsx`로 나눈다.

## 화면 설계

frontend-design 스킬의 규칙을 적용했다. 기존 설정 탭에 칸을 더하는 일이라 새 시각 방향을 정하지 않고 기존 폼 공식을 따른다. 배치와 문구는 [contracts/ui.md](contracts/ui.md)에 있다.

```text
칭찬 관리 > 설정
├ 칭찬 채널 / 시간대 / 리더 직책          (기존)
├ 주간 감사 타임                          (fieldset)
│   [✓] 매주 감사 타임 열기 + 도움말
│   요일 [금요일▾]  시작 [15:00▾]  마감 [18:00▾]
├ 개인 주간 요약                          (fieldset)
│   [✓] 월요일 오전 9시에 ... 보내기 + 도움말
├ 마지막 변경                             (기존)
└ [저장]                                  (기존, 하나)
```

- 문구는 사용자가 하는 일로 쓴다("매주 감사 타임 열기", "보내기").
- 끄면 아래 칸은 보이되 비활성이다. 무엇을 끄는지 보이게 하기 위해서다.
- 칭찬 채널이 없으면 도움말로 알려 주고 저장은 막지 않는다.
- 게시물은 굵은 글씨나 구분선 없이 짧은 문장으로 쓴다. 이모지는 시작 안내에만 하나 쓴다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: Cursor용 세 스킬이 없다(`missing` 3). 사용자가 설치하지 않기로 해(2026-12-07) 다시 묻지 않고 프로젝트 사본(`.claude/skills`)으로 진행한다.
- frontend-design: 이 절에 썼다. 미적 방향 단계는 기존 화면 확장이라 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. 기존 폼 공식과 디자인 참조가 형식을 정한다.
- web-design-guidelines: 구현 뒤 설정 탭 변경 파일과 문구, 게시물·DM 문구를 검토한다. 브라우저 확인과 동작 테스트는 따로 적는다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `014-weekly-thanks`, `master` `ad3a876` 위 명세 커밋 `8bd887a`
- 관련 지침과 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, constitution, `.specify/implementation-discipline.md`, `spec-docs/design.md`. using-git-worktrees, executing-plans, test-driven-development, requesting/receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch, frontend-design, web-design-guidelines
- 영역별 변경: 일정 계약 → 마이그레이션·설정 저장 → 통계 조회 → 감사 타임 일 → 개인 요약 일 → 설정 API → 설정 탭·설정 칸 → 문서
- worktree: 계획 산출물을 커밋한 뒤 `.worktrees/014-weekly-thanks`를 만든다. `.specify/feature.json`은 git이 무시하므로 worktree에서 `specs/014-weekly-thanks`를 가리키게 다시 쓴다
- 실행 방식: executing-plans(순차, TDD). tasks.md의 ID를 원장 `.superpowers/sdd/tasks/progress.md`에 쓴다
- 리뷰: 구현 뒤 독립 서브에이전트(Opus) 한 번. Review Focus: 단계 구간 경계와 그날 기한, 함께 칭찬 시각, 설정 PUT의 값 유지, 개인 요약의 부분 실패, 일정 계약 변경이 013 동작을 바꾸지 않는지
- 원본 충돌: 원본 소유 파일 변경 없음. `server/notification_*.go`는 포크 파일
- 기준선·게이트: 구현 전 `make test`(DB 있음) 기준선, 끝에 `go vet`, `make check-style`, `make test`, `make dist`, `npx jest src/styles`, quickstart 1~5
- 재현: 저장소 상대 경로와 quickstart의 명령만 쓴다. DB 연결 값은 명령줄 환경 변수로만 준다
