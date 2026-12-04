# Quickstart: 배포 경로 종단 검증

서버 주소·소켓 경로·토큰·계정은 실행할 때만 환경변수로 주고 저장소·`verification.md`에 쓰지 않는다. 결과는 `verification.md`에 명령·종료 코드·결과로 적는다.

## 준비

- worktree `.worktrees/006-deploy-path`, `nvm use`, `cd webapp && npm ci --ignore-scripts --legacy-peer-deps`
- 품질 게이트 기준선: `go vet ./server/... ./badgesmodel/...`, `make check-style`, `make test`(PostgreSQL 15 컨테이너, `BADGES_TEST_POSTGRES_DSN`), `make dist`

## 1. 사전 검사 스크립트 (SC-003)

```bash
bash .github/scripts/release-guard.test.sh
```

기대: 정상 1건 통과, 거부 5건(형식·버전·`master` 미포함·릴리스 있음·확인 오류)이 각각 종료 코드 1과 계약의 메시지. 전체 종료 코드 0. 스크립트 구현 전에는 실패해야 한다(RED).

## 2. 워크플로 문법

```bash
GOMODCACHE=<scratch>/gomod GOCACHE=<scratch>/gocache \
  go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
```

기대: 출력 없음, 종료 코드 0. 확인: `release.yml`의 작업별 `permissions`(쓰기는 `release`만), `uses:` 고정 해시, `run:`에 `${{ github.ref_name }}` 같은 표현식이 직접 들어가지 않음(SC-004, FR-008).

## 3. 번들과 매니페스트

```bash
make apply && git diff --exit-code server/manifest.go   # 커밋된 생성 파일이 최신
make dist
tar -xzOf dist/com.okrbest.badges-0.3.0.tar.gz com.okrbest.badges/plugin.json | node -e 'const m=JSON.parse(require("fs").readFileSync(0));console.log(m.id,m.version)'
```

기대: `com.okrbest.badges 0.3.0`.

## 4. PR 검사

PR(사용자 승인 뒤)에서 `checks`와 `Workflow wiring`이 통과하고, `checks`에 검사 스크립트 테스트 단계가 보이며 산출물 업로드 단계는 건너뛰어진다(입력 기본값 `false`).

## 5. 첫 릴리스 (SC-001, SC-003 일부)

1. PR을 rebase merge로 `master`에 반영(사용자 승인)
2. `git fetch origin && git tag v0.3.0 origin/master && git push origin v0.3.0`(사용자 승인)
3. 릴리스 실행에서 `guard` → `checks` → `release` 순서로 통과 확인
4. 릴리스 확인: 공개 상태, 첨부 2개, 본문에 커밋·체크섬·문서 링크
5. scratch 디렉터리에 두 파일을 받아 `sha256sum -c com.okrbest.badges-0.3.0.tar.gz.sha256` → `OK`
6. 같은 실행을 다시 실행(re-run) → `guard`가 `release v0.3.0 already exists`로 실패, 릴리스 첨부·수정 시각 변화 없음

## 6. 로컬 12.2 설치·되돌리기 (SC-002)

`spec-docs/deploy.md`의 토큰 절차를 로컬 모드로 따른다.

```bash
export MM_LOCALSOCKETPATH=<로컬 소켓 경로>
./build/bin/pluginctl deploy com.okrbest.badges <받은 파일>
mmctl --local plugin list
```

기대: `com.okrbest.badges` 0.3.0 활성. 원본 ID가 켜져 있지 않음.

되돌리기: `77aa25f`에서 만든 0.2.2 번들을 같은 방법으로 올려 0.2.2 활성 확인 → 다시 `v0.3.0` 파일을 올려 0.3.0 활성 확인.

## 7. 비밀값 (SC-005)

```bash
git grep -nE 'MM_ADMIN_TOKEN=|MM_ADMIN_PASSWORD=|https?://[^ ]*:8065|secrets\.' -- . ':!specs/0[0-5]*'
```

기대: 저장소·워크플로에 실제 값 0건(변수 이름·자리 표시만). 릴리스 실행 로그에 토큰 값이 없다(`GITHUB_TOKEN`은 Actions가 가린다).

## 8. 운영 업로드 (SC-006)

사용자가 `spec-docs/deploy.md`대로 운영 서버에 올리고 버전·활성 여부를 알려준다. 받기 전까지 `verification.md`에 "미완료"로 둔다.
