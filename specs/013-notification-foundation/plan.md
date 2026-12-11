# Implementation Plan: 알림 기반(정기 알림 관문·정기 실행기·개인 알림 설정)

**Branch**: `013-notification-foundation` | **Date**: 2026-12-11 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/013-notification-foundation/spec.md`

## Summary

014~016이 정기 알림 DM을 더하기 전에 공통 장치 세 가지를 만든다.

- **발송 관문:** 정기 알림 DM은 모두 `sendPeriodicNotification`을 지난다. 판정 순서는 이미 판정한 회차 건너뛰기, 대상 확인, 개인 설정 읽기, 그리고 잠금 안에서 중복·끔·하루 2건 상한이다([contracts/notification.md](contracts/notification.md) "발송 관문"). 결과는 새 표 `rr_notification_log`에 남긴다. 받는 사람 단위 DB 잠금으로 여러 팀·여러 서버에서도 상한과 중복을 지킨다(research R1, R2).
- **정기 실행기:** `pluginapi/cluster.Schedule`로 5분마다 한 서버에서 깨어난다. 등록된 일마다 팀 시간대로 회차와 때를 판정하고, 끝낸 회차는 `rr_notification_runs`에 표시한다(research R4, R5).
- **개인 알림 설정:** 종류가 있을 때만 호스트 `registerUserSettings`로 "칭찬" 칸을 등록한다. 서버는 호스트 환경설정(`pp_com.okrbest.badges`, `notify_<kind>`)을 읽는다(research R3, R7).

013에는 실제 종류가 없다. 종류 목록은 서버·웹앱 모두 비어 있고, 동작은 테스트의 시험용 종류로 확인한다. 기존 사건 알림은 바꾸지 않는다(FR-017).

기술 결정은 [research.md](research.md)에 있다. 데이터는 [data-model.md](data-model.md), 계약은 [contracts/notification.md](contracts/notification.md)와 [contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi, `pluginapi/cluster`), sqlx, lib/pq, go-i18n, react-intl. 새 의존성은 없다.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000006_notifications`: `rr_notification_log`, `rr_notification_runs`, 색인 3개
- 개인 설정은 호스트 사용자 환경설정에 있다. 플러그인은 API로 읽기만 한다.

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`, 컨테이너 `badges-test-pg-013`), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 관문·실행기는 서버, 설정 칸은 웹·데스크톱(모바일은 알려진 한계)

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 정해진 팀 시각부터 10분 안에 발송(SC-004). 실행기 한 사이클은 종류 수 × 팀 수만큼 완료 표시를 읽는다. 관문 한 건은 사용자·팀 멤버·환경설정 읽기 3번과 짧은 트랜잭션 하나다.

**Constraints**:
- 배포한 `000001`~`000005`를 고치지 않는다.
- 원본 소유 파일(`server/plugin.go`, `server/api.go`, `server/store.go`, `webapp/src/index.tsx`)에는 등록·위임·새 메서드만 더한다. `server/plugin.go`에는 실행기 시작 한 줄과 새 `OnDeactivate`를 더한다. `webapp/src/index.tsx`에는 등록 호출 한 줄을 더한다.
- 배지 화면 원본(`components/rhs/`, `components/user_popover/`)은 고치지 않는다.
- 기존 사건 알림 DM 경로는 바꾸지 않는다(FR-017).
- 정기 실행기 오류가 다른 기능을 막지 않는다(FR-018). 실행기 시작 실패는 로그만 남기고 활성화를 계속한다.
- 모든 문자열은 ko·en(원칙 VIII).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명. 014~016 뒤 종류 3~5개, 구성원당 주 1~3건.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `013-notification-foundation` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 마이그레이션 `000006`. 저장은 `sqlstore/notification_store.go`, 관문·실행기·일정은 `server/notification_*.go`. 원본 소유 파일에는 시작·정지 호출과 등록 한 줄만. 웹앱은 서버를 부르지 않는다(호스트 registry만) |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`. 기준선 대비 새 실패 0 |
| IV. 증거로 설명 | 통과 | SC-001~SC-004를 관문·실행기 테스트로, SC-005를 기존 테스트와 로컬 확인으로 만든다. quickstart 결과를 `verification.md`에 남긴다. SC-006은 014로 넘긴다고 기록한다 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `badges.server.rr.notify.footer`, 웹앱 `rr.notify.settings.*` ko·en |
| IX. OKR.BEST 디자인 | 통과 | 화면은 호스트 설정 창이 그린다. 아이콘은 앱 바 아이콘과 같다. 플러그인 스타일 변경 없음 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/013-notification-foundation/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── notification.md  # 종류 더하기, 일정, 일, 관문, DM 끝 안내
│   └── ui.md            # 설정 창 "칭찬" 칸
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000006_notifications.{up,down}.sql
│   ├── notification_store.go           # 기록 판정 트랜잭션, 상태 바꾸기·지우기, 실행 완료, 정리
│   └── notification_store_test.go
├── notification_schedule.go            # NotificationSchedule, Weekly
├── notification_schedule_test.go
├── notification_kinds.go               # NotificationJob, 종류 목록(비어 있음), 등록 검사
├── notification_gate.go                # sendPeriodicNotification, 설정 읽기, DM 끝 안내
├── notification_gate_test.go
├── notification_runner.go              # 실행기 시작·정지, 사이클, 팀 반복, 정리
├── notification_runner_test.go
├── notification_store.go               # NotificationStore 인터페이스·어댑터
├── plugin.go                           # OnActivate에서 실행기 시작, 새 OnDeactivate에서 정지
└── i18n/{en,ko}.json                   # badges.server.rr.notify.footer

webapp/
├── i18n/{en,ko}.json                   # rr.notify.settings.*
└── src/
    ├── notifications/
    │   ├── kinds.ts                    # 종류 목록(비어 있음)
    │   ├── register.ts                 # registerNotificationSettings(registry, kinds, formatMessage, iconURL)
    │   └── register.test.ts
    ├── types/mattermost-webapp/index.d.ts  # registerUserSettings 형식(선택)
    └── index.tsx                       # 등록 호출 한 줄
```

**Structure Decision**: 008~012처럼 기능 파일을 따로 둔다.
- 일정은 순수 함수로 두고 표 테스트로 시험한다.
- 관문은 DM 발송과 시각을 주입할 수 있게 해 테스트에서 실패·날짜 경계를 만든다.
- 실행기는 종류 목록을 인자로 받는 함수로 두어 테스트에서 시험용 종류를 넘긴다. 운영 목록은 비어 있다.
- 웹앱 등록 함수는 종류 목록을 인자로 받아 jest에서 시험용 종류로 확인한다.

## 화면 설계

frontend-design 스킬의 규칙을 적용했다. 새 화면을 그리지 않고 호스트 설정 창에 형식만 넘기므로 시각 방향을 새로 정하지 않는다.

```text
설정(톱니)
├ 알림 / 표시 / ...           (호스트)
└ 플러그인 환경설정
  └ [아이콘] 칭찬              ← 종류가 있을 때만
      <종류 제목>          받기        ← 닫힌 섹션은 이 종류의 값만 요약
        <종류 설명>
        ○ 받기  ○ 받지 않기             ← 연 섹션
      <다음 종류 제목>     받지 않기
```

종류마다 섹션을 따로 둔다. 호스트는 닫힌 섹션에 첫 설정의 값만 보이므로, 한 섹션에 모으면 다른 종류를 꺼도 요약에 나타나지 않는다(T015 리뷰).

- 문구는 사용자가 하는 일로 쓴다. "받기·받지 않기"는 호스트의 다른 알림 선택지와 같은 동사형이다.
- DM 끝 안내는 본문 뒤 빈 줄 하나와 한 줄 문장이다. 굵게나 구분선을 쓰지 않아 본문보다 약하게 보인다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: Cursor용 세 스킬이 없다. 사용자가 설치하지 않기로 해(2026-12-07) 프로젝트 사본(`.claude/skills`)으로 진행한다.
- frontend-design: 이 절에 썼다. 미적 방향 단계는 위 이유로 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. 호스트 설정 창이 형식을 정한다.
- web-design-guidelines: 구현 뒤 `webapp/src/notifications/`와 문구를 검토한다. 실제 칸의 브라우저 확인은 종류가 생기는 014에서 한다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `013-notification-foundation`, `master` `e0a5cb4` 위 명세 커밋 `43ea939`
- 관련 지침과 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, constitution v1.0.2, `.specify/implementation-discipline.md`, `spec-docs/design.md`. using-git-worktrees, executing-plans, test-driven-development, requesting/receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch, web-design-guidelines
- 영역별 변경: 저장소(마이그레이션·저장) → 일정 → 관문 → 실행기·활성화 → 웹앱 등록 → 문서
- worktree: 계획 산출물을 커밋한 뒤 `.worktrees/013-notification-foundation`을 만든다. `.specify/feature.json`이 `specs/013-notification-foundation`을 가리키는지 확인한다
- 실행 방식: executing-plans(순차, TDD). tasks.md의 ID를 원장 `.superpowers/sdd/tasks/progress.md`에 그대로 쓴다
- 리뷰: 구현 뒤 독립 서브에이전트(Opus) 한 번. 명세 준수·코드 품질·Review Focus(동시성, 날짜 경계, 설정 읽기 실패)
- 원본 충돌: `server/plugin.go`에 `OnDeactivate`가 새로 생긴다. 원본이 같은 훅을 더하면 동기화 때 합친다
- 기준선·게이트: 구현 전 `make test`(DB 있음) 기준선, 끝에 `go vet`, `make check-style`, `make test`, `make dist`, quickstart 1~5
- 재현: 저장소 상대 경로와 quickstart의 명령만 쓴다. DB 연결 값은 명령줄 환경 변수로만 준다
