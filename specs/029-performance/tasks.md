---

description: "029 개시 규모 성능 실행 태스크"
---

# Tasks: 개시 규모 성능

**Tests**: 규모 시험이 기준을 넘는 것(RED)을 먼저 보고 고친다. 수가 같다는 것은 기존 재계산 시험으로 지킨다. 결과는 verification.md에 적는다.

**규칙**(모든 태스크 공통):
- 로컬 서버 주소·토큰·계정·DSN은 파일과 커밋에 쓰지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다
- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 `000001`~`000018`은 바꾸지 않는다
- 기존 시험을 고쳐서 통과시키지 않는다. 가짜 저장소에 새 메서드를 더하거나 목록 길이 값만 맞춘다
- API 응답 모양, 세는 규칙, 권한, 화면은 바꾸지 않는다
- push, PR, 반영은 각각 사용자 승인 뒤에 한다

- [X] T001 worktree와 테스트 DB 컨테이너를 준비하고 기준선(평소 검사)을 `specs/029-performance/verification.md`에 적는다
- [X] T002 [US1] `server/sqlstore/scale_test.go`(빌드 태그 `scale`)에 개시 규모 자료와 재는 시험을 만들고 기준선 표를 적는다. 분석과 요약은 요청 하나의 읽기(구성원·조직, 두 기간)를 잰다
- [ ] T003 [US1] `server/sqlstore/migrations/000019_range_reads`: 하위 표 세 곳의 보조 열, 넣을 때 채우는 트리거, 기존 줄 채우기, 기간 인덱스, 지워진 카드 부분 인덱스. 시험(`server/sqlstore/range_reads_test.go`): 채우기, 트리거(저장소 경로와 SQL 직접 넣기), 올리고 내리고 다시 올리기
- [ ] T004 [US1] `server/sqlstore/analytics_store.go`의 집계를 보조 열로 한 번에 읽게 고치고 `TotalsOnly`를 더한다. 31일보다 긴 기간은 조각으로 나눠 4개까지 동시에 읽어 합친다(나눠 센 값이 한 번에 센 값과 같다는 시험). `server/analytics_api.go`의 직전 기간이 `TotalsOnly`를 쓴다. 재계산 시험이 그대로 통과한다
- [ ] T005 [US2] dashboard 요약을 보조 열로 한 번에 읽고 직전 기간은 칭찬 수만 센다(`server/sqlstore/culture_store.go`, `server/culture_api.go`)
- [ ] T006 [US1] `server/analytics_scale_test.go`: 5,000명·부서 100개의 부서 계산이 50ms 이하인지 본다
- [ ] T007 규모 시험을 다시 돌려 표를 적는다. 기준: 분석 30일 이하 500ms, 90일 1초, 366일 3초, 그 밖은 500ms
- [ ] T008 무변경 점검과 게이트: 보호 파일 diff 없음, `make check-style`·`make test`·`make dist`
- [ ] T009 독립 코드 리뷰를 받는다. Critical·Important는 회귀 시험으로 고치고 Minor는 판정을 verification.md에 적는다
- [ ] T010 speckit-converge로 수렴을 확인하고 SC 결과를 verification.md에 적는다
- [ ] T011 문서를 갱신한다: `spec-docs/recognition/HANDOFF.md`(4-6절), `03-roadmap.md`
- [ ] T012 finishing-a-development-branch로 마무리하고 사용자 승인 뒤 push·PR을 한다

## Dependencies

T001 → T002 → T003 → T004 → T005 → T006 → T007 → T008 → T009 → T010 → T011 → T012.
