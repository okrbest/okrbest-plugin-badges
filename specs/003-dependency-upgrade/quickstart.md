# Quickstart: 서버 기준·의존성 갱신 검증

각 명령의 종료 코드와 결과를 `verification.md`에 기록한다. 실행하지 않은 항목은 미검증으로 남긴다.

## 준비

```bash
nvm use                                   # Node 24.13.1(.nvmrc)
go version                                # 로컬 판. GOTOOLCHAIN=auto(기본값)면 go.mod 판을 자동으로 받는다
cd webapp && npm ci --ignore-scripts --legacy-peer-deps && cd ..
```

## 1. 단계별 검사(SC-006)

단계 ①~④의 커밋마다 아래를 모두 실행하고 통과해야 다음 단계로 간다.

```bash
go vet ./...
go test -race ./server/... ./badgesmodel/...
cd webapp
npm run lint
npm run check-types
npm test
npm run build
cd ..
make dist
```

- 기대: 모두 종료 코드 0. 웹앱 테스트 파일이 없으면 `npm test`는 형식적 통과이므로 그 사실을 함께 적는다. `make dist`가 `dist/com.okrbest.badges-0.2.2.tar.gz`를 만든다.
- 단계 ①만 끝난 상태에서는 웹앱이 바뀌지 않았으므로 웹앱 결과가 기준선과 같아야 한다.

## 2. 서버 기준(SC-002)

```bash
grep -n '"min_server_version"' plugin.json                  # "12.2.0"
grep -n 'min_server_version' server/manifest.go             # "12.2.0"
grep -n 'server/public ' go.mod                             # v0.6.0
grep -rn 'SlackAttachment' --include=*.go server badgesmodel # 0건
git diff master -- badgesmodel/ server/sqlstore/ build/ Makefile .github/   # 출력 없음(FR-011)
```

## 3. 예전 경로·제거 API(SC-004)

`webapp/`에서 실행한다.

```bash
grep -rnE "mattermost-redux/types/(store|users|channels|emojis)|mattermost-redux/client/client4" src   # 0건
grep -rn "defaultProps\|findDOMNode\|ReactDOM.render\|contextTypes\|childContextTypes" src            # 0건
grep -rnE "ref=\"[^\"]+\"" src                                                                       # 0건(문자열 ref)
```

## 4. 호스트 제공 라이브러리 번들 제외(SC-003)

`webapp/`에서 번들 모듈 목록을 만들어 호스트 제공 라이브러리 구현이 없는지 본다.

```bash
npx webpack --mode=production --json > "${TMPDIR:-/tmp}/badges-stats.json"
node -e '
const s = require(process.argv[1]);
const names = [];
const walk = (ms) => (ms || []).forEach((m) => { names.push(m.name || ""); walk(m.modules); });
walk(s.modules);
const re = /node_modules\/(react|react-dom|react-intl|redux|react-redux)\//;
const hits = names.filter((n) => re.test(n));
console.log("bundled host libs:", hits.length); hits.slice(0, 10).forEach((n) => console.log(n));
process.exit(hits.length ? 1 : 0);
' "${TMPDIR:-/tmp}/badges-stats.json"
```

- 기대: `bundled host libs: 0`, 종료 코드 0. externals 목록은 [contracts/host-libraries.md](contracts/host-libraries.md)를 본다.
- 개발용 주 판 비교: `npm ls react react-dom react-intl redux react-redux --depth=0`의 주 판이 호스트 판(19, 19, 7, 5, 9)과 같다.

## 5. 보안 취약점(SC-008)

```bash
cd webapp
npm audit --json | node -e 'let s="";process.stdin.on("data",d=>s+=d).on("end",()=>console.log(JSON.parse(s).metadata.vulnerabilities))'
cd ..
```

- 기대: `critical: 0`. high·moderate·low와 전체 건수는 [data-model.md](data-model.md#보안-취약점-집계)의 표에 기록한다.
- GitHub Dependabot 건수는 푸시 후 확인한다(푸시는 사용자 승인 후). Go `govulncheck`는 실행 전 사용자에게 확인한다.

## 6. 새 clone 검사(SC-001)

커밋한 상태가 새 저장소에서도 통과하는지 본다. 작업 디렉터리 밖의 임시 위치를 쓴다.

```bash
CLONE="${TMPDIR:-/tmp}/badges-fresh"
rm -rf "$CLONE"
git -c core.autocrlf=false clone --branch 003-dependency-upgrade "$(git rev-parse --show-toplevel)" "$CLONE"
cd "$CLONE"
cd webapp && npm ci --ignore-scripts --legacy-peer-deps && cd ..
# 이후 1절의 명령 7개(go vet, go test, lint, check-types, test, build, make dist)를 실행한다
```

- 기대: 7개 중 7개 통과.

## 7. OKR.BEST 12.2 서버 화면 확인(SC-005, US1)

사용자가 서버 주소와 관리자 계정을 대화로 준다. **주소·계정은 저장소·`verification.md`·커밋 메시지에 쓰지 않는다.** `verification.md`에는 "사용자 제공 12.2 서버"와 서버 판만 적는다.

1. 기존 `com.mattermost.badges`가 켜져 있으면 끈다(같은 명령·봇·테이블).
2. `dist/com.okrbest.badges-0.2.2.tar.gz`를 시스템 콘솔에서 업로드하고 활성화한다. 기대: 오류 없이 켜진다(US1 시나리오 1).
3. 브라우저 개발자 도구 콘솔을 연 채 다섯 화면을 연다(US1 시나리오 2).
   - RHS 배지 목록(스크롤 포함, `react-custom-scrollbars`)
   - 프로필 팝오버의 배지(툴팁 포함, `react-bootstrap`)
   - 채널 헤더 버튼
   - 앱 바 아이콘
   - 배지 부여 다이얼로그
4. 슬래시 명령으로 배지를 부여하고 받은 사람의 목록에서 확인한다(US1 시나리오 3).
5. 기대: 화면 모양·동작이 갱신 전과 같고, 콘솔에 `com.okrbest.badges` 관련 오류가 0건이다.
6. 12.2 미만 서버가 없으면 US1 시나리오 4는 미검증으로 남기고 2절의 `min_server_version` 값으로 대신 기록한다.

화면이 깨지면(스크롤바·툴팁 등) 구현을 멈추고 교체 여부를 사용자에게 묻는다.

## 8. 워크플로 구성(SC-007)

```bash
node .specify/scripts/check-workflow-wiring.mjs   # Workflow wiring OK: 3 integrations × 11 skills (fork)
```
