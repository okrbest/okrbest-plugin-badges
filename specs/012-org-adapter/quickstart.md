# Quickstart: 조직 어댑터 검증

로컬 서버 주소·소켓·계정·DSN은 이 문서와 `verification.md`에 쓰지 않는다.

## 준비

- worktree에서 `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`
- 저장소 테스트용 PostgreSQL 15 컨테이너(004 quickstart의 명령, 이름 `badges-test-pg-012`). `BADGES_TEST_POSTGRES_DSN`과 `BADGES_TEST_REQUIRE_DB=true`는 명령줄에만 둔다.
- 로컬 12.2 서버(`spec-docs/deploy.md`의 로컬 확인 절차)에 새 비공개 시험 팀을 만든다. 코어 조직 관리 API나 화면으로 다음을 준비한다.
  - 본부 A, 그 아래 부서 A1·A2, 따로 부서 B
  - 직급 셋(rank 1·2·3), 직책 둘(팀장, 본부장)
  - 사람: 본부장(A, 본부장), 팀장(A1, 팀장), 팀원 둘(A1, 직급 2·3), A2 팀원, B 팀원, 소속 없는 사람
- 시험이 끝나면 시험 팀·계정·조직 데이터를 지운다.

## 1. 저장소

```bash
go test -race -run 'Org|LeaderDut|RecognitionPage|CreateRecognition' ./server/sqlstore/...
```

- 코어 표가 없을 때와 `kind` 열이 없을 때 `ErrOrgUnavailable`
- 유효 기간이 지난 프로필, 비활성 부서·직급·직책은 빈 값
- 리더 직책 저장·교체·해제와 팀 범위
- 받는 사람 기록 네 열 저장, 기록 없는 칭찬은 `unknown`·NULL
- `department` 탭: 받은·보낸 쪽 부서 모두 포함, 공개만, 숨김 규칙과 커서는 `all`과 같음
- `000005` up·down·up

## 2. 서버 규칙(SC-001, SC-002, SC-004)

```bash
go test -race ./server/...
```

- 분류 표: 리더→팀원, 팀원→리더, 본부장→하위 부서원, 같은 부서 리더끼리, 직급 상·하·같음, rank가 모두 같은 팀, 소속·직급 없음, 조직 정보 없음, 환경 변수로 꺼짐
- 부서 범위: 본부는 하위 전체, 부서는 자신만, 순환에도 끝남
- 보내기: 모든 경로에서 기록, 조직 읽기 오류에도 칭찬은 성공하고 로그
- 설정 API: 리더 직책 검사(다른 팀, 비활성, 직책 아닌 정의, 조직 없음), 빠진 필드는 유지, 응답에 활성만
- `GET /org/me`와 `department` 탭의 권한·빈 범위

## 3. 웹앱

```bash
cd webapp && npx jest
```

- 탭 표시 판정(플래그 `"false"`, `available` 거짓, `unit` 없음, 판정 전)과 숨겨질 때 "전체"로
- 아래쪽 칭찬하기가 모든 탭에 있고 누르면 `/kudos`
- 설정 탭: 관리자 체크박스 저장, 구성원 읽기, 안내 문구, 오류 표시
- i18n 키 일치, 스타일 규칙 검사(`npx jest src/styles`)

## 4. 품질 게이트

`go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(DB 있음), `make dist`. 기준선 대비 새 실패 0

## 5. 로컬 서버(SC-001~SC-006)

- 준비한 사람들 사이에 칭찬을 보내고 DB에서 받는 사람 행의 기록을 확인한다(경로: 다이얼로그, 한 줄 명령, 메시지 메뉴, 감사 메시지).
- 팀원 한 명의 부서·직급을 바꾸고 지난 기록이 그대로인지 확인한다(SC-002).
- 사람마다 패널을 열어 "우리 부서" 탭 표시 여부와 목록을 확인한다(SC-003). 본부장은 A1·A2를 모두, A1 팀원은 A1과 A1이 오간 칭찬을 본다.
- 기본 너비 RHS에서 탭 다섯 개가 한 줄에 잘리지 않고, 칭찬하기가 아래쪽에 고정되어 목록을 내려도 보이는지 확인한다.
- 칭찬 관리에서 리더 직책을 고르고 저장하는 시간을 재고(SC-005), 다시 열어 확인한다.
- 받는 사람 10명 칭찬의 보내기 응답 시간을 012 전후 빌드로 비교한다(SC-006).
- 조직 정보가 없는 팀에서 보내기·패널·관리가 그대로인지 확인한다(SC-004).
