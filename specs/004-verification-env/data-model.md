# Data Model: 검증 환경(로드맵 0-4)

이 기능은 플러그인 데이터를 바꾸지 않는다. 여기서는 검증 환경이 다루는 대상을 정리한다.

## 품질 게이트

CI 작업 `checks`의 단계 하나가 검사 하나다. 순서대로 실행하고 실패하면 뒤 단계를 실행하지 않는다.

| # | 검사 | CI 단계 | 실제 명령 | 근거 |
|---|---|---|---|---|
| 1 | 서버 정적 검사 | `go vet` | `go vet ./server/... ./badgesmodel/...` | FR-001 |
| 2 | 웹앱 lint | `make check-style` | `cd webapp && npm run lint` | FR-001·FR-002 |
| 3 | 웹앱 타입 검사 | `make check-style` | `cd webapp && npm run check-types` | FR-001·FR-002 |
| 4 | 서버 lint | `make check-style` | `golangci-lint run ./server/...` | FR-001·FR-008 |
| 5 | 서버 테스트 | `make test` | `go test -v -race ./server/...`(DB 필수) | FR-001·FR-003·FR-004 |
| 6 | 웹앱 테스트 | `make test` | `cd webapp && npm run test` | FR-001 |
| 7 | 배포판 빌드 | `make dist` | `apply` → 서버 바이너리 → 웹앱 번들 → 묶기 | FR-001 |

- 2~4와 5~6은 Makefile 대상 하나 안에서 차례로 실행된다. 실패한 검사는 단계 기록의 마지막 명령으로 구분한다.
- 준비 단계(체크아웃, Go·Node 설치, golangci-lint 설치·`config verify`, `npm ci`)는 검사 수에 넣지 않는다. 다만 준비 단계가 실패해도 CI는 실패한다.

## 테스트용 데이터베이스

| 속성 | 개발자 환경 | CI |
|---|---|---|
| 지정 방법 | `BADGES_TEST_POSTGRES_DSN`(선택) | 서비스 컨테이너의 고정 DSN |
| 판 | 제한 없음. PostgreSQL 15 권장 | `postgres:15` |
| 없을 때 | DB 테스트 건너뜀(`--- SKIP`) | `BADGES_TEST_REQUIRE_DB=true`로 실패 |
| 격리 | 테스트마다 `badgestest_<26자 id>` 스키마 | 같음 |
| 정리 | 테스트 끝에 `DROP SCHEMA ... CASCADE`. 실패하면 테스트 오류 | 같음. 컨테이너는 작업 뒤 사라짐 |

변수의 형식과 규칙은 [contracts/test-environment.md](contracts/test-environment.md)에 있다.

## 저장소 스키마(검증 대상, 변경 없음)

`server/sqlstore/migrations/000001_init.up.sql` 기준.

| 테이블 | 열 | 대표 테스트 |
|---|---|---|
| `Badges_System` | `SKey`(PK), `SValue` | 시스템 값, KV 완료 표시 |
| `badge_types` | `id`, `name`, `frame`, `created_by`, `can_grant`(JSONB), `can_create`(JSONB) | 유형(기존), KV 이전 |
| `badges` | `id`, `name`, `description`, `image`, `image_type`(기본 `emoji`), `multiple`, `type_id`, `created_by` | 배지, KV 이전 |
| `badge_ownership` | `id`, `user_id`, `badge_id`, `granted_by`, `reason`(NULL 허용), `granted_at`(BIGINT, ms) | 부여, KV 이전 |
| `badge_subscriptions` | `type_id`, `channel_id`(PK는 두 열) | 구독, KV 이전 |

## KV 테스트 데이터

예전 판이 KV 저장소에 JSON으로 남긴 값의 모양이다. 테스트는 이 모양으로 값을 만들어 `KVGet` 결과로 돌려준다.

| KV 키 | 모양 | 옮겨지는 곳 | 이전 규칙 |
|---|---|---|---|
| `types` | `[]badgesmodel.BadgeTypeDefinition` | `badge_types` | 같은 `id`가 있으면 건너뜀 |
| `badges` | `[]badgesmodel.Badge` | `badges` | 같은 `id`가 있으면 건너뜀 |
| `ownership` | `[]{User, GrantedBy, Badge, Reason, Time}`(`Time`은 시각) | `badge_ownership` | 행마다 새 `id`, 빈 `Reason`은 NULL, `granted_at`은 `Time`의 밀리초 |
| `subs` | `[]{TypeID, ChannelID}` | `badge_subscriptions` | 같은 쌍이 있으면 건너뜀 |

완료 표시: `Badges_System`의 `KVMigrationDone` = `"true"`. 이 표시가 있으면 이전 전체를 건너뛴다.

기대값: 테스트 데이터의 각 항목이 대응 테이블에 한 행씩 있고, 위 규칙대로 값이 바뀐다. 최소 구성은 유형 1, 배지 2(그중 하나는 `multiple`), 부여 2(사유 있음·없음), 구독 1이다.

한계: 완료 표시를 지운 뒤 다시 실행하면 부여 행이 중복된다(지원 경로 아님). 형식이 틀린 JSON과 삽입 실패는 다루지 않는다.

## 기준선

`.specify/implementation-discipline.md`의 "이 프로젝트의 검증 수단"에 기록한다(FR-010).

| 기록 항목 | 값 |
|---|---|
| 측정일·대상 커밋 | 구현 마지막 커밋 |
| 명령별 | 명령, 종료 코드, 결과(통과 수·건너뜀 수·위반 수) |
| 서버 lint | golangci-lint 판(v2.15.0), `config verify` 결과, 위반 수, 끈 위반 목록 |
| DB 테스트 | PostgreSQL 판, DSN 지정 여부 |

갱신 규칙: "서버 저장소 계층" 행의 "0-4에서 만든다" 안내를 실제 명령으로 바꾸고, "golangci-lint v2 기준선은 아직 측정하지 않았다" 같은 미래형·미측정 문장을 0-4 측정값으로 바꾼다. 이전 기준선 표는 이력으로 남긴다.
