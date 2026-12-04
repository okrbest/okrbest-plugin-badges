# Research: 배포 경로

## R1. 품질 게이트를 한 곳에만 두는 방법(FR-002, SC-004)

- **Decision**: `ci.yml`에 `on: workflow_call`을 추가하고, 입력 `upload-bundle`(boolean, 기본 `false`)을 받는다. `release.yml`의 `checks` 작업은 `uses: ./.github/workflows/ci.yml`로 그 워크플로를 호출하고 `upload-bundle: true`를 넘긴다. `checks` 작업은 마지막 단계 `make dist` 뒤에, 이 입력이 참일 때만 `dist/*.tar.gz`를 실행 산출물(`bundle`, 보관 1일)로 올린다.
- **Rationale**:
  - 검사 단계를 복사하지 않아 게이트가 갈라질 수 없다.
  - PR·`master` 실행에서는 입력이 없어 `false`가 되므로 지금 동작이 그대로다(산출물 보관은 비목표).
  - `master`에 브랜치 보호·ruleset이 없다(2026-12-04 `gh api`로 확인). 그래서 호출될 때 검사 이름이 `checks / checks`로 보여도 필수 검사 설정이 깨지지 않는다.
- **세부**:
  - `ci.yml`의 `concurrency` 그룹은 `ci-${{ github.ref }}`다. 호출하는 쪽(`release.yml`)은 `release-${{ github.ref }}`로 이름을 달리해 같은 그룹으로 서로 막는 일을 피한다. 태그 실행은 취소하지 않는다(`cancel-in-progress`가 `pull_request`일 때만 참).
  - 호출되는 작업의 권한은 호출 쪽 `permissions: contents: read`로 제한한다.
- **Alternatives considered**:
  - 검사 단계를 `release.yml`에 복사하는 방법: 두 벌이 생겨 SC-004를 어긴다.
  - 복합 Action(composite)으로 단계를 묶는 방법: 서비스 컨테이너(PostgreSQL)를 composite에 넣을 수 없어 작업 정의가 여전히 두 벌이 된다.
  - 태그 푸시도 `ci.yml`의 `on`에 넣고 같은 실행에서 릴리스하는 방법: 검사 작업 전체가 쓰기 권한을 갖게 되어 FR-008을 어긴다.

## R2. 사전 검사(FR-003·004·005, SC-003)

- **Decision**: `.github/scripts/release-guard.sh`가 태그 이름을 인자로 받아 다음 순서로 확인한다. 하나라도 어긋나면 이유를 한 줄로 출력하고 0이 아닌 값으로 끝낸다.
  1. 형식이 `^v[0-9]+\.[0-9]+\.[0-9]+$`인지 확인한다.
  2. `v` 뒤의 값이 `plugin.json`의 `version`과 같은지 확인한다. 값은 `node`로 읽는다(로컬에 `jq`가 없다).
  3. `git merge-base --is-ancestor HEAD origin/master`로 태그 커밋이 `master`에 포함되는지 확인한다. checkout은 `fetch-depth: 0`으로 한다.
  4. 같은 태그 이름의 릴리스가 없는지 확인한다. `gh api repos/$GITHUB_REPOSITORY/releases/tags/$TAG`가 404면 통과다. 성공하면 "이미 있음"으로 실패한다. 그 밖의 오류도 실패다(확인할 수 없으면 진행하지 않는다).

  `release.yml`의 `guard` 작업이 이 스크립트를 `checks`보다 먼저 실행한다. `checks`와 `release`는 `needs`로 `guard` 뒤에 실행된다.
- **Rationale**:
  - 빠르게 실패해 게이트 실행 시간을 아낀다.
  - 스크립트로 분리했기 때문에 로컬과 PR 검사에서 테스트할 수 있다.
  - 태그 이름은 `env:`로 넘긴다. `${{ }}`를 셸에 직접 넣지 않아 스크립트 인젝션을 막는다.
- **Alternatives considered**:
  - YAML 안의 인라인 셸: 테스트할 수 없다.
  - 태그 패턴을 `on.push.tags`에서 `v[0-9]+.[0-9]+.[0-9]+`로 좁히는 방법: 잘못된 형식의 태그가 실행조차 안 되어 실패가 보이지 않는다. 그래서 `v*`로 받고 스크립트가 거부한다.

## R3. 사전 검사 테스트(TDD)

- **Decision**: `.github/scripts/release-guard.test.sh`가 실행마다 임시 디렉터리를 만들고 다음을 준비한다.
  - `master` 브랜치를 가진 원격 역할의 bare 저장소와 그 복제본
  - `plugin.json`
  - 작업 브랜치 커밋
  - `PATH` 앞에 둔 가짜 `gh`: 환경변수로 404·200·기타 오류를 흉내 낸다

  확인할 경우는 다음과 같다.
  - 정상: 통과
  - 형식 오류
  - 버전 불일치
  - `master` 미포함
  - 릴리스 있음
  - 릴리스 확인 오류

  각 거부 경우에는 종료 코드와 출력 이유를 함께 확인한다. 이 테스트는 `ci.yml`의 단계로 PR마다 실행한다.
- **Rationale**: SC-003의 거부 3종을 실제 GitHub에 잘못된 태그를 올리지 않고 재현한다. 저장소에 쓸모없는 태그·실패 기록을 남기지 않는다.
- **Alternatives considered**:
  - bats 같은 테스트 도구: 새 의존성이 생긴다.
  - 실제 저장소에 잘못된 태그를 푸시하는 방법: 외부에 흔적이 남는다. 대신 실제 환경에서는 "이미 있는 릴리스" 한 가지만 확인한다. `v0.3.0` 생성 뒤 같은 실행을 다시 실행해 실패하는지 본다(quickstart 5).

## R4. 릴리스 생성과 덮어쓰기 방지(FR-005·006·007·008)

- **Decision**: `release` 작업은 `needs: [guard, checks]`, `permissions: contents: write`로 실행하며 checkout하지 않는다. 단계는 다음과 같다.
  1. `bundle` 산출물을 내려받는다.
  2. 파일이 정확히 `com.okrbest.badges-<버전>.tar.gz` 하나인지 확인한다.
  3. 묶음 안의 `com.okrbest.badges/plugin.json`의 `id`·`version`이 기대값과 같은지 확인한다.
  4. `sha256sum <파일> > <파일>.sha256`으로 체크섬 파일을 만든다. 이 형식은 `sha256sum -c`로 바로 확인할 수 있다.
  5. 본문 파일을 만든다(태그 커밋, 체크섬, `spec-docs/deploy.md`의 태그 고정 링크).
  6. `gh release create "$TAG" <두 파일> --repo "$GITHUB_REPOSITORY" --verify-tag --draft --title "$TAG" --notes-file <본문>`을 실행한다.
  7. 마지막으로 `gh release edit "$TAG" --draft=false`로 공개한다.
- **Rationale**:
  - 쓰기 권한을 가진 작업은 외부 코드(npm·Go 의존성)를 실행하지 않는다.
  - 초안으로 만든 뒤 두 파일이 모두 올라가야 공개되므로, 파일이 일부만 첨부된 공개 릴리스가 생기지 않는다(Edge Case).
  - 같은 태그의 공개 릴리스가 있으면 `guard`에서 실패한다. 경합으로 그 사이에 생겨도 `gh release create`가 이미 있는 태그에 대해 오류(422)를 낸다. `--clobber`는 쓰지 않는다.
- **남는 위험**:
  - 실패한 실행이 초안을 남길 수 있다. 초안은 태그 조회(`releases/tags/…`)에 잡히지 않아 다음 실행을 막지 않지만, 쌓일 수 있다. 절차 문서에 "실패한 초안은 지운다"를 적는다.
  - 공개 릴리스는 저장소 관리자가 손으로 파일을 바꿀 수 있다. GitHub 저장소 설정 "Immutable releases"를 켜면 막을 수 있다. 이 설정은 저장소 관리 결정이라 이번 구현에서 바꾸지 않고, 사용자에게 권고만 한다.
- **Alternatives considered**:
  - 외부 릴리스 Action(softprops/action-gh-release 등): 외부 코드에 쓰기 권한을 줘야 한다.
  - 한 번에 공개 생성: 파일 업로드가 중간에 실패하면 일부만 첨부된 릴리스가 남는다.

## R5. 버전과 매니페스트 링크(FR-012)

- **Decision**: `plugin.json`의 `version`을 `0.3.0`으로 올린다. 원본 저장소를 가리키는 `homepage_url`·`support_url`·`release_notes_url`은 이 저장소로 바꾼다. `release_notes_url`은 `.../releases/tag/v0.3.0`이다. `make apply`로 `server/manifest.go`를 다시 만든다.
- **Rationale**:
  - 시스템 콘솔의 "릴리스 노트" 링크가 원본 v0.2.2를 가리키면 운영본 추적이 틀어진다.
  - 버전을 올릴 때 `release_notes_url`도 함께 바꾸는 것을 절차 문서의 버전 올림 단계에 적는다.
- **Alternatives considered**:
  - 버전만 올리는 방법: 링크가 계속 원본을 가리킨다.
  - 검사 스크립트가 `release_notes_url`까지 확인하는 방법: 가능하지만 요구 범위 밖이다. 문서 단계로 충분하고, 틀려도 링크 하나라서 위험이 낮다.

## R6. 운영 업로드 절차(FR-009·010)

- **Decision**: `spec-docs/deploy.md`에 두 방법을 적는다.
  - (가) 시스템 콘솔: 플러그인 관리 → 업로드 → 활성화.
  - (나) 토큰: 저장소 체크아웃의 `./build/bin/pluginctl deploy com.okrbest.badges <받은 파일>`. 이 명령은 업로드(덮어쓰기)와 활성화를 함께 한다. `MM_SERVICESETTINGS_SITEURL`·`MM_ADMIN_TOKEN`은 그 셸에서만 설정한다. 셸 기록에 남지 않도록 `read -s`로 토큰을 입력받는 예를 쓴다.

  `make deploy`는 받은 파일이 아니라 새로 빌드한 파일을 올리므로 운영에 쓰지 않는다고 명시한다. 대안으로 `mmctl plugin add --force` + `mmctl plugin enable`도 적는다. 업로드 전에는 `sha256sum -c`로 확인하고, 업로드 후에는 콘솔 또는 `mmctl plugin list`로 버전·활성 상태를 확인한다. 원본 ID(`com.mattermost.badges`)가 켜져 있으면 끄는 단계를 넣는다. 되돌리기는 이전 릴리스 파일로 같은 업로드를 반복한다.
- **Rationale**:
  - 사용자가 지금 쓰는 두 방법(콘솔, 토큰)을 그대로 쓰되, 받은 파일을 올리도록 고정한다.
  - `pluginctl`은 저장소에 이미 있고 로컬 모드 소켓(`MM_LOCALSOCKETPATH`)도 지원해 로컬 검증과 같은 명령을 쓸 수 있다.
- **Alternatives considered**:
  - `make deploy`를 그대로 안내하는 방법: 검사되지 않은 로컬 빌드가 올라간다(안티 목표).
  - curl로 API를 호출하는 방법: 토큰이 명령줄 인자로 보인다.

## R7. 워크플로 문법 확인

- **Decision**: 구현 중에 `GOMODCACHE`·`GOCACHE`를 scratch 경로로 둔다. 그 상태로 `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12`를 실행한다. shellcheck가 없으면 actionlint의 셸 검사는 건너뛰어지므로, 그 사실을 `verification.md`에 적는다.
- **Rationale**:
  - 푸시 전에 YAML·표현식·`needs`·재사용 워크플로 입력 오류를 잡는다.
  - 홈 디렉터리의 도구 설치나 설정을 바꾸지 않는다.
- **Alternatives considered**: 푸시해서 확인하는 방법은 실패한 실행 기록이 남는다.

## R8. 종단 검증과 첫 릴리스 순서

- **Decision**: 순서는 다음과 같다.
  1. PR을 rebase merge로 `master`에 반영한다(사용자 승인).
  2. 그 `master` 커밋에 `v0.3.0` 태그를 단다(사용자 승인).
  3. 실행 결과와 릴리스를 확인한다.
  4. 파일을 scratch 경로로 받아 체크섬을 확인한다.
  5. 로컬 12.2 서버의 로컬 모드로 `pluginctl deploy`(`MM_LOCALSOCKETPATH`)로 설치하고 ID·버전·활성 상태를 확인한다.
  6. 되돌리기 연습: 원본 0.2.2 번들을 직접 빌드해 올린 뒤 다시 `v0.3.0` 파일을 올린다. 0.2.2 번들은 `master`의 이전 커밋 `77aa25f`로 `make dist`해서 만든다.
  7. 같은 태그 실행을 다시 실행해 "이미 있는 릴리스"로 실패하는지 본다.
  8. 운영 업로드는 사용자가 하고 버전·활성 여부를 받아 기록한다.

  구현 브랜치의 PR 검사가 통과해야 1번으로 간다.
- **Rationale**: 태그는 `master` 커밋에만 달 수 있다(FR-004). 그래서 실제 릴리스 확인은 반영 뒤에만 가능하다. 반영 뒤 문제가 나오면 새 `fix/` 브랜치와 다음 수 버전(`v0.3.1`)으로 고친다. 기존 릴리스는 덮어쓰지 않는다.
- **Alternatives considered**:
  - 작업 브랜치에 시험 태그 달기: FR-004로 실패하는 게 정상이므로 정상 경로를 확인할 수 없다.
  - 포크 저장소에서 시험: 추가 저장소가 필요하고 사용자 범위 밖이다.
