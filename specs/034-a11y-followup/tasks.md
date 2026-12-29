---

description: "034 접근성 후속 수정 실행 태스크"
---

# Tasks: 접근성 후속 수정

**Tests**: 고치는 것마다 실패를 먼저 본다. 결과는 verification.md에 적는다.

**규칙**(모든 태스크 공통):
- 원본 소유 파일, 서버 코드, 마이그레이션은 바꾸지 않는다
- 기존 시험은 가짜 메서드와 목록 길이 말고는 고치지 않는다. 마크업을 고쳐 기존 단언이 바뀌어야 하면 판정으로 적는다
- 로컬 서버 주소·토큰·계정은 파일과 커밋에 쓰지 않는다
- 로컬 서버 배포와 SQL 쓰기, push, PR, 반영은 각각 사용자 승인 뒤에 한다

- [X] T001 worktree와 기준선, 항목별 조사 결과를 `specs/034-a11y-followup/research.md`에 적는다
- [X] T002 공용 조각: `webapp/src/components/utils/announcer.tsx`, `loading.tsx`, `focus.ts`와 시험
- [X] T003 [US1] 포커스: 밖에서 연 피드백 창(`feedback/feedback_tab.tsx`)
- [X] T004 [US1] 포커스: "더 보기"와 "다시 시도"(패널의 목록·포인트·리워드, 칭찬 관리의 탭들)
- [X] T005 [US1] 포커스: 처음 교환 신청(`recognition_panel/rewards_tab.tsx`), 시작하기 ↔ 탭(`recognition_admin/index.tsx`, `admin_view.tsx`)
- [X] T006 [US2] 불러오는 중을 상태 글자로(탭과 목록)
- [X] T007 [US2] 결과 알림을 미리 있는 영역으로, 창이 사라진 뒤에(`values_tab.tsx`, `celebrations_tab.tsx`, `rewards_tab.tsx`, 카드 셋, `select_dialog.tsx`), 응원 확인(`cheer_modal.tsx`)
- [ ] T008 [US3] 폼: 꺼진 제출 버튼의 이유, 필수 표시, 콤보박스의 결과 수와 이른 Enter
- [ ] T009 [US4] 줄마다 반복되는 버튼의 이름, 15분 뒤 사라지는 버튼, 주별 값, 축하 표의 줄 머리, 잘린 글
- [ ] T010 무변경 점검과 게이트: 보호 파일 diff 없음, `make check-style`·`make test`·`make dist`
- [ ] T011 독립 코드 리뷰와 web-design-guidelines 검토를 받는다. Critical·Important는 회귀 시험으로 고친다
- [ ] T012 로컬 서버에서 고친 흐름을 키보드로 지난다(배포와 SQL은 사용자 승인 뒤). 시험 데이터를 정리한다
- [ ] T013 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [ ] T014 문서를 갱신한다: `spec-docs/recognition/accessibility.md`(2~5절), `HANDOFF.md`, `03-roadmap.md`
- [ ] T015 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다

## Dependencies

T001 → T002 → T003 → … → T015.
