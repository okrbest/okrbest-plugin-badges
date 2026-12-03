---

description: "002 플러그인 ID 변경 실행 태스크"
---

# Tasks: 플러그인 ID 변경(com.okrbest.badges)

**Input**: `specs/002-plugin-id/`의 설계 문서

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/plugin-path.md](contracts/plugin-path.md), [quickstart.md](quickstart.md)

**Tests**: 원칙 IV와 plan.md R6에 따라 회귀 테스트를 먼저 쓰고 실패를 확인한다. 문서 태스크에는 테스트를 만들지 않는다.

**Organization**: 사용자 스토리별로 나눈다. US1은 manifest ID, US2는 공개 경로 상수, US3은 문서다.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 다른 파일을 바꾸고 미완료 태스크에 의존하지 않아 병렬로 할 수 있다
- **[Story]**: 해당 사용자 스토리(US1~US3)

---

## Phase 1: Setup

**Purpose**: 격리 환경과 기준선 준비

- [X] T001 `.worktrees/002-plugin-id`에 `002-plugin-id` 브랜치의 worktree를 준비하고, 그 안에 `.specify/feature.json`(`{"feature_directory": "specs/002-plugin-id"}`)을 만든다. 완료 조건: worktree에서 `git status`가 깨끗하고 spec·plan·tasks가 보인다
- [X] T002 worktree에서 `nvm use`(Node 24.13.1) 후 `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`를 실행한다. 완료 조건: 종료 코드 0
- [X] T003 변경 전 기준선을 측정해 `specs/002-plugin-id/verification.md`에 기록한다: `go vet ./server/... ./badgesmodel/...`, `go test -race ./server/... ./badgesmodel/...`, `cd webapp && npm run lint && npm run check-types && npm test`, `make dist`, `node .specify/scripts/check-workflow-wiring.mjs`. golangci-lint v2가 없으면 미실행으로 적는다

---

## Phase 2: Foundational

**Purpose**: 없음. 스토리마다 원천 파일이 달라 공통 선행 작업이 없다. US2의 테스트는 US1의 `server/plugin_id_test.go`에 함수를 추가하므로 US1 다음에 진행한다.

---

## Phase 3: User Story 1 - 관리자가 새 ID의 플러그인을 설치하고 쓴다 (Priority: P1) 🎯 MVP

**Goal**: manifest ID가 `com.okrbest.badges`이고 배포판이 새 이름으로 만들어진다(FR-001, FR-003, FR-004, FR-006)

**Independent Test**: [quickstart.md](quickstart.md) 1·3·4·5단계

### Tests for User Story 1

- [X] T004 [US1] `server/plugin_id_test.go`에 `TestManifestID`를 만든다. 생성된 `manifest.Id`가 `com.okrbest.badges`인지 확인한다([data-model.md](data-model.md) 플러그인 ID). `go test -race -run TestManifestID ./server/...`로 실패를 확인하고 출력을 verification.md에 남긴다. 커밋: `test(002): ...`

### Implementation for User Story 1

- [X] T005 [US1] `plugin.json`의 `id`를 `com.okrbest.badges`로 바꾼다. 다른 필드(이름·판·URL)는 바꾸지 않는다(FR-008)
- [X] T006 [US1] `make apply`로 `server/manifest.go`를 다시 만든다. 손으로 고치지 않는다. `webapp/src/manifest.ts`는 바꾸지 않는다(research.md R2). 완료 조건: `TestManifestID` 통과
- [X] T007 [US1] 웹앱 검사(`cd webapp && npm run lint && npm run check-types && npm test`)와 `make dist`를 실행한다. 완료 조건: 기준선 대비 새 실패 0개, `dist/com.okrbest.badges-0.2.2.tar.gz` 안의 `plugin.json` ID가 `com.okrbest.badges`(quickstart 5단계), 빌드한 `webapp/dist/main.js`에 `com.okrbest.badges`가 있고 `com.mattermost.badges`가 없다(FR-004). 커밋: `feat(002): ...`

**Checkpoint**: 새 ID로 배포판이 만들어진다. 공개 경로 상수는 아직 예전 값이다.

---

## Phase 4: User Story 2 - 다른 플러그인이 공개 모델로 배지 API를 부른다 (Priority: P2)

**Goal**: `badgesmodel.PluginPath`가 `/com.okrbest.badges`이다(FR-002, [contracts/plugin-path.md](contracts/plugin-path.md))

**Independent Test**: `go test -race -run TestPluginPathMatchesManifest ./server/...`

### Tests for User Story 2

- [X] T008 [US2] `server/plugin_id_test.go`에 `TestPluginPathMatchesManifest`를 추가한다. `badgesmodel.PluginPath == "/" + manifest.Id`를 확인한다([data-model.md](data-model.md) 검증 규칙). 실행해서 실패를 확인하고 verification.md에 남긴다. 커밋: `test(002): ...`

### Implementation for User Story 2

- [X] T009 [US2] `badgesmodel/constants.go`의 `PluginPath`를 `/com.okrbest.badges`로 바꾼다. 다른 상수는 그대로 둔다. 완료 조건: `go test -race ./server/... ./badgesmodel/...`와 `go vet ./server/... ./badgesmodel/...` 통과. 커밋: `feat(002): ...`

**Checkpoint**: 코드에 예전 ID가 남지 않는다.

---

## Phase 5: User Story 3 - 개발자가 문서에서 새 ID를 본다 (Priority: P3)

**Goal**: 문서가 새 ID를 안내하고 로드맵이 범위 조정을 반영한다(FR-005, FR-007)

**Independent Test**: [quickstart.md](quickstart.md) 2·7단계

- [X] T010 [P] [US3] `README.md`, `README_en.md`의 `com.mattermost.badges`를 `com.okrbest.badges`로 바꾼다(`PluginPath` 설명, ensure·grant URL 예시). 설치 안내에 "원본(Mattermost) Badges 플러그인이 설치되어 있으면 먼저 끄고 지운다. 두 플러그인은 같은 데이터 테이블을 쓴다"를 추가한다(spec.md Edge Cases 첫 항목). FR-005를 지키도록 안내 문장에 예전 ID 문자열을 쓰지 않는다
- [X] T011 [P] [US3] `spec-docs/ARCHITECTURE.md`의 Plugin ID 표, 배포판 경로, 스토어 키, API URL 예시를 새 ID로 바꾼다
- [X] T012 [P] [US3] `spec-docs/plan.md`의 API URL, 스토어 키, 클라이언트 URL, 웹소켓 이벤트 이름 예시를 새 ID로 바꾼다
- [X] T013 [P] [US3] `spec-docs/recognition/03-roadmap.md`에서 0-2 완료 기준의 KV→SQL 이전 검증을 빼고 0-4 완료 기준에 넣는다(research.md R5, 2026-12-03 사용자 결정). 0-2 행에 완료 날짜는 넣지 않는다(병합 후 갱신)
- [X] T014 [P] [US3] `spec-docs/recognition/HANDOFF.md` 0-2 행의 "`server/manifest.go`와 `webapp/src/manifest.ts`를 다시 만든다"를 사실에 맞게 고친다(manifest.ts는 `plugin.json`을 직접 가져온다, research.md R2)
- [X] T015 [US3] quickstart 2단계 검색이 출력 없이 끝나는지 확인한다. 커밋: `docs(002): ...`

**Checkpoint**: 모든 스토리 완료.

---

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T016 requesting-code-review로 독립 리뷰를 받는다(입력: `master..HEAD` diff, spec.md, contracts/plugin-path.md). Critical·Important 문제를 receiving-code-review로 처리한다. 독립 리뷰를 못 하면 한계를 기록한다
- [X] T017 [quickstart.md](quickstart.md) 1~8단계를 실행하고 verification.md에 명령·종료 코드·결과, SC-001~SC-005 판정, 기준선 대비 새 실패 수를 기록한다. 서버가 없으면 SC-003은 미검증으로 적는다. 함께 확인한다: `git diff master -- plugin.json`이 `id` 줄만 바꿨다(FR-008). 빈 KV에서 KV→SQL 이전이 활성화를 막지 않는다는 판단은 코드 확인(`server/sqlstore/kv_migration.go`)만 했고 실행 확인은 0-4로 넘긴다고 적는다(spec.md Edge Cases 둘째 항목)
- [ ] T018 speckit-converge로 명세와 구현의 차이를 확인한다. 남은 일은 이 파일에 태스크로 추가한다
- [ ] T019 finishing-a-development-branch로 마무리한다. `master`에 `--ff-only`로 반영하고, 병합 후 로드맵 0-2에 완료 날짜를 적을지 사용자에게 확인한다. SC-003이 미검증이면 "완료(설치 미검증, 0-6 배포 경로에서 확인)"처럼 미검증을 함께 적는다. 확인하지 않은 설치를 완료로 쓰지 않는다. push는 사용자 확인 후 한다

---

## Dependencies & Execution Order

- T001 → T002 → T003 → US1 → US2 → US3 → Polish 순서로 진행한다.
- US1(T004~T007): 기준선(T003) 뒤. T004 실패 확인 → T005 → T006 → T007.
- US2(T008~T009): `server/plugin_id_test.go`를 US1과 함께 쓰므로 US1 뒤. 코드상으로는 독립이다.
- US3(T010~T015): 코드와 독립이다. US1·US2와 병렬로 할 수 있지만, 한 사람이 진행하므로 순서대로 한다.
- T016~T019: 모든 스토리 뒤.

## Parallel Example: User Story 3

```text
T010 README.md, README_en.md
T011 spec-docs/ARCHITECTURE.md
T012 spec-docs/plan.md
T013 spec-docs/recognition/03-roadmap.md
T014 spec-docs/recognition/HANDOFF.md
```

## Implementation Strategy

- MVP는 US1이다. 새 ID 배포판이 만들어지면 설치를 시험할 수 있다.
- US2는 공개 계약을 맞추고, US3은 문서를 맞춘다. 세 스토리를 모두 마친 뒤 한 번에 `master`에 반영한다. 중간 상태(US1만 완료)는 ID와 `PluginPath`가 어긋나므로 반영하지 않는다.
- 실행 방식은 executing-plans다(plan.md 프로젝트 검토).

## Notes

- 생성 파일(`server/manifest.go`)은 `make apply`로만 만든다.
- 판 번호, Go 모듈 경로, 테이블 이름, 플러그인 이름, `homepage_url` 등 URL은 바꾸지 않는다(FR-008).

## 검증 과제 (삭제하지 않는다)

- 실행 입력: 태스크 ID, 선행 의존, 변경 파일, 완료 조건과 검증 명령을 적는다. Superpowers 실행 스킬은 이 tasks.md를 정본으로 사용한다.
- 작업 격리: 구현 코드 수정 전에 worktree를 준비·확인하고 같은 기능의 spec·plan·tasks가 있는지 확인한다.
- 코드 리뷰: 명세 준수·코드 품질을 검토하고 Critical·Important 문제를 해결한다. 독립 리뷰를 못 하면 그 한계를 기록한다.
- 품질 게이트: 변경 범위에 맞는 검사와 운영 문서(spec-docs/workflow.md)의 품질 게이트를 실행하고, 기준선 대비 새 실패가 0개인지 기록한다.
- 종단 검증: quickstart.md를 실제로 실행하고 결과를 verification.md에 기록한다.
- SC 검증: spec.md의 SC-###마다 측정·확인 결과를 남긴다.
- 동작 테스트에는 구현 전 실패와 구현 후 통과를 연결한다. 문서·번역만 바꾸면 해당 없음과 이유를 기록한다.
- 브랜치 마무리: 최신 검증과 converge 뒤에 진행한다. 남은 과제가 있으면 구현·리뷰·검증으로 돌아간다.
- 원본 관련 변경이면 원본 SHA와 cherry-pick·adapt·exclude·spec·건너뜀·기준선 판정을 남긴다. 이 기능은 원본 커밋을 반영하지 않으므로 해당 없음이다.

## Phase 7: Convergence

- [X] T020 `spec-docs/recognition/HANDOFF.md` 0-4 행의 완료 기준에 "KV→SQL 이전 코드를 테스트 데이터로 검증한다"를 추가해 로드맵 0-4와 맞춘다 per FR-007 (partial)
