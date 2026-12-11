# Research: 리더 독려

명세의 Clarifications와 설계 문서(`docs/superpowers/specs/2026-12-11-leader-nudge-design.md`, 로컬 전용)에서 정한 사항을 기술 결정으로 옮긴다. 남은 NEEDS CLARIFICATION은 없다.

## R1. 격주 일정

- **Decision:** 일정 `EvenWeeks{Schedule}`를 더한다. 안쪽 일정이 때가 됐고 회차 기준 시각의 ISO 주 번호가 짝수일 때만 때다. 리더 독려 일정은 `WhenEnabled{EvenWeeks{Weekly{Monday, 10, 0, SameDay: true}}, LeaderNudgeEnabled}`이다.
- **Rationale:** 014 `Weekly{SameDay}`(그날 안 기한)와 `WhenEnabled`(꺼진 팀은 완료로 남기지 않음)를 그대로 쓴다. 회차 키는 ISO 주(`2026-W50`)라서 짝수 주만 실행되면 회차마다 한 번이 보장된다.
- **Alternatives considered:** 기준일로부터 14일 단위 계산(기준일을 저장해야 하고 시간대 변경에 약함), 마지막 발송 시각을 저장해 14일 뒤 판정(실행 기록과 중복). ISO 53주 해의 3주 간격은 받아들인다(명세 Edge Cases).

## R2. 하루 상한 예외

- **Decision:** `ClaimNotification`의 입력 `NotificationClaim`에 `Uncapped bool`(이 알림은 상한 판정을 건너뜀)과 `UncountedKinds []string`(하루 건수에서 뺄 종류)을 더한다. 관문은 서버 목록 `uncappedNotificationKinds`(`leader_nudge`)로 두 값을 채운다. 하루 건수 쿼리는 `kind <> ALL(UncountedKinds)`로 예외 종류를 뺀다.
- **Rationale:** 기록 표 스키마를 바꾸지 않는다. 사람 단위 잠금·중복 검사·결과 기록은 그대로라 예외 종류도 회차마다 한 번이다. 예외 목록이 서버 코드 한곳에 있어 다른 종류가 실수로 예외를 쓰지 않는다(설계 반목표).
- **Alternatives considered:** `rr_notification_log`에 `counts_toward_cap` 열 추가(마이그레이션과 기존 행 채우기 필요), 관문을 건너뛰는 별도 발송 경로(개인 끄기·중복 방지를 다시 짜야 함), 상한을 3으로 올림(사용자가 고르지 않음).

## R3. 팀 설정 저장

- **Decision:** 마이그레이션 `000008_leader_nudge`로 `rr_team_settings`에 `leader_nudge_enabled boolean NOT NULL DEFAULT true`를 더한다. Go에서는 014 `WeeklySettings`에 `LeaderNudgeEnabled`를 더한다(기본 `true`).
- **Rationale:** 014가 만든 "읽을 때 늘 채움, `Weekly`가 nil인 저장은 이 열들을 건드리지 않음" 규칙을 그대로 쓴다. 설정 PUT의 "빼면 유지"도 같은 경로로 처리된다. 정기 참여 장치의 팀 설정이 한 구조체에 모인다.
- **Alternatives considered:** 별도 구조체와 저장 경로(같은 nil 규칙을 한 번 더 구현), 별도 표(행 하나짜리 설정을 나눌 이유 없음).

## R4. 팀원 목록과 합류 시각

- **Decision:** 저장소 조회 `NudgeMembers(teamID)`를 더한다. 코어 표 `teammembers`·`users`·`bots`를 SELECT해 그 팀의 활성 멤버 중 게스트·봇·비활성 사용자가 아닌 사람의 `user_id`, `username`, `joined_at`(`teammembers.createat`, 없으면 0)을 돌려준다.
- **Rationale:** 팀원 수천 명을 API로 한 명씩 읽지 않고 한 번에 읽는다. 코어 표는 읽기만 한다(constitution, 012 선례). 리더 본인의 대상 확인은 관문이 다시 한다.
- **Alternatives considered:** `GetUsersInTeam` 페이지 반복(합류 시각이 없고 호출이 많음).

## R5. 받은 사람 집합

- **Decision:** 014 `WeeklySummaryRecipients(teamID, from, to)`를 `from = now - 30×24h`, `to = now`로 다시 쓴다.
- **Rationale:** 공개 칭찬과 비공개 감사 메시지를 모두 세고, 카드 게시물이 지워진 공개 칭찬은 뺀다. 명세 FR-002의 "받음"과 같다. 실제 DB 테스트가 이미 있다.
- **Alternatives considered:** 새 쿼리(같은 조건을 다시 씀).

## R6. 리더별 목록 계산

- **Decision:** 일 `leader_nudge`가 팀마다 다음 순서로 계산한다.
  1. `NudgeMembers`로 팀원을 읽는다.
  2. `readOrgSnapshot(teamID, 팀원 ID)`로 조직 정보를 읽는다. nil이면(조직 기능 꺼짐·조직 표 없음) 끝낸다.
  3. `WeeklySummaryRecipients`로 30일 받은 사람 집합을 읽는다.
  4. 리더(리더 직책을 주 직책으로 갖고 부서가 있는 팀원)마다 범위 부서 집합을 한 번 만들고, 범위 안 팀원 중 리더 본인이 아니고 받은 사람 집합에 없는 사람을 고른다.
  5. 부서 이름, 사용자 이름 순으로 정렬한다. 비어 있으면 건너뛰고, 아니면 리더마다 `sendPeriodicNotification`을 부른다. DM 본문은 `Build`에서 리더 언어로 만든다.
- **Rationale:** 읽기는 리더 수와 상관없이 팀마다 네다섯 번이다(조직 정보 네 번 포함). 범위 집합을 리더마다 한 번 만들어 팀원 수 × 리더 수 비교를 집합 조회로 줄인다.
- **Alternatives considered:** 리더마다 조회(사용자가 고르지 않음, 설계 접근 2).

## R7. 실패와 재시도

- **Decision:** 014 개인 요약처럼 리더마다 오류를 모아 일이 오류 하나를 돌려준다. 다음 사이클은 관문의 `NotificationDecided`로 이미 판정한 리더를 건너뛴다. 오류 문자열에는 실패한 리더 수와 처음 몇 명의 ID만 넣는다(014 리뷰 Minor 4의 교훈).
- **Rationale:** 명세 FR-008. 실패한 리더만 그날 안에 다시 시도한다.

## R8. 문구와 언어

- **Decision:** DM은 관문이 주는 리더의 번역 함수로 만든다. 키는 `badges.server.rr.nudge.*`(서버 ko·en)다. 이름은 `@username`, 부서는 조직 단위 이름이다. 20명을 넘으면 "외 N명" 줄을 붙인다. 설정 창 칸 문구는 `rr.notify.leader_nudge.*`, 설정 탭 문구는 `rr.settings.nudge.*`(웹앱 ko·en)다.
- **Rationale:** 원칙 VIII. 기존 DM·014 요약과 같은 이름 표기다.

## R9. 설정 탭

- **Decision:** 설정 탭에 "리더 독려" fieldset을 개인 주간 요약 아래에 더한다. 체크박스 하나와 도움말이다. 조직 정보를 쓸 수 없거나(`org.available=false`) 리더 직책이 비어 있으면 "리더 직책을 정해야 리더 독려가 가요" 안내를 보인다(저장은 막지 않음). 구성원 보기에는 켜짐·꺼짐 한 줄이다.
- **Rationale:** 014 `weekly_fields.tsx`의 체크박스 칸 공식을 그대로 쓴다. 안내 조건은 폼에서 고른 리더 직책을 따른다(014 "채널 없음" 안내와 같은 판단).
