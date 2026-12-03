# 원본을 반영한다

이 문서는 constitution 원칙 I의 실행 절차다. 에이전트는 `speckit-sync` 스킬로 같은 절차를 따른다.
원본은 larkox/mattermost-plugin-badges 저장소의 `upstream/master` 브랜치이고, mirror는 `upstream-master` 브랜치다.

## 커밋별 평가가 기본이다

원본 커밋을 merge commit 하나로 일괄 반영하지 않는다.
미반영 커밋을 오래된 순서로 한 커밋씩 평가하고, 커밋마다 사용자의 명시적인 결정을 받아 다음 중 하나로 처리한다.
날짜보다 의존 순서를 우선한다. 도구는 `--reverse --topo-order`로 부모를 자식보다 먼저 나열한다.

| 처리 | 기준 | 기록 |
|---|---|---|
| cherry-pick | 텍스트 충돌과 의미 충돌이 없다 | 커밋 본문의 `(cherry picked from commit <해시>)`와 `Upstream: <링크>` |
| adapt | 충돌이나 포크와의 차이가 있지만 작게 맞출 수 있다 | 맞춤 수정 요지, `(cherry picked from commit <해시>, adapted for this fork)`, `Upstream: <링크>` |
| exclude | 포크가 그 기능을 바꾸거나 지웠다, 같은 결과가 이미 있다, 포크에서 쓸 수 없다 | ledger의 제외 부록에 근거가 되는 사유 |
| spec | 포크 변경과 크게 겹친다, DB 마이그레이션이 있다, 대형 신규 기능이다, 포크에서 쓸 수 없는 외부 의존이 있다 | ledger의 spec 부록과 별도 spec-kit 기능 |
| 건너뜀 | 지금 판단할 수 없다 | 기록하지 않는다. 예외적이고 일시적이어야 한다 |

규모(파일 수, 줄 수)는 판단 재료일 뿐 spec 전환 기준이 아니다. 원본이 PR을 squash해서 넣으면 큰 커밋도 흔하다.
일부만 받은 커밋은 `Upstream-partial: <링크>`와 포함·제외한 경로를 남긴다. 처리 완료로 세지 않으므로 목록에 계속 남는다.
원본 링크 형식은 `https://github.com/larkox/mattermost-plugin-badges/commit/<전체 해시>`다.

## 추적한다

- mirror `upstream-master` 브랜치는 `upstream/master` 브랜치만 fast-forward로 추적한다. 자체 커밋을 넣지 않고, origin에 push하지 않는다.
- 미반영 목록은 기준(기본은 현재 HEAD)에 조상으로 들어 있지 않은 mirror 커밋에서, 처리 기록이 있는 커밋을 뺀 목록이다.
- 처리 기록은 세 가지다. 포크 자체 커밋(`upstream-master..<기준>`) 본문의 원본 기록, ledger(`spec-docs/upstream/upstream-unmerged-commits.md`)의 제외·spec 부록,
  그리고 ledger 기준선 부록에 적은 커밋과 그 조상이다. 원본 커밋 자체의 본문은 세지 않는다.
- 별도 상태 파일은 두지 않는다. ledger의 미반영 표는 매번 다시 계산하고, 부록은 사람이 기록한 결정이므로 보존한다.
- 반영을 revert하면 revert 커밋에 `Upstream-Revert: https://github.com/larkox/mattermost-plugin-badges/commit/<원본 전체 해시>`를 남긴다.
  도구는 포크의 원본 기록을 순서대로 읽어 반영을 취소하고, 이후 새 `Upstream:` 기록이 생기면 다시 처리된 것으로 센다.
  일반 revert 메시지는 해석하지 않는다. 제외·spec·기준선 기록은 별도 결정이므로 자동 취소하지 않는다.

## 병합 때 추가한 변경도 검토한다

원본 merge commit의 개별 커밋을 모두 평가했어도 merge 자체를 곧바로 제외하지 않는다.
`signals`의 `MERGE REVIEW`와 `git show --remerge-diff <원본 SHA>`로 병합 때 추가한 코드와 충돌 해결을 확인한다.
추가 변경이 없거나 포크에 동등한 결과가 있음을 검증한 경우에만 exclude한다. 나머지는 adapt 또는 spec으로 처리한다.
부모가 셋 이상이면 각 부모와 최종 트리의 차이를 직접 검토한다.

## 도입할 때 기준선을 정한다

원본 기록 없이 원본 커밋을 받아 온 포크나, 원본 이력과 무관하게 스냅샷으로 시작한 포크는 원본 커밋이 전부 미반영으로 보인다.
이미 포크에 들어간 마지막 원본 커밋을 찾아 한 번만 기준선으로 기록한다.

```bash
bash .specify/scripts/bash/upstream-sync.sh baseline <원본 SHA> "<어떻게 들어왔는지>"
```

원본과 공통 조상이 없는데 기준선도 없으면 `update`와 `status`가 "record a baseline first"로 멈춘다. 기준선은 되돌리기 어려운 판단이므로
근거(이전 동기화 기록, 스냅샷 시점)를 사유에 적고 사용자의 확인을 받는다.

## 절차

1. 작업 트리가 깨끗한지 확인한다. 추적되지 않은 파일이 있어도 멈추고, 사용자 작업을 보존할 방법을 정한다.
2. `git fetch origin` 후 `master` 브랜치를 `origin/master` 위치로 fast-forward하고, `sync/upstream-YYYYMMDD` 작업 브랜치를 만든다.
   예전 sync 브랜치는 fetch한 뒤 `git cherry origin/master <브랜치>`의 출력이 없거나(fast-forward 반영) 모든 줄이 `-`이면(rebase merge 반영)
   이미 들어간 것이므로 재사용하지 않는다.
3. `bash .specify/scripts/bash/upstream-sync.sh update`로 원본을 fetch하고 mirror를 갱신한다.
   fetch가 실패하거나, mirror가 분기되었거나, mirror가 다른 worktree에 체크아웃되어 있으면 도구가 거부한다. 그때는 멈추고 보고한다.
4. 커밋마다 `next`로 대상을 고르고, `signals <해시>`와 `git show <해시>`로 판단 재료를 본다.
   충돌 예측은 현재 HEAD 기준이므로, 이 세션에서 앞서 반영한 커밋이 예측에 반영된다.
5. 의도, 포크 변경과의 관계, 의미 충돌, 아직 반영하지 않은 선행 커밋에 대한 의존을 분석하고 보고한다.
   텍스트 충돌이 없어도 포크가 바꾼 원본 파일, 보호 경로, CI·서명·배포 설정, 로캘의 의미 충돌을 검토한다.
   원본 의도가 불명확하면 PR·이슈·테스트에서 근거를 찾는다. adapt·spec은 가져올 효과와 유지할 포크 동작을 각각 검증한다.
6. 사용자의 결정을 받은 뒤에만 반영하거나 기록한다. exclude와 spec은
   `upstream-sync.sh exclude <해시> <사유>`와 `upstream-sync.sh to-spec <해시> <spec>`으로 기록한다.
7. cherry-pick·adapt 직후 그 커밋이 건드린 영역의 테스트를 실행한다. 실패하면 먼저 반영 전 커밋에서 같은 검사를 실행해서
   기존 실패인지 구분한다. 이번 반영이 만든 실패를 안고 다음 커밋으로 넘어가지 않는다.
8. 세션을 마칠 때 품질 게이트를 실행하고, `update`로 ledger를 다시 계산해서 작업 브랜치에 커밋한다.
9. `master`에는 작업 브랜치를 `git merge --ff-only`로 반영하거나 rebase merge PR로 반영한다.
   squash는 커밋별 원본 기록을 합쳐 차감을 깨뜨리고, merge commit은 선형 이력을 깨뜨리므로 둘 다 사용하지 않는다.

도구는 cherry-pick, push, PR 생성, 병합, 배포를 자동으로 실행하지 않는다.

## 기록 형식

세션마다 ledger 커밋 메시지와 최종 보고에 다음을 남긴다.

- 처리별 개수(cherry-pick, adapt, exclude, spec, 건너뜀)와 남은 개수
- 처리한 원본의 전체 해시 범위와 마지막 처리 커밋
- 포크 변경과 충돌한 경로와 해결 이유
- 검증 명령, 종료 코드, 미검증 사항
- 다국어 후속 작업과 spec으로 넘긴 커밋

## 사용하지 않는 동작

- fetch가 실패해도 경고만 내고 진행하는 동작
- mirror를 조건 없이 덮어쓰는 동작
- 작업 브랜치가 아니라 기본 브랜치를 기준으로 하는 충돌 예측과 미반영 계산
- 규모만으로 spec 전환을 정하는 기준

<!-- spec-workflow v1.4.0 -->
