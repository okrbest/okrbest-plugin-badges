# Quickstart: 플러그인 ID 변경 검증

저장소 루트에서 실행한다. 결과는 `verification.md`에 명령·종료 코드·결과로 남긴다.

## 준비

```bash
nvm use                                   # Node 24.13.1
cd webapp && npm ci --ignore-scripts --legacy-peer-deps && cd ..
```

## 1. 회귀 테스트 (FR-001, FR-002)

```bash
go test -race ./server/... ./badgesmodel/...
go vet ./server/... ./badgesmodel/...
```

기대: 통과. 변경 전에는 ID 테스트가 실패해야 한다.

## 2. 예전 ID 검색 (SC-001, FR-005)

```bash
git grep -n 'com.mattermost.badges' -- plugin.json badgesmodel server webapp/src README.md README_en.md spec-docs/ARCHITECTURE.md spec-docs/plan.md
```

기대: 출력 없음(종료 코드 1).

## 3. 생성 파일 (FR-003)

```bash
make apply && git diff --exit-code server/manifest.go
```

기대: 커밋한 `server/manifest.go`가 생성 결과와 같다(종료 코드 0).

## 4. 웹앱 (FR-004)

```bash
cd webapp && npm run lint && npm run check-types && npm test && cd ..
```

기대: 기준선과 같이 통과.

## 5. 배포판 (SC-002, FR-006)

```bash
make dist
ls dist/*.tar.gz
tar -xzOf dist/com.okrbest.badges-0.2.2.tar.gz com.okrbest.badges/plugin.json | grep '"id"'
```

기대: `dist/com.okrbest.badges-0.2.2.tar.gz` 하나가 있고 `"id": "com.okrbest.badges"`가 나온다.

## 6. 서버 설치 (SC-003)

OKR.BEST 서버와 관리자 계정이 있으면 `make deploy` 또는 시스템 콘솔로 배포판을 올린다.
예전 ID의 플러그인이 있으면 먼저 끄고 지운다. 활성화 후 RHS 배지 목록을 열고 `/badges grant`로 배지를 1회 부여한다.
서버가 없으면 미검증으로 기록한다.

## 7. 로드맵 (SC-005)

`spec-docs/recognition/03-roadmap.md`에서 KV→SQL 이전 검증이 0-4 완료 기준에만 있는지 확인한다.

## 8. 구성 검사 (SC-004)

```bash
node .specify/scripts/check-workflow-wiring.mjs
```

기대: `Workflow wiring OK`.
