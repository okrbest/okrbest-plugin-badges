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
