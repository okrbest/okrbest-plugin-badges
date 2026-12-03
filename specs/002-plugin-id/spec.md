# Feature Specification: 플러그인 ID 변경(com.okrbest.badges)

**Feature Branch**: `002-plugin-id`

**Created**: 2026-12-03

**Status**: Draft

**Input**: User description: "로드맵 0-2 플러그인 ID 변경(com.mattermost.badges → com.okrbest.badges). 입력: spec-docs/recognition/HANDOFF.md 0-2 행, 03-roadmap.md 0-2, 승인된 짧은 설계 docs/superpowers/specs/2026-12-03-plugin-id-design.md. KV→SQL 이전 검증은 0-4로 이월(사용자 결정)."

## 배경

이 저장소는 원본 badges 플러그인의 포크이고, OKR.BEST의 칭찬·시상·리워드 기능(`spec-docs/recognition/`)을 이 위에 만든다.
핵심 결정(`spec-docs/recognition/README.md`)에 따라 플러그인을 OKR.BEST 플러그인으로 구분하는 ID `com.okrbest.badges`를 쓴다.
운영 중인 설치가 없으므로 예전 ID로 저장한 데이터는 옮기지 않는다.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 관리자가 새 ID의 플러그인을 설치하고 쓴다 (Priority: P1)

OKR.BEST 서버 관리자가 빌드한 배포판을 서버에 올리면 플러그인이 `com.okrbest.badges`로 등록되고 활성화된다.
구성원은 지금과 같이 배지 목록을 보고, 슬래시 명령으로 배지를 만들고 부여한다.

**Why this priority**: 이후 모든 로드맵 단계가 새 ID 위에서 진행된다. 설치와 기본 기능이 새 ID로 동작하지 않으면 다른 작업을 시작할 수 없다.

**Independent Test**: 배포판을 만들어 파일 이름과 들어 있는 플러그인 ID를 확인하고, 서버에 설치해 활성화한 뒤 배지 화면을 연다.

**Acceptance Scenarios**:

1. **Given** 변경한 저장소, **When** 배포판을 빌드한다, **Then** 배포판 파일 이름이 `com.okrbest.badges-<판>.tar.gz`이고 안의 플러그인 ID가 `com.okrbest.badges`이다.
2. **Given** 새 배포판, **When** 관리자가 서버에 설치하고 활성화한다, **Then** 플러그인이 `com.okrbest.badges`로 표시되고 오류 없이 켜진다.
3. **Given** 활성화한 플러그인, **When** 구성원이 배지 화면을 열거나 슬래시 명령을 쓴다, **Then** 웹앱이 새 ID의 경로로 서버를 호출하고 기능이 정상 동작한다.

---

### User Story 2 - 다른 플러그인이 공개 모델로 배지 API를 부른다 (Priority: P2)

다른 플러그인 개발자는 공개 모델(`badgesmodel`)의 경로 상수로 배지 보장(ensure)과 부여(grant) API를 부른다. 상수가 새 ID의 경로를 가리킨다.

**Why this priority**: `badgesmodel`은 다른 플러그인과 함께 쓰는 공개 계약이다. 상수가 예전 ID에 머물면 연동 호출이 실패한다.

**Independent Test**: 공개 모델의 경로 상수 값을 확인하고, 그 경로로 만든 API 주소가 새 ID를 쓰는지 확인한다.

**Acceptance Scenarios**:

1. **Given** 변경한 공개 모델, **When** 다른 플러그인이 경로 상수로 ensure·grant 주소를 만든다, **Then** 주소가 `/com.okrbest.badges/papi/v1/...`이다.

---

### User Story 3 - 개발자가 문서에서 새 ID를 본다 (Priority: P3)

개발자와 다음 작업자가 README와 spec-docs의 경로 예시를 보고 새 ID로 연동한다. 로드맵은 이번에 정한 범위 조정을 반영한다.

**Why this priority**: 코드가 바뀌어도 문서가 예전 ID를 안내하면 연동 실수가 생긴다. 기능 동작에는 영향이 없어 마지막 순위다.

**Independent Test**: 지정한 문서에서 예전 ID를 검색해 결과가 없는지, 로드맵의 0-2·0-4 완료 기준이 결정과 맞는지 확인한다.

**Acceptance Scenarios**:

1. **Given** 변경한 문서, **When** `README.md`, `README_en.md`, `spec-docs/ARCHITECTURE.md`, `spec-docs/plan.md`에서 예전 ID를 찾는다, **Then** 결과가 없다.
2. **Given** 변경한 로드맵, **When** 0-2와 0-4 완료 기준을 읽는다, **Then** KV→SQL 이전 검증이 0-4의 완료 기준에 있고 0-2에는 없다.

### Edge Cases

- 같은 서버에 원본 플러그인이나 예전 ID로 빌드한 이 포크가 설치되어 있으면 `/badges` 명령과 `badges` 봇이 겹친다. 예전 ID의 포크 빌드와는 데이터 테이블도 함께 쓴다. 원본 플러그인은 KV에 저장하므로 그 데이터는 새 ID로 옮겨 오지 않는다. 이 경우 예전 플러그인을 끄고 지운 뒤 새 플러그인을 설치하도록 안내한다(코드 리뷰 반영, 2026-12-03).
- 새 ID의 플러그인은 예전 ID로 저장한 KV 데이터를 읽지 못한다. 처음 활성화할 때 KV→SQL 이전은 옮길 데이터 없이 끝나야 하고, 활성화를 막지 않아야 한다.
- 예전 ID를 쓰는 외부 연동이 있으면 호출이 실패한다. OKR.BEST 서버와 형제 플러그인 저장소에서는 참조를 찾지 못했다(2026-12-03 확인).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 플러그인 매니페스트의 ID MUST `com.okrbest.badges`이다.
- **FR-002**: 공개 모델의 플러그인 경로 상수 MUST `/com.okrbest.badges`이다.
- **FR-003**: 매니페스트에서 생성하는 서버·웹앱 파일 MUST 생성 명령으로 다시 만들어 새 ID를 담는다. 손으로 고치지 않는다.
- **FR-004**: 웹앱의 API 경로, 액션 이름, 스토어 키, 아이콘 경로 MUST 매니페스트 ID에서 파생되어 새 ID를 쓴다.
- **FR-005**: `plugin.json`, `badgesmodel/`, `server/`, `webapp/src/`, `README.md`, `README_en.md`, `spec-docs/ARCHITECTURE.md`, `spec-docs/plan.md`에 `com.mattermost.badges`가 MUST 남지 않는다.
- **FR-006**: 배포판 빌드 MUST `com.okrbest.badges-<판>.tar.gz`를 만든다.
- **FR-007**: `spec-docs/recognition/03-roadmap.md`의 0-2 완료 기준에서 KV→SQL 이전 검증을 빼고 0-4 완료 기준으로 MUST 옮긴다. `HANDOFF.md`와 충돌하지 않아야 한다.
- **FR-008**: 플러그인 이름, 봇, 판 번호, 데이터 테이블 이름, Go 모듈 경로는 MUST 바뀌지 않는다.

### Key Entities

- **플러그인 ID**: 서버가 플러그인을 구분하는 값. 설치 경로, API 경로, KV 저장 범위, 웹앱 스토어 키의 기준이 된다.
- **공개 경로 상수**: 다른 플러그인이 배지 API 주소를 만들 때 쓰는 공개 모델의 값. 호환성 계약이다.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: FR-005에 적은 범위에서 예전 ID 검색 결과가 0건이다.
- **SC-002**: 깨끗한 상태에서 배포판을 빌드하면 `com.okrbest.badges-<판>.tar.gz` 1개가 생기고, 안의 매니페스트 ID가 `com.okrbest.badges`이다.
- **SC-003**: 새 배포판을 서버에 설치하면 오류 없이 활성화되고, 배지 목록 화면과 배지 부여 흐름이 1회 이상 정상 완료된다. 검증할 서버가 없으면 미검증으로 기록한다.
- **SC-004**: 워크플로 구성 검사가 변경 전과 같이 통과한다.
- **SC-005**: 로드맵에서 KV→SQL 이전 검증이 0-4에만 있다.

## Assumptions

- 운영 중인 설치가 없다(`HANDOFF.md` 0-2). 예전 ID의 데이터 이전과 하위 호환은 하지 않는다.
- KV→SQL 이전 코드의 테스트 데이터 검증은 0-4(검증 환경)에서 한다(사용자 결정, 2026-12-03).
- Go 모듈 경로는 원본 동기화 충돌을 줄이려고 바꾸지 않는다.
- 판 번호(0.2.2)는 원본 동기화와 맞추려고 바꾸지 않는다.
- 외부에 공개된 배포판이나 외부 연동은 없다.
