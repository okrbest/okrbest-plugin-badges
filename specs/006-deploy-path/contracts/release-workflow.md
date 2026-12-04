# Contract: 릴리스 워크플로

파일: `.github/workflows/release.yml`(새), `.github/workflows/ci.yml`(재사용 가능하게 바꿈), `.github/scripts/release-guard.sh`, `.github/scripts/release-publish.sh`(리뷰 반영으로 추가).

## 시작 조건

- `push`의 `tags: ['v*']`에서만 시작한다. 브랜치 푸시·PR에서는 시작하지 않는다(FR-001)
- 워크플로 기본 권한은 `contents: read`
- `concurrency.group`: `release-${{ github.ref }}`, 취소하지 않는다

## 작업

| 작업 | needs | 권한 | 하는 일 |
|---|---|---|---|
| `guard` | - | `contents: read` | checkout(`fetch-depth: 0`, 자격 증명 저장 안 함) → `release-guard.sh "$TAG"`(`TAG`, `GH_TOKEN`은 `env:`로) |
| `checks` | `guard` | `contents: read` | `uses: ./.github/workflows/ci.yml`, `with: upload-bundle: true` |
| `release` | `guard`, `checks` | `contents: write` | 산출물 받기 → 번들 확인 → 체크섬·본문 → 검사한 커밋의 `.github/scripts`만 sparse checkout → `release-publish.sh`(이 단계만 `GH_TOKEN`) |

`release` 작업은 프로젝트 빌드·npm·Go 코드를 실행하지 않는다. 실행하는 저장소 코드는 검사한 커밋의 `release-publish.sh`뿐이다.

## `ci.yml` 변경

- `on`에 `workflow_call` 추가. 입력 `upload-bundle`(boolean, 기본 `false`)
- `pull_request`·`push: master` 동작과 단계는 그대로다. 단, 릴리스 스크립트 테스트 단계(`release-guard.test.sh`, `release-publish.test.sh`)를 하나 추가한다
- `make dist` 뒤에 `if: inputs.upload-bundle`일 때만 `dist/*.tar.gz`를 산출물 `bundle`로 올린다(보관 1일, 파일 없으면 실패)

## 사전 검사 (guard)

`release-guard.sh <tag>`. 환경: 현재 디렉터리가 태그 커밋의 checkout, `origin/master` 참조가 있음, `GITHUB_REPOSITORY`, `GH_TOKEN`.

| 순서 | 조건 | 실패 메시지(앞부분) | 종료 |
|---|---|---|---|
| 1 | 태그가 `^v[0-9]+\.[0-9]+\.[0-9]+$` | `invalid tag format` | 1 |
| 2 | 태그 버전 = `plugin.json` `version` | `tag version ... does not match plugin.json version ...` | 1 |
| 3 | `HEAD`가 `origin/master`에 포함 | `tag commit ... is not on origin/master` | 1 |
| 4 | 같은 태그의 릴리스가 없음(조회 404) | `release ... already exists` / `cannot check release` | 1 |
| - | 모두 통과 | `release guard passed for <tag>` | 0 |

## 게시 (publish)

`release-publish.sh <tag> <commit> <bundle> <checksum> <notes>`. 환경: `GITHUB_REPOSITORY`, `GH_TOKEN`(쓰기).

| 순서 | 조건 | 실패 메시지(앞부분) |
|---|---|---|
| 1 | 원격 태그가 아직 `<commit>`을 가리킨다 | `tag … now points at …` |
| 2 | 같은 태그의 초안이 없다(조회 실패도 실패) | `draft release for … already exists` |
| 3 | `gh release create --draft --verify-tag`(공개 릴리스가 있으면 gh가 실패) | gh 오류 |
| 4 | 초안이 정확히 하나 | `expected one draft release …` |
| 5 | 그 초안의 첨부가 번들·체크섬 두 개 | `draft … has assets …` |
| - | 그 초안을 id로 공개(`PATCH draft=false`) | 성공 시 `published <tag> (release <id>)` |

## 릴리스 단계의 확인

- 산출물 안 파일이 정확히 `com.okrbest.badges-<버전>.tar.gz` 하나
- 그 안의 `com.okrbest.badges/plugin.json` `id`·`version`이 기대값
- 하나라도 어긋나면 릴리스를 만들지 않고 실패

## 산출

- 공개 릴리스 `<tag>`: 번들, `<번들>.sha256`, 본문(커밋·체크섬·`https://github.com/<repo>/blob/<tag>/spec-docs/deploy.md`)
- 실행 로그에 비밀값이 없다(쓰는 토큰은 Actions가 주는 `GITHUB_TOKEN`뿐)

## 테스트

`bash .github/scripts/release-guard.test.sh`: 정상 1 + 형식·버전·`master` 미포함·릴리스 있음·릴리스 확인 오류 5. 모두 기대한 종료 코드와 메시지일 때 0으로 끝난다.

`bash .github/scripts/release-publish.test.sh`: 정상 게시 1 + 기존 초안·태그 이동·첨부 누락·초안 2개·초안 조회 오류 5. 거부 경우에는 생성·공개 호출이 없어야 한다.
