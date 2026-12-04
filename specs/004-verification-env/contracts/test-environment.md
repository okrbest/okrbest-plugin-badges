# 계약: 저장소 테스트 환경 변수

`server/sqlstore`의 데이터베이스 테스트가 읽는 환경 변수다. 개발자 환경과 CI가 같은 규칙을 따른다.

## `BADGES_TEST_POSTGRES_DSN`

- 형식: URL DSN. 스킴은 `postgres` 또는 `postgresql`이다. 그 밖의 형식(키=값 DSN 등)이면 테스트가 실패한다.
- 테스트 도우미가 덧붙이는 값:
  - `binary_parameters=yes`: 운영 Mattermost 서버의 DSN 조건과 같게 한다. 이미 있으면 덮어쓴다.
  - `search_path=badgestest_<id>`: 테스트마다 만드는 임시 스키마.
- 필요한 권한: 대상 DB에서 `CREATE SCHEMA`와 `DROP SCHEMA ... CASCADE`.
- 기록 규칙: 실제 서버의 DSN·계정·암호를 저장소 파일, verification.md, 커밋 메시지, 로그에 남기지 않는다. 예시는 아래 CI 값만 쓴다.

## `BADGES_TEST_REQUIRE_DB`

| 값 | `BADGES_TEST_POSTGRES_DSN` 있음 | 없음 |
|---|---|---|
| 없음 또는 `true`가 아닌 값 | DB 테스트 실행 | DB 테스트 건너뜀(`t.Skip`) |
| `true` | DB 테스트 실행 | DB 테스트 실패(`t.Fatal`) |

- 비교는 정확히 `true`(소문자)일 때만 켠다.
- DB를 쓰지 않는 테스트는 두 변수와 상관없이 실행된다.

## CI 값

| 변수 | 값 |
|---|---|
| `BADGES_TEST_POSTGRES_DSN` | `postgres://badges:badges@localhost:5432/badges_test?sslmode=disable` |
| `BADGES_TEST_REQUIRE_DB` | `true` |

이 계정은 CI 서비스 컨테이너 안에서만 존재하는 일회용 값이다. 비밀값으로 다루지 않는다.
