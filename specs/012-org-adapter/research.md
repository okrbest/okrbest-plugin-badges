# Research: 조직 어댑터

## R1. 코어 조직 표 읽기

- **결정**: 플러그인 저장소(`sqlstore`)의 같은 DB 연결로 코어 표를 SELECT만 한다. 표와 열은 okrbest 마이그레이션 `000150`·`000152`·`000153` 기준이다. 따옴표 없이 만들었으므로 이름은 소문자다.
  - `orgunits(id, teamid, name, type, parentid, active)`
  - `positiondefinitions(id, teamid, name, rank, active, kind)`
  - `userorgprofiles(teamid, userid, primarypositionid, primaryorgunitid, primarydutyid, effectiveto)`
- **표나 열이 없을 때**: PostgreSQL 오류 `42P01`(표 없음)과 `42703`(열 없음)이면 `ErrOrgUnavailable`로 바꾼다. 호출 쪽은 이를 "조직 정보 없음"으로 처리한다. 그 밖의 오류는 오류로 돌려준다. 그래도 보내기 경로에서는 로그만 남긴다(FR-012).
- **이유**: 02-design 7절의 결정이다. 플러그인은 `GetMasterDB`로 호스트 DB에 붙는다.
- **버린 방안**:
  - 호스트 REST API: 플러그인이 사용자 토큰 없이 부를 수 없다.
  - 조직 데이터 복사: 동기화 문제가 생긴다.
  - `to_regclass`로 미리 확인: 질의마다 한 번 더 읽어야 하고, 열 없음은 잡지 못한다.

## R2. 조직 기능 플래그

- **사실**: 코어의 `FeatureFlags.EnableOrgRoleManagement`(기본 true)는 플러그인이 쓰는 원본 `server/public` v0.6.0 모델에 없다. 그래서 `p.API.GetConfig()`로는 읽을 수 없다.
  - 웹앱은 호스트 클라이언트 설정의 `FeatureFlagEnableOrgRoleManagement`(문자열 `"true"`/`"false"`)로 읽을 수 있다(okrbest `server/config/client.go`).
- **결정**:
  - **웹앱:** 클라이언트 설정 값이 `"false"`면 "우리 부서" 탭과 리더 직책 칸을 숨긴다.
  - **서버:** 플러그인 프로세스가 물려받는 환경 변수 `MM_FEATUREFLAGS_ENABLEORGROLEMANAGEMENT`가 거짓 값이면 조직 정보 없음으로 본다. 코어 표가 없어도 같다.
- **한계**: 플래그를 `config.json`에서만 끈 서버에서 서버는 남은 조직 정보로 관계를 기록하고 `GET /org/me`에 부서를 돌려줄 수 있다. 웹앱이 탭과 칸을 숨기므로 화면에는 드러나지 않는다. spec Assumptions에 적었다.
- **버린 방안**: 포크 `server/public`로 의존성 교체. 의존성 변경 범위가 커서 이 기능에 맞지 않는다.

## R3. 유효한 프로필과 비활성 항목

- `effectiveto`가 0이 아니고 지금 시각보다 작으면 프로필이 없는 것으로 본다.
- 부서·직급·직책은 `active`가 거짓이면 비어 있는 것으로 본다. 직급·직책 ID가 다른 팀의 정의를 가리켜도 비어 있는 것으로 본다(팀 범위로만 조회한다).
- 직책은 `kind = 'duty'`, 직급은 `kind = 'position'`인 정의만 쓴다. `kind` 열이 없으면(000153 이전) 조직 정보 없음이다.

## R4. 부서 범위와 관계 분류

- **부서 범위**: 부서가 `type = 'division'`이면 그 부서와 모든 하위 부서, 아니면 그 부서 하나다. 하위 탐색은 팀의 활성 부서 전체를 한 번 읽어 메모리에서 한다. 방문 집합을 두어 순환이 있어도 끝난다.
- **리더**: 직책이 팀의 리더 직책에 들어 있고 주 소속 부서가 있는 사람이다. 리더의 범위는 위 부서 범위다.
- **분류 순서**(spec FR-009):
  1. 보낸 사람이 리더이고 받는 사람 부서가 보낸 사람 범위 안이며, 받는 사람이 리더이면서 보낸 사람 부서가 받는 사람 범위 안인 경우가 아니면 `down`. 대칭으로 `up`.
  2. 팀의 활성 직급 중 서로 다른 `rank` 값이 둘 이상이고 두 사람 모두 활성 직급이 있으면 `rank` 비교. 작은 쪽이 상위다. 받는 사람이 상위면 `up`, 보낸 사람이 상위면 `down`, 같으면 `peer`.
  3. 그 밖은 `unknown`.
- **같은 부서**: 두 부서 ID가 같고 비어 있지 않으면 참, 다르고 둘 다 있으면 거짓, 하나라도 없으면 NULL.

## R5. 보내기 경로의 읽기 수

`storeRecognition`이 저장 직전에 조직 스냅숏을 만든다. 읽기는 최대 네 번이다.
1. 보낸 사람과 받는 사람의 프로필(`userid = ANY`)
2. 팀의 활성 부서
3. 팀의 활성 직급·직책 정의
4. 팀의 리더 직책

조직 정보 없음이면 1에서 멈춘다. 실패하면 로그를 남기고 모든 받는 사람을 `unknown`·부서 NULL로 저장한다.
- 버린 방안: 받는 사람마다 따로 읽기. 받는 사람 10명이면 읽기가 열 배가 된다.

## R6. 기록 위치와 "우리 부서" 조건

- 받는 사람 행에 `relation`, `same_unit`, `sender_unit_id`, `recipient_unit_id`를 둔다(02-design 7절). 보낸 사람 부서는 받는 사람마다 같지만 02-design이 정한 위치를 따른다.
- 목록 조건은 `EXISTS (받는 사람 행 중 sender_unit_id = ANY(범위) OR recipient_unit_id = ANY(범위))`이고 공개 칭찬만이다. 나머지 숨김 규칙과 커서는 010 그대로다.
- 색인은 `(recipient_unit_id)`와 `(sender_unit_id)` 두 개다. 부분 색인 조건은 `IS NOT NULL`이다.
- 범위는 요청 때 보는 사람의 지금 소속으로 계산한다. 커서는 그대로 쓴다. 다음 묶음에서 범위가 바뀌어도 커서 순서는 유지된다(spec 엣지 케이스).

## R7. 저장소 테스트의 코어 표

- 테스트 DB에는 코어 표가 없다. `org_store_test.go`의 도우미가 R1의 열만 가진 표를 만들고 각 테스트 끝에 지운다.
- 표 없음(`ErrOrgUnavailable`) 경로는 표를 만들지 않은 상태로 시험한다. 열 없음은 `kind` 없는 `positiondefinitions`로 시험한다.
- 다른 저장소 테스트와 같은 DB를 쓰므로 표 이름 충돌을 피하려 테스트마다 만들고 지운다(병렬 실행 없음, 기존 도우미와 같은 순차 방식).

## R8. 패널 머리 줄 폭

- 010 탭 알약: 13/600, 좌우 10, 사이 4. 기존 스크린샷(1280 폭, 기본 RHS)에서 탭 네 개가 245px, 칭찬하기가 92px이다.
- "우리 부서"(약 70px)를 더하면 탭만 약 320px + 사이 16 = 약 336px이고, 머리 패딩을 더하면 368px다. 버튼과 함께는 넘친다. 그래서 버튼을 아래쪽으로 옮긴다(사용자 결정, 2026-12-11).
- 영어 문구나 좁은 RHS에서는 010처럼 탭 목록만 가로 스크롤한다. 브라우저에서 잘림 여부를 확인한다(quickstart 5).

## R9. 리더 직책 설정 API

- 기존 `PUT /settings`에 `leader_duty_ids`(선택)를 더한다. 빠지면 저장된 값을 유지한다. 이전 웹앱과의 호환을 위해서다.
- 저장 검사: 각 ID가 그 팀의 활성 직책이어야 한다. 중복은 하나로 친다. 조직 정보가 없으면 빈 목록만 받는다. 어긋나면 400 `rr.leader_duty.invalid`(필드 `leader_duty_ids`).
- 저장은 `rr_team_settings` 저장과 한 트랜잭션에서 팀의 리더 직책 행을 바꾼다.
- 응답:
  - `leader_duty_ids`: 지금 활성인 것만
  - `org.available`
  - `org.duties`: 팀의 활성 직책 `{id, name}`, 이름순

  구성원도 같은 응답을 받는다. 직책 이름은 팀 구성원이 코어 화면에서도 보는 정보다.

## R10. 탭 표시 판정

- 새 `GET /org/me?team_id=`는 `{available, unit: {id, name, type} | null}`을 준다. 팀 활성 멤버만 부를 수 있다.
- 웹앱은 다음 경우에만 탭을 보인다.
  - 패널을 열 때와 팀을 바꿀 때 부르고, `available && unit`일 때
  - 그리고 클라이언트 설정 플래그가 `"false"`가 아닐 때
- 선택된 탭이 `department`인데 숨겨지면 "전체"로 바꾼다.
- 목록 API는 범위가 비면(소속 없음, 조직 정보 없음) `department` 탭에 빈 목록을 돌려준다(FR-017).
