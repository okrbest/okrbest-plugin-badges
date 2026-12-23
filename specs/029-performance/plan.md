# Implementation Plan: 개시 규모 성능

**Branch**: `029-performance` | **Date**: 2026-12-23 | **Spec**: [spec.md](spec.md)

## Summary

개시 규모(5,000명·100만 건) 자료를 만들어 읽기 시간을 재는 시험을 두고, 기준을 넘는 분석 집계를 고친다. 피드는 지금도 기준 안이라 기록만 한다.

기준선에서 본 원인([verification.md](verification.md) 기준선):

- 분석은 범위 하나에 질의 여덟 개를 돌리고, 질의마다 범위(`scope_ids`)를 다시 구한다.
- 부서로 좁히면 구성원이 **지금까지** 받은 칭찬을 모두 읽은 뒤 기간으로 거른다(250명이면 6만 5천 줄). 기간이 길면 계획이 무너져 끝나지 않는다.
- 함께 칭찬은 만든 때로 찾는데 그 열에 인덱스가 없어 표 전체를 읽는다.
- 요약 API는 직전 기간에도 같은 전체 집계를 돌린다(쓰는 것은 총계뿐이다).

고치는 방법:

- **한 번 읽기:** 기간 안의 칭찬과 받는 사람을 한 번 읽어 두고(기간 인덱스에서 출발) 그 위에서 모든 수를 한 질의로 낸다. 구성원 여부는 배열 대조로 거른다.
- **직전 기간은 총계만:** `AnalyticsQuery.TotalsOnly`이면 가치·주별·흐름을 세지 않는다.
- **인덱스:** `rr_recognition_cosigns (created_at)`를 새 마이그레이션 `000019`로 더한다(되돌리기 포함).
- **dashboard 요약:** 직전 기간은 칭찬 수만 세는 가벼운 읽기로 바꾼다(028이 미룬 항목).
- 수는 바뀌지 않는다. 026 재계산 시험과 028 저장소 시험이 그대로 지킨다.

## Technical Context

Go 서버와 SQL만 바뀐다. 새 의존성, 문구, 화면 변경 없음. 새 마이그레이션 하나(인덱스).

**Testing**: 규모 시험은 `server/sqlstore/scale_test.go`(빌드 태그 `scale`). `go test -tags scale -run TestAtLaunchScale ./sqlstore`로 돌리고, 몇 분 걸려 평소 검사(`make test`)에는 들지 않는다. 표는 `RR_SCALE_REPORT`가 가리키는 파일로도 쓴다. 느린 읽기는 다섯 번만 재고, 20초를 넘는 읽기는 DB가 멈춰 "멈춤"으로 적는다.

**Constraints**: 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000018`을 바꾸지 않는다. 기존 시험은 가짜 저장소 메서드 추가와 목록 길이 값(마이그레이션 수)만 고친다. API 응답과 세는 규칙은 그대로다.

**366일 범위**: 목표는 다른 범위와 같은 500ms다. 한 번 읽기로도 들지 못하면 집계표 없이는 어렵다는 뜻이므로, 그때 기준을 어떻게 할지 사용자에게 묻는다(재분류하지 않고 이 계획 안에서 묻는다).

## Constitution Check

| 원칙 | 판정 | 근거 |
|---|---|---|
| I~III | 통과 | 작업 브랜치와 worktree, 기존 저장소 구조 안에서 질의만 고침, 새 의존성 없음 |
| IV. 증거로 설명 | 통과 | 기준선과 고친 뒤의 표를 같은 시험으로 낸다. 수가 같다는 것은 재계산 시험으로 본다 |
| V. spec-kit·Superpowers 역할 | 통과 | 순서는 사용자가 정했고 설계 판단은 맡았다. clarify·analyze는 건너뛰고 수렴 확인에서 본다 |
| VI~IX | 통과 | 상대 경로, 한국어, 새 문구 없음, 화면 변경 없음 |

## Project Structure

```text
server/
├── sqlstore/scale_test.go                 # 규모 자료와 재기(빌드 태그 scale)
├── sqlstore/analytics_store.go            # 한 번 읽기 집계, TotalsOnly
├── sqlstore/culture_store.go              # 직전 기간용 칭찬 수 읽기
├── sqlstore/migrations/000019_scale_indexes.{up,down}.sql
├── analytics_api.go, culture_api.go       # 직전 기간 호출만 바꿈
├── analytics_scale_test.go                # 5,000명 부서 계산 시간
```

## 프로젝트 검토

- 시작 기준: `master` `565a9fc`
- 순서: 규모 시험(기준선=실패 확인) → 분석 집계 → 인덱스 → dashboard 요약 → 처리기 계산 시험 → 다시 재기 → 게이트 → 리뷰 → 수렴 → 문서 → 마무리
- 실행 방식: executing-plans(순차, TDD), 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 고친 질의가 옛 질의와 다른 수를 내는 경우(범위 경계, 좁힌 범위에서 보낸 사람만 구성원인 칭찬, 함께 칭찬의 기간 기준, 수상 카드, 지워진 카드), 빈 구성원 목록, 마이그레이션 되돌리기, 규모 시험이 실제 요청과 다른 것을 재는 곳
- 기준선: Go 1,474, jest 67 suites / 760
- 승인이 필요한 일: push, PR, `master` 반영. 로컬 서버 배포와 로컬 DB 쓰기는 이 기능에서 하지 않는다(테스트 DB 컨테이너만 쓴다)
