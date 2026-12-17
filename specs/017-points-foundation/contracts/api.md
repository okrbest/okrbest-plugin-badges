# 계약: API

경로 앞부분은 `/plugins/com.okrbest.badges/api/v1`. 모든 요청은 로그인한 사용자다. 오류 본문과 ID는 기존 `writeRecognitionError` 형식을 따른다.

## 1. 칭찬 설정 확장 — `GET/PUT /settings?team_id=`

### GET 응답에 더하는 필드

```json
{
  "points": {
    "enabled": false,
    "monthly_allowance": 100,
    "per_recipient_max": 30,
    "krw_value": null,
    "show_on_card": true
  }
}
```

- 늘 있다. 저장한 적 없는 팀은 위 기본값이다. 팀 멤버면 읽을 수 있다.

### PUT 요청에 더하는 필드(선택)

- `points`를 빼거나 `null`이면 저장된 값을 그대로 둔다.
- 보내면 다섯 필드가 모두 있어야 한다(`krw_value`는 `null` 허용). 범위(data-model)를 어기면 400 `rr.request.invalid`. `per_recipient_max > monthly_allowance`도 400.
- 팀 관리자만 PUT할 수 있다(기존 403). 응답은 GET과 같다.

## 2. 내 포인트 — `GET /points/me?team_id=&cursor=`

권한: 그 팀의 활성 구성원(게스트 제외). 아니면 403 `rr.forbidden`. 언제나 요청한 사람 본인 것만 돌려준다.

포인트가 꺼진 팀:

```json
{"enabled": false}
```

켜진 팀:

```json
{
  "enabled": true,
  "balance": 120,
  "allowance": 100,
  "used": 40,
  "remaining": 60,
  "per_recipient_max": 30,
  "entries": [
    {
      "id": "l1",
      "kind": "recognition",
      "delta": 10,
      "actor_id": "u_minji",
      "recognition_id": "r1",
      "permalink": "/team/pl/p1",
      "created_at": 1765850000000
    }
  ],
  "next_cursor": "MTc2NTg1MDAwMDAwMDpsMQ"
}
```

- `remaining = max(0, allowance - used)`. `used`는 이번 달(팀 시간대 1일 0시부터) 보낸 살아 있는 칭찬의 포인트 합(research R2).
- `entries`: 내 잔액이 바뀐 장부 줄, `(created_at, id)` 내림차순 20개. `kind`는 `recognition`·`recognition_cancel`.
- `permalink`: 그 칭찬이 남아 있고 요청한 사람이 볼 수 있을 때만(010 보기 판정). 공개 칭찬은 카드, 감사 메시지는 받는 사람 사본 DM 링크. 아니면 `null`.
- `cursor`가 있으면 그 뒤 줄만 주고 요약 필드는 같은 값으로 다시 계산한다. 잘못된 커서는 400 `rr.request.invalid`. 마지막이면 `next_cursor`는 `""`.

## 3. 칭찬 상태 — `GET /recognitions/{id}` (009) 확장

- `recipients[]`에 `points`(정수 또는 `null`)를 더한다. 팀이 포인트를 켜고 `show_on_card`가 켜졌고 그 칭찬의 포인트가 0보다 클 때만 값이 있다(research R9). 판정은 요청 시점의 팀 설정이다.
- 패널 목록(`GET /recognitions?tab=`) 항목도 같은 본문이므로 같은 규칙을 따른다.

## 4. 칭찬 보내기 (008) 확장

### 다이얼로그 제출

- 포인트가 켜진 팀에서만 칸 `points`가 있다(contracts/ui.md). 빈 값은 0.
- 오류(그 칸 오류로 돌려줌):
  - 정수가 아니거나 0 미만: `badges.server.rr.send.points_invalid`
  - `points > per_recipient_max`: `badges.server.rr.send.points_over_max` (최대치)
  - `points × 받는 사람 수 > remaining`: `badges.server.rr.send.points_over_allowance` (남은 한도, 필요한 양)
- 다이얼로그를 연 뒤 팀이 포인트를 꺼 `points > 0`이 오면 `badges.server.rr.send.points_disabled`.

### 한 줄 명령

- `+N` 토큰(contracts/ui.md 문법). 포인트가 꺼진 팀에서 토큰이 있으면 `points_disabled`, 두 번 쓰면 `badges.server.rr.send.points_twice`. 나머지 오류는 다이얼로그와 같다.

### 저장

- 검사는 저장 트랜잭션 안에서 다시 한다(동시 요청). 트랜잭션이 한도 초과로 거부하면 `points_over_allowance`를 그때의 남은 한도로 돌려준다.

## 5. 취소·삭제 (009) 확장

`DELETE /recognitions/{id}`, 15분 안 카드 삭제 훅, 게시 실패 되돌림은 응답·권한이 그대로다. 저장소가 같은 트랜잭션에서 환불한다(research R3).

## 6. 바뀌지 않는 것

- `POST`·`DELETE /recognitions/{id}/cosign`, 수정 다이얼로그, 주간·리더·축하 API, 다른 플러그인용 API는 포인트를 받거나 돌려주지 않는다.
