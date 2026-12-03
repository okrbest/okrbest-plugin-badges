# okrbest-plugin-badges 개발 원칙

## 핵심 원칙

### I. 작업 브랜치에서 일하고 선형으로 반영한다

`master` 브랜치는 공표 기준이다. 첫 편집 전에 작업 브랜치를 준비하거나 기존 작업 브랜치를 확인한다. 기능은 `NNN-기능`, 작은 수정은 `fix/`·`chore/` 브랜치를 쓴다.
`master`에는 모든 작업 브랜치를 선형으로만 반영한다. 방법은 로컬 `git merge --ff-only` 또는 rebase merge PR이다.
merge commit은 선형 이력을 깨뜨리고, squash는 커밋별 기록을 합치므로 둘 다 쓰지 않는다.
`master` 브랜치가 앞서 있으면 작업 브랜치를 그 위로 rebase한 뒤 반영한다. 이미 push한 작업 브랜치를 rebase했다면
그 브랜치에만 `--force-with-lease`로 push한다. `master` 브랜치는 rebase하거나 force push하지 않는다.

이 저장소는 원본을 포크해서 독자적으로 개발한다. `upstream` 원격은 원본(larkox/mattermost-plugin-badges)을 가리킨다.
`upstream-master` 브랜치는 `upstream/master` 브랜치만 fast-forward로 추적한다. mirror에는 자체 커밋을 넣지 않고,
origin에 push하지 않으며, reset하거나 force push하지 않는다.

원본 반영은 `sync/upstream-YYYYMMDD` 작업 브랜치에서 진행한다. 미반영 커밋을 오래된 순서로 한 커밋씩 평가해서
cherry-pick·adapt·exclude·spec·건너뜀 중 하나로 처리한다. 커밋마다 사용자의 명시적인 결정을 받고, 결정 전에는 코드를 바꾸지 않는다.
여러 원본 커밋을 merge commit 하나로 일괄 반영하지 않는다.
처리 여부는 커밋 본문의 원본 기록(`cherry picked from commit` 문구와 `Upstream:` 링크)과 ledger(`spec-docs/upstream/upstream-unmerged-commits.md`)의
제외·spec·기준선 부록으로 추적한다. 별도 상태 파일은 두지 않는다.

### II. 기존 아키텍처와 프로젝트 규칙을 따른다

저장소에 이미 있는 에이전트 지침(`AGENTS.md CLAUDE.md`)과 프로젝트 문서의 규칙을 유지한다.
생성 파일은 직접 고치지 않고 생성 명령으로 다시 만든다. 영역의 경계를 넘는 변경은 작게 나눠서 검토한다.

이 저장소는 Mattermost(OKR.BEST) 서버에 설치하는 Badges 플러그인이다. 영역은 다음과 같이 나뉜다.

- `server/`: Go 플러그인 백엔드다. HTTP API(`server/api.go`), 슬래시 명령, 봇 알림을 담당한다.
  데이터는 PostgreSQL에 저장한다(`server/sqlstore/`, morph 마이그레이션). 처음 활성화할 때 예전 KV store 데이터를 한 번 옮긴다.
  스키마는 `server/sqlstore/migrations/`에 새 번호로만 추가하고, 이미 배포한 마이그레이션은 고치지 않는다.
- `webapp/`: React·TypeScript·Redux 웹앱 번들이다. 서버 API는 `webapp/src/client/`를 통해서만 호출한다.
- `badgesmodel/`: 서버와 다른 플러그인이 함께 쓰는 공개 Go 모델이다. 필드를 바꾸면 호환성 변경으로 다룬다.
- `build/`: Mattermost 플러그인 빌드 도구다. 원본 템플릿에서 온 파일이므로 필요한 경우에만 고친다.

서버와 웹앱의 계약은 HTTP API와 `badgesmodel/`이다. 두 영역을 함께 바꾸는 변경은 API·모델 변경을 먼저 명세한다.
구조를 바꾸기 전에 [아키텍처 문서](../../spec-docs/ARCHITECTURE.md)를 읽는다.

`server/manifest.go`와 `webapp/src/manifest.ts`는 `plugin.json`에서 `make apply`로 생성한다. 직접 고치지 않는다.
`dist/`, `server/dist/`, `webapp/dist/`는 빌드 산출물이며 커밋하지 않는다.
라이선스는 Apache License 2.0(`LICENSE`)이다. 소스 파일별 라이선스 헤더 규칙은 없고, 원본의 저작권 고지를 지우지 않는다.

### III. 도구와 검사를 통일한다

전역 환경 관리자와 개인 플러그인 설정을 프로젝트 작업 중에 임의로 설치하거나 수정하지 않는다.
이미 실패하는 검사가 있으면 변경 전후의 실패 목록으로 구분하고, 기준선 대비 새 실패를 0개로 유지한다.

서버는 Go 모듈(`go.mod`), 웹앱은 npm(`webapp/package.json`)으로 관리한다. Python 도구가 필요하면 uv를 쓴다.
품질 게이트는 Makefile을 따른다.

- `make check-style`: 웹앱 `npm run lint`·`npm run check-types`, 서버 `golangci-lint run ./server/...`(설정은 v2 형식)
- `make test`: `go test -v -race ./server/...`, 웹앱 `npm run test`(jest)
- `make dist`: 서버 바이너리와 웹앱 번들을 만들고 배포판을 묶는다

서버만 바꿨다면 `go vet ./server/...`, `go test -race ./server/...`, golangci-lint를 실행한다.
웹앱만 바꿨다면 `webapp/`에서 `npm run lint`, `npm run check-types`, `npm test`를 실행한다.
기준선과 비교 방법은 [구현 규율](../implementation-discipline.md#이-프로젝트의-검증-수단)에 적는다.

### IV. 결과를 증거로 설명한다

의미 있는 동작 검증은 실패 → 수정 → 통과를 확인한다. 문서·번역·단순 설정에는 불필요한 테스트를 만들지 않는다.
명령·종료 코드·결과·미검증 항목을 `specs/<feature>/verification.md`에 기록한다.
`quickstart.md`를 실제로 실행하고, `spec.md`의 SC-###별 결과를 대응시킨다.
실행하지 않은 검사와 보호 설정을 완료했다고 쓰지 않는다.

### V. spec-kit과 Superpowers의 역할을 나눈다

요청마다 운영 문서의 분류 기준을 적용한다. 아래 전체 흐름은 새 기능·설계 변경과 해당 기능의 구현 재개에 적용한다.
단순 수정과 국소 버그 수정은 운영 문서·구현 규율에 정한 단축 절차를 따른다. 영향이 커지면 재분류한다.

spec-kit 산출물은 `specs/<feature>/`에 모은다. 구현 계획을 중복해서 작성하지 않는다.
설계는 brainstorming으로 시작하고 원칙을 수립·확인한 뒤 specify·plan·tasks로 구체화한다. clarify·analyze는 필요한 경우 보완한다.
spec-kit 스킬의 진입점은 .claude/skills, .agents/skills, .cursor/skills이며, 모두 같은 정본을 합성한다.
공식 스킬을 직접 편집하지 않고 `project-workflow` preset으로 규율을 합성한다. 합성과 업그레이드는
`.specify/scripts/bash/upgrade-integrations.sh`로 모든 통합에 함께 적용한다.
implement 뒤에는 converge로 명세와 구현의 차이를 확인한다. 완료 체크 표시만으로 통과를 추정하지 않는다.
speckit-implement는 `.specify/implementation-discipline.md`를 읽고 해당 Superpowers 스킬을 명시적으로 로드한다.
코드 수정 전에 using-git-worktrees로 작업 격리를 준비·확인한다. tasks.md를 입력으로 subagent-driven-development 또는 executing-plans를 실행한다.
TDD, requesting-code-review·receiving-code-review, verification-before-completion을 거쳐 구현을 검증한다.
finishing-a-development-branch는 검증과 converge 뒤에 실행하고 이 문서의 선형 반영·사용자 작업 보존 규칙을 따른다.
Superpowers 규율은 자동으로 적용되지 않는다. 설치되지 않은 도구는 실제로 실행한 동등 절차와 구분해서 기록한다.
사용자가 승인한 범위는 반복해서 승인받지 않는다. 외부 게시·PR 병합·배포는 현재 요청의 권한 범위에서 판단한다.

### VI. 경로와 메모리를 이식하지 않는다

명세·스킬·에이전트 규칙·메모리에는 저장소 상대 경로를 쓴다. 실행 중 저장소 루트는
스크립트 위치나 `git rev-parse --show-toplevel`로 구한다. 사용자명·홈 절대 경로·
플러그인 캐시 버전 경로·다른 프로젝트의 활성 명세·세션 기록을 복사하지 않는다.
로컬 `feature.json`, worktree, brainstorm 출력, 에이전트의 개인 설정은 추적하지 않는다.

### VII. 한국어로 짧게 쓴다

명세와 운영 문서는 한국어로 쓴다. 짧은 문장·능동태·단정적 서술을 쓰되, 조사와 어미는 생략하지 않는다.
번역투, 불필요한 명사화, 영어 은유의 직역, 과도한 관형절을 피한다.
코드 식별자·명령·경로·API·FR/SC 식별자·Given/When/Then은 원형을 유지한다.

### VIII. 사용자에게 보이는 문자열은 다국어로 관리한다

웹앱의 사용자 문자열은 `webapp/i18n/`의 메시지 키로 관리하고, 영어와 한국어 메시지를 함께 갱신한다.
서버가 사용자에게 보내는 메시지(슬래시 명령 응답, 봇 알림, 오류 응답)도 같은 원칙을 따른다.
다국어 구조와 진행 상황은 [다국어 작업 문서](../../spec-docs/i18n-task.md)를 따른다.

### IX. UI는 OKR.BEST 디자인 시스템을 따른다

웹앱 UI는 OKR.BEST 디자인 시스템([okrbest/okrbest](https://github.com/okrbest/okrbest)의 `DESIGN.md`)을 기준으로 한다.
플러그인은 호스트 앱의 테마 CSS 변수와 등록된 토큰을 사용하고, 근거 없는 색상·간격·글꼴 리터럴을 새로 만들지 않는다.
디자인 시스템에 없는 값이 필요하면 `DESIGN.md`의 변경 절차를 따른다. 접근성 하한선도 `DESIGN.md`의 기준을 따른다.
UI 작업에 쓰는 디자인 스킬과 검증 절차는 [운영 문서](../../spec-docs/workflow.md#ui-작업)에 정한다.

## 거버넌스

이 원칙은 이 저장소의 다른 관행보다 우선한다. 외부에서 받은 지침과 충돌하면, 어느 한쪽을 조용히 바꾸지 않고 차이를 보고한다.

- 개정: `speckit-constitution`으로 진행하고 사용자의 명시적 승인을 받는다. 개정과 같은 작업에서 관련 스킬·preset·운영 문서·검사를 맞춘다.
- 버전: 원칙의 삭제나 의도의 재정의는 MAJOR, 원칙 추가나 절차의 실질적 변경은 MINOR, 표현 교정은 PATCH로 올린다.
- 준수 검토: 기능마다 `plan.md`의 Constitution Check에 원칙별 판정을 적고, 위반은 Complexity Tracking에 정당화한다.
- 실행 지침: [운영 문서](../../spec-docs/workflow.md), [구현 규율](../implementation-discipline.md)
- 원본 반영: [원본 정책](../upstream-policy.md)과 `speckit-sync` 스킬

**Version**: 1.0.2 | **Ratified**: 2026-12-03 | **Last Amended**: 2026-12-03

<!-- spec-workflow v1.4.0 -->
