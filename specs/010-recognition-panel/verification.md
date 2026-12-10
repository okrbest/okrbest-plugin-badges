# Verification: 칭찬 패널

로컬 서버 주소·소켓·계정·DSN은 이 문서에 쓰지 않는다. 테스트 DB 환경 변수(`BADGES_TEST_POSTGRES_DSN`, `BADGES_TEST_REQUIRE_DB=true`)는 명령줄에만 둔다.

## 실행 방식

- 분류: 전체 결합 흐름의 implement 단계(spec·plan·tasks 커밋 `ff57cba`·`31fda4b`·`ee82753`).
- 격리: using-git-worktrees. 메인 체크아웃을 `master`로 돌리고 `.worktrees/010-recognition-panel`에 `010-recognition-panel`을 체크아웃했다. `.specify/feature.json`은 worktree에서 다시 만들었다.
- 실행: executing-plans로 tasks.md를 순서대로 직접 실행한다(plan "Superpowers 실행 방식"). TDD는 test-driven-development를 따른다.
- 체크리스트: `checklists/requirements.md` 16/16 통과.

## T001 기준선

환경: Node 24.13.1(`nvm use`), `npm ci --ignore-scripts --legacy-peer-deps`, PostgreSQL 15 컨테이너 `badges-test-pg-010`, golangci-lint v2.15.0(Go bin 경로를 `PATH`에 더해 실행). 기준 커밋 `ee82753`.

| 명령 | 종료 코드 | 결과 |
|---|---|---|
| `go vet ./server/... ./badgesmodel/...` | 0 | 통과 |
| `make check-style` | 0 | 웹앱 lint·타입 통과, golangci-lint 0 issues. Go bin 경로 없이 실행하면 golangci-lint를 찾지 못해 2로 끝난다(환경 문제) |
| `make test`(DB 있음) | 0 | `server`·`server/i18n`·`server/sqlstore` ok. jest 18 suites, 97 tests 통과 |
| `make dist` | 0 | `dist/com.okrbest.badges-0.3.0.tar.gz` |

## T002~T004 009 공개 채널 보기 판정 (FR-001~004)

- RED: `TestCanReadRecognitionChannel`(판정 표 8건)과 `TestPublicChannelOutsiderSeesAndCosigns`를 쓰고, 지금 동작(`read_channel`만)을 옮긴 `canReadRecognitionChannel`로 실행했다. `go test -race -run 'TestCanReadRecognitionChannel|TestPublicChannelOutsiderSeesAndCosigns' ./server/` → 실패 2건: 상태 API `expected: 200, actual: 404`, 표의 "team member outside a public channel" `expected: true, actual: false`. 009 결함 그대로다.
- GREEN: 호스트 `HasPermissionToReadChannel` 규칙으로 구현(`read_channel` → 공개 채널이고 컴플라이언스가 꺼졌으면 팀 `read_public_channel`). 같은 명령 통과, `go test -race ./server/...` 통과, golangci-lint 0 issues. 커밋 `4630072`.
- 기존 테스트: 기대를 바꾼 009 테스트는 없다. 009 테스트의 `rrOutsider`는 다른 팀 사람이라 404가 여전히 맞다. `TestCardViewerFromHost`에는 그 사람의 팀 공개 채널 권한이 거짓이라는 mock만 더했다. 테스트 헬퍼 `readAccess`는 팀 공개 채널 권한을 거짓으로 기본 설정한다.
- 범위 밖으로 둔 것: 008 메시지 메뉴의 원본 메시지 읽기 검사(`recognition_send.go`의 `read_channel`)는 칭찬을 보는 판정이 아니라 보내는 사람의 원본 접근 검사이므로 바꾸지 않았다(FR-026).
- T004: `specs/009-recognition-cards/verification.md` T029의 상태 API 행 아래에 정정 행을 더했다(원래 행 유지). 커밋 `284a0aa`.
