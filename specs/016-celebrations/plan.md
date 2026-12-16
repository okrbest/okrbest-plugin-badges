# Implementation Plan: 생일·입사기념일 축하

**Branch**: `016-celebrations` | **Date**: 2026-12-16 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/016-celebrations/spec.md`

## Summary

013 정기 실행기 위에 하루 단위 일 하나를 더하고, 인사 담당자용 관리 탭과 설정 창 칸을 더한다.

- **데이터:** 마이그레이션 `000009_celebrations`로 표 셋(축하 정보, 인사 담당자, 게시 기록)과 팀 설정 열 둘(축하 켜기, 연차 규칙)을 더한다(research R6·R7·R11).
- **게시:** 일정 `Daily{9,0}`과 일 `celebrations`. 회차 날짜에서 축하 날짜(금요일은 금·토·일)를 만들고, 순수 함수 `celebrationsFor`로 대상을 고른다. 카드마다 `rr_celebration_posts`를 먼저 차지해 팀·사람·종류·연도마다 한 번만 올린다(R1·R2·R10).
- **카드와 축하하기:** 봇 게시물 `custom_rr_celebration`을 웹앱이 카드로 그린다. "축하하기"는 웹앱 모달과 `POST /celebrations/cheer`로 누른 사람 이름의 댓글을 만든다(R3·R4).
- **관리:** 설정 API에 축하 설정과 인사 담당자를 더하고, 새 축하 탭에서 목록·편집·CSV(서버 검사, 미리보기→반영)·다가오는 축하를 다룬다(R6·R8·R9).
- **본인 설정:** 설정 창 "칭찬"에 생일(기본 꺼짐)·기념일(기본 켜짐) 섹션과 읽기 전용 "등록된 날짜" 섹션을 더한다(R5).

기술 결정은 [research.md](research.md), 데이터는 [data-model.md](data-model.md), 계약은 [contracts/schedule.md](contracts/schedule.md)·[contracts/api.md](contracts/api.md)·[contracts/messages.md](contracts/messages.md)·[contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx, lib/pq, 표준 `encoding/csv`, go-i18n 카탈로그(`fmt.Sprintf` 형식), react-intl. 새 의존성 없음.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000009_celebrations`: `rr_celebration_profiles`, `rr_celebration_managers`, `rr_celebration_posts`, `rr_team_settings.celebrations_enabled`·`anniversary_years`
- 코어 표 `teammembers`·`users`·`bots`·`preferences`는 SELECT만
- 하루 실행 기록은 013 `rr_notification_runs`를 그대로 쓴다

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`, 컨테이너 `badges-test-pg-016`), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 카드 문구(`Message`)는 모든 클라이언트, 카드 단추·관리 화면·설정 창 칸은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**:
- 정한 팀 시각부터 10분 안 게시(SC-001, 실행기 5분 간격).
- 팀마다 하루 한 번 읽기: 팀원 1회, 축하 정보 1회, 본인 설정 1회, 카드마다 게시 기록 차지·갱신.
- 축하 탭 응답은 팀 5,000명 기준 한 번의 조회로 만든다.
- CSV 5,000줄 검사·반영을 사용자 조회 한 번(사용자 이름·이메일 묶음)으로 끝낸다(SC-005).

**Constraints**:
- 배포한 `000001`~`000008`을 고치지 않는다.
- 원본 소유 파일 `server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`는 바꾸지 않는다. `server/api.go`에는 012처럼 `initializeCelebrationAPI(apiRouter)` 등록 한 줄만 더한다.
- 배지 화면 원본(`components/rhs/`, `components/user_popover/`)과 칭찬 보내기·카드 경로(`recognition_send.go`, `recognition_card.go`, `utils.go`)는 바꾸지 않는다.
- 웹앱 등록은 `index.tsx`가 이미 부르는 포크 등록 함수 안에서 한다(카드 유형 등록은 `recognition_card/register.tsx`, 설정 창은 `notifications/register.ts`).
- 생일·입사일은 개인정보다. 축하 탭 API는 인사 담당자·팀 관리자만, 본인 정보 API는 본인 것만 돌려준다. 로그에 날짜를 남기지 않는다.
- 모든 문자열 ko·en(원칙 VIII).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명. 팀당 하루 카드 수십 장 이하.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `016-celebrations` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 마이그레이션 `000009`. 저장은 `sqlstore/`, 저장소 인터페이스는 `server/celebration_store.go`(015 `weekly_store.go` 방식), 일정·일은 `server/notification_*.go`·`server/celebration*.go`. 원본 소유 파일은 `api.go` 등록 한 줄뿐 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음(`encoding/csv`는 표준). `go vet`, `make check-style`, `make test`, `make dist`, 스타일 규칙 검사 |
| IV. 증거로 설명 | 통과 | SC-001~SC-004는 일정·대상·저장소·API 테스트로, SC-005~SC-007은 로컬 브라우저로, SC-008은 게이트로 확인해 `verification.md`에 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → (analyze) → implement(worktree, TDD, 리뷰, 검증, converge, finishing). clarify는 설계 단계에서 질문을 마쳐 건너뛴다 |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 서버 `badges.server.rr.celebrate.*`, 웹앱 `rr.settings.celebrations.*`·`rr.settings.managers.*`·`rr.celebrations.*`·`rr.celebrate.*`·`rr.notify.celebrate.*` ko·en |
| IX. OKR.BEST 디자인 | 통과 | 관리 탭은 `RecognitionAdmin__*`, 카드는 칭찬 카드 공식. 새 값은 `spec-docs/design.md` "쓰는 값"에서만 고르고 규칙 검사를 돌린다 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/016-celebrations/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── schedule.md      # Daily, celebrations 일, celebrationsFor
│   ├── api.md           # 설정 확장, 축하 탭, 한 사람 저장, CSV, 본인 정보, 축하하기
│   ├── messages.md      # 카드 문구
│   └── ui.md            # 설정 탭, 축하 탭, 카드, 모달, 설정 창
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000009_celebrations.{up,down}.sql
│   ├── recognition_store.go            # WeeklySettings.CelebrationsEnabled·AnniversaryYears
│   ├── celebration_store.go            # 프로필·인사 담당자·게시 기록·본인 설정·CSV 반영
│   └── celebration_store_test.go
├── celebration_store.go                # CelebrationStore 인터페이스와 어댑터(RecognitionStore에 포함)
├── notification_schedule.go            # Daily
├── notification_schedule_test.go
├── notification_kinds.go               # celebrations 일 등록
├── celebration.go                      # 축하 날짜, celebrationsFor, 일, 카드 문구, 서수
├── celebration_test.go
├── celebration_csv.go                  # CSV 읽기·검사
├── celebration_csv_test.go
├── celebration_api.go                  # /celebrations, /celebrations/{user_id}, /import, /me, /cheer
├── celebration_api_test.go
├── recognition_api.go                  # 설정 GET·PUT 확장, can_manage_celebrations
├── api.go                              # initializeCelebrationAPI 등록 한 줄
└── i18n/{en,ko}.json

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts                   # 축하 API
    ├── types/recognition.ts            # celebrations, celebration_managers, can_manage_celebrations
    ├── types/mattermost-webapp/index.d.ts   # 사용자 정의 설정 섹션
    ├── notifications/register.ts       # 섹션별 기본값, 축하 섹션, 등록된 날짜 섹션
    ├── notifications/celebration_dates.tsx
    ├── components/recognition_admin/
    │   ├── tabs.ts                     # celebrations 탭
    │   ├── admin_view.tsx              # 탭 노출 조건
    │   ├── index.tsx                   # 축하 탭 패널 연결
    │   ├── settings_tab.tsx            # 축하 묶음, 인사 담당자 칸
    │   ├── celebration_fields.tsx
    │   ├── celebrations_tab.tsx        # 다가오는 축하, 목록, 찾기, 떠난 사람
    │   ├── celebration_modal.tsx       # 한 사람 편집
    │   ├── celebration_import.tsx      # CSV 모달
    │   └── *.test.tsx
    └── components/celebration_card/
        ├── register.tsx                # custom_rr_celebration 등록(recognition_card/register.tsx에서 호출)
        ├── celebration_card.tsx
        ├── cheer_modal.tsx
        ├── celebration_card.scss
        └── *.test.tsx
```

**Structure Decision**: 008~015처럼 기능 파일을 따로 둔다.
- 대상 계산(`celebrationsFor`), 축하 날짜 집합, 연차 규칙, 서수, CSV 검사는 입력을 받는 순수 함수로 두고 표 테스트로 시험한다.
- 저장소 조회·트랜잭션은 실제 DB로 시험한다.
- 일은 013 `notificationJobs`에 등록하고, 실행기 테스트 방식(메모리 저장소, `thanksEnv` 계열 환경)을 이어 쓴다.
- 웹앱 카드 등록은 `index.tsx`를 고치지 않으려고 이미 불리는 `recognition_card/register.tsx`에서 축하 카드 등록 함수를 부른다.

## 화면 설계

frontend-design 스킬의 규칙을 적용했다. 칭찬 관리 화면과 칭찬 카드의 기존 공식 안에 새 탭과 카드 유형을 더하는 일이라 새 시각 방향(색·글꼴)은 정하지 않는다. 배치와 문구는 [contracts/ui.md](contracts/ui.md)에 있다.

- **주인공은 카드의 문장 하나다.** "오늘은 @민지 님의 생일이에요!" 한 줄이 크게, 보조 문장은 작게, 강조는 이모지 하나다. 색 띠·배경 그라데이션·색종이 장식은 쓰지 않는다. 칭찬 카드와 같은 테두리·여백을 써서 채널에서 같은 식구로 보이게 한다.
- **축하 탭은 "빠진 사람 찾기"와 "곧 올라갈 것 확인"이 일이다.** 그래서 위에 다가오는 축하(7일)를, 아래에 전체 표를 둔다. 표는 값이 없는 칸을 "—"로 보여 빈 곳이 눈에 띄게 한다. 숫자 요약 줄 하나(등록 인원)는 있지만 큰 숫자 카드는 만들지 않는다.
- **CSV는 미리보기가 중심이다.** 틀린 줄은 줄 번호와 이유를 사람 말로 보인다. 반영 단추는 "맞는 4명 반영"처럼 결과를 그대로 말한다.
- **본인 동의가 보이게 한다.** 다가오는 축하에서 생일 축하를 켜지 않은 사람은 흐린 글씨와 이유로 보인다. 인사 담당자가 "왜 안 올라가지?"를 묻지 않게 한다.
- 모달은 관리 화면 `value_modal.tsx`와 같은 구조(제목, 칸, 취소·저장)이고 초점 가두기·Esc 닫기를 그대로 쓴다.
- 움직임은 없다. 성공·실패 알림은 `aria-live="polite"`로 읽힌다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: Cursor용 세 스킬이 없다(`missing` 3). 사용자가 설치하지 않기로 해(2026-12-07) 다시 묻지 않고 프로젝트 사본(`.claude/skills`)으로 진행한다.
- frontend-design: 이 절에 썼다. 새 화면이지만 기존 화면 공식의 확장이라 팔레트·글꼴 선택 단계는 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. 표·모달·폼은 기존 공식과 `spec-docs/design.md`가 정한다. 구현 중 표 정렬·빈 칸 표기에 근거가 더 필요하면 관련 검색만 돌린다.
- web-design-guidelines: 구현 뒤 축하 탭·모달·카드·설정 탭·설정 창 변경 파일과 문구를 검토한다. 브라우저 확인과 동작 테스트는 따로 적는다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `016-celebrations`, `master` `f6eeb9b` 위 명세 커밋 `a22b6ea`
- 관련 지침과 스킬: `CLAUDE.md`, `spec-docs/workflow.md`, constitution, `.specify/implementation-discipline.md`, `spec-docs/design.md`. using-git-worktrees, executing-plans, test-driven-development, requesting/receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch, frontend-design, web-design-guidelines
- 영역별 변경 순서: 마이그레이션·저장소 → 하루 일정·대상 계산·서수 → 게시 일 → 설정 API·권한 → 축하 탭 API·CSV → 본인 정보·축하하기 API → 웹앱 설정 탭 → 축하 탭 → 카드·모달 → 설정 창 → 문서(HANDOFF, 03-roadmap, 02-design 5.8)
- worktree: 계획 산출물을 커밋한 뒤 `.worktrees/016-celebrations`를 만든다. `.specify/feature.json`은 git이 무시하므로 worktree에서 `specs/016-celebrations`를 가리키게 다시 쓴다
- 실행 방식: executing-plans(순차, TDD). tasks.md의 ID를 원장 `.superpowers/sdd/tasks/progress.md`에 쓴다
- 리뷰: 구현 뒤 독립 서브에이전트(Opus) 한 번. Review Focus: 생일 기본 꺼짐과 본인 정보 노출 범위(개인정보), 금요일 묶음·2월 29일·연말연시·연차 규칙, 카드 한 장 단위 중복 방지와 실패 재시도, CSV 검사(머리글·BOM·이메일·중복·빈 칸 유지)와 반영 트랜잭션, 인사 담당자 권한(떠난 사람), 축하하기의 채널 넣기·본인·게스트, 설정 PUT의 값 유지
- 원본 충돌: `server/api.go` 등록 한 줄. 나머지는 포크 파일
- 기준선·게이트: 구현 전 `make test`(DB 있음) 기준선, 끝에 `go vet`, `make check-style`, `make test`, `make dist`, `npx jest src/styles`, quickstart 1~6
- 재현: 저장소 상대 경로와 quickstart의 명령만 쓴다. DB 연결 값은 명령줄 환경 변수로만 준다
