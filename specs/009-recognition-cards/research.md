# Research: 칭찬 카드 상호작용

근거 코드: `server/recognition_send*.go`, `server/sqlstore/recognition_store.go`, `server/store.go`(`GrantBadge`), `server/utils.go`(`canGrantBadge`, `notifyGrant`), `server/suggestions.go`(`filterGrantBadges`), 호스트 `server/channels/app/post.go`·`plugin_api.go`(OKR.BEST 12.2 포크).

## R1. 상태는 저장소가 정본이고 실제 수정만 게시물 글을 고친다

- **Decision**: 카드 게시물에는 칭찬 ID만 두고, 카드가 상태 API를 읽는다. 함께 칭찬은 게시물을 건드리지 않는다. 15분 안 수정만 게시물 `message`를 고친다(설계 접근 방식 3, 사용자 선택).
- **Rationale**: 동참 때 게시물을 고치면 "(수정됨)"이 붙고(반목표) 동시 동참이 게시물 갱신을 겹치게 한다. 실제 수정은 모바일 대체 문구에도 반영해야 한다.
- **Alternatives**: 게시물 `props`에 상태 저장(방식 1), 게시물을 전혀 고치지 않음(방식 2). 설계에서 기각했다.

## R2. 카드 게시물 형식과 대체 문구

- **Decision**: 공개 칭찬 게시물, 감사 메시지의 받는 사람 DM, 보낸 사람 사본의 형식을 `custom_rr_recognition`으로 한다. `props`는 008과 같다(`from_plugin`, `rr_recognition_id`). `message`는 008의 글을 그대로 둔다. 공개 게시물은 지금처럼 보낸 사람 명의다.
- **Rationale**: 웹앱은 `registerPostTypeComponent`로 이 형식을 카드로 그린다. 모바일과 카드를 못 그리는 클라이언트는 `message`를 보여 준다(가정, SC-010에서 확인). 멘션 알림은 `message`의 멘션으로 생긴다.
- **멈춤 조건**: 로컬 12.2에서 `custom_` 형식 게시물의 멘션이 알림을 만들지 않으면 멈추고 알림 방식을 다시 정한다.

## R3. 호스트 기본 수정 막기 — 수정 허용 표

- **사실**: 호스트는 사용자 수정뿐 아니라 플러그인 API `UpdatePost`에도 `MessageWillBeUpdated` 훅을 부른다(`app.UpdatePost` → `runGuardedMessageWillBeUpdated`). 훅 안에서 수정 주체를 구별할 정보가 없다. 고정(pin) 같은 호스트 동작도 같은 훅을 지난다.
- **Decision**: 플러그인은 메모리의 "수정 허용 표"(게시물 ID → 바꿀 `message`)를 둔다. 카드 게시물을 고치기 직전에 표에 넣고 `UpdatePost`가 끝나면 뺀다. 훅은 `custom_rr_recognition` 게시물에 대해 다음만 통과시킨다.
  - `message`·형식·`rr_recognition_id`가 그대로인 수정(고정 등 호스트 동작)
  - `message`가 허용 표의 값과 같은 수정
  - 나머지는 거절하고 거절 이유는 서버 기본 언어로 돌려준다(훅에서는 수정한 사람을 알 수 없다. contracts/command.md와 같다).
- **Rationale**: 플러그인 API 호출과 훅은 같은 서버 프로세스에서 동기로 돈다(`PluginAPI.UpdatePost` → `app.UpdatePost` → 훅). 그래서 메모리 표로 충분하다. 저장소 상태로 기대 글을 다시 만들어 비교하는 방법은 DB 조회와 언어별 렌더링이 훅에 들어와 무겁다.
- **Alternatives**: 게시물 `props`에 수정 토큰 넣기 — 사용자가 같은 `props`를 보낼 수 있어 기각.
- **알려진 한계(T028 리뷰)**: 훅은 `message`·형식·`rr_recognition_id`만 비교한다. 카드의 주인(보낸 사람)이 글을 그대로 두고 다른 `props`(예: `attachments`)를 더하는 수정은 통과한다. 주인만 할 수 있고 글이 바뀌지 않으므로 고치지 않는다. 고정처럼 호스트가 바꾸는 `props`를 빼고 비교하려면 호스트 판마다 목록이 달라 오히려 고정을 막을 위험이 있다.

## R4. 호스트 기본 삭제 — 공개 카드만 취소·"게시물 없음"으로 잇는다

- **사실**: `MessageHasBeenDeleted`는 삭제 뒤 비동기로 불린다. 플러그인이 취소하며 지운 게시물에도 불린다.
- **Decision**:
  - 훅은 `rr_recognition_id`가 있고 칭찬의 `post_id`와 같은 게시물(공개 카드)만 다룬다. 처음 보낸 시각부터 15분 안이면 취소(R7)를 하되 이미 지워진 그 카드는 건너뛴다. 15분이 지났으면 `post_missing_at`을 채운다.
  - 칭찬이 이미 없으면(취소가 먼저 지움) 아무것도 하지 않는다.
  - 다른 연결 게시물(답글, DM, 감사 카드, 보낸 사람 사본)이 지워지면 `rr_recognition_posts`의 그 행만 지운다.
- **Rationale**: 감사 카드와 사본은 봇 게시물이라 보낸 사람이 기본 삭제로 지울 수 없다. 시스템 관리자가 받는 사람 한 명의 DM을 지웠다고 칭찬 전체를 취소하거나 숨기면 지나치다. spec FR-024와 Edge Cases를 이에 맞춰 좁혔다.
- **비용(틀렸을 때)**: 감사 메시지의 사본이 지워져도 칭찬이 남는다. 보낸 사람은 수정·취소 수단을 잃는다(15분 안에만 문제).
- **15분 판정 시점(T028 리뷰로 보강)**: 훅은 뮤텍스를 기다리기 전에 시각을 잡고 그 시각으로 15분을 판정한다. 뮤텍스를 끝내 얻지 못하면 취소는 하지 않고, 공개 카드였을 때만 `post_missing_at`을 채워 숨기며 오류를 남긴다.
- **알려진 한계(T028 리뷰)**: 받는 사람 알림 DM, 함께 칭찬 DM, 배지 구독 알림에는 `rr_recognition_id`가 없어 훅이 보지 못한다. 이들이 기본 삭제되어도 기록 행이 남는다. 그 뒤 취소하면 없는 게시물 삭제가 실패로 기록되고, 함께 칭찬 DM은 다음 동기화가 다시 만든다. 봇 게시물이라 시스템 관리자만 지울 수 있어 고치지 않는다.

## R5. 칭찬별 직렬화 — 클러스터 뮤텍스

- **Decision**: 보내기(저장 직후부터 마지막 게시물까지, T028 리뷰로 보강), 함께 칭찬, 거두기, 수정, 취소, 삭제 훅 처리는 칭찬마다 `cluster.Mutex`(`rr_recognition_<id>`)를 잡고 한다. 저장소 변경은 트랜잭션이고, 게시물·DM 작업은 뮤텍스 안에서 트랜잭션 뒤에 한다.
- **Rationale**: 첫 동참 두 건이 동시에 오면 함께 칭찬 DM이 두 개 생길 수 있다(SC-001 위반). 취소와 동참이 겹치면 지운 칭찬에 DM이 남는다. 호스트가 여러 노드일 수 있으므로 프로세스 뮤텍스로는 부족하다. 008이 쓰는 `cluster.NewMutex`와 같은 방식이다.
- **Alternatives**: DB 행 잠금만 쓰기 — DM 작업이 트랜잭션 밖이라 순서를 보장하지 못해 기각.

## R6. 함께 칭찬 DM 동기화

- **Decision**: 동참이나 거두기를 저장한 뒤 `syncCosignNotices(recognitionID)`를 부른다. 이 함수는 저장소의 지금 동참자 목록을 기준으로 받는 사람마다 기록된 함께 칭찬 DM을 맞춘다. DM이 없고 동참자가 있으면 만들고, 있으면 고치고, 동참자가 없으면 지운다. 문구의 "○○님"은 가장 최근 동참자다.
- **Rationale**: 결과가 순서에 기대지 않는다. 실패한 DM은 다음 동기화가 바로잡는다.
- **비용(틀렸을 때)**: 받는 사람 수만큼 DM 수정 호출이 생긴다(최대 10건).

## R7. 취소 순서

- **Decision**: 뮤텍스 안에서 다음 순서로 한다.
  1. 칭찬 확인: 보낸 사람, 15분, 게시물 있음.
  2. 연결 게시물 목록을 읽는다.
  3. 한 트랜잭션으로 `badge_ownership`의 `recognition_id` 행, 칭찬 행(동참·게시물 행은 CASCADE)을 지운다.
  4. 게시물을 하나씩 지운다. 실패는 기록하고 계속한다.
- **Rationale**: 기록을 먼저 지워야 게시물 삭제가 부르는 삭제 훅(R4)이 아무것도 하지 않는다. 배지 회수와 칭찬 삭제가 함께 성공하거나 함께 실패한다. 게시물 삭제 일부 실패는 FR-014에 따라 남긴다.

## R8. 칭찬에 붙인 배지

- **Decision**:
  - 다이얼로그에 `badge` 칸을 더한다(`select`, `dynamic`, 선택, 하나). 검색 주소는 `filterGrantBadges(sender)`를 이름으로 거르고 20개까지 돌려준다.
  - 제출 때 `canGrantBadge`로 다시 검사한다. "받는 사람에게만"이면서 배지가 있으면 배지 칸 오류다.
  - 칭찬 저장 때 `rr_recognitions.badge_id`를 채운다. 카드 게시·연결이 끝난 뒤 받는 사람마다 새 저장소 메서드로 배지를 준다. 이 메서드는 기존 `GrantBadge`와 같은 중복 규칙을 따르고 `recognition_id`를 채운다. 부여 이유는 비운다.
  - 받는 사람 DM은 보내지 않는다. 새 함수 `notifyRecognitionBadge`가 구독 채널 게시물만 만들고 그 게시물 ID를 돌려준다. 기존 `notifyGrant`는 바꾸지 않는다(FR-027).
  - 부여 실패는 기록하고 칭찬은 유지한다.
- **Rationale**: 기존 부여·알림 경로를 건드리지 않고 칭찬 경로만 더한다. 구독 게시물을 기록해야 취소 때 지울 수 있다.
- **Alternatives**: `notifyGrant`에 인자 추가 — 원본 소유 함수의 동작 위험 때문에 기각.

## R9. 상태 변경 알림 — 플러그인 웹소켓 이벤트

- **Decision**: 이벤트 이름은 `rr_recognition_changed`(웹앱에서는 `custom_com.okrbest.badges_rr_recognition_changed`)이고 데이터는 `{recognition_id}`다. 공개 칭찬은 카드 채널로(`Broadcast.ChannelId`), 감사 메시지는 보낸 사람과 받는 사람마다(`Broadcast.UserId`) 보낸다. 웹앱은 이벤트를 받으면 그 칭찬의 카드만 상태를 다시 읽는다.
- **Rationale**: 데이터에 내용을 싣지 않으므로 권한 검사는 상태 API 한 곳에 모인다(SC-006). 공개 채널 브로드캐스트는 호스트가 채널 멤버에게만 보낸다.

## R10. 수정 다이얼로그

- **Decision**: 카드의 "수정"은 숨은 명령 `/kudos --edit <id>`를 실행한다(008의 `--post`와 같은 방식, 트리거 ID 확보). 서버는 보낸 사람·15분·게시물 있음을 검사한 뒤 콜백 `rr_edit` 다이얼로그를 연다. 칸은 메시지(채움)와 가치(채움, 사용 중 가치와 이미 붙은 가치)다. `state`는 `{recognition_id}`이고, 제출 때 모든 검사를 다시 한다.
- **Rationale**: 호스트 다이얼로그 하나로 웹·데스크톱을 맞추고, 008의 검사 규칙(`checkMessage`, 가치 규칙)을 다시 쓴다.

## R11. 15분 판정

- **Decision**: `now - created_at < 15*60*1000`(서버 밀리초). 상태 API는 보낸 사람에게 `editable_until`(밀리초)을 준다. 웹앱은 그 시각에 버튼을 숨기는 타이머를 둔다. 서버는 모든 요청에서 다시 판정한다.
- **Rationale**: 클라이언트 시계가 틀려도 서버 판정이 정본이다(FR-009).

## R12. 카드 시각 설계

`plan.md`의 "화면 설계" 절에 둔다. OKR.BEST `DESIGN.md`의 토큰과 공식만 쓴다.
