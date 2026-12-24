# Verification: 개시 규모 성능

## 분류와 준비

- 분류: 전체 결합 흐름. 근거: 새 수용 기준(개시 규모 p95)을 재고 질의와 인덱스(마이그레이션)를 고친다
- 사용자 결정(2026-12-23): 6단계는 "위험 먼저" 순서로 한다(029 성능 → 030 보안·개인정보 → 031 온보딩 → 032 접근성 → 033 운영 문서)
- brainstorming은 순서 확인으로 갈음했다. clarify·analyze는 건너뛴다(설계 판단을 맡음, 수렴 확인에서 본다)
- 테스트 DB는 026 때 만든 컨테이너를 다시 띄워 쓴다. 로컬 서버는 쓰지 않는다
- 화면 변경이 없어 UI 스킬은 쓰지 않는다
- 실행 방식: executing-plans(순차, TDD). 서브에이전트는 독립 리뷰에만 쓴다

## 기준선 표(T002, 고치기 전)

`go test -tags scale -run TestAtLaunchScale ./sqlstore`, 5,000명·100만 건, 자료 만들기 59초. 이 표는 기간 하나의 집계만 잰 첫 판이다(요청 하나의 읽기로 바꾼 표는 아래 T002 기록).

| read | p50 | p95 | max | runs | criterion |
|---|---|---|---|---|---|
| feed: all, first page | 1.4ms | 1.8ms | 1.9ms | 40 | within |
| feed: all, deep page | 1.5ms | 1.9ms | 2.3ms | 40 | within |
| feed: received, first page | 4.8ms | 8.4ms | 8.8ms | 40 | within |
| feed: received, deep page | 3.7ms | 5.6ms | 6.5ms | 40 | within |
| feed: sent, first page | 1.6ms | 2ms | 2.2ms | 40 | within |
| feed: sent, deep page | 1.7ms | 2.1ms | 2.1ms | 40 | within |
| feed: department, first page | 4.2ms | 5.3ms | 7.2ms | 40 | within |
| feed: department, deep page | 4.4ms | 6.1ms | 6.3ms | 40 | within |
| card: recognition, cosigns, posts | 1.9ms | 2.1ms | 2.5ms | 40 | within |
| analytics: team, 7 days | 410ms | 518.7ms | 547ms | 40 | OVER |
| analytics: team, 30 days | 582.1ms | 623.3ms | 647.2ms | 40 | OVER |
| analytics: team, 90 days | 865.1ms | 914ms | 945.3ms | 40 | OVER |
| analytics: team, 366 days | 2.1974s | 2.2604s | 2.3125s | 40 | OVER |
| analytics: unit of 250, 30 days | 743.8ms | 842ms | 891.6ms | 40 | OVER |
| analytics: unit of 250, 90 days | 1.1274s | 1.2064s | 1.3709s | 40 | OVER |
| analytics: unit of 250, 366 days | 20s | 20s | 20s | 0 | OVER (stopped at 20s) |
| culture summary: week | 115.2ms | 123.2ms | 127.5ms | 40 | within |
| culture summary: month | 348.2ms | 361.5ms | 428.7ms | 40 | within |
| weekly summary: one person | 4.6ms | 7.4ms | 8.1ms | 40 | for the record |
| weekly summary: who received | 27.8ms | 33.2ms | 37.1ms | 40 | for the record |
| points: summary | 700µs | 900µs | 1ms | 40 | for the record |
| points: history, first page | 500µs | 800µs | 900µs | 40 | for the record |
| mutual review: pairs, 90 days | 84.3ms | 89.4ms | 99.2ms | 40 | for the record |

- 피드와 카드는 기준 안이다.
- 분석은 모든 경우가 기준을 넘고, 250명 부서의 366일은 20초에 멈췄다(멈추지 않게 했을 때 5분 넘게 돌았다).
- 실행 계획(250명·30일의 첫 질의 하나 362ms): 구성원이 받은 줄 65,000개를 모두 읽고 칭찬을 하나씩 찾아 기간으로 거른다. 이 일을 질의 여덟 개가 되풀이한다.

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T001 | 해당 없음(준비) | 기준선 Go 1,474·jest 67 suites/760(028 마지막 게이트와 같은 트리 `565a9fc`) |
| T002 | 규모 시험이 기준을 넘음(아래 표): 분석 전 경우와 dashboard 요약 월 | 해당 없음(재는 시험. 통과는 T007) |
| T003 | 열이 없어 시험 셋 실패(42703, 마이그레이션 파일 없음) | 000019: 보조 열·트리거·채우기·인덱스. 저장소 경로와 SQL 직접 넣기 모두 값이 들어감, 내린 뒤 넣은 줄을 올릴 때 채움, 두 번 올려도 같음. 서버 시험 전체 통과 |
| T004 | 규모 시험에서 분석 전 경우 기준 초과(기준선 표), 직전 기간이 총계만 묻는다는 시험 실패, 나눠 읽기 시험은 함수 없음으로 빌드 실패(합치기를 망가뜨려 실패하는 것도 확인) | 보조 열로 한 번에 읽고 31일 조각을 4개씩 동시에 읽어 합침. 재계산 시험·나눠 읽기=한 번 읽기·총계만 시험 통과. 규모: 팀 7/30/90/366일 p95 0.12/0.38/0.51/1.39초, 부서 0.07/0.25/0.30/0.93초 |
| T005 | 직전 기간을 수만 센다는 API 시험 실패, 저장소 시험은 메서드 없음으로 빌드 실패 | CultureStats를 보조 열로 한 질의에, 직전 기간은 CultureRecognitions. 028 저장소·API 시험 그대로 통과 |
| T006 | 해당 없음(재는 시험. 처음 기대값을 잘못 적어 한 번 실패: below는 사람이 아니라 부서 집합) | 5,000명·부서 100개·흐름 1만 쌍의 부서 계산 5.4ms(기준 50ms) |
| T007 | 기준선 표(분석 전 경우와 dashboard 요약 월 초과) | 규모 시험 통과: 모든 읽기가 기준 안(위 표). 20초에 멈추는 읽기 0건 |
| T008 | 해당 없음(게이트). goimports 1건을 고침 | 보호 파일 diff 0줄. make check-style 0, make test 0(Go 1,483 통과·실패 0·건너뜀 0, jest 67 suites/760), make dist 0. 규모 빌드 태그 포함 lint 0 |
| T009 | 리뷰 표의 각 항목(읽는 자리 공유·실패 뒤 멈춤·조각 넘침은 시험 먼저) | Critical 0. Important 3: 읽는 자리 공유(고침), 마이그레이션 36초(판정), 실제 서버 확인(통과). 서버 시험 -race 통과, lint 0 |

## 요청 단위 기준선(T002, 고치기 전)

분석은 구성원·조직 읽기와 이번·직전 기간 집계, dashboard 요약은 두 기간을 합친 시간이다. 20초를 넘으면 DB가 멈춘다.

| read | p50 | p95 | max | runs | criterion |
|---|---|---|---|---|---|
| feed: all, first page | 1.4ms | 1.6ms | 2ms | 40 | within |
| feed: all, deep page | 1.6ms | 1.7ms | 1.9ms | 40 | within |
| feed: received, first page | 4.7ms | 7.9ms | 8.7ms | 40 | within |
| feed: received, deep page | 3.9ms | 5.5ms | 6.4ms | 40 | within |
| feed: sent, first page | 1.7ms | 1.9ms | 2.1ms | 40 | within |
| feed: sent, deep page | 1.7ms | 2.2ms | 2.2ms | 40 | within |
| feed: department, first page | 4.2ms | 4.9ms | 5.6ms | 40 | within |
| feed: department, deep page | 4.3ms | 8.4ms | 9.7ms | 40 | within |
| card: recognition, cosigns, posts | 1.9ms | 2ms | 2.1ms | 40 | within |
| analytics: team, 7 days | 794.9ms | 891.9ms | 910.7ms | 40 | OVER |
| analytics: team, 30 days | 1.0747s | 1.1016s | 1.1266s | 40 | OVER |
| analytics: team, 90 days | 1.492s | 1.5411s | 1.5701s | 40 | OVER |
| analytics: team, 366 days | 3.1797s | 3.202s | 3.202s | 5 | OVER |
| analytics: unit of 250, 7 days | 795.8ms | 846.4ms | 888ms | 40 | OVER |
| analytics: unit of 250, 30 days | 1.244s | 1.355s | 1.4603s | 40 | OVER |
| analytics: unit of 250, 90 days | 1.812s | 1.9515s | 2.2604s | 40 | OVER |
| analytics: unit of 250, 366 days | 20s | 20s | 20s | 0 | OVER (stopped at 20s) |
| culture summary: week | 184.4ms | 191.3ms | 195.3ms | 40 | within |
| culture summary: month | 609.2ms | 636.5ms | 645.8ms | 40 | OVER |
| weekly summary: one person | 4ms | 6.3ms | 7.4ms | 40 | for the record |
| weekly summary: who received | 20.7ms | 25ms | 26.7ms | 40 | for the record |
| points: summary | 600µs | 700µs | 800µs | 40 | for the record |
| points: history, first page | 500µs | 800µs | 900µs | 40 | for the record |
| mutual review: pairs, 90 days | 69ms | 76.3ms | 79.7ms | 40 | for the record |

## 원인과 시제품(T002 뒤 조사, 테스트 DB의 시험 스키마에서만)

- 질의 여덟 개를 하나로 합친 첫 판은 더 느렸다(팀 30일 1.1초, 부서 90일 멈춤). 실행 계획: 기간의 칭찬 4만 건에 받는 사람을 붙이려고 받는 사람 표 130만 줄을 모두 읽고(390ms), 가치 표 70만 줄을 두 번 읽었다(370ms).
- 하위 표에 칭찬의 팀·날짜 열과 인덱스를 더한 시제품: 기간 하나에 팀 30일 0.26초, 90일 0.77초, 366일 4.4초, 부서 30일 0.13초, 90일 0.42초. 기존 줄 채우기는 130만 줄 48초, 70만 줄 8초.
- 함께 칭찬은 만든 때 인덱스만으로는 부족했다: 칭찬을 하나씩 찾는 데 30일에 390ms. 함께 칭찬 줄에 팀과 공개 여부를 적고, 카드가 지워진 칭찬만 따로 대조하게 한다.
- 366일을 31일 조각 12개로 나눠 4개씩 동시에 읽으면 팀 약 1.1~1.5초, 부서 약 1초(프로세스 시작 시간 포함해 1.6초·1.0초로 잼).
- 사용자 결정(2026-12-23): "정확히 세기 유지, 긴 기간은 기준 완화". 기준은 30일 이하 500ms, 90일 1초, 366일 3초.

## 고친 뒤 표(T007)

`go test -tags scale -run TestAtLaunchScale ./sqlstore` 통과. 같은 자료(5,000명·100만 건), 요청 하나의 읽기, 실행 40번.

| read | p50 | p95 | max | runs | criterion |
|---|---|---|---|---|---|
| feed: all, first page | 1.5ms | 1.9ms | 2ms | 40 | within 500ms |
| feed: all, deep page | 1.6ms | 2ms | 2.1ms | 40 | within 500ms |
| feed: received, first page | 4.8ms | 7.6ms | 7.8ms | 40 | within 500ms |
| feed: received, deep page | 4.3ms | 5.9ms | 6.9ms | 40 | within 500ms |
| feed: sent, first page | 1.8ms | 2.2ms | 2.3ms | 40 | within 500ms |
| feed: sent, deep page | 1.8ms | 2.1ms | 2.2ms | 40 | within 500ms |
| feed: department, first page | 4.6ms | 5.5ms | 5.8ms | 40 | within 500ms |
| feed: department, deep page | 4.6ms | 5.8ms | 6.3ms | 40 | within 500ms |
| card: recognition, cosigns, posts | 2ms | 2.4ms | 2.6ms | 40 | within 500ms |
| analytics: team, 7 days | 103ms | 118.3ms | 133.8ms | 40 | within 500ms |
| analytics: team, 30 days | 349.9ms | 390.7ms | 444.5ms | 40 | within 500ms |
| analytics: team, 90 days | 428.9ms | 461.1ms | 481.6ms | 40 | within 1s |
| analytics: team, 366 days | 1.3161s | 1.3905s | 1.4717s | 40 | within 3s |
| analytics: unit of 250, 7 days | 63.3ms | 67.9ms | 70.4ms | 40 | within 500ms |
| analytics: unit of 250, 30 days | 214.2ms | 242.1ms | 295.2ms | 40 | within 500ms |
| analytics: unit of 250, 90 days | 285.5ms | 307.3ms | 312.6ms | 40 | within 1s |
| analytics: unit of 250, 366 days | 847.8ms | 905.2ms | 919.2ms | 40 | within 3s |
| culture summary: week | 33.2ms | 38.1ms | 43.6ms | 40 | within 500ms |
| culture summary: month | 128.8ms | 144.1ms | 168.3ms | 40 | within 500ms |
| weekly summary: one person | 5.4ms | 9.5ms | 9.6ms | 40 | for the record |
| weekly summary: who received | 23.2ms | 25.9ms | 28.7ms | 40 | for the record |
| points: summary | 800µs | 900µs | 1ms | 40 | for the record |
| points: history, first page | 600µs | 1ms | 1.1ms | 40 | for the record |
| mutual review: pairs, 90 days | 92.2ms | 103.9ms | 107.1ms | 40 | for the record |

| 경우 | 고치기 전 p95 | 고친 뒤 p95 | 기준 |
|---|---|---|---|
| 분석 팀 7일 / 30일 | 0.89초 / 1.10초 | 0.12초 / 0.39초 | 500ms |
| 분석 팀 90일 | 1.54초 | 0.46초 | 1초 |
| 분석 팀 366일 | 3.20초 | 1.39초 | 3초 |
| 분석 부서 7일 / 30일 | 0.85초 / 1.36초 | 0.07초 / 0.24초 | 500ms |
| 분석 부서 90일 | 1.95초 | 0.31초 | 1초 |
| 분석 부서 366일 | 20초에 멈춤 | 0.91초 | 3초 |
| dashboard 요약 주 / 월 | 0.19초 / 0.64초 | 0.04초 / 0.14초 | 500ms |

개발 기기(16코어)의 PostgreSQL 15 컨테이너(기본 설정: `work_mem` 4MB, `shared_buffers` 128MB)에서 잰 값이다. 운영 환경의 값은 아니다.

## 독립 리뷰(T009)

- 독립 리뷰: 서브에이전트, 범위 `565a9fc..e39d9a3`, 읽기 전용. Critical 0, Important 3, Minor 9.
- 리뷰어가 옛 `AnalyticsCounts`·`CultureStats`를 임시 시험에 옮겨 새 구현과 무작위 자료 세 벌로 대조했고(경계 위의 칭찬·함께 칭찬, 수상 카드, 지워진 카드, 중복·빈 구성원, 거꾸로 된 기간, 조각 크기 31일~1ms, `-race`) 다른 수가 없었다고 보고했다. 임시 파일은 지웠다.

| 구분 | 내용 | 실패 확인 | 통과 |
|---|---|---|---|
| Final: fixed | 동시 읽기 한도가 요청마다 4개였다(관리자 N명이면 연결 4N개) → 모든 요청이 읽는 자리 4개를 함께 쓴다 | `readPieces` 없음으로 빌드 실패 | 요청 6개가 조각 5개씩 읽어도 동시에 3개(시험의 한도)를 넘지 않음. `-race` 통과 |
| Final: fixed | 조각 하나가 실패해도 나머지를 모두 읽었다 → 아직 시작하지 않은 조각은 읽지 않는다 | 같은 빌드 실패 | 두 번째 조각이 실패하면 2개만 시작 |
| Final: fixed | `analyticsSpans`가 시간 끝 근처에서 넘쳐 끝나지 않을 수 있었다(지금은 닿지 않는 경로) | 같은 실행 | 끝 근처·빈 기간·거꾸로 된 기간 시험 통과 |
| Final: fixed | 규모 시험이 센 수를 보지 않아, 트리거가 아무것도 채우지 않아도 빠르게 통과할 수 있었다 → 수·사람·가치·흐름이 0이면 실패 | 해당 없음(시험 보강) | 규모 시험 통과 |
| Final: fixed | 규모 자료에 지워진 카드와 수상 카드가 없어 그 걸러내기의 비용이 재지지 않았다 → 지워진 카드 2,500건, 수상 카드 약 2,000건을 넣었다 | 해당 없음 | 아래 표 |
| Final: fixed | 채운 뒤 통계가 없어 한동안 인덱스만 읽기가 안 됐다 → 마이그레이션 끝에 `ANALYZE` | 해당 없음 | 마이그레이션 시험 통과 |
| Final: fixed | 평소 검사의 50ms 시간 단언이 느린 CI에서 흔들릴 수 있다(경합 검사에서 24~27ms) → 250ms에서 실패 | 해당 없음 | 통과(5ms) |

- **마이그레이션 시간(Important 1):** 개시 규모 자료(칭찬 100만, 하위 줄 234만)에 `000019`를 한 트랜잭션으로 올리는 데 36초(`TestRangeReadsMigrationAtLaunchScale`). 그동안 하위 표 셋이 잠긴다. NULL로 남은 줄 0건.
  - Final: Ruling: 마이그레이션을 나누지 않고 한 번에 올린다(잠금 36초를 올리는 시간으로 받아들임) — 지금 운영 자료는 이보다 훨씬 작고, 나눠서 `CONCURRENTLY`로 만들면 중간 상태(열은 있고 값은 없음)에서 수가 틀린다 — 틀렸을 때 비용: 자료가 개시 규모에 이른 뒤 올리면 그 시간만큼 칭찬 보내기와 피드가 멈춘다. 운영 문서(033)에 적는다.
- **실제 서버 확인(Important 3):** 2026-12-24에 사용자 승인(029 배포, 정리 SQL)을 받아 `9a1cee2` 빌드를 로컬 서버에 올렸다. 서버 주소·계정·토큰은 적지 않는다.
  - 마이그레이션: 스키마 18 → 19. 이미 있던 줄(받는 사람 910, 가치 9, 함께 칭찬 5)이 모두 채워졌고 칭찬과 다른 값 0건, 트리거 3개.
  - 시험 자료(API로 만든 팀): 공개 칭찬 4건, 비공개 감사 1건, 함께 칭찬 1건.
  - 분석 요약(관리자, 30일·7일·366일 직접 지정): 칭찬 5, 참여자 5(보낸·받은·함께 칭찬한 사람), 받은 사람 3, 관계 모름 6쌍, 가치 협업 2·도전 1·신뢰 1, 가치 없음 2, 주별 5. 손으로 센 값과 같다. 366일은 조각 12개로 읽은 값이다(주 53개).
  - CSV: 200, 30줄, 요약과 같은 수(칭찬 5, 참여율 100.0, 도달률 60.0).
  - dashboard 요약(주·월): 칭찬 4, 보낸 3, 받은 3, 참여 4, 가치 2·1·1, 직전 0.
  - 팀 밖 계정의 요약 403, 일반 구성원의 분석 403, 받은 피드 2건.
  - 정리: 시험 계정 6개와 팀을 API로, 그 팀의 `rr_` 행(칭찬 5와 하위 줄, 가치 3, 설정 1, 알림 실행 4)을 SQL로 지우고 다시 세어 0건. 사용자의 배지 "?"(종류 "ㅇㅇ")는 그대로다.
  - 로컬 서버에는 029 판이 올라가 있다(스키마 19). 옛 판을 다시 올리면 스키마 버전이 맞지 않을 수 있다.
  - 확인하지 못한 것: 실제 서버에서의 큰 자료 시간(시험 팀은 작다), 클러스터에서의 올리기.
- Final: Ruling: 보조 열에 NOT NULL 제약을 두지 않는다 — 값이 비는 넣기 경로를 리뷰어도 찾지 못했고(외래 키, 트리거, 채우기 순서), 큰 표에 제약 검증을 더하면 올리는 시간이 는다 — 틀렸을 때 비용: 값이 빈 줄이 생기면 그 줄이 수에서 조용히 빠진다.
- Final: minor (deferred): 규모 시험이 권한 확인과 팀 설정 읽기를 재지 않는다(FR-002의 범위 밖).
- Final: minor (deferred): 사람 목록과 흐름의 순서가 DB 정렬에서 바이트 순서로 바뀌었다(부르는 쪽은 길이와 집합만 쓰고 흐름은 다시 정렬한다).
- Final: minor (deferred): 여러 사람이 동시에 긴 기간을 보면 읽는 자리 4개를 나눠 써서 366일이 3초를 넘을 수 있다(동시 부하는 재지 않았다).

리뷰 반영 뒤 다시 잰 값(같은 시험, 지워진 카드·수상 카드 포함):

| read | p50 | p95 | max | runs | criterion |
|---|---|---|---|---|---|
| analytics: team, 7 days | 101.7ms | 116.4ms | 120.4ms | 40 | within 500ms |
| analytics: team, 30 days | 352.2ms | 375ms | 381.7ms | 40 | within 500ms |
| analytics: team, 90 days | 443.6ms | 471.7ms | 546.9ms | 40 | within 1s |
| analytics: team, 366 days | 1.261s | 1.3306s | 1.3528s | 40 | within 3s |
| analytics: unit of 250, 7 days | 55.8ms | 64.9ms | 68.6ms | 40 | within 500ms |
| analytics: unit of 250, 30 days | 180.5ms | 206.5ms | 232.3ms | 40 | within 500ms |
| analytics: unit of 250, 90 days | 249.9ms | 265.2ms | 281.3ms | 40 | within 1s |
| analytics: unit of 250, 366 days | 769.4ms | 844.1ms | 864ms | 40 | within 3s |
| culture summary: week | 29.6ms | 33.9ms | 36.9ms | 40 | within 500ms |
| culture summary: month | 117.3ms | 124.2ms | 128ms | 40 | within 500ms |

## 수렴(T010)

마지막 게이트(리뷰 반영 뒤 트리): `make check-style` 0, `make test` 0(Go 1,486 통과·실패 0·건너뜀 0, jest 67 suites/760), `make dist` 0. 보호 파일 diff 0줄. 규모 시험은 리뷰 반영 뒤 다시 돌려 통과했다.

| 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 | 충족 | 분석 팀·부서 × 7·30·90·366일 모두 기준 안(리뷰 반영 뒤 표) |
| SC-002 | 충족 | 피드 아홉 경우 2~8ms, dashboard 요약 주 0.03초·월 0.12초 |
| SC-003 | 충족 | 026 재계산 시험, 028 요약 시험, 나눠 읽기=한 번 읽기 시험, 리뷰어의 옛·새 구현 대조, 로컬 서버 손 계산 |
| SC-004 | 충족 | 20초에 멈춘 읽기 0건(고치기 전 1건) |
| SC-005 | 충족 | 기준선 Go 1,474·jest 760 대비 새 실패 0건 |
| SC-006 | 충족 | 내리고 줄을 넣고 다시 올리는 시험, 개시 규모에서 올리기(빈 줄 0건), 로컬 서버 18 → 19 |

FR-008(부서 계산 5ms), FR-009(다른 읽기 기록: 주간 요약 9.5ms·26ms, 포인트 1ms, 상호 칭찬 검토 104ms), FR-010(만든 자료만) 충족.
speckit-converge: 요구 FR·SC와 계획 결정을 코드와 대조했고 남은 일이 없다(`tasks.md`에 더한 태스크 없음).

## 마무리(T012)

- 사용자 결정(2026-12-24): push·PR 뒤 CI가 통과하면 `master`에 선형으로 반영한다.
- PR #33(`029-performance` → `master`). 반영 뒤 worktree와 브랜치를 정리하고 `.superpowers/sdd/tasks/`를 지우고 테스트 DB 컨테이너를 멈춘다.
