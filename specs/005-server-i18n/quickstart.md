# Quickstart: 서버 다국어 확인 절차

저장소 루트(구현 worktree)에서 실행한다. 결과(명령·종료 코드·통과 수)는 `specs/005-server-i18n/verification.md`에 기록한다.
서버 주소·DSN·계정은 기록하지 않는다. 준비(Go·Node·golangci-lint·테스트 DB)는 [004 quickstart](../004-verification-env/quickstart.md#준비)와 같다.

## 1. 카탈로그 검사(SC-005)

```bash
go test -v -race ./server/i18n/...
```

기대: 종료 코드 0. 키 집합 비교, printf 동사 비교, 빈 문구·`{{` 검사, 코드-카탈로그 키 대조, 언어 맞추기(`ko`, `ko-KR`, `en`, 빈 값, `fr`) 테스트가 모두 통과한다.

카탈로그 검사가 실제로 누락을 잡는지 한 번 확인한다(되돌릴 임시 변경):

- `ko.json`에서 키 하나를 지운다 → 키 집합 테스트 실패
- `ko.json` 문구 하나의 `%s`를 지운다 → 동사 테스트 실패
- 코드의 키 리터럴 하나를 없는 키로 바꾼다 → 코드-카탈로그 대조 실패

## 2. 서버 흐름 테스트(SC-001~004 자동 부분)

```bash
go test -v -race -run 'I18n|Locale|Notify|Command|Dialog|Flag' ./server/
```

기대: 종료 코드 0. 한국어 사용자의 명령 응답·오류, 받는 사람 언어의 DM, 서버 기본 언어의 채널 알림, 부여자 언어의 권한 없음 안내, 배지 수정 제목, 영어 대표 문구 불변, pflag 오류 분류 테스트가 통과한다.

## 3. 웹앱(SC-007)

```bash
cd webapp && npm run lint && npm run check-types && npm test
```

기대: 셋 다 종료 코드 0. `user_row` 테스트가 부여자를 찾지 못하면 `UserRow.unknownUser` 문구를 쓰는지 확인한다.

## 4. 품질 게이트(SC-006)

```bash
go vet ./server/...
golangci-lint run ./server/...
BADGES_TEST_REQUIRE_DB=true BADGES_TEST_POSTGRES_DSN=... go test -race ./server/...   # DSN은 실행 시점에만 넘긴다
make dist
```

기대: 모두 종료 코드 0. 구현 전 기준선 대비 새 실패 0개. 푸시 승인 후 CI도 통과한다.

## 5. 수동 확인(SC-001~003, 로컬 OKR.BEST 12.2)

`make dist`로 만든 번들을 로컬 서버에 올린다(업로드 방법은 사용자와 정한다).

1. 사용자 A의 언어를 한국어로 둔다. `/badges`, `/badges create`, `/badges create badge`, `/badges create type`, `/badges edit badge --id <id>`, `/badges edit type --type <id>`, `/badges grant`, `/badges ungrant --badge x`, `/badges subscription create`, `/badges subscription remove`, `/badges test-clean`(관리자가 아닌 사용자), `/badges grant --nope`를 실행하고 응답·다이얼로그·제출 오류에 영어 문구가 없는지 본다(사용자 입력·명령 이름 제외).
2. 사용자 B(한국어)에게 사유를 적어 뱃지를 부여·회수하고 DM을 확인한다.
3. 서버 기본 언어를 한국어로 두고 플러그인을 껐다 켠 뒤, `/badges ` 자동완성, 봇 프로필, 구독 채널 알림을 확인한다.
4. 사용자 A의 언어를 영어로 바꿔 1을 반복하고, 문구가 기능 전과 같은지(계약의 예외 제외) 본다.

결과는 화면별로 통과·미확인을 verification.md에 적는다. 확인하지 못한 항목은 통과로 적지 않는다.
