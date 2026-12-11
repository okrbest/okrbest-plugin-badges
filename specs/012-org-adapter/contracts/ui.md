# Contract: 화면

모든 색은 테마 변수다. 길이는 `DESIGN.md` 3.1 단계를 따르고, 스타일은 `spec-docs/design.md` 규칙 검사를 통과한다.

## 칭찬 패널

| 요소 | 값 |
|---|---|
| 탭 순서 | 전체, 우리 부서(보일 때만), 받은 칭찬, 보낸 칭찬, 배지 |
| "우리 부서" 표시 조건 | 클라이언트 설정 `FeatureFlagEnableOrgRoleManagement`가 `"false"`가 아니고, `GET /org/me`가 `available`이며 `unit`이 있음. 판정 전에는 숨김. 단 이미 고른 탭이 "우리 부서"면(패널을 다시 열거나 팀을 옮길 때) 판정까지 탭을 두고 목록만 기다린다 |
| 숨겨질 때 | 판정이 "없음"으로 나오면 선택된 탭이 "우리 부서"였을 때 "전체"로 바꾼다 |
| 머리 줄 | 탭 목록만. 패딩 12 16, 아래 1px 0.12. 탭 목록은 넘치면 가로 스크롤 |
| 아래쪽 칸 | 모든 탭에서 보임. 패딩 12 16, 위 1px 0.12, 배경 `--center-channel-bg`, `flex: none` |
| 칭찬하기 | 폭 100%, 높이 32, r8, 13/600, `--button-bg`·`--button-color`, 별 16 + 간격 4, 호버 배경 `rgba(var(--button-bg-rgb), 0.88)` 80ms, 포커스 2px `--button-bg` 외곽선 간격 2. 누르면 010과 같이 `/kudos`를 실행 |
| "우리 부서" 빈 화면 | 010 빈 화면 공식. 제목 "우리 부서의 칭찬이 아직 없어요", 설명 "부서 동료의 좋은 일을 칭찬해 보세요.", 칭찬하기 버튼 |
| 나머지 | 항목, 더 보기, 오류, 다시 시도는 010 그대로 |

문구 키(ko / en):

| 키 | ko | en |
|---|---|---|
| `rr.panel.tab_department` | 우리 부서 | My team |
| `rr.panel.empty_department_title` | 우리 부서의 칭찬이 아직 없어요 | No recognition in your team yet |
| `rr.panel.empty_department_body` | 부서 동료의 좋은 일을 칭찬해 보세요. | Recognize a teammate for something they did well. |

## 칭찬 관리 설정 탭: 리더 직책

| 요소 | 값 |
|---|---|
| 위치 | 표준 시간대 칸 다음, 저장 버튼 위 |
| 라벨·설명 | 기존 설정 칸 공식. 라벨 "리더 직책", 설명 "이 직책을 가진 사람을 자기 부서의 리더로 봐요. 칭찬의 상향·하향 구분에 쓰여요." |
| 관리자 | `fieldset`(라벨이 `legend`) 안 체크박스 목록. 행 높이 28, 13/20, 체크박스와 글 간격 8. 목록 최대 높이 240, 넘치면 세로 스크롤 |
| 구성원 | 고른 직책 이름을 쉼표로 이어 13/20 글로. 없으면 "지정한 직책이 없어요" |
| 조직 정보 없음·직책 없음 | 칸 대신 보조색 13/20 한 줄 "조직 정보에 직책이 없어요. OKR.BEST 조직 관리에서 직책을 만들면 여기서 고를 수 있어요." |
| 저장 | 기존 저장 버튼이 세 칸을 함께 저장. 오류 `rr.leader_duty.invalid`는 칸 아래 오류 글 |

문구 키(ko / en):

| 키 | ko | en |
|---|---|---|
| `rr.settings.leader.label` | 리더 직책 | Leader roles |
| `rr.settings.leader.help` | 이 직책을 가진 사람을 자기 부서의 리더로 봐요. 칭찬의 상향·하향 구분에 쓰여요. | People with these roles lead their own department. Used to tell upward and downward recognition apart. |
| `rr.settings.leader.none` | 지정한 직책이 없어요 | No roles chosen |
| `rr.settings.leader.unavailable` | 조직 정보에 직책이 없어요. OKR.BEST 조직 관리에서 직책을 만들면 여기서 고를 수 있어요. | Your organization has no roles yet. Add roles in OKR.BEST organization settings to choose them here. |

서버 오류(ko / en): `rr.leader_duty.invalid` — "고를 수 없는 직책이 있어요. 목록을 새로 고친 뒤 다시 고르세요." / "Some roles can no longer be chosen. Reload the list and choose again."
