# 운영 배포 절차

이 플러그인은 OKR.BEST 서버 이미지에 들어 있지 않다(서버 spec 034). 운영 서버의 파일 저장소에 업로드해서 설치하고, 업로드한 플러그인은 서버를 다시 시작해도 남는다.

이 문서는 릴리스를 만들고 번들을 올리는 손순서다. 올리기 전에 볼 것, 올린 뒤의 상태 확인, 정기 작업, 장애 대응, 스키마를 되돌리는 계획은 [운영 안내](operations.md)에 있다.

## 개요

- 운영에 올리는 파일은 [GitHub 릴리스](https://github.com/okrbest/okrbest-plugin-badges/releases)에 첨부된 `com.okrbest.badges-<버전>.tar.gz`뿐이다. 이 파일은 PR과 같은 품질 게이트를 통과한 뒤 만들어진다
- 직접 빌드한 `dist/` 파일이나 `make deploy`는 운영에 쓰지 않는다. `make deploy`는 받은 파일이 아니라 그 자리에서 새로 빌드한 파일을 올린다
- 운영 서버는 하나다. 별도 스테이징은 없으므로 처음 올리는 버전은 로컬 OKR.BEST 12.2 서버에서 같은 파일로 먼저 확인한다
- 서버 주소, 관리자 토큰, 계정은 이 문서·저장소·이슈·PR·채팅 기록에 적지 않는다. 실행할 때 그 셸에서만 입력한다

## 새 버전 만들기

1. 작업 브랜치에서 `plugin.json`의 `version`을 올리고, `release_notes_url`의 태그도 같은 버전으로 바꾼다. 이어서 `make apply`로 `server/manifest.go`를 다시 만든다
2. 일반 PR로 검사를 통과시키고 rebase merge로 `master`에 반영한다
3. 반영된 `master` 커밋에 태그를 달아 푸시한다

   ```bash
   git fetch origin
   git tag vX.Y.Z origin/master
   git push origin vX.Y.Z
   ```

4. Actions의 `Release` 실행이 `guard` → `checks` → `release` 순서로 끝나면, 같은 이름의 릴리스에 번들과 `.sha256` 파일이 붙어 공개된다

`guard`가 실패하면 릴리스는 만들어지지 않는다. 실패 이유와 대처는 다음과 같다.

| 메시지 | 원인 | 대처 |
|---|---|---|
| `invalid tag format` | 태그가 `vX.Y.Z` 형식이 아니다 | 원격 태그를 지우고(`git push origin :refs/tags/<태그>`) 올바른 이름으로 다시 단다 |
| `does not match plugin.json version` | 태그와 `plugin.json` 버전이 다르다 | 태그를 지운다. 버전을 올리는 PR을 먼저 반영한 뒤 다시 단다 |
| `is not on origin/master` | 태그 커밋이 `master`에 없다(작업 브랜치 커밋 등) | 태그를 지우고 `master`에 반영된 커밋에 다시 단다 |
| `already exists` | 같은 이름의 릴리스가 이미 있다 | 기존 릴리스는 고치지 않는다. 버전을 올려(`X.Y.Z+1`) 새로 만든다 |
| `cannot check release` | GitHub 조회 오류 | 잠시 뒤 실패한 실행을 다시 실행한다 |

`release` 작업이 실패하면 초안(draft) 릴리스가 남을 수 있다(`guard`·`checks`가 실패하면 `release`는 실행되지 않아 초안도 없다). 초안은 운영에 쓰지 않는다. 같은 태그의 초안이 남아 있으면 다음 실행의 `release`가 `draft release … already exists`로 멈춘다. 원인을 고친 뒤 GitHub의 릴리스 화면에서 그 초안을 지우고 실행을 다시 한다.

다시 실행할 때는 "Re-run all jobs"를 쓴다. 검사를 통과한 번들은 실행 산출물로 하루만 보관되므로, 하루가 지난 뒤 실패한 작업만 다시 실행하면 번들을 받지 못해 실패한다. `release`가 `tag … now points at …`로 멈췄다면 실행 도중 태그가 다른 커밋으로 옮겨진 것이다. 태그를 의도한 커밋에 다시 달고 새로 실행한다.

## 릴리스 받기·확인

번들과 체크섬 파일 둘 다 받는다. 둘 중 하나라도 없는 릴리스는 쓰지 않는다.

```bash
gh release download vX.Y.Z --repo okrbest/okrbest-plugin-badges --dir badges-vX.Y.Z
cd badges-vX.Y.Z
sha256sum -c com.okrbest.badges-X.Y.Z.tar.gz.sha256
```

`OK`가 나와야 다음 단계로 간다. 브라우저로 받았다면 같은 폴더에서 `sha256sum -c`만 실행한다.

## 업로드 가: 시스템 콘솔

1. 운영 서버에 시스템 관리자로 로그인한다
2. 시스템 콘솔 → 플러그인 → 플러그인 관리 → 플러그인 업로드에서 확인한 `.tar.gz`를 올린다. 같은 ID가 이미 있으면 바꿀지 묻는다. 바꾼다
3. 목록에서 `com.okrbest.badges`를 활성화한다

플러그인 업로드가 꺼져 있으면(`PluginSettings.EnableUploads`) 업로드 버튼이 보이지 않는다. 이 설정은 서버 운영자가 정한다.

## 업로드 나: 관리자 토큰

저장소를 받은 컴퓨터에서 `pluginctl`을 쓴다. 이 명령은 강제 업로드(같은 ID 덮어쓰기)와 활성화를 함께 한다. 저장소 루트에서 `(cd build/pluginctl && go build -o ../bin/pluginctl)`로 `build/bin/pluginctl`을 만든다(Go 필요).

> **주의**: `pluginctl`은 먼저 이 컴퓨터의 로컬 모드 소켓(기본 `/var/tmp/mattermost_local.socket`)에 연결을 시도한다. 소켓이 있으면 운영 서버가 아니라 그 로컬 서버에 올라간다. 로컬 서버가 실행 중인 컴퓨터라면 존재하지 않는 경로를 `MM_LOCALSOCKETPATH`로 준다. 그러면 소켓 연결이 실패하고 아래 토큰 방식으로 넘어간다. 실행 로그의 `Authenticating using token against ...` 줄로 대상을 확인한다.

```bash
read -r MM_SERVICESETTINGS_SITEURL && export MM_SERVICESETTINGS_SITEURL   # 운영 서버 주소를 입력한다
export MM_LOCALSOCKETPATH=/nonexistent       # 로컬 서버가 있는 컴퓨터에서만
read -rs MM_ADMIN_TOKEN && export MM_ADMIN_TOKEN   # 입력이 화면·셸 기록에 남지 않는다
./build/bin/pluginctl deploy com.okrbest.badges <받은 폴더>/com.okrbest.badges-X.Y.Z.tar.gz
unset MM_ADMIN_TOKEN MM_SERVICESETTINGS_SITEURL MM_LOCALSOCKETPATH
```

토큰은 시스템 관리자의 개인 액세스 토큰이다. 명령줄 인자나 파일에 적지 않는다.

`pluginctl`을 권장한다. `mmctl`을 써야 한다면 토큰을 명령줄에 쓰지 않도록 `--access-token-file`로 로그인한다. `mmctl auth login`은 토큰을 사용자 설정 파일에 저장하므로 작업이 끝나면 지운다.

```bash
umask 077; tf=$(mktemp); read -rs tok && printf '%s' "$tok" > "$tf"; unset tok
read -r site                                   # 운영 서버 주소를 입력한다
mmctl auth login "$site" --name okrbest-prod --access-token-file "$tf"; rm -f "$tf"
mmctl plugin add --force com.okrbest.badges-X.Y.Z.tar.gz
mmctl plugin enable com.okrbest.badges
mmctl auth delete okrbest-prod
```

## 확인

- 시스템 콘솔 플러그인 관리 또는 `mmctl plugin list`에서 `com.okrbest.badges`가 받은 릴리스와 같은 버전으로 **활성** 상태다
- 원본 Badges 플러그인(`com.mattermost.badges`)이 켜져 있지 않다. 켜져 있으면 끄고 제거한다. 두 플러그인은 같은 `/badges` 명령과 `badges` 봇을 쓴다
- 아무 채널에서 `/badges`를 입력하면 명령 도움말이 나온다
- 판과 스키마가 맞는지, 정기 작업이 걸렸는지는 [운영 안내 3절](operations.md#3-올린-뒤-확인)의 상태 조회로 본다

## 되돌리기

1. 이전 버전 릴리스의 번들과 체크섬을 받아 [릴리스 받기·확인](#릴리스-받기확인)을 한다
2. 위의 업로드(가 또는 나)를 같은 방법으로 반복한다. 같은 ID라 덮어쓴다
3. [확인](#확인)에서 버전이 이전 릴리스로 돌아왔는지 본다

플러그인을 되돌려도 새 버전이 실행한 데이터베이스 마이그레이션은 되돌려지지 않는다. 0.3.0의 마이그레이션은 `000001_init` 하나이고, 그 뒤 판은 `000002`부터 `000019`까지를 더한다. 이전 판이 바뀐 스키마에서 켜지는지, 스키마까지 내려야 하는지, 내리면 무엇을 잃는지는 [운영 안내 6절](operations.md#6-되돌리기)에 있다.

**0.3.0보다 뒤의 판을 올린 서버에는 0.3.0 번들을 다시 올려도 켜지지 않는다.** 올리기 전에 운영 안내 6절의 "0.3.0으로 돌아가기"를 읽고 DB 백업을 받는다.

## 기록

누가, 언제, 어느 릴리스를 올렸는지는 운영 기록(저장소 밖)에 남긴다. 주소와 토큰은 적지 않는다.
