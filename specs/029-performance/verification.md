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
