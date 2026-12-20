# Quickstart: 상호 지급 검토 목록 검증

DB 연결 값, 서버 주소, 계정, 토큰은 적지 않는다. 테스트 DB 환경 변수는 명령줄로만 준다.

## 1. 저장소

```bash
BADGES_TEST_REQUIRE_DB=true go test -race ./server/sqlstore/ -run 'Mutual|Audit'
```

기준 안팎의 짝, 감사 메시지 제외, 취소·숨김, 30일 경계, 확인 뒤 다시 세기, 동시 확인, 감사 원자성, 만 건 성능이 통과한다.

## 2. API

```bash
BADGES_TEST_REQUIRE_DB=true go test -race ./server/ -run 'Mutual|Audit|PointsAdmin'
```

## 3. 웹앱

```bash
cd webapp && npx jest src/components/recognition_admin src/styles src/client
```

## 4. 로컬 서버(배포와 SQL은 사용자 승인 뒤)

1. 시험 팀에서 포인트를 켜고 A→B 3회, B→A 2회 공개 칭찬을 보낸다.
2. 팀 관리자로 포인트 관리 탭을 연다. 두 사람과 횟수·포인트가 보이고, 펼치면 다섯 칭찬과 링크가 보인다.
3. A와 B에게 검토와 관련된 DM이 없는지 본다.
4. 메모와 함께 확인함으로 표시한다. 줄이 빠지고 감사 기록 "검토"에 한 줄이 보인다.
5. 시험 자료를 정리한다.

## 5. 전체 게이트

```bash
go vet ./server/... ./badgesmodel/...
make check-style
BADGES_TEST_REQUIRE_DB=true make test
make dist
```
