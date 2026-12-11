# Quickstart: 주간 감사 타임과 개인 주간 요약 검증

DB 연결 값과 로컬 서버 주소·계정은 파일에 쓰지 않는다. 명령줄 환경 변수로만 준다.

## 1. 자동 검사

```bash
go vet ./server/... ./badgesmodel/...
make check-style
BADGES_TEST_POSTGRES_DSN='<테스트 DB DSN>' BADGES_TEST_REQUIRE_DB=true make test
make dist
cd webapp && npx jest src/styles
```

기대: 모두 종료 코드 0, 기준선 대비 새 실패 0(SC-006).

## 2. 일정과 단계(서버 테스트)

```bash
BADGES_TEST_POSTGRES_DSN='<테스트 DB DSN>' BADGES_TEST_REQUIRE_DB=true \
  go test -race ./server/ -run 'Schedule|ThanksTime|WeeklySummary|NotificationCycle'
```

기대:
- 시작·중간·마감이 정한 구간에서만 때가 되고, 그날을 넘기면 실행되지 않는다(FR-001~FR-003, FR-018).
- 사이클을 겹쳐 돌려도 단계마다 게시 1건, 사람마다 요약 1건(SC-002).
- 꺼진 팀·칭찬 채널 없는 팀은 게시 0건, 완료 표시 없음(FR-017).

## 3. 세는 규칙(저장소 테스트, 실제 DB)

```bash
BADGES_TEST_POSTGRES_DSN='<테스트 DB DSN>' BADGES_TEST_REQUIRE_DB=true \
  go test -race ./server/sqlstore/ -run 'ThanksTimeStats|WeeklySummary'
```

기대: 함께 칭찬, 여러 받는 사람, 비공개 감사 메시지, 지워진 카드, 다른 팀, 범위 경계, 가치 동률에서 기대 값과 같다(SC-003).

## 4. 설정 API와 화면

```bash
go test ./server/ -run 'RecognitionSettings'
cd webapp && npx jest src/components/recognition_admin src/notifications
```

기대: 기본값, 저장·유지(빼면 그대로), 검사 오류 400과 `field: thanks_time`, 구성원 403. 폼이 저장 요청에 두 객체를 넣고 오류를 칸 아래에 보인다. 설정 칸에 `weekly_summary`가 등록된다.

## 5. 로컬 12.2 서버

1. `make deploy`로 올린다. `badges_schema_migrations`가 7인지 본다.
2. 시험 팀을 만들고 칭찬 채널을 정한다. 팀 관리자로 감사 타임 요일을 오늘, 시작을 지금 몇 분 뒤, 마감을 그 30분 뒤로 저장한다(중간은 생략되는 구성).
3. 구성원 몇 명으로 공개 칭찬(함께 칭찬 포함)과 감사 메시지를 보낸다.
4. 시작·마감 게시물이 각 시각부터 5분 안에 한 번씩 올라오고 수치가 맞는지 본다. `rr_notification_runs`에 단계마다 1행인지 본다.
5. 개인 요약: 실제 월요일 9시를 기다리지 않는다. 서버 테스트로 내용을 확인하고, 로컬에서는 설정 창 "칭찬 > 개인 주간 요약" 칸이 보이고 끄기 값이 저장되는지(SC-007) 브라우저로 본다.
6. 시험 팀·계정·칭찬을 지운다.

기대: SC-001, SC-005, SC-007. 결과는 `verification.md`에 적는다.
