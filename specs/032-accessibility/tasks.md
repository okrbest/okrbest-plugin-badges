---

description: "032 접근성 점검 실행 태스크"
---

# Tasks: 접근성 점검

**Tests**: 고치는 것마다 실패를 먼저 본다. 결과는 verification.md에 적는다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션은 바꾸지 않는다
- 기존 시험은 가짜 메서드와 목록 길이 말고는 고치지 않는다. 마크업을 고쳐 기존 단언이 바뀌어야 하면 판정으로 적는다
- 로컬 서버 배포와 SQL 쓰기, push, PR, 반영은 각각 사용자 승인 뒤에 한다

- [X] T001 worktree와 기준선, 정적 조사 결과를 `specs/032-accessibility/research.md`에 적는다
- [X] T002 [US2] `webapp/src/a11y/sweep.ts`, `webapp/tests/setup.tsx`: 화면 시험이 그린 상태를 모아 axe-core를 돌린다. 나온 위반을 research.md에 적는다
- [X] T003 [US2] `webapp/src/a11y/coverage.test.ts`: 화면 파일이 훑기에 들지 않으면 실패한다
- [X] T004 [US2] 훑기에서 나온 위반을 고친다(파일은 research.md A절)
- [X] T005 [US3] `webapp/src/a11y/style_rules.ts`, `styles.test.ts`: 포커스 테두리와 움직임 줄이기의 소스 검사. 위반을 고친다
- [X] T006 [US1][US3] 로컬 서버에서 측정한다(사용자 승인 뒤): 대비(밝은·어두운), 대상 크기, 키보드 흐름, 다이얼로그 포커스. 결과를 research.md B절에 적는다
- [X] T007 [US1][US3] 측정에서 나온 것을 고친다. 회귀를 막을 수 있는 것은 시험으로 남긴다
- [X] T008 `spec-docs/recognition/accessibility.md`를 쓴다
- [X] T009 무변경 점검과 게이트: 보호 파일 diff 없음, `make check-style`·`make test`·`make dist`
- [X] T010 독립 코드 리뷰와 web-design-guidelines 검토를 받는다. Critical·Important는 회귀 시험으로 고친다
- [X] T011 고친 판을 로컬 서버에서 다시 재고 시험 데이터를 정리한다
- [X] T012 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [X] T013 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`(4-6절), `03-roadmap.md`, `spec-docs/design.md`
- [X] T014 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다

## Dependencies

T001 → T002 → T003 → T004 → T005 → T006 → T007 → T008 → T009 → T010 → T011 → T012 → T013 → T014.
