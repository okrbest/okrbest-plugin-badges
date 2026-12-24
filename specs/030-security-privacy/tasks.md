---

description: "030 보안·개인정보 점검 실행 태스크"
---

# Tasks: 보안·개인정보 점검

**Tests**: 고치는 것마다 실패하는 시험을 먼저 본다. 결과는 verification.md에 적는다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션은 바꾸지 않는다
- 기존 시험을 고쳐서 통과시키지 않는다. 권한을 좁혀서 기존 단언이 바뀌어야 하면 판정으로 적는다
- 사람 ID·이름, 칭찬 내용, 포인트를 로그와 오류 문자열에 쓰지 않는다
- push, PR, 반영은 각각 사용자 승인 뒤에 한다

- [X] T001 worktree와 테스트 DB 컨테이너를 준비하고 기준선과 조사 결과를 `specs/030-security-privacy/`에 적는다
- [ ] T002 [US1] `server/permission_matrix_test.go`: 자체 경로 전부와 호출자 열두 가지의 표, 표에 없는 경로가 있으면 실패하는 시험. 지금의 빈틈(research.md A1~A4)에서 실패하는 것을 본다
- [ ] T003 [US1] 비활성 계정을 거절하고(`server/recognition.go`, `server/recognition_send.go`) 내 포인트를 참여자만 읽게 한다(`server/points_api.go`)
- [ ] T004 [US1] 시상 회차 조회를 목록과 같은 기준으로 한다(`server/awards_api.go`)
- [ ] T005 [US1] 설정 응답의 축하 담당자 목록을 관리자에게만 준다(`server/recognition_api.go`). 웹앱이 그 목록을 관리자가 아닌 화면에서 쓰는지 먼저 확인한다
- [ ] T006 [US1] 축하 응원의 읽기·가입·글쓰기 권한(`server/celebration_api.go`)
- [ ] T007 [US2] 비공개 감사를 받는 사람이 읽을 때 받는 사람 목록을 자기로 좁힌다(`server/recognition_card.go`)
- [ ] T008 [US2] `server/private_visibility_test.go`: 표시가 든 비공개 감사를 두고 모든 경로·호출자의 응답, 봇이 보낸 글, 로그를 훑는다. DM 실패 로그에서 사람을 뺀다(`server/recognition_send.go`)
- [ ] T009 [US3] 문구 여섯 곳을 한국어·영어로 고친다(`server/i18n`, `webapp/i18n`)
- [ ] T010 [US4] `spec-docs/recognition/privacy.md`를 쓰고 `spec-docs/recognition/HANDOFF.md` 7절에 남은 결정을 올린다
- [ ] T011 무변경 점검과 게이트: 보호 파일 diff 없음, `make check-style`·`make test`·`make dist`
- [ ] T012 독립 코드 리뷰를 받는다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T013 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [ ] T014 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`(4-6절), `03-roadmap.md`
- [ ] T015 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다

## Dependencies

T001 → T002 → T003~T006 → T007 → T008 → T009 → T010 → T011 → T012 → T013 → T014 → T015.
