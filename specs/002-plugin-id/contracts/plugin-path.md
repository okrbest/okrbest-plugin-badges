# Contract: 공개 플러그인 경로

`badgesmodel`은 다른 플러그인이 import하는 공개 Go 모델이다. 이 변경은 호환성 변경이다.

## 변경

| 상수 | 변경 전 | 변경 후 |
|---|---|---|
| `badgesmodel.PluginPath` | `/com.mattermost.badges` | `/com.okrbest.badges` |

`PluginAPIPath`, `PluginAPIPathEnsure`, `PluginAPIPathGrant`, `PluginAPIPathBadgeCount` 등 나머지 상수는 그대로다.

## 호출 주소

다른 플러그인이 `PluginHTTP`로 부르는 주소:

- ensure: `PluginPath + PluginAPIPath + PluginAPIPathEnsure` → `/com.okrbest.badges/papi/v1/ensure`
- grant: `PluginPath + PluginAPIPath + PluginAPIPathGrant` → `/com.okrbest.badges/papi/v1/grant`
- badge-count: `PluginPath + PluginAPIPath + PluginAPIPathBadgeCount` → `/com.okrbest.badges/papi/v1/badge-count`

웹앱·외부 HTTP 주소는 `/plugins/com.okrbest.badges/...`이다.

## 호환성

- 예전 경로는 지원하지 않는다. 운영 설치와 알려진 외부 호출자가 없다([research.md](../research.md) R7).
- 이 모델을 쓰는 플러그인은 새 판의 `badgesmodel`로 갱신해야 한다.
- 불변식: `PluginPath == "/" + manifest.Id`. `server` 패키지의 회귀 테스트가 확인한다.
