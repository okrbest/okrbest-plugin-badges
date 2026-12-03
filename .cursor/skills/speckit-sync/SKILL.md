---
name: speckit-sync
description: Evaluate upstream commits one at a time, oldest first, and apply each (cherry-pick, adapt, exclude, spec or skip) only after the user decides, keeping the upstream ledger current.
---

<!-- spec-workflow v1.4.0: sync -->
# 원본 동기화

## User Input

```text
$ARGUMENTS
```

입력이 있으면 먼저 반영한다. 예를 들어 이번 세션에서 처리할 커밋 수 같은 힌트다.

## 목적

이 저장소는 larkox/mattermost-plugin-badges 저장소를 포크해서 독자적으로 개발한다. 원본 커밋을 merge commit 하나로 일괄 반영하지 않고,
**부모가 자식보다 먼저 오도록 한 커밋씩** 분석해서 다음 중 하나로 처리한다. 날짜가 어긋나도 의존 순서를 우선한다.

| 처리 | 언제 | 결과 |
|---|---|---|
| cherry-pick | 텍스트 충돌과 의미 충돌이 없다 | `git cherry-pick -x` 커밋과 `Upstream:` 줄 |
| adapt | 충돌이나 포크와의 차이가 있지만 작게 맞출 수 있다 | 포크에 맞게 고친 새 커밋과 원본 기록 |
| exclude | 포크가 그 기능을 바꾸거나 지웠다, 같은 결과가 이미 있다, 포크에서 쓸 수 없다 | ledger 제외 부록의 사유 |
| spec | 포크 변경과 크게 겹친다, DB 마이그레이션이 있다, 대형 신규 기능이다, 포크에서 쓸 수 없는 외부 의존이 있다 | ledger spec 부록과 별도 spec-kit 기능 |
| 건너뜀 | 지금은 판단할 수 없다(예외적이고 일시적이어야 한다) | 기록하지 않고 목록에 남긴다 |

규모(파일 수, 줄 수)는 판단 재료일 뿐 spec 전환 기준이 아니다. 큰 커밋도 포크와 겹치지 않으면 cherry-pick 후보다.

정본 규칙은 저장소 루트의 `.specify/memory/constitution.md`(원칙 I), `.specify/upstream-policy.md`, `spec-docs/workflow.md`다.
처리 여부는 커밋 본문의 원본 기록과 ledger(`spec-docs/upstream/upstream-unmerged-commits.md`)의 부록으로 추적한다. 별도 상태 파일은 없다.
원본 링크 형식은 `https://github.com/larkox/mattermost-plugin-badges/commit/<전체 해시>`다.

도우미는 `bash .specify/scripts/bash/upstream-sync.sh`(아래에서 `SYNC`)다. 명령은 `update`, `status`, `next [n]`,
`signals <hash>`, `exclude <hash> <사유>`, `to-spec <hash> <spec>`, `baseline <hash> <사유>`이다.
도우미는 판단하지 않으며, cherry-pick·push·PR·병합도 하지 않는다.

## 1. 세션 준비

1. `git status --porcelain`이 비어 있는지 확인한다. 추적되지 않은 파일이 있어도 사용자에게 보고하고 멈춘다. stash나 reset을 하지 않는다.
2. `git fetch origin` 후 현재 브랜치를 판별한다.
   - `master`: `git merge --ff-only origin/master` 명령을 실행하고 3으로 간다.
   - `sync/*`: 방금 fetch한 `origin/master`를 기준으로 `git cherry origin/master HEAD`로 판별한다.
     출력이 없거나(fast-forward로 이미 반영됨) 모든 줄이 `-`이면(rebase merge로 이미 반영됨) 재사용하지 않는다.
     `master`로 돌아가 `git merge --ff-only origin/master`를 실행한 뒤 3으로 간다.
     `+`가 있으면 그 브랜치에서 이어서 작업한다.
   - 그 밖의 브랜치: 의도된 상태일 수 있으므로 사용자에게 보고하고 지시를 기다린다.
3. `git switch -c sync/upstream-$(date +%Y%m%d)`로 작업 브랜치를 만든다. 같은 이름이 있으면 사용자와 이름을 정한다.
4. `SYNC update`를 실행한다. fetch 실패, mirror 분기, 다른 worktree의 mirror 체크아웃으로 거부되면 멈추고 보고한다.
   "record a baseline first"로 멈추면 [원본 정책](../../../.specify/upstream-policy.md)의 기준선 절을 사용자와 함께 진행한다.
   그 뒤 `SYNC status`를 요약해서 보고한다.

## 2. 커밋 루프

사용자가 멈출 때까지 커밋마다 아래를 반복한다. 여러 커밋을 한꺼번에 처리하지 않는다.

### 2-1. 재료 모으기

- `SYNC next`: 대상 커밋의 전체 해시
- `SYNC signals <hash>`: 규모, merge commit 여부, 현재 HEAD 기준 충돌 예측, HEAD에 없는 경로, 보호 경로, 마이그레이션, 같은 경로를 바꾼 포크 커밋
- `git show <hash>`: 실제 diff

### 2-2. 분석

신호는 참고 자료이고, 판단은 여기서 한다.

1. 원본 커밋의 의도: 무엇을 왜 바꾸는가(버그 수정, 기능, 리팩터, 문서, 번역, CI).
   메시지만으로 불명확하면 연결된 PR·이슈·테스트를 읽는다. 확인한 근거와 추정을 구분한다.
2. 포크 변경과의 대조: FORK HISTORY의 커밋을 `git show`로 읽는다. 이번 세션에서 cherry-pick한 커밋도 여기에 나오므로 구분한다.
   필요하면 `git log -p upstream-master..HEAD -- <경로>`와 `specs/`를 조사한다. 포크가 이 영역을 의도적으로 바꾸거나 지웠는지 확인한다.
3. 의미 충돌: CLEAN이어도 확인한다. 대상은 에이전트 지침의 프로젝트 규칙, 포크가 바꾼 원본 파일, 원본 계정이나 비밀값을 전제로 하는
   서명·배포·CI 설정, 로캘 파일, 저장된 사용자 데이터를 옮기는 코드다.
4. 미반영 의존: 이 커밋이 아직 반영하지 않았거나 제외한 선행 커밋(리팩터, 설정 기본값, DB 스키마)에 의존하는지
   ledger 부록과 `git log upstream-master` 명령으로 확인한다. 뒤의 대기 커밋이 같은 파일을 고치는지도 확인한다.
5. 포크에서 유지할 동작과 원본에서 가져올 효과를 각각 적는다. adapt·spec은 원본 회귀 사례를 포크에서 재현할 검증과
   포크 고유 동작을 보존할 검증을 정한다. 의도나 검증 방법이 불명확하면 완료로 처리하지 않는다.
6. 근거와 함께 권고 결정을 정한다.

### 2-3. 보고와 결정

커밋마다 반드시 보고한다. 보고에는 다음을 모두 담는다.

1. 커밋 요약: 의도, 변경 파일과 규모, 원본 링크
2. 포크와의 관계: 겹치는 포크 커밋과 그 내용, 관련 규칙
3. 판단 근거: 신호와 분석의 결론
4. 선택지별 결과: cherry-pick·adapt·exclude·spec·건너뜀을 고르면 각각 무엇이 바뀌는지, 장단점, 잘못 골랐을 때 되돌리는 방법
5. 권고와 이유: 왜 이 선택인지, 왜 다른 선택은 아닌지

그 뒤 열린 대화로 결정을 받는다. "궁금한 점이 있으면 물어보세요. 결정되면 알려주세요."로 마친다.
"추천해줘"나 "뭐가 맞아?"는 결정이 아니다. 근거를 더 설명하고 다시 결정을 기다린다.
표현이 모호하면 "○○로 진행한다는 뜻이 맞나요?"로 다시 확인한다.

**사용자의 명확한 결정 전에는 어떤 코드 변경이나 기록도 하지 않는다.**

### 2-4. 실행

- cherry-pick:

  ```bash
  git cherry-pick -x <hash>
  git commit --amend --no-edit --trailer "Upstream: https://github.com/larkox/mattermost-plugin-badges/commit/<hash>"
  ```

  충돌하면 `git cherry-pick --abort`로 되돌리고, adapt로 바꿀지 사용자에게 묻는다.
  원본 코드를 그대로 가져온 커밋에는 에이전트 공동 작성자 표기를 붙이지 않는다.
- adapt: `.specify/implementation-discipline.md`의 격리·실행·TDD·리뷰 절차를 적용한다.
  현재 sync 작업 공간을 재사용하며 커밋마다 별도 브랜치를 마무리하지 않는다. 세션 전체 검증 뒤에 마무리한다.
  동작을 바꾸면 test-driven-development로 테스트를 먼저 쓰고,
  원인이 불분명하면 systematic-debugging을 쓴다. 커밋 형식은 다음과 같다.

  ```text
  <원본 원래 제목>

  <포크 맞춤 수정 요지 1~3줄>

  (cherry picked from commit <hash>, adapted for this fork)
  Upstream: https://github.com/larkox/mattermost-plugin-badges/commit/<hash>
  ```

- exclude: `SYNC exclude <hash> "<사유>"`. 사유에는 근거가 되는 포크 커밋이나 문서를 구체적으로 적는다.
- spec: `SYNC to-spec <hash> "<specs/NNN-이름 또는 가칭>"`. 그 뒤 `speckit-specify` 착수 여부를 사용자에게 명시적으로 묻는다.
  별도 기능을 시작하기로 정하면 brainstorming → constitution 확인 → specify·plan·tasks → Superpowers 구현 절차로 진행한다.
  기록하는 즉시 미반영 목록에서 빠지고 ledger의 spec 부록에 남는다는 점, 그리고 spec을 구현한 커밋 본문에
  `Upstream: https://github.com/larkox/mattermost-plugin-badges/commit/<hash>` 줄을 넣어 어떤 구현이 그 원본 커밋을 대신하는지 남긴다는 점을 알린다.
  spec 부록은 아직 구현하지 않은 원본 커밋의 목록이기도 하므로 세션 마감 보고에 남은 항목을 적는다.
- 원본의 merge commit(`signals`의 `parents: 2 (MERGE)`): 목록에 그 merge로 들어온 커밋들이 먼저 나오므로 각각 평가한다.
  그 뒤 `MERGE REVIEW`와 `git show --remerge-diff <hash>`로 병합 때 추가한 코드·충돌 해결을 검토한다.
  추가 변경이 없거나 포크에 동등한 효과가 있음을 검증한 경우에만 근거를 적고 exclude한다. 남은 변경은 adapt 또는 spec으로 처리한다.
  부모가 셋 이상이면 remerge-diff를 쓸 수 없으므로 각 부모와 최종 트리의 차이를 직접 검토한다.
  merge commit의 변경 전체를 한 번에 받기로 사용자가 정했다면 `git cherry-pick -x -m 1 <hash>`를 쓰고, 들어온 커밋들은 같은 사유로 exclude한다.
- 일부만 받기: `Upstream-partial: <링크>`와 포함·제외한 경로를 적는다. 처리 완료로 세지 않으므로 목록에 남는다.
- 건너뜀: 아무것도 하지 않는다.

### 2-5. 커밋 직후 검증

cherry-pick과 adapt 뒤에는 그 커밋이 건드린 영역을 바로 검사해서, 회귀를 커밋 단위로 귀속시킨다.

| 변경 영역 | 검사 명령 |
|---|---|
| `server/`, `badgesmodel/`, `go.mod` | `go vet ./server/... ./badgesmodel/...`, `go test -race ./server/...`, `golangci-lint run ./server/...`(v2 필요) |
| `webapp/` | `webapp/`에서 `npm run lint`, `npm run check-types`, `npm test` |
| `plugin.json`, `build/`, `Makefile` | `make apply` 뒤 생성 파일의 diff를 확인하고 `make dist`로 빌드한다 |
| 웹앱 문자열(`webapp/i18n/`) | `npm run check-types`와 영어·한국어 메시지 키의 대응을 확인한다 |

웹앱 검사에는 `webapp/node_modules`가 필요하다. 없으면 `make test`가 `npm install --ignore-scripts --legacy-peer-deps`로 설치한다.
README·CHANGELOG·`.circleci/` 등 코드가 아닌 변경은 위 검사를 생략하고, 생략한 사실과 이유(실행 코드에 영향 없음)를 커밋 기록에 적는다.
golangci-lint v2가 없거나 웹앱 기준선이 미측정이면 [구현 규율](../../../.specify/implementation-discipline.md#이-프로젝트의-검증-수단)의 기준선 표에 따라 미검증으로 기록한다.

실패하면 먼저 반영 전 커밋(`HEAD~1`)에서 같은 명령을 실행해서, 이번 반영이 만든 실패인지 기존 실패인지 구분한다.
기존 실패는 기록만 하고, 이번 반영이 만든 실패는 바로 원인을 찾아 고치거나(systematic-debugging), 그 커밋을 되돌리고 사용자에게 보고한다.
원본 코드 자체가 만든 lint 오류는 cherry-pick 커밋을 고치지 않고 따로 기록한다.

반영을 되돌릴 때는 `git revert <포크 반영 커밋>` 뒤 revert 커밋에
`Upstream-Revert: https://github.com/larkox/mattermost-plugin-badges/commit/<원본 전체 해시>` trailer를 넣는다.
이 기록이 있어야 도구가 기존 반영 기록을 취소하고 다시 미반영으로 계산한다. 나중에 다시 반영하면 새 `Upstream:` 기록을 넣는다.
해당 원본이 제외·spec·기준선에도 들어 있으면 그 판단도 별도로 재검토해야 한다. 일반 revert 메시지만으로는 자동 판정하지 않는다.

### 2-6. 목록 확인

`SYNC status`로 남은 개수와 마지막 처리 커밋을 확인한다. 기준은 현재 HEAD이므로 이 브랜치의 반영이 바로 차감된다.

## 3. 세션 마감

1. 품질 게이트: 운영 문서(`spec-docs/workflow.md`)의 품질 게이트를 실행하고, 세션 시작 전 기준선과 비교한다.
   통과 증거를 보인 뒤에만 완료를 말한다(verification-before-completion).
2. ledger 커밋: `SYNC update`를 실행한 뒤 ledger만 커밋한다.

   ```bash
   git add spec-docs/upstream/upstream-unmerged-commits.md
   git commit -m "docs(upstream): record sync progress (picked N, adapted M, excluded K, spec S)"
   ```

3. 세션 범위의 검증과 리뷰 뒤 `finishing-a-development-branch`로 마무리한다.
   `master` 반영(사용자 확인 뒤): `git switch master && git merge --ff-only sync/upstream-YYYYMMDD`로
   반영하거나 rebase merge PR로 반영한다. squash와 merge commit은 금지한다. push와 PR 생성은 사용자가 결정한다.
4. 요약 보고: 처리별 개수, 남은 개수, 다음 대상, 브랜치 상태, 운영상 확인할 점(배포·데이터 이전·설정 변경)
5. 로캘 후속 안내: 원본이 기준 로캘만 바꿔서 다른 로캘에 후속 작업이 생긴 키를 커밋 해시와 함께 나열한다. 여기서 로캘을 직접 고치지 않는다.

## 주의

- `master` 브랜치와 `upstream-master` 브랜치에서 직접 작업하지 않는다. mirror는 원본만 추적하고 origin에 push하지 않는다.
- 오래된 순서를 건너뛰어 최신 커밋을 먼저 반영하지 않는다. 건너뜀은 예외적이고 일시적이어야 한다.
- 대량 자동 처리를 하지 않는다. 커밋마다 분석하고 결정을 받는다.
- 라이선스와 저작권 고지에 대한 원본 변경은 그대로 받는다.
