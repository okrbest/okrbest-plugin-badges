# API 계약: 원화 운영 화면(정산)

경로 앞부분은 `/plugins/<플러그인 ID>/api/v1`. 요청 사용자는 `Mattermost-User-Id`. 오류 본문은 기존 형식 `{id, message, status_code, field?}`. 모든 요청에 `team_id`가 필요하다.

## 권한 요약

| 호출 | 구성원 | 리워드 담당자 | 정산 담당자 | 팀 관리자·시스템 관리자 |
|---|---|---|---|---|
| `GET /settlement`, `/settlement/payouts`, `/settlement/payouts.csv` | 403 | 403 | 됨 | 됨 |
| `PUT /settings` | 403 | 403 | 403 | 됨 |
| `GET /points/people/{user_id}`, `POST /points/adjustments`, `GET /audit` | 403 | 403 | 403 | 됨 |
| `GET /settings` | 됨(지금과 같음) | 됨 | 됨 | 됨 |

팀 관리 권한이 없는 게스트, 봇, 비활성 사용자, 다른 팀 사람은 정산 호출에서 모두 403 `rr.forbidden`이다. 정산 담당자로 지정돼 있어도 같다. 팀 관리 권한은 기존 관리 API와 같은 방식으로 판정하고 봇인지 따로 보지 않는다. 떠난 정산 담당자도 같다. 한 사람이 두 역할이면 두 권한을 모두 갖는다.

## `GET /settlement?team_id=&month=`

정산 탭의 첫 화면. 한 시점의 값이다. `month`는 `YYYY-MM`이고 없으면 팀 시간대의 이번 달이다. 포인트가 꺼진 팀에서도 답한다.

응답 200:

```json
{
  "month": "2026-11",
  "first_month": "2026-10",
  "current_month": "2026-12",
  "krw_value": 120,
  "outstanding": {"points": 12340, "krw_amount": 1480800},
  "pending": {
    "requested": {"count": 2, "points": 80, "krw_amount": 9600},
    "approved": {"count": 3, "points": 120, "krw_amount": 14400}
  },
  "paid": {"count": 4, "points": 160, "krw_amount": 8000, "unknown_count": 1, "none_count": 1},
  "items": [
    {
      "id": "…",
      "fulfilled_date": "2026-11-28",
      "user": {"id": "…", "username": "minsu", "display_name": "김민수", "org_unit_name": "개발팀"},
      "reward_name": "커피 쿠폰",
      "price": 40,
      "krw_status": "recorded",
      "krw_value": 100,
      "krw_amount": 4000
    }
  ],
  "next_cursor": ""
}
```

- 맨 위 `krw_value`는 지금 1P 원화 가치다. 비어 있으면 null이고 `outstanding`·`pending`의 `krw_amount`도 null이다.
- `paid.krw_amount`는 `recorded` 줄만 더한 값이다. 그런 줄이 없으면 null이다.
- `first_month`는 지급 완료가 한 번도 없으면 null이다.
- 줄의 `krw_status`는 `recorded`·`none`·`unknown`이다. `recorded`가 아니면 `krw_value`와 `krw_amount`는 null이다.
- `fulfilled_date`는 팀 시간대의 날짜다.
- 이름을 읽지 못한 사람은 `username`과 `display_name`이 빈 문자열이다. `org_unit_name`은 없으면 null이다.
- 줄은 최근 지급부터 50개다. 이메일, 처리한 사람, 사람별 잔액, 메모는 응답에 없다.

## `GET /settlement/payouts?team_id=&month=&cursor=`

더 보기. `month`와 `cursor`가 필요하다. 응답 200 `{"items": […], "next_cursor": "…"}`. 줄 모양은 위와 같다.

## `GET /settlement/payouts.csv?team_id=&month=`

`month`가 필요하다. 응답 200:

- `Content-Type: text/csv; charset=utf-8`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`
- `Content-Disposition: attachment; filename="rewards-payouts-<팀 이름>-<YYYY-MM>.csv"`. 팀 이름은 주소에 쓰는 이름(영문·숫자·하이픈)이다.
- 본문은 UTF-8 BOM으로 시작하고 줄 끝은 CRLF다. 머리글 한 줄과 그 달의 지급 완료 줄 전체가 최근 지급부터 있다.

| 순서 | 열 | 값 |
|---|---|---|
| 1 | 지급일 | 팀 시간대 `YYYY-MM-DD` |
| 2 | 이름 | 표시 이름. 읽지 못하면 빈칸 |
| 3 | 아이디 | 사용자 이름. 읽지 못하면 사용자 ID |
| 4 | 이메일 | 읽지 못하면 빈칸 |
| 5 | 부서 | 없으면 빈칸 |
| 6 | 항목 | 신청 때 저장한 이름 |
| 7 | 포인트 | 정수 |
| 8 | 1P 원화 가치 | 정수. `none`·`unknown`이면 빈칸 |
| 9 | 원화 금액 | 정수. `none`·`unknown`이면 빈칸 |
| 10 | 처리한 사람 | 표시 이름. 읽지 못하면 사용자 ID |

글자 칸이 `=`, `+`, `-`, `@`, 탭, CR, LF로 시작하면 앞에 `'`를 붙인다. 머리글은 요청한 사람의 언어다([messages.md](messages.md)).

## 오류

| 오류 | 상태 | 비고 |
|---|---|---|
| `rr.request.invalid` | 400 | `team_id`·`month`·`cursor`가 없거나 형식이 틀림 |
| `rr.forbidden` | 403 | 위 권한 표 |
| `rr.settlement.empty` | 404 | CSV만. 그 달에 지급 완료가 없음 |
| `rr.internal` | 500 | 사람 정보를 읽지 못했을 때도 같다. 이메일이 빠진 파일을 주지 않는다 |

## 기존 API 변경

- `GET /settings`, `PUT /settings` 응답: 모두에게 `can_view_settlement`(참·거짓)를, 팀 관리자에게만 `settlement_managers`(`[{id, username, display_name, active}]`)를 더한다.
- `PUT /settings` 요청: `settlement_managers`(사용자 ID 목록, 20명까지)를 더한다. 빼면 저장 값을 유지하고, 빈 목록이면 모두 뺀다. 틀리면 400 `rr.settings.settlement_managers_invalid`, `field: settlement_managers`.
- `GET /points/me`: 포인트가 꺼진 팀에서 잔액이 0이 아니거나 장부 줄이 있으면 기존 `{"enabled": false, "open_redemptions": n}`에 `balance`, `entries`, `next_cursor`를 더한다. 줄 모양과 커서는 켜진 팀과 같다. 한도·교환 관련 필드는 없다. 그 밖에는 지금과 같다.
- `GET /audit`: `redemption_fulfilled` 줄의 `detail`에 `won_per_point`가 있을 수 있고, 새 동작 `settlement_manager_added`·`settlement_manager_removed`가 나온다.
- 교환 신청·처리 API의 요청과 응답, `/papi/v1`, 분석은 바뀌지 않는다.
