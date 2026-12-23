---

description: "028 대시보드 연동(Culture Signals) 실행 태스크"
---

# Tasks: 대시보드 연동(Culture Signals)

**Tests**: 서버는 TDD로 만든다. 시험의 실패(RED)를 본 뒤 구현하고 결과를 verification.md에 적는다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000018`은 바꾸지 않는다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소에 새 메서드를 더하거나 목록 길이 값만 맞춘다
- 요약과 이벤트에 사람·칭찬 내용·포인트를 넣지 않는다
- 로컬 서버 배포와 로컬 DB SQL, push, PR, 반영은 각각 사용자 승인 뒤에 한다

- [X] T001 worktree와 테스트 DB 컨테이너를 준비하고 기준선을 `specs/028-culture-signals/verification.md`에 적는다
- [X] T002 [US1] `server/sqlstore/culture_store.go`에 `CultureStats`를 만든다: 칭찬 수, 보낸·받은·참여자 수, 가치 3개. 비공개·수상 카드·지워진 카드·기간 경계·다른 팀 시험(TDD)
- [X] T003 [US1] `server/culture_store.go`에 인터페이스와 어댑터, 가짜 저장소 메서드를 더하고 `server/culture_api.go`에 `GET /culture/summary`를 만든다: 기간, 직전 수, 변화, 권한, 잘못된 값([contracts/api.md](contracts/api.md), TDD)
- [X] T004 [US2] `rr_culture_changed` 이벤트를 공개 칭찬 보내기 성공·취소·카드 삭제에서 팀에 보낸다. 비공개 감사와 실패한 보내기에는 보내지 않는다(TDD)
- [X] T005 무변경 점검과 게이트: 보호 파일 diff 없음, `make check-style`·`make test`·`make dist`
- [X] T006 독립 코드 리뷰를 받는다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [X] T007 dashboard 저장소의 Culture Signals 기능이 준비되면 두 플러그인을 로컬 서버에 올려 [quickstart.md](quickstart.md) 2절을 실행한다(배포와 SQL은 사용자 승인 뒤)
- [X] T008 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [X] T009 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`, `03-roadmap.md`, `02-design.md` 3절 표·8.2절
- [ ] T010 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다

## Dependencies

T002 → T003 → T004 → T005 → T006. T007은 dashboard 쪽 기능 뒤. T008~T010은 순서대로 한다.
