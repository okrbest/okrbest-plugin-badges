# Quickstart: 칭찬 기반 종단 검증

서버 주소·소켓 경로·토큰·계정은 실행할 때만 환경변수로 주고 저장소·`verification.md`에 쓰지 않는다. 결과는 `verification.md`에 명령·종료 코드·결과로 적는다.

## 준비

- worktree `.worktrees/007-recognition-foundation`, `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`
- PostgreSQL 15 테스트 컨테이너와 `BADGES_TEST_POSTGRES_DSN`, `BADGES_TEST_REQUIRE_DB=true`(004 quickstart)
- 기준선: `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`, `make dist`

## 1. 저장소 계층 (FR-001·005~011, SC-003 일부)

```bash
go test -race ./server/sqlstore/ -run 'TestTeamSettings|TestValues' -count=1 -v
```

기대: 설정 기본값·저장·갱신, 가치 추가·수정·순서·이름 중복(대소문자·공백·비활성 포함)·사용 중 20개·전체 100개·순서 집합 불일치가 모두 통과한다. 구현 전에는 실패해야 한다(RED). 마이그레이션 `000002`의 up·down이 테스트 DB에서 적용된다.

## 2. API 권한·검증 (FR-002~004·013·014, SC-003)

```bash
go test -race ./server/ -run 'TestRecognitionSettingsAPI|TestRecognitionValuesAPI' -count=1 -v
```

기대: 권한 표의 모든 칸(구성원·팀 관리자·팀 멤버가 아닌 시스템 관리자·다른 팀 사용자 × 설정 읽기·저장, 가치 읽기·비활성 포함 읽기·추가·수정·순서)이 [api 계약](contracts/api.md)과 일치한다. 채널 검증(다른 팀·비공개·보관·없음), 무효 채널을 둔 채 시간대만 저장, 시간대 오류, 오류 응답의 `id`와 번역 메시지가 기대와 같다.

## 3. 웹앱 (FR-012·016~018·020, SC-006)

```bash
cd webapp && npm run lint && npm run check-types && npm test
```

기대: 관리 화면 상태별 렌더링(불러오는 중·오류·빈 상태·권한 없음·멤버 읽기 전용·무효 채널 안내), 예시 추가 계획(겹치는 이름 건너뜀), 순서 이동 함수, ko·en 메시지 키 일치 테스트가 통과한다.

## 4. 전체 게이트 (SC-007)

```bash
go vet ./server/... ./badgesmodel/...
make check-style
make test
make dist
```

기대: 기준선 대비 새 실패 0, 기존 배지 테스트 모두 통과.

## 5. 로컬 12.2 서버 확인 (SC-001·002·004·005·006)

`make dist`로 만든 번들을 `spec-docs/deploy.md`의 로컬 확인 절차로 로컬 서버에 올린다. 다음을 직접 수행하고 걸린 시간·동작 수·결과를 기록한다.

1. 팀 관리자로 메인 메뉴 "칭찬 관리" → 칭찬 채널·시간대 저장(시간 측정, SC-001). 새로 고침 후 값 유지.
2. 가치 없는 팀에서 "예시 모두 추가"(동작 수 측정, SC-002). 하나 편집, 하나 사용 안 함, 순서 변경.
3. 마우스 없이 키보드만으로 1·2를 다시 수행(SC-004).
4. 라이트(Slate)·다크 테마에서 대비 확인(브라우저 개발자 도구 대비 검사, SC-005).
5. 한국어·영어 로캘로 각각 화면 확인(SC-006).
6. 구성원 계정으로 열어 읽기 전용 확인. 다른 팀 사용자로 주소 직접 입력 시 거부 확인.
7. 칭찬 채널로 저장한 채널을 보관한 뒤 설정 탭의 안내 확인, 시간대만 바꿔 저장.
8. 기존 배지 화면(RHS, 프로필 팝오버, 배지 만들기)이 그대로 동작하는지 확인(SC-007).

## 6. `/칭찬` 확인 (FR-022, SC-008)

임시 브랜치 `spike/hangul-trigger`에서 확인용 등록 빌드를 만들어 로컬 서버에 올린다(research R12).

1. 웹에서 `/칭` 입력 → 자동완성에 `칭찬` 표시 여부.
2. `/칭찬`, `/kudos` 실행 → 플러그인 응답 여부.
3. 모바일 앱이 있으면 같은 확인, 없으면 미검증.
4. 정상 빌드를 다시 올리고 임시 브랜치를 지운다. 기능 브랜치 diff에 확인용 등록이 없는지 `git diff master... -- server/command.go`로 확인한다.

결과와 008이 쓸 명령 이름을 `verification.md`에 적는다.

## 7. UI 검토

- web-design-guidelines로 변경한 웹앱 파일과 함께 쓴 공통 컴포넌트를 검토한다.
- 브라우저 확인(5절)과 자동 테스트(3절) 결과를 따로 기록한다. 확인하지 않은 항목은 통과로 적지 않는다.
