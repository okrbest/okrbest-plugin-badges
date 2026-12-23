# Implementation Plan: 관리자 분석

**Branch**: `026-admin-analytics` | **Date**: 2026-12-23 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/026-admin-analytics/spec.md`

## Summary

팀 관리자가 칭찬 관리의 "분석" 탭에서 참여, 도달, 가치, 수평 문화, 부서 흐름을 집계로 본다.

- **집계:** 새 표 없이 요청마다 원천 표에서 센다. 서버가 구성원 집합과 기간을 만들고, 저장소가 그 집합으로 수를 센다(research R1~R4, R6).
- **개인 보호:** 사람 ID는 서버 안에서만 쓰고 응답에는 수만 간다. 구성원 3명 미만인 범위는 수치를 주지 않고, 3명 미만 부서는 묶는다(R5, R9).
- **화면:** 타일 다섯, 주별 막대, 가치·관계·흐름의 막대 목록, 미참여 부서(R11).
- **계약:** [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md).

## Technical Context

**Language/Version**: Go(서버, `go.mod` 기준), TypeScript 5·React 19(웹앱)

**Primary Dependencies**: Mattermost server/public, sqlx, lib/pq, go-i18n 카탈로그, react-intl. 새 의존성 없음.

**Storage**: PostgreSQL. 새 마이그레이션 없음([data-model.md](data-model.md)). 호스트 표는 읽기만 한다.

**Testing**: `go test -race`(PostgreSQL 15 컨테이너, `BADGES_TEST_REQUIRE_DB=true`), 서버 패키지는 메모리 가짜 저장소, jest, golangci-lint v2, 로컬 서버

**Target Platform**: OKR.BEST 서버 플러그인. 화면은 웹·데스크톱

**Project Type**: Mattermost 플러그인(Go 서버 + React 웹앱)

**Performance Goals**: 구성원 1,000명·칭찬 5만 건에서 2초 안(SC-006)

**Constraints**:
- 배포한 `000001`~`000018`, 원본 소유 파일(`server/plugin.go`, `server/store.go`, `webapp/src/index.tsx`, `webapp/src/components/rhs/`, `webapp/src/components/user_popover/`), `server/api.go`, `badgesmodel/`을 바꾸지 않는다.
- 분석은 읽기만 한다. 어떤 표에도 쓰지 않는다(FR-022).
- 사람 ID·이름, 칭찬 내용, 포인트를 응답과 로그에 넣지 않는다(FR-017, FR-020, FR-024).
- 기존 동작이 그대로다. 기존 테스트는 가짜 저장소 메서드 추가와 목록 길이 값만 바꾼다.

**Scale/Scope**: 고객사 하나 = 팀 하나. 사용자 최대 5,000명

## Constitution Check

*GATE: Phase 0 전과 Phase 1 설계 후 다시 확인했다.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `026-admin-analytics` 브랜치와 worktree, fast-forward 반영 |
| II. 기존 아키텍처 | 통과 | 014의 세는 규칙 상수, 015의 구성원 질의, 012 조직 어댑터, 관리자 탭 공식 재사용 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음. Makefile 게이트 |
| IV. 증거로 설명 | 통과 | SC-001은 다른 방법으로 다시 계산해 대조하는 저장소 시험, SC-006은 저장소 시간 측정, 나머지는 API·화면 시험과 로컬 서버 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 순서 제안을 승인하고 진행을 맡겨 brainstorming을 짧게 끝냈고 clarify·analyze는 건너뛴다(spec Clarifications에 판단 기록). 수렴 확인에서 다시 본다 |
| VI. 경로·메모리 비이식 | 통과 | 저장소 상대 경로만 |
| VII. 한국어로 짧게 | 통과 | 산출물은 한국어 |
| VIII. 다국어 | 통과 | 서버·웹앱 문구 ko·en |
| IX. OKR.BEST 디자인 | 통과 | 테마 변수와 기존 관리자 화면 공식. 새 색 없음 |

위반 없음.

## Project Structure

### Documentation (this feature)

```text
specs/026-admin-analytics/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/{api,ui}.md
├── checklists/requirements.md
├── tasks.md
└── verification.md
```

### Source Code (repository root)

```text
server/
├── sqlstore/
│   └── analytics_store.go, analytics_store_test.go   # AnalyticsCounts 집계
├── analytics_store.go                # AnalyticsStore 인터페이스·어댑터(RecognitionStore에 끼움)
├── analytics.go                      # 기간, 구성원 범위, 부서 묶기, 미참여 부서
├── analytics_api.go                  # GET /analytics/summary(initializeCelebrationAPI 사슬에서 등록)
└── i18n/{en,ko}.json                 # 오류 문구 둘

webapp/
├── i18n/{en,ko}.json
└── src/
    ├── client/api.ts, types/recognition.ts
    └── components/recognition_admin/
        ├── tabs.ts, index.tsx        # 탭 목록에 분석
        ├── analytics_tab.tsx         # 탭(읽기, 기간·부서 고르기, 상태)
        ├── analytics_parts.tsx       # 타일, 막대 목록, 주별 막대
        ├── analytics_format.ts       # 비율, 변화, 날짜·부서 이름 글
        └── recognition_admin.scss    # Analytics* 스타일
```

**Structure Decision**: 분석은 새 파일로 두고, 기존 파일은 저장소 인터페이스 묶음, 경로 등록, 탭 목록만 넓힌다.

## 화면 설계

frontend-design과 dataviz를 읽었다. 팔레트·글꼴·배치의 축은 OKR.BEST 디자인 시스템과 기존 칭찬 관리 화면이 정한다. 이 화면에서 정한 것은 다음이다.

- **형태(dataviz):** 수치 다섯은 차트가 아니라 타일이다(값 하나와 변화). 가치·관계·흐름은 값이 큰 순서의 가로 막대 목록, 주별은 세로 막대다. 계열이 하나뿐이라 범주 색을 쓰지 않고 강조색 한 가지만 쓴다. 그래서 색 검증기를 돌릴 팔레트가 없다(테마가 정하는 한 색).
- **힘을 쓰는 한 곳:** 타일의 값(28px)과 그 아래 "42명 중 30명"이다. 비율만 크게 보이는 흔한 타일과 달리 분자와 분모를 늘 함께 보인다. 수가 작은 팀에서 비율이 과장되지 않게 하려는 것이다.
- **칠하지 않는 것:** 변화에 초록·빨강을 쓰지 않는다. 방향은 ▲▼와 글로 보인다. 늘어난 것이 늘 좋은 것은 아니고 상태 색은 상태에만 쓴다.
- **나머지는 조용히:** 묶음 제목은 기존 섹션 제목(18/24), 목록은 기존 행 공식, 단추는 기존 알약 단추. 그림자, 그라데이션, 움직임은 없다.
- **글:** 첫 줄이 이 화면의 약속을 말한다("개인별 수치는 보이지 않아요"). 빈 상태와 숨긴 이유는 한 줄로 적는다.
- 검토: 이 배치가 여느 분석 화면과 같은가? 타일 줄과 막대 목록은 흔한 형태다. 다른 점은 분자·분모를 늘 보이는 것, 변화에 색이 없는 것, 사람이 한 명도 나오지 않는 것이고, 셋 다 "평가 도구가 아니다"라는 이 제품의 원칙에서 나왔다. 그대로 둔다.

설계는 [contracts/ui.md](contracts/ui.md)에 있다.

**UI 스킬 사용 기록**: `check-ui-skills.mjs` 결과(nothing missing)는 verification.md T001 절에 적는다. ui-ux-pro-max는 기존 공식을 쓰므로 검색하지 않는다. web-design-guidelines는 구현 뒤 변경 파일에 돌린다.

## Complexity Tracking

해당 없음.

## 프로젝트 검토

- 시작 기준: `master` `d19bc1d`. worktree `.worktrees/026-admin-analytics`
- 순서: 저장소 집계 → 서버 범위·묶기 → API → 웹앱 클라이언트·형식 → 탭 화면 → 문구·무변경 점검 → 게이트 → 리뷰 → 로컬 확인 → 수렴 → 문서 → 마무리
- 실행 방식: executing-plans(순차, TDD). 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 개인이 드러나는 길(응답의 ID, 작은 부서, 부서로 좁힌 1~2명), 세는 규칙(수상 카드·지워진 카드·비공개), 기간 경계와 시간대, 부서 범위와 짝 단위, 분모 0, 권한
- 기준선: Go 1,417, jest 64 suites / 725(이 worktree에서 확인)
- 승인이 필요한 일: 로컬 서버 배포, 로컬 DB SQL, push, PR, `master` 반영을 각각 묻는다
- 문서: HANDOFF·로드맵, 02-design 8.1절·10절
