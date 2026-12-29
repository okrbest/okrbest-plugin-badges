---

description: "033 운영 문서 실행 태스크"
---

# Tasks: 운영 문서

**Tests**: 고치는 것마다 실패를 먼저 본다. 결과는 verification.md에 적는다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션은 바꾸지 않는다
- 기존 시험은 가짜 메서드와 목록 길이 말고는 고치지 않는다
- 사람 ID·이름, 칭찬 내용, 포인트를 로그와 오류 문자열에 쓰지 않는다
- 로컬 서버 배포와 SQL 쓰기, push, PR, 반영은 각각 사용자 승인 뒤에 한다

- [X] T001 worktree, 테스트 DB, 기준선을 준비하고 조사 결과를 `specs/033-operations/research.md`에 적는다
- [X] T002 [US2] `server/sqlstore/migration_chain_test.go`: 모두 내렸다 다시 올리기, 마이그레이션이 적은 소스로 앞선 스키마 열기
- [X] T003 [US3] `server/notification_runner.go`: 한 일이 있는 주기의 요약 로그와 이 노드의 마지막 주기 기록
- [ ] T004 [US1] `server/sqlstore/ops_store.go`: 스키마 상태와 종류별 마지막 실행
- [ ] T005 [US1] `server/ops_status.go`: `GET /ops/status`(시스템 관리자). 권한 표에 넣는다
- [ ] T006 [US1][US2][US3] `spec-docs/operations.md`를 쓰고 `spec-docs/deploy.md`를 고친다
- [ ] T007 [US2][US3] `server/ops_docs_test.go`: 문서의 마이그레이션 표와 로그 표가 코드와 어긋나면 실패한다
- [ ] T008 무변경 점검과 게이트: 보호 파일 diff 없음, `make check-style`·`make test`·`make dist`
- [ ] T009 독립 리뷰를 받는다. Critical·Important는 회귀 시험으로 고친다
- [ ] T010 로컬 서버에서 문서의 "올린 뒤 확인"과 상태 조회를 따라 한다(배포는 사용자 승인 뒤)
- [ ] T011 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [ ] T012 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`(4-6절), `03-roadmap.md`, `README.md`
- [ ] T013 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다

## Dependencies

T001 → T002 → T003 → T004 → T005 → T006 → T007 → T008 → T009 → T010 → T011 → T012 → T013.
