# Data Model: 플러그인 ID 변경

데이터 스키마는 바뀌지 않는다. 바뀌는 것은 식별자와 그 파생 값이다.

## 플러그인 ID

| 항목 | 변경 전 | 변경 후 | 원천 |
|---|---|---|---|
| 플러그인 ID | `com.mattermost.badges` | `com.okrbest.badges` | `plugin.json`의 `id` |
| 공개 경로 상수 | `/com.mattermost.badges` | `/com.okrbest.badges` | `badgesmodel.PluginPath` |

검증 규칙: `badgesmodel.PluginPath == "/" + manifest.Id`

## 파생 값

| 값 | 형식 | 위치 |
|---|---|---|
| 배포판 이름 | `<id>-<version>.tar.gz` | `Makefile`의 `BUNDLE_NAME` |
| 웹앱 API 경로 | `/plugins/<id>/api/v1` | `webapp/src/client/api.ts` |
| 웹앱 스토어 키 | `plugins-<id>` | `webapp/src/selectors/index.ts` |
| 웹앱 액션 이름 | `<id>_received_...` | `webapp/src/action_types/index.ts` |
| 앱 바 아이콘 | `/plugins/<id>/public/app-bar-icon.png` | `webapp/src/index.tsx` |
| KV 저장 범위 | 플러그인 ID별 | Mattermost 서버 |

## 바뀌지 않는 값

- SQL 테이블 이름과 마이그레이션 테이블(`badges_schema_migrations`)
- 플러그인 이름, 판 번호(0.2.2), Go 모듈 경로, 봇
