# Implementation Plan: 보안·개인정보 점검

**Branch**: `030-security-privacy` | **Date**: 2026-12-24 | **Spec**: [spec.md](spec.md)

## Summary

조사([research.md](research.md))에서 나온 것을 셋으로 처리한다: 계속 지키는 시험을 만들고, 빈틈을 고치고, 문서로 남긴다.

- **권한 표 시험** `server/permission_matrix_test.go`: 자체 경로마다 쓸 수 있는 호출자를 적고 호출자 열두 가지로 부른다. 라우터를 걸어 표에 없는 경로가 있으면 실패한다. 처리 중 패닉(빈 200)도 실패로 본다.
- **권한 수정**: 비활성 계정 거절(`recognitionAccessFor`, `isActiveTeamMember`), 내 포인트는 참여자만, 시상 회차 조회를 목록과 같은 기준으로, 설정의 축하 담당자 목록은 관리자에게만, 축하 응원의 읽기·가입·글쓰기 권한.
- **비공개 감사**: 받는 사람이 읽을 때 받는 사람 목록을 자기로 좁힌다(`recognitionStateWith`). 표시가 든 비공개 감사를 두고 모든 경로·호출자의 응답과 봇 글, 로그를 훑는 시험을 둔다. DM 실패 로그에서 사람을 뺀다.
- **문구**: research.md D절의 여섯 곳을 한국어·영어로 고친다. 새 화면 요소는 만들지 않는다.
- **문서** `spec-docs/recognition/privacy.md`: 개인 자료 처리 방침. `HANDOFF.md` 7절에 남은 결정을 올린다.

## Technical Context

Go 서버와 문구 파일(`server/i18n`, `webapp/i18n`)이 바뀐다. 새 의존성, 표, 마이그레이션 없음. 웹앱은 문구 값만 바뀐다(구성 요소 변경 없음).

**Constraints**: 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션은 바꾸지 않는다. 기존 시험은 가짜 저장소 메서드 추가와 목록 길이 값만 고친다. 권한을 좁히는 수정 때문에 기존 시험의 기대가 바뀌어야 하면(예: 게스트가 축하 담당자 목록을 읽는다는 단언) 판정으로 적고 그 단언만 고친다.

**UI**: 문구 값만 바뀌므로 UI 스킬 점검(`check-ui-skills`)과 화면 검토는 하지 않는다. 문구 키 시험(`webapp`의 i18n 검사)은 돌린다.

## Constitution Check

| 원칙 | 판정 | 근거 |
|---|---|---|
| I~III | 통과 | 작업 브랜치와 worktree, 기존 권한 도구 안에서 고침, 새 의존성 없음 |
| IV. 증거로 설명 | 통과 | 고치는 것마다 실패하는 시험을 먼저 본다. 표 시험이 지금의 빈틈에서 실패하는 것이 RED다 |
| V. spec-kit·Superpowers 역할 | 통과 | 사용자가 판단을 맡겼다. clarify·analyze는 건너뛰고 수렴 확인에서 본다 |
| VI~IX | 통과 | 상대 경로, 한국어, 문구는 두 언어 함께, 화면 구성 변경 없음 |

## Project Structure

```text
server/
├── permission_matrix_test.go          # 경로 × 호출자 표, 빠진 경로 지킴이
├── private_visibility_test.go         # 비공개 감사가 당사자 밖으로 나가는지 훑기
├── recognition.go, recognition_send.go, points_api.go   # 비활성 계정, 봇
├── awards_api.go                      # 회차 조회 기준
├── recognition_api.go, celebration_access.go            # 담당자 목록
├── celebration_api.go                 # 응원 권한
├── recognition_card.go                # 받는 사람 좁히기
├── recognition_send.go                # 로그
├── i18n/{ko,en}.json
webapp/i18n/{ko,en}.json
spec-docs/recognition/privacy.md
```

## 프로젝트 검토

- 시작 기준: `master` `d9594fc`
- 순서: 표 시험(지금 동작을 적고 빈틈에서 실패) → 권한 수정 넷 → 받는 사람 좁히기와 훑기 시험 → 로그 → 문구 → 문서 → 게이트 → 리뷰 → 수렴 → 문서 갱신 → 마무리
- 실행 방식: executing-plans(순차, TDD), 구현 뒤 독립 서브에이전트 리뷰 한 번
- Review Focus: 표의 "쓸 수 있는 사람"이 설계와 맞는지, 권한을 좁혀서 정당한 사용자가 막히는 곳(팀 관리자, 담당자, 위원), 비활성 검사가 빠진 경로, 받는 사람 좁히기가 빠진 응답(패널·카드·수정·웹소켓 뒤 다시 읽기), 훑기 시험이 놓치는 출구, 문구가 여전히 사실보다 많이 약속하는 곳, 처리 방침 문서와 코드의 차이
- 기준선: Go 1,486, jest 67 suites / 760
- 승인이 필요한 일: push, PR, `master` 반영. 로컬 서버 배포는 하지 않는다(서버 시험으로 확인한다)
