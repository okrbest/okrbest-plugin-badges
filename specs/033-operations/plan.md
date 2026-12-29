# Implementation Plan: 운영 문서

**Branch**: `033-operations` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

## Summary

운영 안내 문서를 쓰고, 문서가 가리킬 두 가지(주기 요약 로그, 상태 조회)를 만들고, 문서의 되돌리기 계획과 표를 시험으로 묶는다.

## Technical Context

- 마이그레이션: morph 1.1.0이 켜질 때 `ApplyAll`을 한다(`server/sqlstore/migrate.go`). 적용 기록은 `badges_schema_migrations`. 내리는 길은 플러그인에 없다. `*.down.sql`을 사람이 실행한다.
- morph는 적용된 수가 소스의 항목 수(올리기·내리기 파일을 합친 수)보다 많을 때만 "migration mismatch"로 멈춘다. 그래서 마이그레이션이 적은 이전 판도 켜진다(시험으로 확인한다).
- 정기 작업: `cluster.Schedule`로 5분마다 한 노드가 `runNotificationCycle`을 돈다(`server/notification_runner.go`). 종류 일곱(주간 감사 타임, 주간 요약, 리더 독려, 축하, 시상, 피드백, 포인트 대조). 끝난 실행은 `rr_notification_runs`에 남고 120일 뒤 지워진다.
- 새 경로 `GET /ops/status`는 `initializeCelebrationAPI` 사슬에 건다. 저장소 메서드는 `NotificationStore`에 더한다(`server/store.go`는 바꾸지 않는다).

## Constitution Check

- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션: 바꾸지 않는다. 새 마이그레이션 없음.
- 로그와 응답에 사람 ID·이름, 내용, 포인트를 쓰지 않는다. 상태 응답에는 팀도 없다.
- 고치는 것마다 실패하는 시험을 먼저 본다. 문서는 시험으로 코드와 묶는다.

## Project Structure

```text
server/ops_status.go, ops_status_test.go      # GET /ops/status
server/notification_runner.go                 # 주기 요약, 이 노드의 마지막 주기
server/sqlstore/ops_store.go, ops_store_test.go   # 스키마 상태, 종류별 마지막 실행
server/sqlstore/migration_chain_test.go       # 모두 내렸다 올리기, 이전 판의 소스
server/ops_docs_test.go                       # 문서의 마이그레이션 표와 로그 표가 코드와 같은지
spec-docs/operations.md                       # 운영 안내
spec-docs/deploy.md                           # 낡은 내용 고침
```

## 상태 응답

```json
{
  "version": "0.3.0",
  "schema": {"applied": 19, "expected": 19, "latest": "000019_range_reads", "current": true},
  "jobs": [{"kind": "weekly_thanks", "last_finished_at": 1766000000000, "runs_7d": 3}],
  "node": {"scheduled": true, "last_cycle_at": 1766000000000, "last_cycle_ms": 42, "last_ran": 1, "last_failed": 0}
}
```
