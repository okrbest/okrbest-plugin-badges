# 계약: 화면

## 칭찬 관리 > 설정 탭(팀 관리자)

기존 칭찬 채널·시간대·리더 직책 칸 아래, 마지막 변경 표시 위에 두 묶음을 더한다. 저장 버튼은 기존 하나다.

```text
주간 감사 타임                                   ← legend
  [✓] 매주 감사 타임 열기
      칭찬 채널에 시작 안내, 2시간 뒤 참여 수, 마감 때 이번 주 요약을 올려요.   ← 도움말
  요일  [금요일 ▾]   시작 [15:00 ▾]   마감 [18:00 ▾]
  (칭찬 채널이 없을 때) 칭찬 채널을 정해야 감사 타임이 올라가요.

개인 주간 요약                                   ← legend
  [✓] 월요일 오전 9시에 지난주 받은 칭찬을 DM으로 보내기
      받은 칭찬이 있는 사람에게만 가요. 구성원은 설정 > 칭찬에서 끌 수 있어요.
```

- 묶음은 `fieldset`과 `legend`다. 요일·시각은 `label`이 붙은 `select`다.
- 시각 목록은 00:00~23:30, 30분 단위, 24시간제 표기다. 저장된 값이 30분 단위가 아니면 그 값도 목록에 넣는다.
- 감사 타임을 끄면 요일·시각 칸은 보이지만 비활성(`disabled`)이다.
- 마감이 시작과 같거나 앞이면 저장을 막고 칸 아래 오류를 보인다(`rr.settings.thanks.order_error`). 서버 오류(`field: thanks_time`)도 같은 자리에 보이고 포커스는 마감 칸으로 간다.
- 서버 응답에 `thanks_time`·`weekly_summary`가 없으면(예전 서버) 두 묶음을 보이지 않고 PUT에서 뺀다.

## 칭찬 관리 > 설정 탭(구성원)

기존 "팀 관리자만 바꿀 수 있어요" 안내 아래에 읽기 전용 줄을 더한다.

```text
주간 감사 타임: 매주 금요일 15:00~18:00        (꺼져 있으면 "꺼짐")
개인 주간 요약: 켜짐
```

## 설정 창(구성원, 호스트)

013 계약대로 "칭찬" 칸에 종류 하나가 나타난다.

| 키 | ko | en |
|---|---|---|
| `rr.notify.weekly_summary.title` | 개인 주간 요약 | Weekly summary |
| `rr.notify.weekly_summary.help` | 지난주 받은 칭찬을 월요일 아침 DM으로 받아요. | Get last week's recognition as a DM on Monday morning. |

## 웹앱 문구

새 키는 `webapp/i18n/{ko,en}.json`에 함께 더한다(`rr.settings.thanks.*`, `rr.settings.summary.*`, `rr.notify.weekly_summary.*`). 요일 이름은 `Intl.DateTimeFormat`(사용자 언어, `weekday: 'long'`)으로 만든다.

## 스타일

기존 `RecognitionAdmin__*` 클래스를 쓴다. 시각·요일 칸을 한 줄에 놓는 배치가 필요하면 `recognition_admin.scss`에 클래스 하나를 더하고 간격은 `spec-docs/design.md` "쓰는 값"(8·12·16)에서만 고른다. 고치면 `cd webapp && npx jest src/styles`를 돌린다.
