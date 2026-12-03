# Verification: 002 플러그인 ID 변경

## 요청 분류

- 분류: 전체 결합 흐름
- 근거: 플러그인 ID는 설치 경로·API 경로·KV 범위·공개 모델(`badgesmodel`)에 영향을 주는 호환성 변경이다. HANDOFF가 spec-kit 기능 하나로 진행하도록 정했다.
- 절차: brainstorming(짧은 설계 승인) → specify → plan → tasks → analyze(수정 5건 반영) → implement

## 실행 환경

| 항목 | 값 |
|---|---|
| 격리 | `.worktrees/002-plugin-id`(git worktree, 브랜치 `002-plugin-id`). 메인 checkout은 `master`로 돌렸다 |
| Node·npm | 24.13.1·11.8.0. 세션 제약으로 `nvm use` 대신 해당 판의 bin 경로를 PATH 앞에 두고 실행했다 |
| Go | 1.24.6 |
| golangci-lint | 설치되어 있지 않다. 미실행 |
| 실행 스킬 | executing-plans(순차 실행). 태스크가 순차 의존이라 subagent-driven-development를 쓰지 않았다 |

## 기준선 (T003, 변경 전 커밋 `1a259cb`)

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `cd webapp && npm ci --ignore-scripts --legacy-peer-deps` | 0 | 설치 완료 |
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `go test -race ./server/... ./badgesmodel/...` | 0 | 통과. 4개 패키지 모두 테스트 파일이 없다 |
| `cd webapp && npm run lint` | 0 | 통과 |
| `cd webapp && npm run check-types` | 0 | 통과 |
| `cd webapp && npm test` | 0 | 통과(테스트 파일 없음) |
| `make dist` | 0 | `dist/com.mattermost.badges-0.2.2.tar.gz`. 추적 파일 변경 없음 |
| `node .specify/scripts/check-workflow-wiring.mjs` | 0 | `Workflow wiring OK` |
| `golangci-lint run ./server/...` | - | 미실행. 도구 없음 |

## 구현 증거 (T004~T015)

| 태스크 | 명령 | 종료 코드 | 결과 |
|---|---|---|---|
| T004 RED | `go test -race -run TestManifestID ./server/` | 1 | `manifest.Id = "com.mattermost.badges", want "com.okrbest.badges"` (커밋 `2bc6247`) |
| T005·T006 GREEN | `make apply` 후 같은 명령 | 0 | 통과. `plugin.json`·`server/manifest.go` 각 1줄 변경 (커밋 `f9e41e7`) |
| T007 | `npm run lint`·`npm run check-types`·`npm test` | 0·0·0 | 기준선과 같다 |
| T007 | `make dist` | 0 | `dist/com.okrbest.badges-0.2.2.tar.gz`, 안의 `plugin.json` ID `com.okrbest.badges` |
| T007 | `grep -c` on `webapp/dist/main.js` | - | `com.okrbest.badges` 1건, `com.mattermost.badges` 0건 (FR-004) |
| T008 RED | `go test -race -run TestPluginPathMatchesManifest ./server/` | 1 | `badgesmodel.PluginPath = "/com.mattermost.badges", want "/com.okrbest.badges"` (커밋 `52918e0`) |
| T009 GREEN | `go vet ./server/... ./badgesmodel/...`, `go test -race ./server/... ./badgesmodel/...` | 0·0 | 통과 (커밋 `7cf7022`) |
| T015 | `git grep -n 'com.mattermost.badges' -- plugin.json badgesmodel server webapp/src README.md README_en.md spec-docs/ARCHITECTURE.md spec-docs/plan.md` | 1 | 출력 없음 (커밋 `f414dc3`) |

결정:
- `TestManifestID`는 상수 값을 확인한다. 원본 동기화나 재생성으로 ID가 원본 값으로 돌아가는 사고를 잡으려고 둔다.
- 로드맵 0-2 완료 기준에서 KV→SQL 이전 검증만 0-4로 옮기고, 설치·활성화 기준은 남겼다.
- README 설치 안내는 FR-005를 지키려고 예전 ID 문자열 없이 "원본(Mattermost) Badges 플러그인"으로 적었다.

## 코드 리뷰 (T016)

| 항목 | 내용 |
|---|---|
| 방식 | requesting-code-review. 독립 리뷰 서브에이전트(opus)에 `214f676..ab2df53` diff, spec·plan·contracts·tasks, 실행 결정 목록을 전달했다 |
| 판정 | With fixes. Critical 0, Important 1, Minor 4 |
| Important 1 | README 설치 안내가 원본 플러그인과 "같은 DB 테이블을 쓴다"고 잘못 적었다. `upstream-master`에 `sqlstore`가 없고 데이터를 KV(`KVGet`)에 저장함을 확인했다. 안내를 "`/badges` 명령과 `badges` 봇이 겹치고, 예전 ID의 포크 빌드와만 테이블을 함께 쓰며, 원본 데이터는 옮기지 않는다"로 고치고 spec.md Edge Cases 첫 항목도 맞췄다(커밋 `35601ef`). 문서 변경이라 실패 테스트 대신 사실 확인과 SC-001 검색으로 검증했다 |
| Minor(미반영) | HANDOFF 0-4 행에 KV→SQL 이전 검증 문구 없음 / README 설치 링크가 원본 릴리스(FR-008 범위 밖) / `plugin_id_test.go` 표 케이스 중복 / ARCHITECTURE.md 판 번호 0.2.1(기존 문제) |

## 종단 검증 (T017, 커밋 `35601ef`)

| quickstart | 명령 | 종료 코드 | 결과 |
|---|---|---|---|
| 1 | `go test -race -count=1 ./server/... ./badgesmodel/...` | 0 | `server` ok(테스트 2개), 나머지 테스트 없음 |
| 1 | `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| 2 | `git grep -n 'com.mattermost.badges' -- plugin.json badgesmodel server webapp/src README.md README_en.md spec-docs/ARCHITECTURE.md spec-docs/plan.md` | 1 | 출력 없음 |
| 3 | `make dist`(내부 `make apply`) 후 `git diff --exit-code server/manifest.go` | 0 | 커밋한 생성 파일과 같다 |
| 4 | `npm run lint`·`npm run check-types`·`npm test` | 0·0·0 | 기준선과 같다 |
| 5 | `make dist`, `tar -xzOf … plugin.json` | 0 | `dist/com.okrbest.badges-0.2.2.tar.gz` 1개, `"id": "com.okrbest.badges"`. 번들 `main.js`에 새 ID 1건, 예전 ID 0건 |
| 6 | 서버 설치 | - | **미검증.** 이 환경에 OKR.BEST 서버와 관리자 계정이 없다 |
| 7 | 로드맵 확인 | - | 0-4 완료 기준에 KV→SQL 이전 검증이 있다. 0-2에는 "0-4에서 한다"는 이월 표기만 있다 |
| 8 | `node .specify/scripts/check-workflow-wiring.mjs` | 0 | `Workflow wiring OK` |
| FR-008 | `git diff master -- plugin.json` | - | `id` 줄만 바뀌었다 |
| - | `golangci-lint run ./server/...` | - | 미실행. 도구 없음(기준선과 같음) |

기준선 대비 새 실패: 0개.

## SC 판정

| SC | 판정 | 근거 |
|---|---|---|
| SC-001 | 통과 | quickstart 2 |
| SC-002 | 통과 | quickstart 5 |
| SC-003 | 미검증 | 서버 없음. 빈 KV에서 KV→SQL 이전이 활성화를 막지 않는다는 판단은 코드 확인(`server/sqlstore/kv_migration.go`)만 했고, 실행 확인은 0-4로 넘긴다. 독립 리뷰도 같은 결론을 코드에서 확인했다 |
| SC-004 | 통과 | quickstart 8 |
| SC-005 | 통과 | quickstart 7 |

## Converge (T018)

- 1차: partial 1건(FR-007, HANDOFF 0-4 행에 KV→SQL 이전 검증 없음) → T020 추가
- T020: HANDOFF 0-4 완료 기준에 문구 추가. 문서 변경이라 테스트 없이 구성 검사(`Workflow wiring OK`, 종료 코드 0)로 확인했다
- 2차: 발견 0건. Converged

## 마무리 (T019)

- 사용자 선택: master에 `--ff-only`로 로컬 반영. push는 하지 않는다
- 로드맵 0-2에 "2026-12-03 완료(설치 미검증, 0-6 배포 경로에서 확인)"를 적었다(사용자 승인)
- 반영 전 검사: `go test -race -count=1 ./server/... ./badgesmodel/...` ok, 웹앱 `npm test` 0
