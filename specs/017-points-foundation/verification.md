# Verification: 감사 포인트 기반

DB 연결 값, 로컬 서버 주소·계정·토큰은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 분류와 실행 방식

- 분류: 전체 결합 흐름(새 기능, 새 표·API·화면, 칭찬 저장 트랜잭션 변경)
- 단계: brainstorming → specify → plan → tasks → analyze(상위 4건 반영, `873e2fa`) → implement. clarify는 설계 단계에서 질문을 마쳐 건너뛰었다
- 전제: 로드맵 2단계 완료 기준(파일럿 참여율)은 확인하지 않고 사용자 요청으로 3단계를 시작했다(2026-12-17)
- 격리: `.worktrees/017-points-foundation`(브랜치 `017-points-foundation`). `.specify/feature.json`은 `specs/017-points-foundation`
- 실행: executing-plans(순차, 이 세션이 직접 실행), test-driven-development. 태스크별 서브에이전트는 쓰지 않는다. 최종 리뷰는 독립 서브에이전트로 받는다
- 테스트 DB: 컨테이너 `badges-test-pg-017`(PostgreSQL 15)
- UI 스킬: `check-ui-skills.mjs` "nothing missing"(2026-12-17)

## T001 기준선(구현 전, 커밋 `873e2fa`)

| 검사 | 결과 |
|---|---|
| `go vet ./server/... ./badgesmodel/...` | 종료 0 |
| `make check-style` | 0 issues, 종료 0 |
| `make test`(DB 있음, `BADGES_TEST_REQUIRE_DB=true`) | Go ok(server, i18n, sqlstore), PASS 678줄, jest 35 suites / 329 tests, 종료 0 |
| `make dist` | 종료 0 |
| `cd webapp && npx jest src/styles` | 26 tests, 종료 0 |

- 웹앱 의존성은 `npm ci --ignore-scripts --legacy-peer-deps`(Node 24.13.1)로 설치했다.

## 태스크 기록

### T002 마이그레이션

- RED: `TestPointsMigrationRoundTrip`·`TestPointLedgerRules`가 `rr_point_ledger` 없음(42P01)으로 실패
- GREEN: `000010_points.{up,down}.sql`. 팀 설정 열 다섯, `rr_recognition_recipients.points`(기본 0), 장부(kind CHECK 두 값, delta ≠ 0, 멱등 키 UNIQUE, 내역 인덱스), 잔액 표, 보낸 사람 인덱스. 왕복과 기존 칭찬의 0점 확인. sqlstore 패키지 전체 ok
- Ruling: 장부 `kind`에 CHECK를 두고 제약 이름을 `rr_point_ledger_kind_check`로 고정했다 — 018·019가 종류를 더할 때 이름으로 바꿀 수 있게 — 틀리면 018 마이그레이션에서 제약을 다시 만들면 된다
