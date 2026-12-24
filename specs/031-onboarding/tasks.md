---

description: "031 온보딩 실행 태스크"
---

# Tasks: 온보딩

**Tests**: 서버와 화면 논리는 TDD로 만든다. 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션은 바꾸지 않는다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소에 새 메서드를 더하거나 목록 길이 값만 맞춘다
- 색은 테마 변수만, 글자·간격·모서리는 디자인 참조의 값만 쓴다. 문구는 한국어와 영어를 함께 넣는다
- 로컬 서버 배포와 로컬 DB SQL, push, PR, 반영은 각각 사용자 승인 뒤에 한다

- [X] T001 worktree와 테스트 DB 컨테이너를 준비하고 기준선과 UI 스킬 점검 결과를 `specs/031-onboarding/verification.md`에 적는다
- [X] T002 [US2] `server/starter_badges.go`: 세트 정의, 상태 읽기, 더하기(없는 것만, 언어가 달라도 중복 없음), `GET`·`POST /badges/starter`. 문구는 `server/i18n`. 경로는 `server/celebration_api.go`의 연쇄에 붙이고 `server/permission_matrix_test.go`에 두 줄을 더한다(TDD)
- [X] T003 [US1] `webapp/src/components/recognition_admin/setup_plan.ts`: 걸음의 선택에서 저장할 일을 만들고, 결과와 다시 시도할 일을 계산한다(TDD)
- [X] T004 [US1] `webapp/src/components/recognition_admin/setup_wizard.tsx`: 다섯 걸음, 걸음 표시, 건너뛰기·이전·나중에 하기, 확인이 결과로 바뀌는 목록, 마친 뒤 화면(TDD)
- [X] T005 [US1] 컨테이너 연결: 언제 보일지(`index.tsx`), 저장 차례, 클라이언트 메서드, 설정 탭의 다시 여는 안내(`settings_tab.tsx`)(TDD)
- [X] T006 [US1] 문구(`webapp/i18n`)와 스타일(`recognition_admin.scss`). `npx jest src/styles`
- [ ] T007 [US3] `spec-docs/recognition/guide-admin.md`, `guide-user.md`를 쓰고 `README.md`에 잇는다
- [ ] T008 무변경 점검과 게이트: 보호 파일 diff 없음, `make check-style`·`make test`·`make dist`
- [ ] T009 독립 코드 리뷰와 web-design-guidelines 화면 검토를 받는다. Critical·Important는 회귀 시험으로 고친다
- [ ] T010 로컬 서버에서 시작하기 화면을 확인한다(배포와 SQL은 사용자 승인 뒤): 다섯 걸음, 건너뛰기, 저장 결과, 배지가 칭찬 보내기에 나오는지, 어두운 테마·좁은 화면·영어·키보드
- [ ] T011 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [ ] T012 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`(4-6절), `03-roadmap.md`, `02-design.md`(5.4절)
- [ ] T013 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다

## Dependencies

T001 → T002 → T003 → T004 → T005 → T006 → T007 → T008 → T009 → T010 → T011 → T012 → T013.
