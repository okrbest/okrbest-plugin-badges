---

description: "006 배포 경로 실행 태스크"
---

# Tasks: 배포 경로(버전 태그 → 검사된 릴리스 → 운영 서버 수동 업로드)

**Input**: `specs/006-deploy-path/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/release-workflow.md](contracts/release-workflow.md), [contracts/deploy-runbook.md](contracts/deploy-runbook.md), [quickstart.md](quickstart.md)

**Tests**:
- 사전 검사 스크립트는 TDD로 만든다(constitution IV, SC-003). 테스트를 먼저 쓰고 실패(RED)를 본 뒤 구현한다. RED 결과는 verification.md에 적는다.
- 워크플로 YAML과 문서는 actionlint, 실제 실행, 문서 대조로 확인한다. 별도 단위 테스트는 만들지 않는다.

**Organization**:
- 사전 검사 스크립트와 `ci.yml` 재사용화는 US1과 US3이 함께 기대므로 Foundational에 둔다.
- 실제 PR·태그·릴리스·설치 확인은 문서(US2)까지 `master`에 반영된 뒤에만 할 수 있다(research R8). 그래서 마지막 phase에 둔다.

**규칙**(모든 태스크 공통):
- 서버 주소·소켓 경로·토큰·계정 값은 파일·커밋·verification.md에 쓰지 않는다(FR-009)
- PR 생성, `master` 반영, 태그 푸시는 각각 사용자 승인 뒤에 한다
- 워크플로의 `run:`에 `${{ github.* }}`·`${{ inputs.* }}` 값을 직접 넣지 않고 `env:`로 넘긴다
- 외부 Actions는 커밋 해시로 고정하고 버전을 주석으로 단다

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US3)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선

- [X] T001 worktree를 준비하고 기준선을 잰 뒤 verification.md를 시작한다.
  - 계획 커밋 뒤 메인 체크아웃을 `master`로 돌린다. `.worktrees/006-deploy-path`에 `006-deploy-path`를 체크아웃하고 `.specify/feature.json`을 다시 만든다.
  - `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`를 실행한다.
  - 기준선: `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(PostgreSQL 15 컨테이너), `make dist`의 종료 코드와 요약을 `specs/006-deploy-path/verification.md`에 적는다.
  - 커밋: `docs(006): start verification record`.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 릴리스 실행(US1)과 거부(US3)가 함께 쓰는 사전 검사와 재사용 품질 게이트

- [X] T002 사전 검사 테스트 `.github/scripts/release-guard.test.sh`를 쓴다.
  - 경우마다 임시 디렉터리를 만들고 다음을 준비한다: bare 원격, 그 원격의 `master`, 복제본, `plugin.json`(version), 작업 브랜치 커밋, `PATH` 앞의 가짜 `gh`.
  - 가짜 `gh`는 환경변수에 따라 404 / 200 / 기타 오류를 흉내 낸다.
  - 러너에는 Git 사용자 정보가 없으므로 임시 저장소의 커밋은 `GIT_AUTHOR_NAME`·`GIT_AUTHOR_EMAIL`·`GIT_COMMITTER_NAME`·`GIT_COMMITTER_EMAIL`을 테스트 안에서 직접 정해 만든다. 전역 Git 설정에 기대지 않는다.
  - 확인할 경우(종료 코드와 메시지 앞부분, [contracts/release-workflow.md 사전 검사](contracts/release-workflow.md#사전-검사-guard)):
    - 정상 1건
    - 형식 오류
    - 버전 불일치
    - `master` 미포함
    - 릴리스 있음
    - 릴리스 확인 오류
  - 규칙 근거: [data-model.md](data-model.md#버전-태그)의 `버전 태그.이름`·`버전 태그.버전`·`버전 태그.커밋`, `릴리스.이름·태그`.
  - 스크립트가 없는 상태에서 실행해 RED를 확인하고 verification.md에 적는다.
  - 커밋: `test(006): add release guard tests`.
- [X] T003 `.github/scripts/release-guard.sh`를 구현해 T002를 통과시킨다(research R2).
  - 규칙: [data-model.md](data-model.md#버전-태그)의 `버전 태그.이름`(형식), `버전 태그.버전`(`plugin.json`과 일치), `버전 태그.커밋`(`origin/master` 포함), [data-model.md](data-model.md#릴리스)의 `릴리스.이름·태그`(같은 이름 하나).
  - 입력: 인자 태그, 환경 `GITHUB_REPOSITORY`·`GH_TOKEN`.
  - 버전은 `node`로 `plugin.json`에서 읽는다.
  - 포함 확인은 `git merge-base --is-ancestor HEAD origin/master`로 한다.
  - 릴리스 확인은 `gh api repos/$GITHUB_REPOSITORY/releases/tags/$TAG`로 한다. 404면 통과, 성공이면 "already exists", 그 밖의 오류면 "cannot check release"로 실패한다.
  - `set -euo pipefail`을 쓰고, 실패 이유는 표준 오류에 한 줄로 출력한다.
  - GREEN을 확인한다: `bash .github/scripts/release-guard.test.sh` 종료 코드 0.
  - 커밋: `feat(006): add release guard script`.
- [X] T004 `.github/workflows/ci.yml`을 재사용 가능하게 바꾼다([contracts/release-workflow.md `ci.yml` 변경](contracts/release-workflow.md#ciyml-변경), research R1).
  - `on.workflow_call.inputs.upload-bundle`(boolean, 기본 `false`)을 추가한다.
  - 검사 스크립트 테스트 단계를 추가한다(Go vet 앞).
  - `make dist` 뒤에 `if: inputs.upload-bundle`일 때만 `actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2`로 `dist/*.tar.gz`를 `bundle`(보관 1일, `if-no-files-found: error`)로 올린다.
  - 출처 규칙: [data-model.md](data-model.md#번들) `번들.출처`.
  - 기존 PR·`master` 동작(시작 조건, 단계 순서, 권한, concurrency)은 그대로 둔다.
  - 커밋: `ci(006): make checks reusable and run release guard tests`.

**Checkpoint**: 검사 스크립트 테스트 통과, `ci.yml`이 호출 가능한 형태

---

## Phase 3: User Story 1 - 유지보수자가 버전 태그로 검사된 릴리스를 만든다 (Priority: P1) 🎯 MVP

**Goal**: `v<버전>` 태그 → 사전 검사 → 같은 품질 게이트 → 번들·체크섬 첨부 릴리스

**Independent Test**: quickstart 2·3(로컬)과 5(반영 뒤 실제 릴리스)

### Implementation for User Story 1

- [X] T005 [US1] `.github/workflows/release.yml`을 만든다([contracts/release-workflow.md](contracts/release-workflow.md) 전체, research R4).
  - 시작 조건: `on.push.tags: ['v*']`. 기본 권한은 `contents: read`. concurrency는 `release-${{ github.ref }}`이고 취소하지 않는다.
  - `guard` 작업:
    - checkout은 `fetch-depth: 0`, `persist-credentials: false`로 한다.
    - `TAG: ${{ github.ref_name }}`·`GH_TOKEN: ${{ github.token }}`을 `env:`로 넘겨(`secrets.*`는 쓰지 않는다) `bash .github/scripts/release-guard.sh "$TAG"`를 실행한다.
  - `checks` 작업: `needs: guard`, `permissions: contents: read`, `uses: ./.github/workflows/ci.yml`, `with: upload-bundle: true`.
  - `release` 작업: `needs: [guard, checks]`, `permissions: contents: write`이고 checkout하지 않는다. 단계는 다음과 같다.
    1. `actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2`로 `bundle`을 받는다.
    2. 파일이 하나뿐이고 이름이 맞는지 확인한다([data-model.md](data-model.md#번들) `번들.파일 이름`).
    3. 묶음 안의 `plugin.json` `id`·`version`을 확인한다(`번들.내용`).
    4. 체크섬 파일을 만든다([data-model.md](data-model.md#체크섬-파일) `체크섬 파일.파일 이름`·`체크섬 파일.내용`).
    5. 본문을 만든다(`릴리스.본문`: 태그 커밋, 체크섬, `https://github.com/$GITHUB_REPOSITORY/blob/$TAG/spec-docs/deploy.md`).
    6. `gh release create "$TAG" … --repo "$GITHUB_REPOSITORY" --verify-tag --draft --title "$TAG" --notes-file …`를 실행한다(`릴리스.첨부`).
    7. `gh release edit "$TAG" --repo "$GITHUB_REPOSITORY" --draft=false`로 공개한다(`릴리스.상태`). `--clobber`는 쓰지 않는다.
  - 커밋: `ci(006): add tag release workflow`.
- [X] T006 [P] [US1] 버전을 올리고 매니페스트를 다시 만든다(research R5, FR-012).
  - `plugin.json`: `version`을 `0.3.0`으로 바꾼다.
  - `homepage_url`·`support_url`·`release_notes_url`을 `https://github.com/okrbest/okrbest-plugin-badges`(…`/issues`, …`/releases/tag/v0.3.0`)로 바꾼다.
  - `make apply`로 `server/manifest.go`를 다시 만들고, 직접 고치지 않는다.
  - 커밋: `chore(006): bump version to 0.3.0 and point manifest links to this repository`.
- [X] T007 [US1] 로컬 확인(quickstart 2·3).
  - scratch `GOMODCACHE`·`GOCACHE`로 actionlint v1.7.12를 실행한다. 출력이 없어야 하고, shellcheck가 없으면 그 사실도 적는다.
  - 다음을 검토한다: `release.yml`의 작업별 권한(쓰기는 `release`뿐), `run:`의 표현식 직접 사용 0건, 고정 해시.
  - `make apply && git diff --exit-code server/manifest.go`를 실행한다.
  - `make dist`를 실행하고, 번들 안 `plugin.json`이 `com.okrbest.badges 0.3.0`인지 확인한다.
  - 결과를 verification.md에 적는다.

**Checkpoint**: 릴리스 워크플로와 0.3.0 번들이 로컬 검사를 통과(실제 실행은 Phase 6)

---

## Phase 4: User Story 2 - 운영자가 문서 절차대로 운영 서버에 설치·확인·되돌린다 (Priority: P2)

**Goal**: 운영자가 따를 단일 절차 문서와 그 링크

**Independent Test**: [contracts/deploy-runbook.md](contracts/deploy-runbook.md)의 절별 필수 내용 대조. 실제 설치는 Phase 6의 quickstart 6.

### Implementation for User Story 2

- [X] T008 [P] [US2] `spec-docs/deploy.md`를 쓴다([contracts/deploy-runbook.md](contracts/deploy-runbook.md)의 모든 절, research R6).
  - 다룰 절: 개요, 새 버전 만들기, 릴리스 받기·확인, 업로드 가(시스템 콘솔), 업로드 나(토큰: `read -s`, `pluginctl deploy`, `unset`, 대안 `mmctl`), 확인(원본 ID 끄기 포함), 되돌리기, 기록.
  - "새 버전 만들기"에는 사전 검사 실패 이유 4가지와 대처, 실패한 초안 지우기를 넣는다(US3 안내).
  - 주소·토큰은 자리 표시와 변수 이름만 쓴다.
  - 커밋: `docs(006): add production deploy runbook`.
- [X] T009 [P] [US2] 링크와 완료 기준을 고친다(FR-013, FR-014).
  - `README.md`에 배포 절차 링크를 단다.
  - `spec-docs/recognition/HANDOFF.md`에 배포 절차 링크를 달고, 0-6 완료 기준을 "운영 서버에 릴리스 파일 설치(먼저 로컬 12.2에서 같은 파일로 확인)"로 바꾼다.
  - `spec-docs/recognition/03-roadmap.md`의 0-6 완료 기준도 같게 바꾼다.
  - 커밋: `docs(006): link deploy runbook and update 0-6 completion criterion`.

**Checkpoint**: 절차 문서가 계약의 모든 절을 담고, README·HANDOFF에서 닿는다

---

## Phase 5: User Story 3 - 잘못된 태그는 릴리스를 만들지 않는다 (Priority: P3)

**Goal**: 거부 3종이 릴리스 없이 실패함을 확인한다(구현은 Phase 2)

**Independent Test**: quickstart 1

- [X] T010 [US3] `bash .github/scripts/release-guard.test.sh`를 다시 실행한다.
  - 경우별 메시지가 [contracts/release-workflow.md 사전 검사](contracts/release-workflow.md#사전-검사-guard) 표와 맞는지 대조한다.
  - `release.yml`에서 `checks`·`release`가 `guard`에 `needs`로 묶여 거부 시 릴리스 단계가 실행되지 않는지 확인한다.
  - verification.md에 SC-003(로컬 근거)으로 적는다.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: 전체 게이트, 리뷰, 반영, 실제 릴리스, 설치 확인

- [X] T011 전체 품질 게이트를 실행하고 기준선과 비교한다.
  - 실행: `go vet`, `make check-style`, `make test`(DB 있음), `make dist`, 검사 스크립트 테스트, `node .specify/scripts/check-workflow-wiring.mjs`.
  - 비밀값 검색(quickstart 7, SC-005)도 한다.
  - 새 실패가 0개인지 verification.md에 적는다.
- [X] T012 requesting-code-review로 독립 리뷰를 받는다.
  - 범위: `master..HEAD` diff, spec, contracts.
  - 중점: FR-002 게이트 단일화, FR-005 덮어쓰기, FR-008 권한, 스크립트 인젝션, FR-009 비밀값, 문서 정확성.
  - receiving-code-review로 Critical·Important를 고치고 다시 검사한다. 고친 결과와 미루는 Minor는 verification.md에 적는다.
- [X] T013 PR을 만들고 CI를 확인한다(quickstart 4). PR 생성은 사용자 승인 뒤에 한다.
  - `checks`(검사 스크립트 테스트 단계 실행, 산출물 업로드 건너뜀)와 `Workflow wiring`이 통과하는지 확인한다.
  - PR 실행에서 `Release` 워크플로가 시작되지 않았는지 확인한다(FR-001).
  - PR 번호와 결과를 verification.md에 적는다.
- [X] T014 rebase merge로 `master`에 반영하고 `v0.3.0` 태그를 단다(quickstart 5, SC-001). 반영과 태그 푸시는 각각 사용자 승인 뒤에 한다.
  - 실행이 `guard` → `checks` → `release` 순서로 통과하는지 확인한다.
  - 릴리스를 확인한다: 공개 상태, 첨부 2개, 본문.
  - scratch 디렉터리에서 파일을 받아 `sha256sum -c`를 실행한다.
  - 같은 실행을 다시 실행해 "already exists"로 실패하고 릴리스가 바뀌지 않는지 확인한다(SC-003 실제 근거 1종).
- [X] T015 로컬 12.2 서버에 설치하고 되돌린다(quickstart 6, SC-002).
  - `spec-docs/deploy.md`의 토큰 절차를 로컬 모드(`MM_LOCALSOCKETPATH`)로 따라 릴리스 파일을 설치한다.
  - `mmctl --local plugin list`로 `com.okrbest.badges` 0.3.0이 활성인지 확인한다.
  - `77aa25f`로 만든 0.2.2 번들을 올렸다가 다시 0.3.0으로 되돌린다.
  - 0-2에서 미룬 새 ID 설치 확인을 완료로 적는다.
- [ ] T016 사용자에게 운영 업로드를 요청하고 결과(버전·활성 여부만)를 받는다(SC-006). 받기 전까지 미완료로 둔다.
  - 2026-12-04 보류(사용자 결정): 이후 기능을 마친 뒤 그 시점의 최신 릴리스로 올린다. 그때 결과를 verification.md에 적고 이 태스크를 완료로 표시한다.
- [ ] T017 T013~T016 결과를 기록해 반영한다.
  - 기록할 곳: `specs/006-deploy-path/verification.md`의 SC별 결과, `spec-docs/recognition/HANDOFF.md`의 0-6 완료 표시.
  - 이 기록은 `master` 반영 뒤에 생기므로 `chore/006-record` 작업 브랜치에서 PR로 반영한다(사용자 승인).
  - 저장소 설정 "Immutable releases" 권고를 결과 보고에 넣는다(research R4).
- [X] T018 verification-before-completion과 speckit-converge로 SC-001~006을 대조한다. 남은 일은 tasks.md에 추가한다. 끝나면 finishing-a-development-branch로 worktree와 브랜치를 정리한다.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2(T002 → T003 → T004) → Phase 3·4·5 → Phase 6
- T005는 T003(스크립트)과 T004(호출 대상 `ci.yml`)에 의존한다
- T006은 T005와 다른 파일이라 병렬 가능하다. T007은 T005·T006 뒤에 한다
- T008·T009는 서로 다른 파일이라 Phase 2 뒤 언제든 병렬로 할 수 있다. 다만 T005의 본문 링크가 T008의 경로(`spec-docs/deploy.md`)를 쓴다
- T010은 T003·T005 뒤에 한다
- T013은 T011·T012 뒤에 한다. T014는 T013 반영 뒤, T015는 T014 뒤에 한다. T016은 T014 뒤면 언제든 할 수 있다. T017은 T014~T016 뒤, T018은 마지막이다

## Parallel Opportunities

- T006(`plugin.json`·`server/manifest.go`), T008(`spec-docs/deploy.md`), T009(README·HANDOFF·로드맵)는 서로 다른 파일이다
- 실행은 executing-plans로 순서대로 하므로(plan 프로젝트 검토) 실제 동시 편집은 하지 않는다

## Implementation Strategy

- **MVP**: Phase 1~3(US1). 검사된 릴리스가 만들어지면 운영본을 식별할 수 있다. 다만 태그는 `master` 커밋에만 달 수 있으므로, 실제 첫 릴리스는 US2 문서까지 반영한 PR 하나로 함께 내보낸다(릴리스 본문이 문서를 링크한다)
- **증분**: US2 문서 → US3 확인 → 전체 게이트·리뷰 → PR → 반영·태그 → 로컬 설치 → 운영 업로드 기록
- 반영 뒤 결함이 나오면 기존 릴리스를 고치지 않고 `fix/` 브랜치와 `v0.3.1`로 고친다(research R8)
