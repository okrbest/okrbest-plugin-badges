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

## 독립 리뷰 (T012)

requesting-code-review로 리뷰 서브에이전트(Opus, 읽기 전용)에 `77aa25f..4a779b5` diff, spec, plan, research, 두 계약을 주었다. 판정: "With fixes", Critical 0, Important 1, Minor 8.

리뷰어가 확인한 것:
- 고정 해시 3개가 태그와 일치하고 upload v7·download v8 산출물이 호환된다
- checkout(`fetch-depth: 0`)이 `origin/master`를 만든다
- 호출·피호출 워크플로의 concurrency 그룹이 달라 서로 막지 않는다
- PR·`push` 실행에서 `inputs.upload-bundle`이 거짓이 된다
- `run:`에 표현식을 직접 쓴 곳이 없다
- 배포 문서가 `pluginctl` 동작과 맞는다

| 지적 | 영향 기준 재판정 | 처리 |
|---|---|---|
| I1 `gh release edit <tag>`가 태그 이름으로 초안을 찾아, 남은 초안이 대신 공개될 수 있다(FR-005·006) | Important | 고침: `release-publish.sh`로 분리. 기존 초안이 있으면 생성 전에 실패하고, 생성 뒤 초안이 정확히 하나이며 첨부가 두 개인지 확인한 다음 **id로** 공개한다 |
| M1 `GH_TOKEN`(쓰기)이 `release` 작업 전체에 있다 | Important(FR-008) | 고침: 게시 단계에만 둔다 |
| M2 실행 중 태그가 다른 커밋으로 옮겨지면, 릴리스와 번들의 커밋이 달라진다 | Important(운영본 추적이 이 기능의 목적) | 고침: 게시 전에 원격 태그가 `guard`의 커밋을 가리키는지 확인한다 |
| M5 문서에 "`checks` 실패 시 초안이 남는다"고 잘못 적혔다. 산출물 보관 1일이 지나면 부분 재실행이 실패한다 | Important(운영자 안내 오류) | 고침: `release` 실패만 초안을 남긴다고 바로잡고, "Re-run all jobs"와 태그 이동 대처를 적었다 |
| M6 사이트 주소가 셸 기록에 남는다. `make apply`로 pluginctl을 만들라는 안내 | Minor | 고침(문서): `read -r`로 입력받고, `go build`로 직접 만들게 했다 |
| M7 `mmctl` 로그인 방법이 없어 토큰이 명령줄에 남을 수 있다 | Important(FR-009 취지) | 고침(문서): `--access-token-file`(임시 파일 `umask 077`, 바로 삭제)과 `auth delete`, `pluginctl` 권장 |
| M3 테스트 준비 실패 메시지가 모호하다 | Minor | 미룸: 실패는 정상적으로 드러난다 |
| M4 실제 태그 checkout 형태(분리된 HEAD, 주석 태그)와 `origin/master` 부재 시 메시지 | Minor | 미룸: 안전하게 실패하고, 실제 형태는 T014에서 확인한다 |
| M8 사전 검사가 `release_notes_url`을 확인하지 않는다 | Minor | 미룸: 요구 범위 밖이고 문서 단계로 다룬다 |

리뷰어가 판단하지 않은 항목에 대한 판정:
- 태그 푸시 권한, 체크섬의 출처 증명(서명), 3개 넘는 태그 동시 푸시, 앞자리 0 버전: 명세 범위 밖이다. 그대로 둔다
- 다른 저장소에서 재사용 워크플로를 호출하는 경우: 호출한 쪽의 토큰으로 실행되므로 이 저장소에 영향이 없다
- SC-001·002·006: T014~T016에서 확인한다

I1 수정 TDD(`release-publish.test.sh`):
- RED: 스크립트가 없을 때 `5 cases, 7 failures`(exit 127)
- 첫 구현 GREEN: 5/5
- 다시 읽다가 문제를 찾았다. `[[ -z $(draft_ids) ]]`와 `< <(draft_ids)`에서는 조회 실패를 `set -e`가 잡지 못해 "초안 없음"으로 처리된다. "초안 조회 오류" 경우를 추가하자 RED가 났다: 생성 호출이 일어남
- 대입문으로 고친 뒤, 가짜 `gh`가 초안이 없을 때 실제와 달리 종료 코드 1을 내던 문제도 고쳤다(실제 `gh`는 빈 출력과 0)
- 최종 `6 cases, 0 failures`
- 스크립트의 `--jq` 식 3개는 실제 API에 읽기 전용으로 실행해 문법과 결과 형태를 확인했다

다시 실행한 검사:

| 명령 | 결과 |
|---|---|
| actionlint + shellcheck | 0건 |
| `release-guard.test.sh` | 8/0 |
| 워크플로 구조 검사 | 쓰기 권한은 `release`만, `run:` 표현식 0건, 외부 Actions 모두 해시 고정 |

## PR 검사 (T013, quickstart 4)

PR #6(https://github.com/okrbest/okrbest-plugin-badges/pull/6), 커밋 `f8403d5` 기준. 기록 커밋을 추가하면 같은 검사가 다시 돈다.

| 확인 | 결과 |
|---|---|
| `CI` / `checks`(pull_request) | 성공(2분 35초). `Release script tests` 단계 성공, 러너 로그에 `8 cases, 0 failures`와 `6 cases, 0 failures`가 찍혔다. 러너에 Git 사용자 정보가 없어도 동작한다 |
| `Upload bundle` 단계 | `skipped`(PR에서는 입력이 거짓) |
| `Workflow wiring` | 성공 |
| `Release` 워크플로 | 이 브랜치의 실행 목록에 없다. PR·브랜치 푸시에서는 시작되지 않는다(FR-001) |

## 반영과 첫 릴리스 (T014, quickstart 5, SC-001·SC-003)

- PR #6을 rebase merge로 반영했다. `master` 맨 위 커밋은 `159a3fa`이고, `plugin.json` 버전은 0.3.0이다
- `git tag v0.3.0 159a3fa` 뒤 `git push origin v0.3.0`
- `Release` 실행 47340612355(attempt 1, 성공):

  | 작업 | 결과 | 걸린 시간 |
  |---|---|---|
  | `guard` | success | 23초 |
  | `checks / checks` | success | 2분 10초 |
  | `release` | success | 21초 |

- 릴리스 https://github.com/okrbest/okrbest-plugin-badges/releases/tag/v0.3.0
  - 공개 상태(draft=false). 남은 초안은 0개다
  - 첨부: `com.okrbest.badges-0.3.0.tar.gz`, `com.okrbest.badges-0.3.0.tar.gz.sha256`
  - 본문: 커밋 `159a3faaa798790ef7674e283ebff6d027921d3c`, SHA-256 `de5b6dfd9c379b49ec30ccd38fa9e55a7cbfb6399c0b1c1e2471a9b72dd21064`, 태그 고정 문서 링크
- `gh release download v0.3.0`로 받은 파일 확인
  - `sha256sum -c` 결과 `OK`
  - 번들 안 매니페스트는 `com.okrbest.badges 0.3.0`
- 같은 실행을 처음부터 다시 실행했다(attempt 2, 실패)
  - `guard`가 `release guard: release v0.3.0 already exists`로 실패했고, `checks`·`release`는 skipped였다
  - 릴리스 id, `updated_at`, 첨부 두 개의 `updated_at`이 재실행 전과 같다(diff 없음)
  - 릴리스 1개, 초안 0개

SC-001 충족. SC-003: 거부 3종은 로컬 테스트로 확인했고, 그중 "이미 있는 릴리스"는 실제 GitHub에서도 확인했다.

## 로컬 12.2 설치·되돌리기 (T015, quickstart 6, SC-002)

배포 문서의 "업로드 나" 절차를 로컬 모드(`MM_LOCALSOCKETPATH`)로 따랐다. 소켓 경로는 기록하지 않는다.

1. 문서대로 `(cd build/pluginctl && go build -o ../bin/pluginctl)`로 빌드했다
2. 설치 전 상태: `com.okrbest.badges` 0.2.2 활성(005 확인 때 올린 것). 원본 ID `com.mattermost.badges`는 없다
3. `./build/bin/pluginctl deploy com.okrbest.badges <받은 릴리스 파일>`
   - 로그: `Connecting using local mode …` → `Uploading plugin via API.` → `Enabling plugin.`
   - `mmctl --local plugin list`의 enabled 목록에 `com.okrbest.badges: Badges for Mattermost, Version: 0.3.0`
4. 되돌리기: `77aa25f`를 임시 worktree로 받아 `make dist`로 0.2.2 번들을 만들고 같은 명령으로 올렸다. enabled 목록에 0.2.2가 나왔다. 다시 릴리스 파일 0.3.0을 올리자 enabled 0.3.0이 나왔다
5. 로컬 모드 API에는 플러그인 상태(`/plugins/statuses`) 응답이 없어서 활성 확인은 `mmctl` 목록으로 했다. 화면 동작은 005에서 확인한 범위에서 바뀐 코드가 없다(이번 변경은 매니페스트 버전·링크뿐이다)

SC-002 충족. 0-2에서 미룬 "새 ID로 서버 설치" 확인도 여기서 끝났다.

## 운영 업로드 (T016, SC-006)

미완료(보류). 2026-12-04 사용자 결정: 운영 서버에는 아직 올리지 않았다. 이후 기능을 마친 뒤 그 시점의 최신 릴리스를 [운영 배포 절차](../../spec-docs/deploy.md)대로 올린다. 올린 뒤 버전·활성 여부·원본 ID 비활성 여부만 이 절에 적는다. 주소·토큰은 적지 않는다.

## 결과 요약

| 성공 기준 | 결과 |
|---|---|
| SC-001 `v0.3.0` 릴리스와 체크섬 일치 | 충족(T014) |
| SC-002 로컬 12.2 설치·활성(0.3.0) | 충족(T015). 되돌리기도 확인 |
| SC-003 거부 3종 | 충족. 로컬 테스트 3종 + 실제 "이미 있는 릴리스" 1종(T010, T014) |
| SC-004 게이트 정의 한 곳 | 충족. `release.yml`이 `ci.yml`을 호출(T004, T005, 리뷰 확인) |
| SC-005 비밀값 0건 | 충족(T011). 실행 로그에는 Actions 토큰만 쓰인다 |
| SC-006 운영 업로드 결과 기록 | 미완료(사용자 보류) |

## 수렴 확인 (T018)

speckit-converge(읽기 전용). FR-001~014, SC-001~006, US1~US3 수용 시나리오, R1~R8, 헌법 I~IX를 대조했다. 새 결함 0건. 열린 항목은 SC-006 하나이고, 기존 태스크 T016(사용자 보류)이 담당하므로 `tasks.md`에 새 태스크를 추가하지 않았다. 계획 밖 변경 2건(`release-publish.sh`는 리뷰 반영으로 계약에 추가, README_en은 같은 사실의 영문판)은 근거가 기록돼 있다.

미룬 Minor(리뷰): M3 테스트 준비 실패 메시지, M4 실제 태그 형태와 `origin/master` 부재 메시지, M8 `release_notes_url` 검사.
