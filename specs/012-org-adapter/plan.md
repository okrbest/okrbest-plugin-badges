# Implementation Plan: 조직 어댑터(리더 직책·관계 기록·"우리 부서" 탭)

**Branch**: `012-org-adapter` | **Date**: 2026-12-11 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/012-org-adapter/spec.md`

## Summary

OKR.BEST 코어의 조직 표를 읽기 전용으로 조회하는 어댑터를 저장소에 둔다. 그 위에 세 가지를 얹는다.

- **관계 기록:** 칭찬을 보낼 때 받는 사람 행에 관계와 부서를 함께 저장한다.
- **리더 직책 설정:** 칭찬 관리 설정 API와 설정 탭에 리더 직책을 더한다.
- **"우리 부서" 탭:** 패널 목록 API에 `department` 탭을 더하고, 패널에 탭을 둔다. 탭이 다섯 개가 되므로 "칭찬하기" 버튼은 패널 아래쪽으로 옮긴다(사용자 결정).

구현은 서버와 웹앱으로 나뉜다.

- **서버**
  - 마이그레이션 `000005`
  - 코어 표 읽기(`sqlstore/org_store.go`)
  - 관계 분류 순수 함수(`server/org.go`)
  - 보내기 경로의 기록
  - 설정 API 확장
  - 패널 탭 조건
  - 내 부서 조회 API(`GET /org/me`)
- **웹앱**
  - 탭 표시 판정(호스트 기능 플래그 + `GET /org/me`)
  - 탭과 아래쪽 고정 버튼
  - 설정 탭의 리더 직책 칸
  - i18n

기술 결정은 [research.md](research.md)에 있다. 데이터는 [data-model.md](data-model.md), 계약은 [contracts/api.md](contracts/api.md)와 [contracts/ui.md](contracts/ui.md), 검증은 [quickstart.md](quickstart.md)에 있다.

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public v0.6.0(plugin API, pluginapi), sqlx, squirrel, lib/pq, gorilla/mux, go-i18n, react-intl, react-redux. 새 의존성은 없다.

**Storage**: PostgreSQL(호스트 DB)
- 새 마이그레이션 `000005_org_adapter`: `rr_recognition_recipients`의 네 열, `rr_leader_duties` 표, 부서 색인 2개
- 코어 표 `orgunits`, `positiondefinitions`, `userorgprofiles`는 읽기만 한다(research R1)

**Testing**: `go test -race`(실제 PostgreSQL 15, `BADGES_TEST_REQUIRE_DB=true`), plugintest mock, jest, golangci-lint v2, 로컬 12.2 서버(브라우저)
- 저장소 테스트는 코어 표를 테스트에서 직접 만든다(research R7).

**Target Platform**: OKR.BEST 서버(Mattermost 12.2 포크) 플러그인. 관계 기록은 모든 보내기 경로, 탭·설정 화면은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 받는 사람 10명 칭찬에서 보내기 응답 증가 100ms 이하(SC-006). 보내기 하나에 조직 읽기 최대 4번(research R5). "우리 부서" 목록은 010의 목록과 같은 읽기 수에 부서 범위 계산 1번을 더한다.

**Constraints**:
- 배포한 `000001`~`000004`를 고치지 않는다. 코어 표에 쓰지 않는다.
- 원본 소유 파일(`server/plugin.go`, `server/api.go`, `server/store.go`, `webapp/src/index.tsx`)에는 등록·위임·새 메서드만 더한다. 배지 화면 원본(`components/rhs/`, `components/user_popover/`)은 고치지 않는다.
- 조직 읽기 실패는 보내기를 막지 않는다(FR-012).
- 스타일은 `spec-docs/design.md` 규칙 검사를 통과한다. 모든 문자열은 ko·en(원칙 VIII).

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명, 부서 수백 개, 직급·직책 수십 개.

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `012-org-adapter` 브랜치, worktree 구현, rebase merge PR |
| II. 기존 아키텍처 | 통과 | 새 마이그레이션 `000005`. 조직 읽기는 `sqlstore/org_store.go`, 분류는 `server/org.go`, 저장소 인터페이스는 `server/recognition_store.go`(칭찬 전용 인터페이스)에 더한다. 원본 소유 파일은 경로 등록 한 줄(`api.go`)만 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. `go vet`, `make check-style`, `make test`, `make dist`. 기준선 대비 새 실패 0 |
| IV. 증거로 설명 | 통과 | 분류 표 테스트(SC-001), 기록 불변(SC-002), 탭 범위(SC-003), 조직 없음(SC-004)을 TDD로 만들고, quickstart 결과를 `verification.md`에 남긴다 |
| V. spec-kit·Superpowers 역할 | 통과 | brainstorming 설계 → spec → 이 plan → tasks → implement(worktree, TDD, 리뷰, 검증, converge, finishing) |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만. 로컬 서버 주소·계정·DSN은 기록하지 않는다 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어. 식별자·명령은 원형 |
| VIII. 다국어 | 통과 | 웹앱 `rr.panel.tab_department`, `rr.panel.empty_department_*`, `rr.settings.leader.*` ko·en. 서버 새 오류 `rr.leader_duty.invalid` ko·en |
| IX. OKR.BEST 디자인 | 통과 | 탭·아래쪽 버튼·체크박스 목록은 `DESIGN.md` 토큰과 `spec-docs/design.md` 규칙만 쓴다(아래 "화면 설계"). 규칙 검사 통과 |

위반 없음. Complexity Tracking은 비워 둔다.

## Project Structure

### Documentation (this feature)

```text
specs/012-org-adapter/
├── spec.md
├── plan.md              # 이 문서
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api.md           # 설정 API 확장, GET /org/me, 목록 department 탭
│   └── ui.md            # 패널 머리·아래쪽 버튼, 우리 부서 탭, 리더 직책 칸
├── checklists/requirements.md
├── tasks.md             # speckit-tasks
└── verification.md      # 구현 중 기록
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   ├── migrations/000005_org_adapter.{up,down}.sql
│   ├── org_store.go                    # 코어 조직 표 읽기, 리더 직책 저장
│   ├── org_store_test.go               # 코어 표를 만들어 시험
│   ├── recognition_store.go            # CreateRecognition: 받는 사람 조직 기록
│   └── recognition_page_store.go       # department 탭 조건
├── org.go                              # 조직 스냅숏, 부서 범위, 관계 분류(순수 함수), 플래그 판정
├── org_test.go                         # SC-001 분류 표
├── org_api.go                          # GET /org/me
├── recognition_send.go                 # storeRecognition에서 기록 채우기
├── recognition_api.go                  # 설정 응답·저장에 리더 직책
├── recognition_panel.go / _api.go      # department 탭
├── recognition_store.go                # 인터페이스·어댑터 메서드
├── api.go                              # 경로 등록 한 줄
└── i18n/{en,ko}.json                   # rr.leader_duty.invalid

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── types/general.ts                # PanelTab에 'department'
    ├── types/recognition.ts            # OrgMe, 설정 형식
    ├── client/api.ts                   # getOrgMe, 설정 저장 형식
    ├── components/recognition_panel/
    │   ├── index.tsx                   # 탭 표시 판정, 숨겨진 탭 선택 시 "전체"로
    │   ├── panel.tsx                   # 머리 줄은 탭만, 아래쪽 고정 칭찬하기
    │   ├── panel_tabs.tsx              # 보일 탭 목록을 받음
    │   ├── recognition_list.tsx        # department 빈 화면 문구
    │   └── recognition_panel.scss
    └── components/recognition_admin/
        └── settings_tab.tsx            # 리더 직책 칸(체크박스 목록)
```

**Structure Decision**: 008~010처럼 칭찬 기능을 별도 파일로 모은다.
- 관계 분류와 부서 범위는 조직 스냅숏을 받는 순수 함수로 두고 표 테스트로 시험한다.
- 코어 표 읽기는 저장소 한 곳에 모은다. 표·열이 없을 때의 처리도 그곳에서만 한다.
- 웹앱 탭 표시 판정은 연결 컴포넌트에서 하고, `Panel`·`PanelTabs`는 보일 탭 목록을 받는 순수 컴포넌트로 둔다.

## 화면 설계

frontend-design 스킬을 읽었다. 시각 방향은 `DESIGN.md`와 010 패널이 이미 정한다. 그래서 미적 방향 단계는 적용하지 않고, 바뀌는 배치만 설계한다.

**머리 줄과 아래쪽 버튼(사용자 결정)**

```text
┌ 호스트 RHS 머리                                          ✕ ┐
├────────────────────────────────────────────────────────────┤
│ (전체) 우리 부서  받은 칭찬  보낸 칭찬  배지                │ 12/16 패딩, 탭만
├─ 1px ──────────────────────────────────────────────────────┤
│ 목록(010과 같음)                                           │ flex 1, 자체 스크롤
│ ...                                                        │
├─ 1px ──────────────────────────────────────────────────────┤
│ [              ☆ 칭찬하기               ]                   │ 12/16 패딩, 높이 32
└────────────────────────────────────────────────────────────┘
```

| 요소 | 값 |
|---|---|
| 머리 줄 | 010 값 그대로(패딩 12 16, 아래 1px 0.12). 탭 목록이 폭 전체를 쓴다. 넘치면 탭 목록만 가로 스크롤(010과 같음) |
| 탭 | 010 알약 그대로. 탭 다섯 개 폭 합은 약 336px로 기본 RHS 폭에 들어간다(research R8) |
| 아래쪽 칸 | `flex: none`, 패딩 12 16, 위 1px 0.12, 배경 `--center-channel-bg` |
| 칭찬하기 | 폭 100%, 높이 32(`--okr-target-l`), r8, 글 13/600, `--button-bg` 배경 + `--button-color` 글, 별 16 + 간격 4, 호버 0.88. 패널의 유일한 채운 버튼은 그대로다 |
| 배지 탭 | 아래쪽 버튼이 그대로 보인다(spec US2 AC9) |

**리더 직책 칸(설정 탭)**: 기존 설정 칸(조직 칭찬 채널, 표준 시간대)과 같은 라벨·설명 공식을 쓴다. 고르기는 `fieldset` + `legend` 아래 체크박스 목록이다. 행 높이는 28(`--okr-row-menu`)이고 글은 13/20이다. 직책이 많아도 칸 높이는 최대 240이고 그 안에서 스크롤한다. 구성원에게는 고른 직책 이름을 글로 보인다. 조직 정보가 없으면 보조색 13/20 안내 한 줄을 보인다.

**기본값을 피한 검토**
- 아래쪽 버튼에 그림자나 떠 있는 표면 마감을 쓰던 안을 버렸다. 패널 안에 고정된 칸이므로 머리 줄과 같은 1px 구분선이 맞다.
- 리더 직책을 콤보박스 다중 선택(칩)으로 두던 안을 버렸다. 직책은 팀에 수십 개 이하이므로, 한눈에 다 보이는 체크박스 목록이 고르기와 확인 모두 빠르다.

**UI 스킬 사용 기록**
- `node .specify/scripts/check-ui-skills.mjs`: Cursor용 세 스킬이 없다. 사용자가 설치하지 않기로 해(2026-12-07) 프로젝트 사본(`.claude/skills`)으로 진행한다.
- frontend-design: 이 절에 썼다. 미적 방향 단계는 위 이유로 적용하지 않았다.
- ui-ux-pro-max: 쓰지 않았다. `DESIGN.md`와 010 패널이 근거를 모두 준다.
- web-design-guidelines: 구현 뒤 바뀐 패널·설정 탭 파일을 검토한다. 브라우저 확인은 quickstart 5절에 따로 적는다.

## Complexity Tracking

해당 없음.
