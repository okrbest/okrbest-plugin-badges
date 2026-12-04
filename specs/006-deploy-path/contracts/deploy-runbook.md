# Contract: 운영 배포 절차 문서(`spec-docs/deploy.md`)

문서가 담아야 할 절과 각 절의 필수 내용이다. 서버 주소·토큰·계정 값은 어디에도 적지 않고 `<서버 주소>` 같은 자리 표시나 환경변수 이름만 쓴다.

| 절 | 필수 내용 | 근거 |
|---|---|---|
| 개요 | 운영본 = GitHub 릴리스 파일. `make deploy`·직접 빌드한 파일은 운영에 올리지 않는다 | FR-010, R6 |
| 새 버전 만들기 | 일반 PR로 `plugin.json` `version`·`release_notes_url` 변경 → `make apply` → rebase merge → 그 `master` 커밋에 `git tag vX.Y.Z` → 태그 푸시. 실패 이유(형식·버전·`master`·기존 릴리스)와 대처, 실패한 초안 지우기 | FR-011, R4 |
| 릴리스 받기·확인 | 번들과 `.sha256` 둘 다 받기, `sha256sum -c` 통과 확인. 둘 중 하나라도 없는 릴리스는 쓰지 않는다 | US2-4, Edge Case |
| 업로드 가: 시스템 콘솔 | 플러그인 관리에서 업로드·활성화 | US2-1 |
| 업로드 나: 토큰 | `MM_SERVICESETTINGS_SITEURL` 설정, `read -s MM_ADMIN_TOKEN`·`export`, `./build/bin/pluginctl deploy com.okrbest.badges <파일>`, 끝나면 `unset`. 대안 `mmctl plugin add --force` + `enable` | US2-2, FR-009 |
| 확인 | ID `com.okrbest.badges`, 버전 = 릴리스, 활성 상태. 원본 ID `com.mattermost.badges`가 켜져 있으면 끄기 | US2-1, Edge Case |
| 되돌리기 | 이전 릴리스 파일을 받아 같은 업로드·확인 반복 | US2-3 |
| 기록 | 누가 언제 어느 버전을 올렸는지는 저장소 밖(운영 기록)에 남긴다. 주소·토큰은 적지 않는다 | FR-009 |

README와 `spec-docs/recognition/HANDOFF.md`에서 이 문서로 링크한다(FR-013).
