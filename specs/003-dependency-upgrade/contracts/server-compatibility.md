# Contract: 서버 호환성

## 최소 서버 판

- `plugin.json`의 `min_server_version`은 `12.2.0`이다. 서버는 이보다 낮은 판에서 플러그인 활성화를 거부한다.
- `server/manifest.go`는 `make apply`로 다시 만들며 같은 값을 가진다.
- 12.2 미만 서버는 지원하지 않는다(운영 중인 설치 없음, spec Assumptions).

## 서버 플러그인 API

- 서버는 `github.com/mattermost/mattermost/server/public` v0.6.0의 `plugin`·`model`·`pluginapi`를 쓴다.
- v0.6.0에서 이름이 바뀐 `model.SlackAttachment`·`model.ParseSlackAttachment`는 `model.MessageAttachment`·`model.ParseMessageAttachment`로 쓴다. 메시지 첨부의 필드와 직렬화 결과는 같다.

## 바뀌지 않는 것(FR-011)

| 항목 | 값 |
|---|---|
| 플러그인 ID | `com.okrbest.badges` |
| 판 번호 | `plugin.json`의 현재 값(0.2.2) |
| Go 모듈 경로 | `github.com/larkox/mattermost-plugin-badges` |
| 공개 패키지 | `badgesmodel`의 타입·상수·`PluginPath` |
| HTTP API 경로 | `/plugins/com.okrbest.badges/...` |
| SQL 스키마 | `server/sqlstore/`의 테이블·마이그레이션 |
| 빌드 구성 | `build/`(별도 `build/go.mod` 포함), Makefile, CI |

## 검증

- `go vet ./...`, `go test -race ./server/... ./badgesmodel/...` 통과.
- `server/plugin_id_test.go`의 manifest ID·`PluginPath` 회귀 테스트 통과.
- `git diff master -- badgesmodel/ server/sqlstore/ build/ Makefile .github/`가 비어 있다.
