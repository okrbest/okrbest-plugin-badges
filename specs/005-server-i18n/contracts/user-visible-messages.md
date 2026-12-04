# 계약: 사용자에게 보이는 서버 문구

이 기능이 지키는 바깥 계약이다. 메시지 구조는 [data-model.md](../data-model.md)에 있다.

## 바뀌지 않는 것

- 슬래시 명령 트리거 `/badges`, 하위 명령(`create badge|type`, `edit badge|type`, `grant`, `ungrant`, `subscription create|remove`, `test-clean`), 인자 이름(`--id`, `--type`, `--badge`, `--user`, `--date`, `--reason`)
- 자동완성의 명령 경로와 동적 목록 URL(`getAutocompletePath`)
- 다이얼로그 URL, 필드 이름(`DialogField*`), 선택지 값, `State` 값, 불리언 값(`TrueString`·`FalseString`)
- 플러그인 HTTP API 경로·요청·응답 JSON(`writeAPIError` 포함)
- 봇 사용자 이름(`badges`)
- 영어 사용자가 받는 문구. 예외:
  - 배지 수정 다이얼로그 제목: `Create badge` → `Edit badge`
  - 사용자 이름 조회 실패: 내부 원문 → `Error getting user %s.`
  - 예상하지 못한 오류: 내부 원문 → `An unknown error occurred. Please talk to your system administrator for help.`(명령은 이미 이 문구. 다이얼로그와 명령의 `isUserError=true` 원문 경로가 바뀐다)
  - 회수 다이얼로그의 부여 시각 해석 실패: `invalid grant time: <해석 오류 원문>` → `invalid grant time`(원문은 로그로. 다이얼로그가 넣은 값이라 정상 경로에서는 보이지 않는다. 구현 중 추가, verification.md T021·T022)

## 바뀌는 것(언어별 문구)

| 화면 | 문구 | 언어 |
|---|---|---|
| 명령 응답 | 도움말, 하위 명령 안내, 성공·오류 응답, `__Error: %s__` 감싸기, 데이터 정리 응답 | 실행한 사용자 |
| 다이얼로그 | 제목, 안내(`IntroductionText`), 제출 버튼, 필드 `DisplayName`·`HelpText`·`Placeholder`, 고정 선택지 `Text` | 연 사용자 |
| 다이얼로그 제출 | `Error: %s` 감싸기, 전체 오류, 필드 오류 | 제출한 사용자 |
| 부여·회수 DM | 첨부 제목, 본문, `Why?` 머리말 | 받는 사람 |
| 권한 없음 안내 | "이 채널에 알리기" 권한 없음 | 부여자 |
| 채널 부여 알림 | 첨부 제목, 본문, `Why?` 머리말 | 서버 기본 |
| 명령 등록·자동완성 | `DisplayName`, `Description`, `AutoCompleteDesc`, `AutoCompleteHint`, 하위 명령·인자 설명·힌트 | 서버 기본(활성화 시점) |
| 봇 프로필 | 표시 이름, 설명 | 서버 기본(활성화 시점) |
| 웹앱 수여자 목록 | 부여자를 찾지 못한 표시 | 웹앱 언어 |

## 번역하지 않는 것

- 사용자 입력: 뱃지·유형 이름, 설명, 이미지 이름, 사유, 사용자 이름
- 동적 선택지의 표시 문구(뱃지·유형 이름)
- 서버 로그
- `plugin.json` 이름·설명·시스템 콘솔 설정 문구
