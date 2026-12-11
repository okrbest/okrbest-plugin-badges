# 계약: 화면

## 칭찬 관리 > 설정 탭(팀 관리자)

014의 "개인 주간 요약" 묶음 아래, 마지막 변경 표시 위에 묶음 하나를 더한다. 저장 버튼은 기존 하나다.

```text
리더 독려                                         ← legend
  [✓] 격주 월요일 오전 10시에 리더에게 칭찬을 받지 못한 팀원 알려 주기
      리더 직책을 가진 사람에게만 가요. 리더는 설정 > 칭찬에서 끌 수 있어요.   ← 도움말
  (조직 정보가 없거나 리더 직책이 비어 있을 때)
      리더 직책을 정해야 리더 독려가 가요.
```

- 묶음은 `fieldset`과 `legend`, 체크박스는 감싼 `label`이다(014와 같다).
- 안내 조건은 폼에서 고른 리더 직책이 비었거나 응답의 `org.available`이 거짓일 때다. 저장은 막지 않는다.
- 서버 응답에 `leader_nudge`가 없으면(예전 서버) 묶음을 보이지 않고 PUT에서 뺀다.

## 칭찬 관리 > 설정 탭(구성원)

014 읽기 전용 줄 아래에 한 줄을 더한다.

```text
리더 독려: 켜짐                                  (꺼져 있으면 "꺼짐")
```

## 설정 창(구성원, 호스트)

013 계약대로 "칭찬" 칸에 종류 하나가 더 나타난다. 리더가 아닌 사람에게도 보인다.

| 키 | ko | en |
|---|---|---|
| `rr.notify.leader_nudge.title` | 리더 독려 | Leader nudge |
| `rr.notify.leader_nudge.help` | 리더에게만 가요. 격주 월요일에 칭찬을 받지 못한 팀원을 알려 줘요. | Sent to leaders only. Every other Monday, it lists teammates who have not been recognized. |

## 웹앱 문구

새 키는 `webapp/i18n/{ko,en}.json`에 함께 더한다(`rr.settings.nudge.*`, `rr.notify.leader_nudge.*`).

## 스타일

기존 `RecognitionAdmin__*` 클래스만 쓴다. 새 스타일이 필요하면 `spec-docs/design.md` "쓰는 값"에서만 고르고 `cd webapp && npx jest src/styles`를 돌린다.
