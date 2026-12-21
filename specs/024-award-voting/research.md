# Research: 시상 투표와 보너스 포인트

| # | 결정 | 이유 | 버린 대안 |
|---|---|---|---|
| R1 | 회차에 `selection`, `bonus_points`, `vote_until`을 열 때 복사한다. 투표 마감은 `마감일 + vote_days` 다음 날 0시(팀 시간대)다 | 023 R3과 같이 진행 중인 회차가 설정 변경에 흔들리지 않는다(FR-004) | 프로그램에서 읽기 |
| R2 | 화면 상태 `voting`을 더하고, 결정·위원 DM이 가능한 시각을 `coalesce(vote_until, nominate_until)`로 한 곳(`awardDecidableAt`)에서 계산한다. 저장소의 `lockAwardCycle`도 같은 식을 SQL로 쓴다 | 023 경로(추천 마감 = 결정 가능)를 그대로 두고 투표 회차만 늦춘다(FR-020) | 투표 회차용 별도 상태 열 |
| R3 | 투표 안내는 새 단계 `vote_announced_at`이다. 023 R4의 "먼저 차지하고 보낸다"를 그대로 쓴다. 추천이 0건이면 023의 `CloseEmptyAwardCycle`이 추천 마감 때 끝내므로 투표가 열리지 않는다 | 한 번만 나감(SC-002). 빈 회차 처리를 다시 만들지 않는다 | 실행 기록만 믿기 |
| R4 | 표는 새 표 `rr_award_votes`(PK cycle_id, voter_id)에 UPSERT한다. 투표 기간 확인과 "후보가 이 회차에 추천받음"은 회차 행을 `FOR SHARE`로 잠근 같은 트랜잭션에서 한다(023 `whileNominating`과 같은 방식) | 한 사람 한 표(SC-003), 결정과의 경합 방지 | 앱에서만 확인 |
| R5 | 후보 목록 API를 따로 둔다(`/candidates`). 이름만 돌려준다 | 위원용 `/nominations`는 사유가 있어 넓힐 수 없다(FR-007) | 회차 항목에 후보 넣기(목록 응답이 커짐) |
| R6 | 득표수는 위원 `/nominations`에서 투표가 끝난 뒤에만 `GROUP BY nominee_id`로 센다. 누가 투표했는지 돌려주는 쿼리는 본인 표(`my_vote`) 하나뿐이다 | 비밀 투표(FR-008, SC-004) | 회차에 득표수 저장 |
| R7 | 보너스는 `DecideAwardCycle` 트랜잭션 안에서 수상자 행을 넣은 뒤 `lockPointBalances` → `addPointLine(award_bonus)` → `addAuditLines` 순서로 쓴다. 포인트가 켜져 있는지는 같은 트랜잭션에서 팀 설정을 읽어 정한다 | 확정과 지급이 함께 남거나 함께 없다(FR-014). 잠금 순서 "업무 행 → 잔액 행"(017) | 카드 게시 때 지급(카드 실패와 엮임) |
| R8 | 보너스는 `rr_recognition_recipients.points`에 넣지 않는다. 카드에는 `rr_award_winners.bonus_points`를 `award.bonus_points`로 보낸다 | 칭찬 포인트로 넣으면 15분 취소 환불, 월 사용량, 남용 검토, 019의 보낸 사람 숨김 규칙에 섞인다(FR-015·FR-019) | 칭찬 포인트 재사용 |
| R9 | 장부 참조는 `ref_type = 'award'`, `ref_id = recognition_id`다. 멱등 키가 수상마다 하나라 두 번 확정돼도 한 줄이다 | `recognition_id`는 수상마다 유일하고 확정 때 만든다(023 R8) | 회차 id(수상자 여럿이면 사용자 id로만 구분) |
| R10 | 내역 줄의 이름은 `rr_award_winners` → `rr_award_cycles.name`으로 찾는다(`ref_id`로 조인) | 메모 칸에 이름을 복사하지 않는다 | memo에 이름 저장 |
| R11 | 감사 줄은 새 종류 `award`, 동작 `award_bonus_paid` 하나다. 프로그램 설정 변경은 023과 같이 남기지 않는다 | 감사 기록은 포인트 처리 자료다(023 가정). 돈이 나가는 순간만 남긴다 | 프로그램 저장마다 줄 |
| R12 | 포인트를 끈 팀은 저장 값과 다른 `bonus_points`를 거부하고 같은 값은 통과시킨다 | 화면에 칸이 없어도 끝낸 프로그램의 위원 바꾸기 등 다른 저장이 막히지 않는다 | 끈 팀에서 0으로 지움(켜면 값이 사라짐) |
| R13 | 투표 기간 검사는 `validAwardPeriod`에 투표 일수를 넘긴다. 회차 n의 `마감일 + vote_days`가 회차 n+1 시작보다 앞서야 한다. 새 날짜를 받을 때 기존 회차와의 겹침도 투표 마지막 날로 본다 | 다음 회차가 열릴 때 이전 투표가 끝나 있다(FR-002) | 겹침 허용 |
| R14 | 투표 안내는 추천 마감 다음 날의 첫 9시 작업에서 올린다. 플러그인이 꺼져 투표 기간이 지났으면 올리지 않고 위원 DM 단계로 간다 | 023 R5의 하루 한 번 작업을 쓴다 | 0시 직후 실행 |
