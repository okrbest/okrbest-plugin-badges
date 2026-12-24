# Contract: 기본 배지 세트 API

기준 경로 `/plugins/com.okrbest.badges/api/v1`. 오류 본문은 기존 칭찬 API와 같다(`{id, message, status_code}`).

권한: 팀 관리 권한이 있는 사람(팀 관리자, 시스템 관리자). 그 밖은 403 `rr.forbidden`. `team_id`가 없거나 틀리면 400 `rr.request.invalid`.

배지는 서버 전체가 함께 쓴다. `team_id`는 누가 부르는지 확인하는 데만 쓴다.

## GET /badges/starter?team_id=

세트의 배지와 지금 있는지를 준다. 이름과 설명은 부른 사람의 언어다.

```json
{
  "badges": [
    {"key": "helper", "emoji": "handshake", "name": "든든한 동료", "description": "막힐 때 먼저 손을 내밀었어요", "exists": false}
  ],
  "existing": 0
}
```

- `badges`는 늘 일곱 개이고 순서가 정해져 있다.
- `exists`: 세트의 종류 아래에 그 배지가 있는지. 이름을 한국어·영어 어느 쪽으로 만들었든 같은 배지로 본다. 이름을 바꾼 배지는 그림으로, 그림도 바꾼 배지는 종류 아래 남은 자리로 맞춘다. 그래서 고친 배지를 다시 만들지 않고 종류 아래 배지가 일곱 개를 넘지 않는다. 여러 노드에서 동시에 더해도 한 번만 만든다(클러스터 잠금).
- `existing`: 있는 배지의 수.

## POST /badges/starter?team_id=

없는 배지를 만든다. 본문은 없다. 응답은 GET과 같고 `created`가 더 있다.

```json
{"badges": [...], "existing": 7, "created": 7}
```

- 세트의 종류가 없으면 만든다: 플러그인 봇이 만든 종류이고 누구나 그 배지를 줄 수 있다.
- 이름과 설명은 부른 사람의 언어로 적는다.
- 이미 있는 배지는 그대로 둔다(이름·설명·그림을 고쳤어도). `created`는 이번에 만든 수다.
- 여러 번 불러도 배지는 일곱 개를 넘지 않는다.
