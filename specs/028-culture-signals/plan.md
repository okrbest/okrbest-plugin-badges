# Implementation Plan: 대시보드 연동(Culture Signals)

**Branch**: `028-culture-signals` | **Date**: 2026-12-23 | **Spec**: [spec.md](spec.md)

## Summary

dashboard가 브라우저에서 읽을 팀 칭찬 요약 API 하나와 새로 고침 이벤트 하나를 badges에 더한다. 최근 목록은 기존 API를 계약으로 삼는다. 계약: [contracts/api.md](contracts/api.md).

- **저장소:** `CultureStats(teamID, from, to)` 한 질의 묶음. 014 주간 칭찬 시간의 상수(`livePublicRecognition`, `sentByAPerson`)를 쓴다.
- **API:** `GET /culture/summary`. 기간은 026의 `analyticsRangeEnding`으로 만든다. 직전 기간은 칭찬 수만 센다.
- **이벤트:** `publishRecognitionChanged`의 공개 분기 한 곳에서 `publishCultureChanged(teamID)`를 부른다. 생성·취소·카드 삭제·수정·함께 칭찬·수상 카드를 모두 덮고, 비공개 분기에서는 부르지 않는다.
- **웹앱 변경 없음.** 화면은 dashboard 저장소에서 만든다.

## Technical Context

Go 서버만 바뀐다. 새 의존성·표·마이그레이션·문구 없음(오류는 기존 `rr.request.invalid`, `rr.forbidden`).

**Constraints**: 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000018`을 바꾸지 않는다. 요약과 이벤트에 사람·내용·포인트를 넣지 않는다. 기존 테스트는 가짜 메서드 추가와 목록 길이 값만 바꾼다.

## Constitution Check

| 원칙 | 판정 | 근거 |
|---|---|---|
| I~III | 통과 | 작업 브랜치와 worktree, 기존 상수·경로 등록 방식 재사용, 새 의존성 없음 |
| IV. 증거로 설명 | 통과 | 저장소·API·이벤트 시험, 두 플러그인을 함께 올린 로컬 확인 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 범위를 정했고 나머지 판단을 맡겼다. clarify·analyze는 건너뛰고 수렴 확인에서 본다. 스킬 지침은 이 세션에서 로드한 것을 적용한다 |
| VI~IX | 통과 | 상대 경로, 한국어, 새 문구 없음, 화면 변경 없음 |

## Project Structure

```text
server/
├── sqlstore/culture_store.go, culture_store_test.go   # CultureStats
├── culture_store.go                                   # CultureStore 인터페이스·어댑터(RecognitionStore에 끼움)
├── culture_api.go                                     # GET /culture/summary, publishCultureChanged
├── recognition_card.go                                # publishRecognitionChanged의 공개 분기에 이벤트 한 줄
```

## 프로젝트 검토

- 시작 기준: `master` `b4c8b2f`
- 순서: 저장소 → API → 이벤트 → 점검·게이트 → 리뷰 → (dashboard 쪽 기능) → 두 플러그인 로컬 확인 → 수렴 → 문서 → 마무리
- 실행 방식: executing-plans(순차, TDD), 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 비공개 감사가 수나 이벤트로 새는 길, 세는 규칙, 기간 경계, 구성원 아닌 사람, 이벤트가 실패한 보내기에 나가는 길, 기존 동작 무변경
- 기준선: Go 1,461, jest 67 suites / 760
- 승인이 필요한 일: 로컬 서버 배포(두 플러그인), 로컬 DB SQL, push, PR, `master`·`main` 반영
