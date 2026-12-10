# Contract: 화면 값

모든 색은 테마 변수다. 길이는 DESIGN 3.1 단계다. 근거는 [research.md](../research.md) R6·R7에 있다.

## 배지 화면 (`webapp/src/styles/okrbest_overrides.scss`)

| 선택 대상(원본 클래스) | 값 |
|---|---|
| `.AllBadges`, `.UserBadges`, `.BadgeDetails` | 패딩 16 |
| 위 화면의 `> div > b`(제목) | block, 15/22, 700, 아래 여백 12 |
| `.AllBadgesRow`, `.UserBadgesRow` | flex, 가운데 정렬, gap 12, 패딩 8 12, 아래 여백 8, 테두리 1px 0.12, 모서리 6. 글 묶음은 남은 폭을 채우고 줄어들 수 있으며, 띄어쓰기 없는 긴 낱말도 칸 안에서 줄을 바꿈(`overflow-wrap: anywhere`) |
| `.UserRow` | 패딩 8 12, 아래 여백 8, 테두리 1px 0.12, 모서리 6 |
| 행의 `.badge-icon`, `.user-badge-icon`(누를 수 있는 이미지 링크) | inline-flex, 패딩 4(이미지 32 → 타깃 40), 모서리 8, 손가락 커서. 호버 배경 0.08을 80ms linear로 바꾸고, 움직임 줄이기 때는 전환하지 않음 |
| `.BadgeDetails .badge-icon` | inline-flex, 패딩 0(누를 수 없음) |
| `.BadgeDetails .badge-info` | flex, gap 12, 패딩 0, 아래 여백 16 |
| `.badge-name`, `.user-badge-name`, `.badge-user-username` | 15/22, 700 |
| `.badge-description`, `.user-badge-description` | 13/20. 안의 `p`는 여백 0 |
| `.badge-type`, `.granted-by`, `.created-by`, `.user-badge-type`, `.user-badge-granted-by`, `.user-badge-granted-at`, `.badge-user-granted-by`, `.badge-user-granted-at`, `.badge-user-reason` | 12/16, 400, 기울임 없음, 색 0.72 |
| `.user-badge-set-status`, `.user-badge-remove`, `.badge-user-remove` | 13/20, 600, 위 여백 4 |
| 행 안의 `a` | 손가락 커서 |
| `.user-badge-set-status a` | `--link-color` |
| `.user-badge-remove a`, `.badge-user-remove a` | `--error-text` |
| `.badge-user-username a` | `--link-color` |

## 팝오버 배지 목록

| 선택 대상 | 값 |
|---|---|
| `#badgePlugin > div > b`(제목) | block, 12/16, 600 |
| `#showMoreButton` | 24×24, 모서리 8, 왼쪽 여백 8, 배경 `--center-channel-bg`, 글리프 16(`// icon`), 색 0.64. 호버 배경 0.08, 색 0.8. 배경과 색을 함께 80ms linear로 바꾸고, 움직임 줄이기 때 없음 |
| `#grantBadgeButton` | inline-flex, 가운데 정렬, gap 4, 위 여백 4, 패딩 0, 13/18, 600, 색 `--button-bg` |
| `#grantBadgeButton .fa-plus-circle` | 오른쪽 여백 0, 글리프 14(`// icon`) |
| 두 버튼 `:focus-visible` | 2px `--button-bg` 외곽선, 간격 2 |

## 칭찬 관리

| 선택 대상 | 값 |
|---|---|
| 채널 고르기 목록(떠 있는 목록) | 테두리 없음, 중형 마감 `0 0 0 1px rgba(var(--center-channel-color-rgb), 0.13), 0 8px 24px rgba(0, 0, 0, 0.12)`, 배경 `--center-channel-bg` |
| 목록 행 | 15/22 |

## 바뀌지 않는 것

- 칭찬 카드와 칭찬 패널은 쓰임새 표시(`// icon`, `// pill`, `// grid-exception`)만 더한다. 계산되는 값은 그대로다.
