# Implementation Plan: 검증 환경(CI 저장소 테스트·웹앱 테스트·lint)

**Branch**: `004-verification-env` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/004-verification-env/spec.md`

**설계 근거**: 승인한 설계(`docs/superpowers/specs/2026-12-04-verification-env-design.md`, 추적하지 않는 임시 문서). 확정 내용은 이 계획과 [research.md](research.md)에 옮겼다.

## Summary

pull request와 `master` 반영마다 품질 게이트 7가지를 자동으로 돌리는 CI를 만들고, 그 CI가 실제 PostgreSQL 15에서 저장소 계층을 검증하게 한다.

1. **lint 정리**: `.golangci.yml`을 v2 형식으로 바로잡는다(`config verify` 통과, goimports local-prefix를 이 모듈 경로로). 바로잡은 설정으로 다시 잰 위반을 동작 변경 없이 고친다. 지금 알려진 위반은 `migrate.go`의 `engine.Close` 반환값과 `store.go`의 쓰지 않는 변수 2건이다([research.md R4](research.md#r4-golangciyml을-v2-형식으로-바로잡기)).
2. **테스트 도우미**: `newTestStore`를 `server/sqlstore/helpers_test.go`로 옮기고 `BADGES_TEST_REQUIRE_DB=true`이면 건너뛰지 않고 실패하게 한다([contracts/test-environment.md](contracts/test-environment.md)).
3. **대표 저장소 테스트**: 배지·부여·구독·시스템 값에 흐름 테스트 하나씩을 더한다. 유형 테스트는 그대로 둔다([research.md R9](research.md#r9-대표-저장소-테스트의-단언)).
4. **KV 이전 테스트**: `plugintest.API`로 KV 네 키를 흉내 내어 이전 결과·완료 표시·재실행·빈 KV를 확인한다([research.md R8](research.md#r8-kv-이전-테스트의-가짜-api)).
5. **CI**: `.github/workflows/ci.yml` 작업 하나에서 `go vet` → `make check-style` → `make test`(PostgreSQL 15 서비스, DB 필수) → `make dist`를 실행한다([contracts/ci-workflow.md](contracts/ci-workflow.md)).
6. **기준선 문서**: `.specify/implementation-discipline.md`의 검증 수단 표와 기준선을 0-4 측정값으로 바꾼다.

테스트가 저장소 결함을 드러내면 0-4를 멈추고 `master`에서 국소 버그 수정으로 따로 고친다(FR-009).

## Technical Context

**Language/Version**: Go 1.26.10(`go.mod`), Node 24.13.1(`.nvmrc`), TypeScript 5.6(웹앱, 변경 없음)

**Primary Dependencies**: `github.com/mattermost/mattermost/server/public` v0.6.0(`plugin/plugintest` 포함), testify, sqlx, squirrel, lib/pq, morph(마이그레이션), jest 30(웹앱, 변경 없음), golangci-lint v2.15.0, GitHub Actions(checkout v7.0.1, setup-go v7.1.0, setup-node v7.2.0, golangci-lint-action v9.3.0)

**Storage**: PostgreSQL. 테스트는 CI에서 `postgres:15` 서비스, 개발자 환경에서는 선택적 DSN. 스키마는 바꾸지 않는다

**Testing**: `go test -v -race ./server/...`(`make test`), 웹앱 `npm run test`, `golangci-lint run ./server/...`, `go vet`. 새 테스트는 모두 `server/sqlstore`의 Go 테스트다

**Target Platform**: GitHub Actions 호스팅 러너 `ubuntu-24.04`, 개발자 Linux/WSL 환경

**Project Type**: 서버 플러그인(Go 백엔드 + React 웹앱 번들)의 개발 도구 구성

**Performance Goals**: CI 한 번이 20분 안에 끝난다(작업 시간 제한). 실제 소요 시간은 기록만 한다

**Constraints**: Makefile·`build/`·플러그인 동작·스키마를 바꾸지 않는다(FR-002, FR-009). 비밀값 없이 실행한다(FR-003). Actions SHA 고정, 읽기 권한(FR-011). 서버 주소·DSN·계정을 기록하지 않는다. 원격 푸시는 사용자 승인 뒤에 한다

**Scale/Scope**: 새 파일 `ci.yml` 1개, 테스트 파일 5~6개(`helpers_test.go`, 배지·부여·구독·시스템·KV 이전), 고칠 파일 `.golangci.yml`·`migrate.go`·`store.go`·`type_store_test.go`(도우미 이동)·구현 규율 문서, lint 재측정으로 늘 수 있는 import 순서 수정

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `004-verification-env`에서 작업하고 `--ff-only`로 반영한다. 결함이 나오면 `master`에 국소 수정을 ff-only로 반영한 뒤 이 브랜치를 rebase한다. force push는 이미 올린 작업 브랜치와 확인용 브랜치(`ci-check/004`)에만 `--force-with-lease`로 쓴다 |
| II. 기존 아키텍처·규칙 | 통과 | 생성 파일(`server/manifest.go`, `webapp/src/manifest.ts`)을 고치지 않는다. `make dist`의 `apply`가 이들을 바꾸지 않는지 확인한다. 테스트 도우미는 같은 패키지 테스트 파일에 둔다. `badgesmodel` 공개 계약과 마이그레이션은 그대로다 |
| III. 도구·검사 통일 | 통과 | CI가 Makefile 대상(`check-style`·`test`·`dist`)을 그대로 부른다. 0-3 이후 기준선(웹앱 4종 통과, `go vet`·`go test` 통과, golangci-lint 위반 2건·설정 일부 무시)을 구현 시작 때 다시 재고, 목표는 lint 0건·새 실패 0건이다. golangci-lint는 이미 로컬에 있다(`~/go/bin`, 설치 변경 없음) |
| IV. 증거 | 통과 | 새 테스트는 RED를 확인한다. 도우미의 필수 조건은 DB 없이 실행해 실패를 먼저 본다. 대표 테스트는 기존 코드를 검증하므로 단언을 잠시 틀리게 해 실패를 보고 되돌려 테스트가 실제로 검사하는지 확인한다. CI는 깨뜨린 변경 3종으로 실패를 확인한다(SC-002). 결과를 verification.md에 적는다 |
| V. spec-kit·Superpowers 역할 | 통과 | tasks.md를 입력으로 구현 규율을 따른다. implement 뒤 converge를 실행한다 |
| VI. 경로 이식성 | 통과 | 저장소 상대 경로만 쓴다. DSN 예시는 CI 일회용 값만 적는다 |
| VII. 한국어 | 통과 | 산출물을 한국어로 쓴다. 코드 주석과 CI 단계 이름은 기존 파일처럼 영어로 쓴다 |
| VIII. 다국어 | 해당 없음 | 사용자 문자열을 바꾸지 않는다 |
| IX. 디자인 시스템 | 해당 없음 | 화면을 바꾸지 않는다 |

설계 후 재확인(Phase 1 이후): 판정 변화 없음. 확인용 브랜치에 force push하는 결정(R11)은 `master`·mirror가 아닌 일회용 브랜치라 원칙 I 안이다.

## Project Structure

### Documentation (this feature)

```text
specs/004-verification-env/
├── spec.md
├── plan.md                         # 이 문서
├── research.md                     # 결정과 근거(R1~R11)
├── data-model.md                   # 품질 게이트·테스트 DB·KV 테스트 데이터·기준선
├── quickstart.md                   # 로컬·CI 확인 절차
├── contracts/
│   ├── ci-workflow.md              # CI 트리거·단계·보장
│   └── test-environment.md         # BADGES_TEST_* 환경 변수
├── checklists/
│   └── requirements.md
├── tasks.md                        # speckit-tasks 산출물
└── verification.md                 # 구현 중 작성
```

### Source Code (repository root)

```text
.github/workflows/ci.yml                     # 새 파일: CI
.github/workflows/workflow-check.yml         # 변경 없음
.golangci.yml                                # v2 형식, local-prefix
server/store.go                              # 쓰지 않는 errBadgeNotFound 제거
server/sqlstore/migrate.go                   # engine.Close 반환값 처리
server/sqlstore/helpers_test.go              # 새 파일: newTestStore + DB 필수 조건
server/sqlstore/type_store_test.go           # 도우미를 옮기고 테스트만 남김
server/sqlstore/badge_store_test.go          # 새 파일
server/sqlstore/ownership_store_test.go      # 새 파일
server/sqlstore/subscription_store_test.go   # 새 파일
server/sqlstore/system_test.go               # 새 파일
server/sqlstore/kv_migration_test.go         # 새 파일
server/**/*.go                               # lint 재측정 결과에 따른 import 순서 등(필요 시)
.specify/implementation-discipline.md        # 검증 수단 표·기준선
spec-docs/recognition/HANDOFF.md, 03-roadmap.md   # 0-4 완료 표시
Makefile, build/, webapp/, badgesmodel/      # 변경 없음
```

**Structure Decision**: 기존 구조를 그대로 쓴다. 테스트는 대상 파일 옆에 `<파일>_test.go`로 둔다. 테스트 전용 도우미는 `helpers_test.go` 하나에 모은다.

## Complexity Tracking

위반 없음.

## 프로젝트 검토

- 시작 브랜치와 기준 커밋: `004-verification-env`, `master`의 `3d1c68c` 위. 명세 커밋 `727fdf8`, 계획 커밋은 이 문서를 커밋한 것.
- 관련 프로젝트 지침과 필요한 스킬: `CLAUDE.md`/`AGENTS.md`, `spec-docs/workflow.md`, `.specify/implementation-discipline.md`, `.specify/upstream-policy.md`. 구현에 using-git-worktrees, executing-plans, test-driven-development, systematic-debugging, requesting-code-review·receiving-code-review, verification-before-completion, speckit-converge, finishing-a-development-branch를 쓴다.
- 영역별 변경을 나눌 방법: 커밋을 ① lint 설정·위반 수정 ② 테스트 도우미(DB 필수 조건) ③ 대표 저장소 테스트 ④ KV 이전 테스트 ⑤ CI 워크플로 ⑥ 기준선·인계 문서·검증 기록으로 나눈다. 각 커밋에서 해당 검사가 통과한다.
- worktree 준비·재사용 방법과 전달할 명세 커밋: 메인 체크아웃을 `master`로 돌린 뒤 `.worktrees/004-verification-env`에 이 브랜치를 체크아웃한다. 명세·계획은 브랜치 커밋으로 전달한다. `.specify/feature.json`은 추적하지 않으므로 worktree에서 다시 만든다. worktree에서 `npm ci`를 새로 실행한다.
- Superpowers 실행 방식: 같은 패키지의 테스트 파일과 도우미가 이어져 있어 executing-plans로 직접 순서대로 실행한다. 태스크 ID는 tasks.md의 T### 그대로 쓴다.
- 리뷰 방법: ①~⑤를 마친 뒤 requesting-code-review로 독립 리뷰 서브에이전트에 diff·spec·contracts를 주고 명세 준수(특히 FR-004 건너뜀 방지, FR-009 동작 불변, FR-011 권한·SHA)와 테스트 품질(단언이 실제 결함을 잡는가)을 검토한다.
- 멈춤 조건: 대표 테스트나 KV 이전 테스트가 저장소 결함을 드러내면 0-4를 멈추고 사용자에게 알린 뒤 `master`에서 국소 버그 수정을 한다(research R9). lint 위반을 동작 변경 없이 고칠 수 없으면 이유를 적어 끈다.
- 원본 충돌 가능성: `.github/workflows/ci.yml`, 테스트 파일, `.golangci.yml`은 원본에 대응 파일이 없거나 원본이 거의 바꾸지 않는 파일이다. `server/store.go`·`server/sqlstore/`는 포크에서 이미 원본과 갈라졌다(0-2 SQL 저장소). 원본 동기화에서 충돌하면 `speckit-sync`에서 adapt한다.
- 기준선·품질 게이트·종단 검증: 구현 시작 때 worktree에서 기준선(`go vet`, `golangci-lint config verify`·`run`, `go test`(DB 있음·없음), 웹앱 3종, `make dist`)을 다시 잰다. 종단 검증은 [quickstart.md](quickstart.md)를 따른다. CI 확인(SC-001~003)은 사용자가 푸시를 승인한 뒤에 한다.
- 다른 체크아웃에서 재현할 방법: `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`, golangci-lint v2.15.0 설치, PostgreSQL 15 컨테이너를 띄우고 quickstart의 DSN 예시를 쓴다. 개인 경로를 쓰지 않는다.
