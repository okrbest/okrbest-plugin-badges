# Quickstart: 떠난 사람의 포인트 정산 검증

DB 연결 값, 서버 주소, 계정, 토큰은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 1. 저장소와 API

```bash
BADGES_TEST_REQUIRE_DB=true go test -race ./server/... -run 'Departed|Settlement|Audit|PointsAdmin'
```

## 2. 웹앱

```bash
cd webapp && npx jest src/components/recognition_admin src/components/recognition_panel src/styles src/client
```

## 3. 로컬 서버(배포와 SQL은 사용자 승인 뒤)

1. 시험 팀에서 포인트를 켜고 1P를 100원으로 정한다. B, C, D가 포인트를 받는다. 15분을 기다린다.
2. B를 비활성화하고 C를 팀에서 뺀다. 팀 관리자의 포인트 관리 탭에 둘만 보인다. D는 없다.
3. B를 지급함과 메모로, C를 정산 없음으로 정산한다. 둘 다 빠지고 감사 기록에 두 줄이 보인다.
4. 정산 탭의 이번 달에 B만 있고 CSV와 합계가 같다.
5. B를 다시 활성화한다. B의 포인트 탭에 잔액 0과 정산 줄이 보이고 메모는 없다.
6. 시험 자료를 정리한다.

## 4. 전체 게이트

```bash
go vet ./server/... ./badgesmodel/...
make check-style
BADGES_TEST_REQUIRE_DB=true make test
make dist
```
