# 인수인계: 칭찬·시상·리워드 구현

승인된 [설계](02-design.md)를 [로드맵](03-roadmap.md) 순서대로 구현해서 서비스 개시까지 진행한다.
0단계(기반 정리)는 마쳤다. 0-6의 운영 서버 업로드만 이후 기능을 마친 뒤 사용자가 한다. 1단계(칭찬 핵심) 진행 기록은 [4절](#4-1단계-진행-상황)에 있다. 지금은 로드맵 2단계를 진행 중이며, 진행 상황과 다음 작업은 [4-2절](#4-2-2단계-진행-상황)에 있다.

## 1. 작업 환경

| 항목 | 내용 |
|---|---|
| 기준 브랜치 | `master`. 작업 브랜치는 최신 `master`에서 만든다 |
| Node | 24.13.1. 저장소 루트에서 `nvm use`(`.nvmrc`) |
| 웹앱 의존성 | `cd webapp && npm ci --ignore-scripts --legacy-peer-deps` |
| Go | `go.mod` 기준 1.26.10. 로컬 Go가 더 낮으면 `GOTOOLCHAIN=auto`로 필요한 판을 자동으로 받는다 |
| 웹앱 도구 | TypeScript 5.6, Babel 7, eslint 8(`@mattermost/eslint-plugin`), jest 30(jsdom), webpack 5. 호스트가 주는 React 19·react-intl 7·redux 5·react-redux 9는 개발용으로만 설치하고 번들에 넣지 않는다 |
| 데이터베이스 | PostgreSQL만 지원한다. 저장소 계층 검증에는 Docker의 PostgreSQL을 쓴다 |
| 워크플로 도구 | specify CLI 1.4.5와 Superpowers. `node .specify/scripts/check-agent-setup.mjs`의 결과에 `missing`이 없어야 한다 |

## 2. 먼저 읽을 문서

1. [AGENTS.md](../../AGENTS.md) 또는 [CLAUDE.md](../../CLAUDE.md): 요청 분류와 단계별 스킬
2. [운영 문서](../workflow.md): 브랜치·선형 반영·품질 게이트·UI 작업 규칙
3. [constitution](../../.specify/memory/constitution.md): 원칙 I~IX
4. [구현 규율](../../.specify/implementation-discipline.md): 영역별 검증 명령과 현재 기준선
   - 운영 서버에 올리거나 새 버전을 만들 때: [운영 배포 절차](../deploy.md)
5. [README](README.md) → [02-design.md](02-design.md) → [03-roadmap.md](03-roadmap.md). **[결정]**은 제품 담당자가 정한 사항이고, **[제안]**은 검토 중 바뀔 수 있는 기본값이다
6. UI 작업 전: OKR.BEST `DESIGN.md`([okrbest/okrbest](https://github.com/okrbest/okrbest))

## 3. 0단계 작업

| ID | 작업 | 완료 기준 |
|---|---|---|
| 0-2 | 플러그인 ID를 `com.mattermost.badges`에서 `com.okrbest.badges`로 바꾼다. 바꿀 곳은 `plugin.json`의 `id`, `badgesmodel/constants.go`의 `PluginPath`, `README.md`·`README_en.md`의 경로 예시, `spec-docs/ARCHITECTURE.md`·`spec-docs/plan.md`의 설명이다. 바꾼 뒤 `make apply`로 `server/manifest.go`를 다시 만든다. `webapp/src/manifest.ts`는 `plugin.json`을 직접 가져오므로 고치지 않는다. 운영 중인 설치가 없으므로 데이터 이전은 하지 않는다 | `plugin.json`, `badgesmodel/`, `server/`, `webapp/src/`, README에 `com.mattermost.badges`가 남지 않는다. `make dist`가 `com.okrbest.badges-<판>.tar.gz`를 만든다 |
| 0-3 | **2026-12-04 완료.** `specs/003-dependency-upgrade/`. `min_server_version` 12.2.0, server/public v0.6.0, 웹앱을 starter-template 수준(mattermost-redux 11.9, React 19, jest 30, TypeScript 5.6, eslint 8)으로 올렸다. 로컬 12.2 서버에서 갱신 전후 화면을 비교했다. 그 과정에서 이미 있던 결함 2건(배지 유형 저장 실패, 팝오버 key 경고)을 고쳤다 | 새로 받은 저장소에서 `make dist`와 웹앱 lint·타입 검사·테스트·빌드가 통과한다 |
| 0-4 | **2026-12-04 완료.** `specs/004-verification-env/`. CI(`.github/workflows/ci.yml`)가 pull request와 `master` 푸시마다 `go vet`, `make check-style`(golangci-lint v2.15.0 포함), PostgreSQL 15에 붙인 `make test`, `make dist`를 실행한다. 저장소 테스트는 CI에서 건너뛰지 않는다(`BADGES_TEST_REQUIRE_DB=true`) | CI에서 저장소 계층 테스트·웹앱 테스트·lint가 실행된다. KV→SQL 이전 코드를 테스트 데이터로 검증한다(0-2에서 이월). 측정한 기준선을 구현 규율의 기준선 표에 기록한다. 결과: 유형·배지·부여·구독·시스템 값 대표 테스트와 KV 이전 테스트 3개, lint 0건, 기준선은 `.specify/implementation-discipline.md`. 로컬 실행 방법도 같은 문서의 검증 수단 표에 있다 |
| 0-5 | **2026-12-04 완료.** `specs/005-server-i18n/`. 서버 문구를 `server/i18n/`(go-i18n v2.7.0, `en.json`·`ko.json`)으로 옮겼다. 명령 응답·다이얼로그·DM은 그 사용자의 언어, 채널 공지·명령 등록·봇 프로필은 서버 기본 언어, 비었거나 지원하지 않으면 영어. 알려진 오류만 번역해 보이고 나머지는 로그 + "알 수 없는 오류" 문구. 웹앱 `user_row.tsx`의 `unknown`도 옮겼다 | 한국어 로캘에서 플러그인의 모든 화면·메시지에 영어 문자열이 남지 않는다. 예외: `plugin.json` 이름·설명과 시스템 콘솔 설정 문구(번역 경로 없음). 서버 기본 언어를 바꾸면 명령 설명·봇 프로필은 플러그인을 다시 활성화해야 바뀐다. 검증·수동 확인 결과는 `specs/005-server-i18n/verification.md` |
| 0-6 | **2026-12-04 배포 경로 완료, 운영 업로드 대기.** `specs/006-deploy-path/`. `vX.Y.Z` 태그를 푸시하면 `.github/workflows/release.yml`이 PR과 같은 품질 게이트(`ci.yml` 재사용)를 통과한 번들과 SHA-256 파일을 GitHub 릴리스에 붙인다. 태그·버전 불일치, `master`에 없는 커밋, 이미 있는 릴리스는 거부한다. 첫 릴리스 `v0.3.0`을 로컬 12.2 서버에 설치·되돌리기까지 확인했다. 운영 서버 업로드는 사용자 결정으로 이후 기능을 마친 뒤 그 시점의 최신 릴리스로 하고, 버전·활성 여부를 `specs/006-deploy-path/verification.md`에 남긴다 | 버전 태그로 만든 GitHub 릴리스 파일을 [운영 배포 절차](../deploy.md)대로 운영 서버에 설치하고 활성화할 수 있다(먼저 로컬 12.2 서버에서 같은 파일로 확인). 별도 스테이징 서버는 없다 |

순서: 0-2를 가장 먼저 한다. 0-4의 웹앱 테스트 환경은 새 의존성 위에 만들어야 하므로 0-3 다음에 한다. 0-5와 0-6은 0-2 이후 언제든 할 수 있다.

후속 과제(0-4에서 발견, 2026-12-04): `server/sqlstore/kv_migration.go`의 `MigrateFromKV`는 행 삽입이 실패하면 로그만 남기고 계속하도록 짜여 있지만, PostgreSQL에서는 실패한 문장이 트랜잭션 전체를 중단시킨다. 그래서 행 하나가 실패하면 이전 전체가 오류로 끝나고 플러그인을 켤 때마다 다시 시도한다. 0-4에서 재현을 확인했다(`specs/004-verification-env/verification.md` Phase 4). 운영 중인 설치와 옮길 KV 데이터가 없어 지금 영향은 없다. **2026-12-07 수정.** 1단계 시작 전에 국소 버그 수정으로 다뤘다. 이제 행마다 SAVEPOINT 안에서 넣고, 거부된 행은 그 지점으로 되돌린 뒤 경고를 남기고 건너뛴다. SAVEPOINT 자체가 실패하면 이전 전체를 멈춘다. 회귀 테스트는 `TestMigrateFromKVSkipsRejectedRow`이다. 128자를 넘는 배지 이름으로 수정 전 실패(22001 → 25P02)와 수정 후 통과를 확인했다.

## 4. 1단계 진행 상황

1단계는 사용자가 정한 순서(2026-12-07)대로 기능 네 개로 나눠 진행한다.

| 기능 | 내용 | 상태 |
|---|---|---|
| 007 칭찬 기반 | 팀 관리자용 웹 관리 화면(메인 메뉴 "칭찬 관리", 경로 `/<팀 이름>/com.okrbest.badges/admin`). 설정 탭: 조직 칭찬 채널(비우면 보낸 채널), 표준 시간대(기본 `Asia/Seoul`). 회사 가치 탭: 추가·수정·사용 안 함·순서 변경, 예시 5개 한 번에 추가, 팀마다 사용 중 20개·전체 100개 한도. 구성원은 읽기만 한다. 설정 없이도 동작한다(A안). 스키마 `000002_recognition_foundation`. `/칭찬` 한글 트리거 확인 | **2026-12-07 구현·검증 완료, master 반영.** `specs/007-recognition-foundation/` |
| 008 칭찬 보내기 | 다이얼로그(호스트 기본 대화상자), `/칭찬`·`/kudos` 명령(다이얼로그형·한 줄형), 메시지 작업 메뉴 "칭찬하기", 프로필 팝오버 버튼, 공개 칭찬(보낸 사람 명의 게시물, 비멤버에게만 봇 DM)과 감사 메시지(받는 사람 DM만), 원본 스레드 답글. 스키마 `000003_recognitions` | **2026-12-10 구현·검증 완료, master 반영(PR #11).** `specs/008-recognition-send/` |
| 009 카드 상호작용 | 칭찬 카드(`custom_rr_recognition` 게시물, 웹 카드·모바일 글 대체), 함께 칭찬(받는 사람마다 봇 DM 1개를 고쳐 씀), 보낸 사람의 15분 내 수정(`/kudos --edit` 다이얼로그)·취소, 공개 칭찬에 배지 붙이기(기존 부여 권한, 부여 DM 없이 구독 알림), 감사 메시지 카드와 보낸 사람 사본, 카드 기본 수정 거절·기본 삭제 처리. 스키마 `000004_recognition_cards` | **2026-12-10 구현·검증 완료, master 반영(PR #12).** `specs/009-recognition-cards/` |
| 010 칭찬 패널 | 웹 오른쪽 패널 "칭찬"(앱바 아이콘·채널 헤더 버튼): 전체·받은 칭찬·보낸 칭찬·배지 탭. 항목은 009 카드의 패널 모양에 채널(또는 "감사 메시지")과 보낸 시각을 더하고 함께 칭찬만 둔다. 20개씩 커서로 이어 읽기, 빈 화면·오류 안내, 열린 항목의 변경 알림 반영. 기존 배지 화면은 "배지" 탭으로 옮김. 009 보기 판정을 고쳐 공개 채널 비멤버도 그 칭찬을 보고 함께 칭찬한다. 새 API `GET /recognitions?team_id&tab&cursor`. 스키마 변경 없음 | **2026-12-10 구현·검증 완료, master 반영(PR #13).** `specs/010-recognition-panel/` |
| 011 디자인 정렬(1단계 뒤 추가) | OKR.BEST 디자인 시스템을 칭찬 화면에 반영하고, 원본 배지 화면은 덮어쓰기 층(`styles/okrbest_overrides.scss`)으로 맞춤. 스타일 규칙 검사(`npx jest src/styles`). 설계 참조는 `spec-docs/design.md` | **2026-12-10 구현·검증 완료, master 반영(PR #14).** `specs/011-design-alignment/` |

007에서 008로 넘기는 사항:

- **`/칭찬` 확인 결과:** 로컬 12.2 서버가 한글 트리거 `칭찬` 등록을 받아들였다. 웹에서 `/칭` 자동완성에 `칭찬`이 나오고 `/칭찬`·`/kudos` 둘 다 응답했다. 그래서 008은 `/칭찬`과 `/kudos`를 함께 등록한다. 모바일 앱은 확인하지 못했으므로 008의 확인 항목으로 넘긴다. 기록: `specs/007-recognition-foundation/verification.md`의 T020 절.
- **칭찬을 올릴 채널:** 008은 설정의 조직 칭찬 채널을 읽는다. 저장된 채널이 보관·비공개·다른 팀·삭제 상태일 수 있으므로 서버의 채널 유효성 판정(`describeRecognitionChannel`)을 그대로 쓴다.
- **회사 가치:** 칭찬에는 사용 중인 가치만 고를 수 있게 한다. 사용 안 함으로 바꾼 가치는 지우지 않으므로, 이미 붙은 칭찬의 가치 표시는 유지된다.
- **로컬 서버 환경 문제:** 이 로컬 DB에는 `pg_catalog.korean` 텍스트 검색 구성이 없어 호스트의 채널 자동완성 API가 500을 돌려준다. 007 화면은 처음 받은 목록을 걸러 보여 주는 방식으로 피했다. 채널을 검색하는 다른 화면도 같은 문제를 겪을 수 있다.
- **호스트 화면 통합:** `registerNeedsTeamRoute`로 띄운 화면은 `grid-area: center`를 직접 지정해야 가운데에 놓이고, 채널 화면을 대신 차지하므로 돌아가는 링크가 필요하다. 호스트 `.btn`은 자체 포커스 링(`a11y--focused`)을 쓰며 플러그인의 외곽선은 덮인다.

008에서 009·010으로 넘기는 사항:

- **칭찬 게시물:** 공개 칭찬은 보낸 사람 명의의 일반 게시물이고 `from_plugin`·`rr_recognition_id` 속성을 단다. 009의 칭찬 카드는 이 속성으로 게시물을 찾는다. 원본 스레드 답글도 같은 속성을 단다.
- **저장 순서와 고아 행:** 칭찬을 저장한 뒤 게시물을 만들고 `SetRecognitionPost`로 연결한다. 게시·연결이 실패하면 칭찬과 게시물을 되돌린다. 그 사이 서버가 멈추면 `post_id`가 없는 공개 칭찬이 남을 수 있으므로 009·010은 `post_id` 없는 공개 칭찬을 보여 주지 않아야 한다.
- **수정·취소:** 008은 게시물을 일반 게시물 동작으로 고치거나 지우는 것을 막지 않는다. 15분 내 수정·취소와 게시물·저장소 동기화는 009에서 정한다.
- **스레드 답글 알림:** 원본과 다른 채널에 칭찬이 올라가면 원본 스레드에 멘션 없는 답글이 달린다. 축소 스레드에서 원본 작성자는 그 스레드를 팔로우하므로 안 읽은 답글 1이 생긴다(멘션 0). 같은 채널·DM·그룹·쓸 수 없는 채널에서는 답글을 달지 않는다. 기록: `specs/008-recognition-send/verification.md`의 T021·T022 절.
- **호스트 12.2 메뉴 위치:** 플러그인 메시지 메뉴 항목은 점 세 개 메뉴가 아니라 "메시지 작업" 메뉴에 나온다.
- **미검증:** 모바일 앱(`/칭찬` 자동완성, 다이얼로그 받는 사람 칸, 한 줄 명령), 게스트 시나리오(로컬 서버에 게스트 라이선스 없음), 사람 손으로 잰 SC-001 시간.

009에서 010으로 넘기는 사항:

- **상태 API와 카드 재사용:** `GET /plugins/com.okrbest.badges/api/v1/recognitions/{id}`가 보는 사람 기준의 카드 상태(보낸 사람·받는 사람·메시지·가치·배지·동참 수·`viewer`)를 준다. 볼 수 없는 경우는 모두 404다. 웹앱 `components/recognition_card/`의 `CardView`·`CosignButton`은 상태만 받아 그리므로 패널에서도 쓸 수 있다. 변경 알림은 웹소켓 이벤트 `rr_recognition_changed`(`recognition_id`만, 공개는 채널, 감사 메시지는 보낸 사람·받는 사람에게)이고 웹앱은 칭찬별 갱신 카운터(`getRecognitionRefresh`)로 받는다.
- **보여 줄 칭찬:** `recognitionVisible` 규칙을 따른다. `post_id`가 없는 공개 칭찬과, 카드가 15분 뒤 기본 삭제되어 `post_missing_at`이 채워진 칭찬은 숨긴다. 취소한 칭찬은 행이 없다.
- **칭찬별 직렬화:** 보내기·동참·거두기·수정·취소·삭제 훅은 칭찬마다 클러스터 뮤텍스 `rr_recognition_<id>`를 잡는다. 패널에서 같은 칭찬을 바꾸는 동작을 더하면 같은 뮤텍스를 써야 한다.
- **원본 동기화 위험:** `badge_ownership`에 `recognition_id` 열(`000004`)을 더했다. 원본 Badges가 같은 표를 바꾸면 동기화 때 충돌할 수 있다. 칭찬 취소는 이 열로 그 칭찬이 준 배지만 회수한다.
- **알려진 한계:** 받는 사람 알림 DM·함께 칭찬 DM·배지 구독 알림에는 `rr_recognition_id`가 없어 삭제 훅이 보지 못한다. 카드 주인이 글을 그대로 두고 다른 `props`를 더하는 기본 수정은 막지 않는다. 기록: `specs/009-recognition-cards/research.md` R3·R4, `verification.md` T028 절.
- **미검증:** 모바일 앱의 카드 글 표시, 어두운 테마 대비, 게스트 시나리오(로컬 서버에 게스트 라이선스 없음).

010을 마친 뒤 남기는 사항(1단계 마무리):

- **1단계 기능 네 개 완료:** 007~010을 마쳤다. 1단계 완료 기준(사내 파일럿 2주, 메시지 메뉴에서 보내는 시간 중앙값 10초 이하)은 파일럿 운영으로 확인한다. 운영 업로드는 아직 하지 않았다(0-6).
- **원본 동기화 위험:** `webapp/src/index.tsx`의 배지 RHS 등록을 `components/recognition_panel/register.tsx` 호출 한 줄로 바꿨다. 원본이 `index.tsx`의 RHS·앱바·채널 헤더 등록을 바꾸면 동기화 때 그 호출과 충돌하므로 `register.tsx`에 옮겨 반영한다. 배지 화면(`components/rhs/`)과 팝오버(`components/user_popover/`)는 고치지 않았다.
- **이벤트 범위(알려진 한계):** `rr_recognition_changed`는 공개 칭찬이면 그 채널 멤버에게만 간다. 채널에 들어가지 않은 사람의 "전체" 탭 항목은 함께 칭찬 수·수정·취소가 패널을 다시 열거나 탭을 바꿀 때 반영된다(US5 AC4). 010에서 취소와 "게시물 없음" 처리 뒤에도 이벤트를 보내도록 넓혔다.
- **팀 전환:** 호스트는 팀이 바뀌면 오른쪽 패널을 닫는다(`webapp/channels/src/components/sidebar_right/sidebar_right.tsx`). 다시 열면 그 팀의 칭찬이 보인다. 열어 둔 채 유지하려면 호스트를 바꿔야 한다.
- **하지 않은 것:** 프로필 팝오버의 칭찬 수, "우리 부서" 탭(2단계 조직 어댑터 뒤), 패널에서 수정·취소, 검색·걸러 보기, 모바일 패널.
- **미룬 작은 개선:** 항목마다 읽는 설정·배지·채널 정보의 캐시(첫 묶음은 200개에서 322~360ms라 지금은 필요 없음), 함께 칭찬을 누른 뒤 도착한 404 갱신을 놓칠 수 있음, 목록 API의 커서를 두 번 해석함.
- **로컬 시험 흔적:** 로컬 DB의 플러그인 칭찬 표에 지운 시험 팀을 가리키는 행이 남아 있다. 삭제 API가 없어 그대로 두었다.
- **미검증:** 게스트 시나리오(로컬 서버에 게스트 라이선스 없음), 어두운 테마 대비, 모바일 앱. 기록: `specs/010-recognition-panel/verification.md` T025·T026 절.

## 4-2. 2단계 진행 상황

2단계는 사용자가 정한 순서(2026-12-11)대로 기능 다섯 개로 나눠 진행한다.

| 기능 | 내용 | 상태 |
|---|---|---|
| 012 조직 어댑터 | 코어 조직 표(`orgunits`, `positiondefinitions`, `userorgprofiles`)를 읽기만 한다. 칭찬을 보낼 때 받는 사람마다 관계(상향·하향·수평·알 수 없음)·같은 부서 여부·양쪽 부서를 남긴다. 리더 규칙이 먼저이고, 직급 순서 값이 둘 이상이면 직급 규칙을 쓴다. 칭찬 패널 "우리 부서" 탭은 칭찬 당시 부서 기준이며 본부는 하위 부서를 포함한다. 칭찬하기 버튼은 패널 아래쪽 전체 폭으로 옮겼다. 칭찬 관리 설정에 리더 직책(체크박스) 칸을 더했다. 새 API `GET /org/me`, 설정 `leader_duty_ids`. 스키마 `000005_org_adapter` | **2026-12-11 완료, `master` 반영(PR #15).** `specs/012-org-adapter/` |
| 013 알림 기반 | 정기 알림 DM이 모두 지나는 발송 관문(대상 확인, 개인 끄기, 같은 회차 중복 방지, 모든 팀 합산 하루 2건 상한, 결과 기록), 5분마다 한 서버에서 도는 정기 실행기(팀 시간대로 회차 판정), 호스트 설정 창의 "칭찬" 칸(종류마다 받기·받지 않기). 정기 알림 DM 끝에 끄는 곳 안내 한 줄. 기존 사건 알림은 그대로다. 실제 알림 종류는 없다. 스키마 `000006_notifications` | **2026-12-11 완료, `master` 반영(PR #16).** `specs/013-notification-foundation/` |
| 014 주간 감사 타임 | 팀이 정한 요일·시각(기본 금 15:00~18:00, 팀 시간대)에 칭찬 채널로 시작 안내, 시작 2시간 뒤 중간 참여 수(마감 전일 때만), 마감 때 이번 주 요약(공개 칭찬 수·참여자 수·많이 나온 가치 3개)을 봇이 서버 언어로 올린다. 월요일 9시에 지난주 칭찬을 받은 사람에게만 개인 주간 요약 DM(받은 수·가치·최근 5건, 013 관문 경유, 설정 창에서 끄기). 칭찬 관리 설정 탭에 감사 타임·개인 요약 칸, 설정 API `thanks_time`·`weekly_summary`(빼면 저장 값 유지). 스키마 `000007_weekly_thanks` | **2026-12-11 완료, `master` 반영(PR #17).** `specs/014-weekly-thanks/` |
| 015 리더 독려 | 격주 월요일(ISO 짝수 주) 10:00 팀 시각에 리더마다 범위 안 팀원 중 지난 30일 동안 칭찬(공개·비공개)을 못 받은 사람 목록 DM. 부서 이름, 합류 30일 미만은 "합류 N일", 20명까지 보이고 "외 N명". 목록이 빈 리더는 보내지 않는다. 013 관문을 거치되 하루 상한에서 빠지고 다른 종류의 하루 건수에도 들지 않는다. 칭찬 관리 설정 탭 "리더 독려" 켜기(기본 켜짐), 설정 API `leader_nudge`(빼면 저장 값 유지), 설정 창 "리더 독려" 칸. 스키마 `000008_leader_nudge` | **2026-12-13 구현·검증 완료, PR 반영 대기.** `specs/015-leader-nudge/` |
| 016 축하 | 축하 정보 입력·CSV 등록, 생일·입사기념일 카드 | 다음 |

012에서 013 이후로 넘기는 사항:

- **조직 정보 읽기:** `readOrgSnapshot(teamID, userIDs)`가 프로필·부서·직급·리더 직책을 한 번에 읽는다. 조직 표가 없거나(42P01·42703) 환경 변수 `MM_FEATUREFLAGS_ENABLEORGROLEMANAGEMENT`가 거짓이면 `nil`이다. 웹앱은 클라이언트 설정 `FeatureFlagEnableOrgRoleManagement !== 'false'`로 판단한다. 015 리더 독려는 `leads`·`scope`(본부는 하위 부서 전체)를 그대로 쓸 수 있다.
- **관계 기록:** `rr_recognition_recipients`의 `relation`·`same_unit`·`sender_unit_id`·`recipient_unit_id`는 보낸 순간의 값이고 다시 계산하지 않는다. 012 이전 칭찬은 `unknown`·NULL이다. 수평 지표(5단계)의 원천 데이터다.
- **리더 직책:** `rr_leader_duties(team_id, duty_id)`. 비활성·삭제된 직책은 프로필 조인에서 빠지므로 리더로 보지 않는다. 설정 PUT에서 `leader_duty_ids`를 빼면 저장된 값을 그대로 둔다.
- **호스트 동작:** 팀을 바꾸면 호스트가 오른쪽 패널을 닫고, 헤더·앱바로 열면 늘 "전체"에서 시작한다.
- **로컬 시험 흔적:** 지운 시험 팀의 코어 조직 행(부서·직급·프로필)과 플러그인 행이 로컬 DB에 남아 있다. 코어에 조직 데이터 삭제 API가 없어 그대로 두었다.
- **미룬 작은 개선:** 조직 읽기의 일시 오류에도 설정 GET·PUT이 500이 됨, 42703 판정 때 경고 로그 없음, 직책 거부 뒤 목록 새로 읽기 없음, 거의 쓰이지 않는 부분 인덱스 둘, 숨긴 탭 스크롤바, 직책 이름 나열에 `Intl.ListFormat` 미사용. 기록: `specs/012-org-adapter/verification.md` T020·T021 절.
- **미검증:** 환경 변수로 조직 기능을 끈 서버(자동 검사만), 영어 화면의 탭 폭, 모바일 앱, 어두운 테마 대비.

013에서 014 이후로 넘기는 사항:

- **종류 더하기:** 정기 알림 종류 하나는 세 곳에 같은 ID(`^[a-z0-9_]{1,64}$`)로 더한다. 서버 `notificationJobs`(`server/notification_kinds.go`, 일정과 일), 웹앱 `NOTIFICATION_KINDS`(`webapp/src/notifications/kinds.ts`, 제목·설명 문구), 양쪽 i18n. 일은 사람마다 `sendPeriodicNotification`을 부르고, DM 본문만 `Build`로 만든다. 끄는 곳 안내는 관문이 붙인다. 계약: `specs/013-notification-foundation/contracts/notification.md`·`contracts/ui.md`.
- **설정 칸:** 종류마다 섹션 하나다. 호스트는 닫힌 섹션에 첫 설정 값만 보이므로 한 섹션에 여러 종류를 넣지 않는다. 값은 사용자 환경설정 `pp_com.okrbest.badges`/`notify_<kind>`(`on`·`off`, 없으면 켜짐)에 있다. 종류가 하나라도 생기면 설정 창에 칸이 나타난다.
- **일정:** `Weekly{Weekday, Hour, Minute}`는 ISO 주(`2026-W50`)를 회차로 쓴다. 시·분 범위는 검사하지 않는다. 회차는 일요일 24시에 끝나므로 일요일 23:56 이후 시각은 실행되지 않는다. 새 일정 형식이 필요하면 `NotificationSchedule`을 구현한다. (014에서 바뀜: 아래 014 넘김 사항의 일정 참고)
- **실행과 기록:** 일이 오류를 돌려주면 그 팀·회차를 다음 사이클(5분 뒤)에 다시 돈다. 이미 판정한 사람은 읽기 없이 건너뛴다. 기록(`rr_notification_log`·`rr_notification_runs`)은 120일 뒤 지운다. 채널 게시물(주간 감사 타임 안내, 축하 카드)은 관문을 거치지 않는다.
- **미룬 작은 개선:** 사이클의 팀 반복·보관 정리 구간에 `recover` 없음, `Weekly` 시·분 범위 미검사, DM 실패 뒤 기록 해제까지 실패하면 그 회차 미발송, `OnDeactivate` 중 사이클 하나가 마저 돌 수 있음, 웹앱 `rr.notify.*` 키 순서. 기록: `specs/013-notification-foundation/verification.md` T015 절.
- **미검증:** 실제 종류의 DM 수신과 설정 칸 표시·끄기(SC-006), 모바일 앱(설정 칸이 없다). 설정 칸 표시·끄기는 014 T017에서 로컬 브라우저로 확인했다.

014에서 015 이후로 넘기는 사항:

- **일정 계약(013에서 바뀜):** `NotificationSchedule.Due(team *sqlstore.TeamRecognitionSettings, localNow)`는 팀 설정을 받는다. 실행기는 일×팀마다 설정을 한 번 읽어 넘긴다. `Weekly`에 `SameDay`(정한 날을 넘기면 그 주는 실행하지 않음)를 더했고, `WhenEnabled{Schedule, Enabled}`는 기능이 꺼진 팀을 때가 아닌 것으로 본다(완료로 남기지 않아 같은 날 다시 켜면 돈다). 015 리더 독려도 팀 설정에 따른 일정이면 이 형식을 쓴다.
- **팀 주간 설정:** `rr_team_settings`의 감사 타임 켜기·요일·시작·마감 분(0~1439)과 개인 요약 켜기. 저장소는 읽을 때 늘 `Weekly`를 채우고, `Weekly`가 nil인 저장은 이 열들을 건드리지 않는다. 설정 PUT에서 `thanks_time`·`weekly_summary`를 빼거나 null로 보내면 저장 값을 그대로 둔다. 꺼진 감사 타임도 시각 범위·순서를 검사한다(웹앱은 꺼진 상태의 틀린 순서를 저장 값으로 바꿔 보낸다).
- **세는 규칙:** 칭찬 수는 카드가 남은 공개 칭찬만 센다. 참여자는 범위 안 공개 칭찬의 보낸 사람과, 범위 안에 공감한 사람(그 팀의 카드가 남은 공개 칭찬, 범위 전에 보낸 칭찬 포함)의 합집합이다. 개인 요약의 "외 N명"은 범위 뒤의 공감도 센다. 쿼리: `server/sqlstore/weekly_store.go`.
- **채널 게시물:** 감사 타임 게시물은 관문을 거치지 않고 실행기가 `rr_notification_runs`로 단계마다 주 1회를 지킨다. 칭찬 채널이 없으면 때가 아니고, 채널이 없어졌으면(404) 로그를 남기고 그 주 단계를 끝낸다. 다른 조회 오류는 다음 사이클에 다시 돈다.
- **로컬 시험 흔적 정리:** 팀을 지워도 플러그인 `rr_` 행은 남는다. 014 시험 뒤 사용자 승인을 받고 시험 팀 ID의 `rr_` 행만 지웠다.
- **미룬 작은 개선:** 요약 읽기 직전에 카드가 지워지면 "0건" 요약이 갈 수 있음, 주간 요약 실패 오류 문자열에 실패한 사람 ID가 모두 들어감. 기록: `specs/014-weekly-thanks/verification.md` T015 절.
- **미검증:** 실제 서버에서 월요일 9시 개인 요약 DM 수신(서버 테스트로 대신), 중간 게시물(로컬은 중간 생략 구성), 팀 관리자 역할만 가진 사람의 실제 저장(로컬 소켓으로 팀 역할을 줄 수 없어 시스템 관리자로 확인, 권한은 서버 테스트), 모바일 앱.

015에서 016 이후로 넘기는 사항:

- **상한 예외:** 하루 상한에서 빠지는 종류는 서버 `uncappedNotificationKinds`(`server/notification_kinds.go`) 한 곳에 둔다. 관문은 이 종류의 청구에 `Uncapped`를 켜고, 모든 청구에 `UncountedKinds`로 이 목록을 넘겨 하루 건수에서 뺀다. 대상 확인·개인 끄기·중복 방지는 그대로다. 016 축하 카드처럼 채널 게시물은 관문을 거치지 않으므로 상관없다. 계약: `specs/013-notification-foundation/contracts/notification.md` 판정 순서 5와 상한 절.
- **격주 일정:** `EvenWeeks{Schedule}`는 안의 일정이 때이고 ISO 주 번호가 짝수일 때만 때다. 53주가 있는 해는 W52 다음 회차가 이듬해 W02라 3주 간격이 된다.
- **팀 구성원 읽기:** `NudgeMembers(teamID)`는 코어 `teammembers`·`users`·`bots`를 읽기만 한다(탈퇴·비활성·게스트·봇 제외). 합류 시각은 `teammembers.createat`이며 호스트에서 NULL이 될 수 있어 0(모름)으로 읽는다. 016 입사기념일은 이 값이 아니라 조직 프로필이나 축하 정보를 써야 한다.
- **로컬 시험 흔적:** 015 시험 팀의 `rr_team_settings` 행은 사용자 승인을 받아 지웠다. 이전 기능 시험의 팀 없는 설정 행 7개는 로컬 DB에 남아 있다(`specs/015-leader-nudge/verification.md` T019 절).
- **미룬 작은 개선:** 한 리더 DM이 계속 실패하면 그날 주기마다 팀 계산을 반복함, 설정 탭이 바뀌지 않은 `leader_nudge`·`weekly`도 보냄(동시 수정 시 마지막 저장이 이김), 영어 DM "joined 1 days ago". 기록: `specs/015-leader-nudge/verification.md` T017·T018 절.
- **미검증:** 실제 서버에서 격주 월요일 10시 리더 독려 DM 수신(서버 테스트로 대신), 로컬에 조직 데이터를 넣은 리더 목록(서버 테스트로 대신), 팀 관리자 역할만 가진 사람의 실제 저장, 모바일 앱.

## 5. 진행 방법

작업 하나를 spec-kit 기능 하나로 진행한다. 0단계 항목은 하나씩 나누거나 묶어서 진행해도 된다.

```text
작업 브랜치 준비(NNN-<기능>) → speckit-specify → (speckit-clarify) → speckit-plan → speckit-tasks → (speckit-analyze)
  → speckit-implement [using-git-worktrees → subagent-driven-development 또는 executing-plans + TDD → 코드 리뷰 → 완료 전 검증]
  → speckit-converge → finishing-a-development-branch
```

- `speckit-specify`에는 위 표의 행과 관련 설계 절(02-design)을 입력으로 준다. 설계 문서를 다시 쓰지 않는다.
- 단계마다 `specs/NNN-<기능>/verification.md`에 실행한 명령, 종료 코드, 결과, 미검증 항목을 남긴다.

## 6. 지켜야 할 규칙

- `master`에는 `--ff-only` 또는 rebase merge로만 반영한다. merge commit을 만들지 않는다.
- 데이터 스키마는 `server/sqlstore/migrations/`에 `000002`부터 새 번호로 추가한다. 이미 배포한 마이그레이션은 고치지 않는다.
- `upstream-master` 브랜치는 원본(larkox)의 mirror이므로 커밋하지 않는다. 원본 변경은 `speckit-sync`로 커밋 단위로 평가한다. 원본은 KV store를 쓰므로, `server/store.go`를 바꾼 원본 커밋은 SQL 저장소에 맞게 adapt한다.
- 설계와 다르게 구현해야 하면 멈추고 02-design을 먼저 고친다.

## 7. 제품 담당자에게 확인할 일

- **[결정]** 항목을 바꿔야 할 때
- 단계를 마친 뒤 `master` 반영과 push
- 외부 서비스 연동, 고객 데이터, 배포처럼 되돌리기 어려운 작업
