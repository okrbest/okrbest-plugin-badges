# Implementation Plan: 리더 분석과 CSV 내보내기

**Branch**: `027-leader-analytics` | **Date**: 2026-12-23 | **Spec**: [spec.md](spec.md)

## Summary

026의 분석을 리더에게 자기 범위로 열고, 보고 있는 수치를 CSV로 내보낸다.

- **보는 사람:** 요청마다 관리자인지 리더인지 판정한다. 리더의 범위는 고정이다(research R1, R2).
- **한 계산:** 요약 계산을 함수 하나로 빼고 JSON과 CSV가 함께 쓴다(R4).
- **CSV:** 긴 표 네 열, 020의 BOM·CRLF·수식 막기(R5).
- **화면:** 탭 조건, 리더 범위 글, 내보내기 단추(R6).
- **계약:** [contracts/api.md](contracts/api.md), [contracts/ui.md](contracts/ui.md).

## Technical Context

**Language/Version**: Go, TypeScript 5·React 19. 새 의존성 없음.

**Storage**: 새 표와 마이그레이션 없음. 읽기만 한다.

**Testing**: `go test -race`(PostgreSQL 15 컨테이너), 서버 메모리 가짜 저장소, jest, golangci-lint, 로컬 서버

**Constraints**:
- 배포한 `000001`~`000018`, 원본 소유 파일, `server/api.go`, `badgesmodel/`을 바꾸지 않는다.
- 사람 ID·이름, 칭찬 내용, 포인트를 응답·파일·로그에 넣지 않는다.
- 026의 관리자 동작과 기존 동작이 그대로다. 기존 테스트는 가짜 메서드 추가와 목록 길이 값만 바꾼다(026 시험에 응답의 새 값이 걸리면 판정으로 남긴다).

## Constitution Check

| 원칙 | 판정 | 근거 |
|---|---|---|
| I. 작업 브랜치·선형 반영 | 통과 | `027-leader-analytics` 브랜치와 worktree |
| II. 기존 아키텍처 | 통과 | 012 조직 스냅숏과 리더 판정, 020 CSV 공식, 026 집계 재사용 |
| III. 도구와 검사 통일 | 통과 | 새 의존성 없음 |
| IV. 증거로 설명 | 통과 | SC-001·002는 API 시험, SC-003은 같은 가짜 자료로 JSON과 CSV 대조, 로컬 서버 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 리더 범위를 정했고 나머지 판단을 맡겼다. clarify·analyze는 건너뛰고 수렴 확인에서 본다. 스킬 지침은 이 세션에서 026 때 로드한 것을 적용한다 |
| VI~IX | 통과 | 상대 경로, 한국어, ko·en 문구, 기존 화면 공식과 테마 변수 |

## Project Structure

```text
server/
├── analytics.go          # 보는 사람 판정, 비율 계산
├── analytics_api.go      # analyticsSummary로 정리, viewer, 리더 범위, export.csv 경로
├── analytics_csv.go      # CSV 쓰기
├── recognition_api.go    # 설정 응답 can_view_analytics
└── i18n/{en,ko}.json     # CSV 머리글·항목, 오류 too_few

webapp/src/
├── client/api.ts, types/recognition.ts          # viewer, can_view_analytics, getAnalyticsFile
└── components/recognition_admin/
    ├── index.tsx                                 # 탭 조건
    ├── analytics_tab.tsx                         # 리더 범위 글, 내보내기 단추
    └── recognition_admin.scss
```

## 화면 설계

026의 화면에 단추 하나와 글 한 줄을 더한다. 새 형태는 없다(frontend-design·dataviz는 026에서 읽은 것을 따른다). 내보내기는 020 정산 탭의 내려받기 공식(3차 단추, 진행 글 "…", 실패 한 줄)이다.

## 프로젝트 검토

- 시작 기준: `master` `a94c2c3`
- 순서: 보는 사람 판정과 요약 함수 정리 → 리더 범위 → 설정 응답 → CSV → 웹앱 → 점검 → 게이트 → 리뷰 → 로컬 확인 → 수렴 → 문서 → 마무리
- 실행 방식: executing-plans(순차, TDD), 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 리더가 범위 밖을 보는 길(질의 값, 본부·부서 판정, 직책이 빠진 뒤), 관리자 동작 무변경, CSV와 화면 수의 일치, CSV의 수식 막기와 사람 정보 없음, too_few
- 기준선: Go 1,441, jest 67 suites / 750
- 승인이 필요한 일: 로컬 서버 배포, 로컬 DB SQL, push, PR, `master` 반영
