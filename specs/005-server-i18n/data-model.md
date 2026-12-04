# Data Model: 서버 다국어

이 기능은 저장 데이터(PostgreSQL 스키마, KV, `badgesmodel/`)를 바꾸지 않는다. 아래는 코드 안의 메시지 구조다.

## 메시지 카탈로그

- 파일: `server/i18n/en.json`, `server/i18n/ko.json`(바이너리에 포함)
- 형식: `[{"id": "<메시지 키>", "translation": "<문구>"}]`
- 규칙:
  - 두 파일의 키 집합이 같다.
  - 같은 키의 printf 동사 목록(인자 위치, 동사)이 같다. 한국어는 `%[n]s`로 어순을 바꿀 수 있다.
  - 문구는 비어 있지 않고 `{{`를 포함하지 않는다.
  - 영어 문구는 이 기능 전의 하드코딩 문구와 같다(명세 FR-005 예외 제외).
  - 한국어 문구는 웹앱 용어(뱃지, 유형, 부여, 회수, 구독, 사유)를 쓴다.

## 메시지 키

- 모양: `badges.server.<영역>.<항목>`, 소문자·숫자·`_`·`.`만 쓴다.
- 영역: `command`, `autocomplete`, `dialog.<다이얼로그>`, `dialog.common`, `error`, `notify`, `bot`
- 코드에서는 키를 문자열 리터럴로만 쓴다(변수 조합 금지). 테스트가 리터럴을 모아 카탈로그와 비교한다.

## 번역기와 번역 함수

- `Translator`: 두 카탈로그를 읽은 묶음. 플러그인 활성화 때 한 번 만들고, 메시지 파일 해석에 실패하면 활성화가 실패한다.
- `Func(id, args...)`: 한 언어로 고정된 번역 함수.
  - 요청 언어에 키가 있으면 그 문구, 없으면 영어 문구, 영어에도 없으면 키 문자열을 돌려준다.
  - 인자가 있으면 printf로 채운다.

## 언어 결정

| 문구 | 언어 출처 | 대체 순서 |
|---|---|---|
| 명령 응답·오류, 다이얼로그, 다이얼로그 제출 오류 | 실행한 사용자의 `Locale` | 서버 기본 언어 → 영어 |
| 부여·회수 DM | 받는 사람의 `Locale` | 서버 기본 언어 → 영어 |
| "이 채널에 알리기" 권한 없음 안내 | 부여자의 `Locale` | 서버 기본 언어 → 영어 |
| 구독·현재 채널 부여 알림 | 서버 기본 언어 | 영어 |
| 명령 정보·자동완성, 봇 프로필 | 서버 기본 언어(활성화 시점) | 영어 |

언어 맞추기: `ko`, `ko-KR` 등 → `ko`. `en`, `en-US`, 지원하지 않는 언어 → `en`.

## 알려진 오류

| 오류 | 출처 | 영어 문구 |
|---|---|---|
| `sqlstore.ErrBadgeNotFound` | 저장소 | `badge not found` |
| `sqlstore.ErrTypeNotFound` | 저장소 | `type not found` |
| `errInvalidBadge` | `server/store.go` | `invalid badge` |
| `errMissingBadgeType` | `server/store.go` | `missing badge type` |
| 명령 인자 해석 오류 4종 | pflag 문구 형식 | pflag 원문과 같다 |
| 사용자 이름 조회 실패 | 호출 위치 | `Error getting user %s.` |

나머지 오류는 원문을 서버 로그에 남기고 알 수 없는 오류 문구(`An unknown error occurred. Please talk to your system administrator for help.`)를 보낸다.
