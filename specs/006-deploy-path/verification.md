# Verification: 배포 경로

분류: 전체 결합 흐름(새 배포 경로, CI 계약 변경) / 실행: executing-plans 순차 실행 / 격리: `.worktrees/006-deploy-path`

서버 주소·소켓 경로·토큰·계정은 기록하지 않는다.

## 기준선 (T001)

시작 커밋 `1b341ab`(`master` `77aa25f` 위). 테스트 DB는 일회용 PostgreSQL 15 컨테이너(`BADGES_TEST_REQUIRE_DB=true`).

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 출력 없음 |
| `make check-style` | 0 | 웹앱 lint·타입, golangci-lint 0건 |
| `make test` | 0 | Go `server`·`server/i18n`·`server/sqlstore` ok, jest 2 suites / 3 tests 통과 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.2.2.tar.gz` |

## 사전 검사 스크립트 (T002·T003)

- 실행 방식: 세션의 worktree 보호 장치가 `.github` 상대 경로를 git 명령으로 오인해 막는다. 그래서 테스트는 worktree 안 절대 경로로 실행한다(`bash <worktree>/.github/scripts/release-guard.test.sh`). 실행 위치와 결과는 같다
- T002 RED: `release-guard.sh`가 없는 상태에서 실행. 종료 코드 1, 8 cases / 9 failures. 모든 경우가 `No such file or directory`(exit 127)로 실패해 구현 부재 때문임을 확인
- T003 GREEN: `release-guard.sh` 구현 뒤 같은 테스트 종료 코드 0, `8 cases, 0 failures`(정상, 형식 2종, 버전 불일치, `master` 미포함, 릴리스 있음, 조회 오류, 조회 인자)
- 실제 `gh api repos/okrbest/okrbest-plugin-badges/releases/tags/v0.3.0` 출력에 `gh: Not Found (HTTP 404)`가 포함됨을 확인해, 가짜 `gh`의 404 형식과 스크립트의 판정 기준이 실제와 같음을 확인

## 릴리스 워크플로 (T004·T005)

- T004: `ci.yml`에 `workflow_call`(입력 `upload-bundle`, 기본 `false`), 검사 스크립트 테스트 단계(Go vet 앞), 입력이 참일 때만 번들 산출물 업로드(`bundle`, 1일, 파일 없으면 실패)를 추가했다. PR·`master` 시작 조건·권한·concurrency는 그대로다
- T005: `release.yml`의 `release` 작업 "번들 확인·체크섬·본문" 단계를 워크플로에서 그대로 뽑아 실제 번들로 로컬 실행했다(`RUNNER_TEMP`·`GITHUB_REPOSITORY` 흉내)

| 경우 | 종료 코드 | 결과 |
|---|---|---|
| 정상(`v0.2.2`, 0.2.2 번들) | 0 | 체크섬 파일 생성, `sha256sum -c` OK, 본문에 커밋·번들·SHA-256·태그 고정 문서 링크 |
| 태그와 파일 이름 불일치(`v0.3.0`, 0.2.2 번들) | 1 | `expected only com.okrbest.badges-0.3.0.tar.gz ...` |
| 산출물에 다른 파일 섞임 | 1 | `expected only ... got: ... hostname` |
| 이름은 0.3.0인데 안의 매니페스트가 0.2.2 | 1 | `bundle manifest is com.okrbest.badges 0.2.2, want ... 0.3.0` |

- 릴리스 생성 단계(`gh release create --draft` → `gh release edit --draft=false`)는 실제 저장소에 쓰므로 로컬에서 실행하지 않았다. T014의 실제 실행으로 확인한다

## 로컬 확인 (T007, quickstart 2·3)

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| actionlint v1.7.12(`go run`, 캐시는 scratch) | 0 | 워크플로 3개 0건. shellcheck 0.11.0(`uvx --from shellcheck-py`, 캐시 scratch)을 붙여 `run:` 셸 검사도 포함 |
| `shellcheck .github/scripts/*.sh` | 0 | 처음에 테스트 스크립트 SC2164(설정 서브셸의 `cd` 실패 처리) 1건 → 서브셸에 `set -e` 추가 후 0건, 테스트 다시 `8 cases, 0 failures` |
| `make apply` 후 `git diff --exit-code server/manifest.go` | 0 | 커밋된 생성 파일이 최신 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` |
| 번들 안 `com.okrbest.badges/plugin.json` | - | `com.okrbest.badges 0.3.0`, `release_notes_url` = 이 저장소 `v0.3.0` |
| 워크플로 구조 검사(YAML 파싱) | - | 최상위 권한 `contents: read`. 쓰기는 `release` 작업만. 세 워크플로의 `run:`에 `${{ }}` 0건. 외부 Actions 모두 커밋 해시 고정 |

## 잘못된 태그 거부 (T010, SC-003 로컬 근거)

- `release-guard.test.sh` 다시 실행: 종료 코드 0, `8 cases, 0 failures`
- 메시지 대조([contracts/release-workflow.md](contracts/release-workflow.md#사전-검사-guard)): `invalid tag format`, `tag version … does not match plugin.json version …`, `tag commit … is not on origin/master`, `release … already exists`, `cannot check release` 모두 계약 표와 같다(앞에 `release guard:` 접두사)
- `release.yml`: `checks`는 `needs: guard`, `release`는 `needs: [guard, checks]`라 `guard`가 실패하면 빌드·릴리스 작업이 실행되지 않는다
- 실제 GitHub에서의 거부 확인은 T014의 "이미 있는 릴리스" 재실행 1종으로 한다

## 전체 품질 게이트 (T011)

| 명령 | 종료 코드 | 결과 | 기준선 대비 |
|---|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 출력 없음 | 같음 |
| `make check-style` | 0 | 0건 | 같음 |
| `make test` | 0 | Go 3패키지 ok(`sqlstore`는 입력 불변으로 캐시 결과), jest 2 suites / 3 tests | 같음 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` | 파일 이름만 버전 따라 바뀜 |
| `bash .github/scripts/release-guard.test.sh` | 0 | `8 cases, 0 failures` | 새 검사 |
| `node .specify/scripts/check-workflow-wiring.mjs` | 0 | `Workflow wiring OK` | 같음 |

새 실패 0개.

비밀값 검색(quickstart 7, SC-005): `git grep -nE 'MM_ADMIN_TOKEN=[^ ]|MM_ADMIN_PASSWORD=[^ ]|https?://[^ ]*:8065|secrets\.'`(지난 기능 명세 제외) 결과 3건. 모두 실제 값이 아니다.

- `specs/006-deploy-path/quickstart.md`: 검색 명령 자체
- `specs/006-deploy-path/tasks.md`: "`secrets.*`는 쓰지 않는다"는 규칙 문장
- `webapp/package.json`: 원본부터 있던 로컬 개발 서버 주소(`localhost`)

워크플로는 `secrets.*`를 쓰지 않고 Actions의 `github.token`만 쓴다. `spec-docs/deploy.md`의 주소·토큰은 자리 표시와 변수 이름뿐이다.
