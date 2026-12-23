# API 계약: 관리자 분석

기준 경로는 `/plugins/com.okrbest.badges/api/v1`이다. 오류 본문은 기존 형식(`id`, `message`, `status_code`)이다.

## GET /analytics/summary

| 질의 | 뜻 |
|---|---|
| `team_id` | 필수 |
| `days` | `7`, `30`, `90` 가운데 하나. `from`·`to`가 없으면 기본 30 |
| `from`, `to` | `YYYY-MM-DD`(팀 시간대). 둘을 함께 준다. `days`와 함께 주면 거부 |
| `org_unit_id` | 선택. 그 부서와 아래 조직으로 좁힌다 |

권한: 그 팀의 팀 관리자와 시스템 관리자(`adminAccess`).

### 200

```json
{
  "range": {"from": "2026-11-24", "to": "2026-12-23", "days": 30,
            "previous_from": "2026-10-25", "previous_to": "2026-11-23"},
  "org_available": true,
  "units": [{"id": "u1", "name": "개발본부", "parent_id": ""}],
  "unit": {"id": "u1", "name": "개발본부"},
  "members": 42,
  "too_few": false,
  "current": {
    "recognitions": 120, "participants": 30, "recipients": 25,
    "relations": {"up": 10, "down": 20, "peer": 60, "unknown": 40},
    "units": {"same": 70, "cross": 20, "unknown": 40}
  },
  "previous": {"recognitions": 90, "participants": 22, "recipients": 20,
               "relations": {"up": 5, "down": 20, "peer": 40, "unknown": 30},
               "units": {"same": 50, "cross": 15, "unknown": 30}},
  "values": [{"id": "v1", "name": "협업", "count": 40}],
  "no_value": 30,
  "flows": [{"from": {"kind": "unit", "name": "개발팀"}, "to": {"kind": "small", "name": ""}, "count": 12}],
  "idle_units": [{"name": "영업팀", "members": 5}],
  "weeks": [{"start": "2026-11-24", "count": 20}]
}
```

- `units`는 부서 고르기용 목록이다(이름순). `org_available`이 false면 비어 있다.
- `unit`은 고른 부서다. 고르지 않았으면 null이다.
- `too_few`가 true면 `current`, `previous`, `values`, `no_value`, `flows`, `idle_units`, `weeks`가 없다(null 또는 생략).
- `org_available`이 false면 `relations`, `units`(짝 수), `flows`, `idle_units`가 없다.
- `flows`의 `kind`는 `unit`(이름 있음), `small`(소규모 부서), `gone`(없어진 부서)이다. 많은 순서로 10개까지다. 소규모 부서를 모두 합쳐 구성원이 3명 미만이면 `small`이 낀 줄을 뺀다. 이름이 같은 부서는 "상위 부서 / 이름"으로 준다(`idle_units`도 같다).
- `idle_units`는 구성원 수 많은 순서, 같은 수는 이름순이다.
- `weeks`의 `start`는 그 주의 첫날이다(첫 주는 기간 시작일).
- 사람 ID와 이름, 칭찬 내용, 포인트는 없다.

### 오류

| 경우 | 상태 | id |
|---|---|---|
| `team_id` 형식이 틀림 | 400 | `rr.request.invalid` |
| 팀 관리자가 아님 | 403 | `rr.forbidden` |
| `days`가 7·30·90이 아님, 날짜 형식이 틀림, 한쪽만 줌, `days`와 함께 줌, 시작이 끝보다 늦음, 끝이 오늘 뒤, 366일 초과 | 400 | `rr.analytics.range_invalid` |
| `org_unit_id`가 그 팀의 부서가 아님, 조직 정보가 없는데 줌 | 400 | `rr.analytics.unit_invalid` |

## 로그

분석 실패 로그에는 팀 ID와 오류만 쓴다. 사람과 수치의 짝을 쓰지 않는다(FR-024).
