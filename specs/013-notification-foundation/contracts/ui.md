# Contract: 호스트 설정 창의 "칭찬" 칸

화면은 호스트가 그린다. 플러그인은 `registerUserSettings`로 설정 형식만 넘긴다. 호스트 형식은 `webapp/channels/src/types/plugins/user_settings.ts`(OKR.BEST 코어)를 따른다.

## 등록 조건

- 웹앱 종류 목록(`webapp/src/notifications/kinds.ts`)이 비어 있으면 등록하지 않는다. 칸이 보이지 않는다(FR-015, 013의 상태).
- 호스트 registry에 `registerUserSettings`가 없으면 등록하지 않는다.
- 등록은 플러그인 시작 때 한 번, 현재 사용자의 언어로 문구를 만든다(다른 메뉴 등록과 같다).

## 형식

```text
id:      com.okrbest.badges
uiName:  rr.notify.settings.name
icon:    플러그인 아이콘(앱 바와 같은 그림)
sections:  (종류마다 한 섹션)
  - title: <종류의 제목 메시지 ID>
    settings:
      - type: radio
        name: notify_<kind>
        helpText: <종류의 설명 메시지 ID>
        default: on
        options:
          - value: on   text: rr.notify.settings.on
          - value: off  text: rr.notify.settings.off
```

| 키 | ko | en |
|---|---|---|
| `rr.notify.settings.name` | 칭찬 | Recognition |
| `rr.notify.settings.on` | 받기 | On |
| `rr.notify.settings.off` | 받지 않기 | Off |

- 종류마다 섹션을 따로 둔다. 호스트는 닫힌 섹션에 첫 설정의 값만 요약해 보이므로(`plugin_setting.tsx`), 여러 종류를 한 섹션에 두면 다른 종류를 꺼도 요약에 보이지 않는다(T015 리뷰).
- 섹션 제목은 서로 달라야 한다(호스트 규칙). 종류의 제목이 서로 다르면 된다.
- 종류의 제목·설명 메시지 ID는 각 종류가 `kinds.ts`에 적고 웹앱 i18n에 ko·en으로 더한다(FR-016).
- `onSubmit`은 쓰지 않는다. 호스트가 환경설정에 저장하고 모든 기기에 적용된다.

## 시각 규칙

호스트 설정 창이 모양을 정하므로 플러그인 스타일은 없다. 아이콘은 앱 바 아이콘과 같은 파일을 써서 OKR.BEST 디자인과 맞춘다(원칙 IX).
