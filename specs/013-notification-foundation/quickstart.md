# Quickstart: 알림 기반 검증

로컬 서버 주소·소켓·계정·DSN은 이 문서와 `verification.md`에 쓰지 않는다.

## 준비

- worktree에서 `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`
- 저장소 테스트용 PostgreSQL 15 컨테이너(004 quickstart의 명령, 이름 `badges-test-pg-013`). `BADGES_TEST_POSTGRES_DSN`과 `BADGES_TEST_REQUIRE_DB=true`는 명령줄에만 둔다.
- 시험용 알림 종류는 테스트 코드 안에서만 만든다. 운영 코드에는 종류가 없다(research R10).

## 1. 저장소

```bash
go test -race -run 'Notification' ./server/sqlstore/...
```

- `000006` up·down·up
- 기록 넣기: 같은 키 두 번째는 중복, 상태 CHECK
- 오늘 건수: 다른 팀 행 포함, `skipped_*` 제외, 범위 밖 제외
- `pending`→`sent`, `pending` 삭제
- 실행 완료 표시와 조회
- 120일 지난 행 정리

## 2. 서버 규칙(SC-001~SC-004)

```bash
go test -race -run 'Notification|Weekly|PeriodicNotification' ./server/...
```

- 일정 `Weekly`: 정한 시각 전·후, 주 경계, 연말 ISO 주, 시간대가 다른 두 팀
- 관문(SC-001): 끔 → `skipped_off`, DM 0건. 값 없음·알 수 없는 값 → 보냄. 설정 읽기 실패 → 오류, 기록 없음
- 관문(SC-002): 같은 날 세 종류 → 2건 보냄, 세 번째 `skipped_cap`. 두 팀 합산. 다음 날 다시 보냄
- 관문(SC-003): 같은 키 다시 → `duplicate`. 동시에 여러 번 → 한 번만 보냄. DM 실패 → 기록 없음, 다시 부르면 보냄
- 관문: 비활성·봇·팀 멤버 아님 → `ineligible`
- DM 끝 안내: 받는 사람 언어로 한 줄
- 실행기(SC-004): 때가 된 팀만 실행, 완료 표시 뒤 같은 회차 건너뜀, 일 오류면 완료 표시 없음, 한 팀의 오류·panic에도 다른 팀 실행, 틀린 시간대 건너뜀
- 종류 등록 검사: 형식이 틀리거나 겹치는 ID는 오류
- 기존 사건 알림 테스트 그대로 통과(SC-005)

## 3. 웹앱

```bash
cd webapp && npx jest
```

- 종류 목록이 비면 `registerUserSettings`를 부르지 않는다
- 시험용 종류 목록을 넘기면 등록 인자가 [contracts/ui.md](contracts/ui.md)의 형식과 같다(이름 `notify_<kind>`, 기본 `on`, 선택지 둘)
- 호스트에 `registerUserSettings`가 없으면 부르지 않는다
- i18n 키 일치

## 4. 품질 게이트

`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`. 기준선 대비 새 실패 0

## 5. 로컬 서버

- `make deploy` 뒤 플러그인이 켜지고 DB에 `rr_notification_log`·`rr_notification_runs`가 생겼는지 SELECT로 확인한다.
- 플러그인을 껐다 켜도 오류가 없고, 실행기가 로그 없이 조용히 도는지(등록된 종류가 없음) 서버 로그로 확인한다.
- 브라우저에서 설정(톱니) 창을 열어 "칭찬" 칸이 없는지 확인한다(FR-015).
- 칭찬 보내기(다이얼로그·한 줄 명령)로 받은 칭찬 DM이 그대로 오는지, `rr_notification_log`에 행이 생기지 않는지 확인한다(FR-017, SC-005).
- 실제 종류로 DM을 받고 끄는 확인(SC-006)은 014에서 한다.
