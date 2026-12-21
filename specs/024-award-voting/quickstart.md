# Quickstart: 시상 투표와 보너스 포인트 검증

DB 연결 값, 서버 주소, 계정, 토큰은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 1. 저장소와 API

```bash
BADGES_TEST_REQUIRE_DB=true go test -race ./server/... -run 'Award|Vote|Bonus|Points|Audit'
```

동시 시험: 같은 사람의 투표 두 건이 한 표만 남김, 동시 확정에서 보너스가 수상자마다 한 줄, 장부 합계 = 잔액(SC-003·SC-005).

## 2. 웹앱

```bash
cd webapp && npx jest src/components src/styles src/client
```

## 3. 로컬 서버(배포와 SQL은 사용자 승인 뒤)

1. 시험 팀에 칭찬 채널, 배지, 포인트 켜기, 구성원 A(관리자), B(위원), C, D, E를 둔다.
2. A가 오늘 시작하는 투표 방식(1일), 보너스 50P 프로그램을 만든다. 안내 카드에 투표 안내 줄이 있다.
3. C·D·E가 추천한다. 회차의 추천 마감을 지난 시각으로 바꾼다(SQL). 작업을 돌리거나 저장으로 투표 안내가 한 번 올라간다.
4. C·D·E가 투표 카드에서 투표하고(SC-001), 하나는 바꾸고 하나는 거뒀다 다시 한다. 후보 목록에 사유와 득표수가 없다. A의 시상 탭에는 투표한 사람 수가 없다(투표 중).
5. 투표 마감을 지난 시각으로 바꾼다(SQL). B가 득표수를 보고 확정한다.
6. 수상 카드의 +50P, 수상자의 포인트 탭 줄, 포인트 관리 탭의 감사 줄, 잔액을 본다. 밝은·어두운 테마, 한국어·영어, 좁은 화면.
7. 시험 자료를 정리한다.

## 4. 전체 게이트

```bash
go vet ./server/... ./badgesmodel/...
make check-style
BADGES_TEST_REQUIRE_DB=true make test
make dist
```
