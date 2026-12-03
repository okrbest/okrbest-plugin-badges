# Research: 플러그인 ID 변경

## R1. 바꿀 원천

- **Decision**: `plugin.json`의 `id`와 `badgesmodel/constants.go`의 `PluginPath` 두 곳만 손으로 바꾼다. `server/manifest.go`는 `make apply`로 만든다.
- **Rationale**: 저장소 검색(2026-12-03) 결과 코드에서 ID 문자열이 직접 들어간 곳은 이 둘과 생성 파일뿐이다. `Makefile`의 `PLUGIN_ID`·`BUNDLE_NAME`도 `build/bin/manifest`가 `plugin.json`에서 읽는다.
- **Alternatives considered**: `server/manifest.go`를 손으로 고치기. 원칙 II 위반이라 제외했다.

## R2. 웹앱 manifest

- **Decision**: `webapp/src/manifest.ts`는 고치지 않는다.
- **Rationale**: 이 파일은 `../../plugin.json`을 직접 import한다. `make apply`(`build/manifest`의 `applyManifest`)는 `server/manifest.go`만 쓴다. `HANDOFF.md` 0-2의 "`webapp/src/manifest.ts`를 다시 만든다"는 문구는 사실과 달라 함께 정정한다.
- **Alternatives considered**: 없음.

## R3. 웹앱에서 파생되는 값

- **Decision**: 추가 변경 없음.
- **Rationale**: `webapp/src/client/api.ts`(API 경로), `webapp/src/action_types/index.ts`(액션 이름), `webapp/src/selectors/index.ts`(스토어 키 `plugins-<id>`), `webapp/src/index.tsx`(아이콘 경로, `registerPlugin`)가 모두 `manifest.id`를 쓴다. 웹소켓 이벤트 처리기는 등록되어 있지 않다.

## R4. 데이터

- **Decision**: 데이터 이전을 하지 않는다. 테이블 이름도 그대로 둔다.
- **Rationale**: 운영 설치가 없다(HANDOFF 0-2). SQL 테이블(`Badges_System`, `badge_types`, `badges`, `badge_ownership`, `badge_subscriptions`, `badges_schema_migrations`)은 ID와 무관하다. KV는 ID별로 나뉘므로 새 ID의 KV는 비어 있다. `MigrateFromKV`는 `KVGet` 결과가 `nil`이면 0건으로 끝내고 완료 표시를 남기므로 활성화를 막지 않는다(`server/sqlstore/kv_migration.go`).
- **Alternatives considered**: 예전 ID의 KV를 읽어 오기. 운영 데이터가 없어 불필요하다.

## R5. KV→SQL 이전 검증

- **Decision**: 0-4로 넘긴다(사용자 결정, 2026-12-03). 로드맵 0-2 완료 기준에서 빼고 0-4 완료 기준에 넣는다.
- **Rationale**: 이전 코드는 ID와 무관하고, 저장소 테스트 환경(PostgreSQL)은 0-4에서 만든다.

## R6. 회귀 방지

- **Decision**: `server` 패키지에 manifest ID가 `com.okrbest.badges`이고 `badgesmodel.PluginPath`가 `"/" + manifest.Id`인지 확인하는 테스트를 추가한다.
- **Rationale**: ID 원천이 두 곳이라 한쪽만 바뀌면 다른 플러그인의 API 호출이 실패한다. 원본 동기화 중 어긋남도 이 테스트가 잡는다. 현재 저장소에는 Go 테스트가 없으므로 이 테스트가 첫 테스트다.
- **Alternatives considered**: 문자열 검색만으로 검증. 이후 회귀를 막지 못해 보조 검증으로만 쓴다.

## R7. 외부 영향

- **Decision**: 외부 수정은 없다.
- **Rationale**: OKR.BEST 서버(`server/`, `webapp/channels/src`)와 형제 플러그인 저장소에서 `git grep`으로 `com.mattermost.badges` 참조를 찾지 못했다(2026-12-03).

## R8. 실행 환경

- **Decision**: 구현 전에 Node 24.13.1을 준비한다. 로컬 nvm에는 24.11.1만 있다.
- **Rationale**: 웹앱 기준선은 Node 24.13.1·npm 11.8.0에서 측정했다. 설치는 홈 디렉터리를 바꾸므로 사용자 동의 후 실행한다. 동의하지 않으면 24.11.1로 실행하고 판 차이를 기록한다.
