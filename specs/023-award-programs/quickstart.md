# Quickstart: 시상 프로그램 검증

DB 연결 값, 서버 주소, 계정, 토큰은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 1. 저장소와 API

```bash
BADGES_TEST_REQUIRE_DB=true go test -race ./server/... -run 'Award|Thanks|WeeklySummary|Recognition'
```

## 2. 웹앱

```bash
cd webapp && npx jest src/components src/styles src/client
```

## 3. 로컬 서버(배포와 SQL은 사용자 승인 뒤)

1. 시험 팀에 칭찬 채널, 배지, 구성원 A(관리자), B(위원), C, D를 둔다.
2. A가 오늘 시작하는 매월 프로그램을 만든다(SC-001). 채널에 안내 카드가 한 번 올라간다.
3. C와 D가 안내 카드에서 동료를 추천한다(SC-002). C가 바꾸고, D가 거뒀다가 다시 추천한다.
4. B가 추천 보기를 연다. A에게는 건수만 보인다.
5. 회차의 마감 시각을 지난 시각으로 바꾼다(SQL). B가 수상자를 확정한다.
6. 칭찬 채널의 수상 카드, 수상자의 배지, 시상 탭의 지난 수상을 본다. 밝은 테마와 어두운 테마, 한국어와 영어를 본다.
7. 시험 자료를 정리한다.

## 4. 전체 게이트

```bash
go vet ./server/... ./badgesmodel/...
make check-style
BADGES_TEST_REQUIRE_DB=true make test
make dist
```
