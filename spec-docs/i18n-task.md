# Badges 플러그인 다국어(i18n) 지원 작업 내역

> okrbest-plugin-agents 프로젝트의 다국어 지원 방식을 참조하여 작성된 상세 작업 내역입니다.

## 실제 서버 구조(0-5, `specs/005-server-i18n/`)

서버 다국어는 아래 구조로 구현한다. 이 문서의 3장·부록 B와 다른 점은 이 절이 우선한다.

| 항목 | 이 문서(3장·B.2·B.3) | 실제 구조 | 이유 |
|---|---|---|---|
| 위치 | 저장소 루트 `i18n/` | `server/i18n/`(`i18n.go`, `en.json`, `ko.json`) | Makefile의 lint·테스트 범위가 `./server/...`라서 품질 게이트 안에 둔다 |
| 영어 원본 | 코드의 `defaultMessage` + `en.json` | `en.json` 하나. 코드는 키만 쓴다(`T(id, args...)`) | 영어를 두 곳에 두면 어긋난다. 누락은 테스트가 잡는다 |
| 키 | `badges.error.*`, `badges.success.*` 등 | `badges.server.<영역>.<항목>`(`command`, `autocomplete`, `dialog.*`, `error`, `notify`, `bot`) | 웹앱 키와 구분한다 |
| 파일 형식 | 배열 `[{id, translation}]` | 같음(go-i18n v2.7.0이 v1 형식으로 읽음) | |
| 언어 | 사용자 `Locale` | 받는 사람이 정해진 문구는 그 사용자, 채널 알림·명령 등록·봇 프로필은 서버 기본 언어. 비었거나 지원하지 않으면 영어 | 명세 FR-002~004 |
| 검사 | 없음 | `server/i18n` 테스트가 두 언어 키 집합, printf 동사, 빈 문구, 코드의 키 리터럴과 카탈로그 일치를 확인 | 명세 FR-013 |

## 목차

1. [현재 상태 분석](#1-현재-상태-분석)
2. [참조 프로젝트 분석 (okrbest-plugin-agents)](#2-참조-프로젝트-분석-okrbest-plugin-agents)
3. [서버 측 i18n 구현 작업](#3-서버-측-i18n-구현-작업)
4. [웹앱 측 i18n 구현 작업](#4-웹앱-측-i18n-구현-작업)
5. [번역 문자열 목록](#5-번역-문자열-목록)
6. [작업 체크리스트](#6-작업-체크리스트)

---

## 1. 현재 상태 분석

### 1.1 서버 측 (Go)

| 항목            |  상태   | 설명                                 |
| --------------- | :-----: | ------------------------------------ |
| i18n 패키지     | ❌ 없음 | go-i18n 패키지 미사용                |
| 번역 파일       | ❌ 없음 | JSON 번역 파일 없음                  |
| 메시지 하드코딩 | ⚠️ 있음 | 모든 사용자 메시지가 영어로 하드코딩 |

**하드코딩된 서버 메시지 예시:**

```go
// server/api.go
dialogError(w, "this type does not exist", nil)
dialogError(w, "you have no permissions to create this badge", nil)
fmt.Sprintf("Badge `%s` created.", toCreate.Name)
```

### 1.2 웹앱 측 (React/TypeScript)

| 항목              |   상태    | 설명                             |
| ----------------- | :-------: | -------------------------------- |
| react-intl        | ❌ 미사용 | 패키지 미설치                    |
| @types/react-intl | ✅ 설치됨 | 타입 정의만 존재                 |
| i18n 폴더         |  ⚠️ 존재  | `webapp/i18n/en.json` 빈 파일    |
| 메시지 하드코딩   |  ⚠️ 있음  | 모든 UI 텍스트가 영어로 하드코딩 |

**하드코딩된 웹앱 메시지 예시:**

```tsx
// webapp/src/components/rhs/all_badges.tsx
<div className='AllBadges'>{'Loading...'}</div>
<div className='AllBadges'>{'No badges yet.'}</div>
<div><b>{'All badges'}</b></div>
```

---

## 2. 참조 프로젝트 분석 (okrbest-plugin-agents)

### 2.1 서버 측 구조

```
okrbest-plugin-agents/
└── i18n/
    ├── i18n.go      # i18n 초기화 및 헬퍼 함수
    ├── en.json      # 영어 번역
    └── es.json      # 스페인어 번역
```

**i18n.go 구현:**

```go
package i18n

import (
    "embed"
    "fmt"
    "github.com/nicksnyder/go-i18n/v2/i18n"
    "golang.org/x/text/language"
)

//go:embed *.json
var i18nFiles embed.FS

type TranslationFunc func(translationId string, defaultMessage string, params ...any) string
type Bundle i18n.Bundle

func Init() *Bundle {
    bundle := i18n.NewBundle(language.English)
    _, _ = bundle.LoadMessageFileFS(i18nFiles, "i18n/es.json")
    return (*Bundle)(bundle)
}

func LocalizerFunc(bundle *Bundle, lang string) TranslationFunc {
    localizer := i18n.NewLocalizer((*i18n.Bundle)(bundle), lang)
    return func(translationId string, defaultMessage string, params ...any) string {
        // 번역 로직
    }
}
```

**번역 JSON 형식:**

```json
[
    {
        "id": "agents.no_longer_access_error",
        "translation": "Sorry, you no longer have access to the original thread."
    }
]
```

### 2.2 웹앱 측 구조

**package.json 의존성:**

```json
{
    "dependencies": {
        "react-intl": "6.6.2"
    },
    "devDependencies": {
        "@formatjs/cli": "6.6.3",
        "babel-plugin-formatjs": "10.5.37"
    },
    "scripts": {
        "i18n-extract": "formatjs extract"
    }
}
```

**컴포넌트에서 사용:**

```tsx
import { useIntl } from "react-intl";

function Component() {
    const intl = useIntl();
    return (
        <input
            placeholder={intl.formatMessage({ defaultMessage: "Reply..." })}
        />
    );
}
```

---

## 3. 서버 측 i18n 구현 작업

### 3.1 파일 생성

#### 3.1.1 `i18n/i18n.go` 생성

```go
// Copyright (c) 2023-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package i18n

import (
    "embed"
    "fmt"

    "github.com/nicksnyder/go-i18n/v2/i18n"
    "golang.org/x/text/language"
)

//go:embed *.json
var i18nFiles embed.FS

type TranslationFunc func(translationId string, defaultMessage string, params ...any) string

type Bundle i18n.Bundle

func Init() *Bundle {
    bundle := i18n.NewBundle(language.English)
    // 추가 언어 로드
    _, _ = bundle.LoadMessageFileFS(i18nFiles, "i18n/ko.json")
    return (*Bundle)(bundle)
}

func LocalizerFunc(bundle *Bundle, lang string) TranslationFunc {
    localizer := i18n.NewLocalizer((*i18n.Bundle)(bundle), lang)

    return func(translationId string, defaultMessage string, params ...any) string {
        msg := localizer.MustLocalize(&i18n.LocalizeConfig{
            DefaultMessage: &i18n.Message{
                ID:    translationId,
                Other: defaultMessage,
            },
        })
        if len(params) > 0 {
            return fmt.Sprintf(msg, params...)
        }
        return msg
    }
}
```

#### 3.1.2 `i18n/en.json` 생성

```json
[
    {
        "id": "badges.error.type_not_exist",
        "translation": "This type does not exist"
    },
    {
        "id": "badges.error.no_permission_create_badge",
        "translation": "You have no permissions to create this badge"
    },
    {
        "id": "badges.error.no_permission_create_type",
        "translation": "You have no permissions to create a type"
    },
    {
        "id": "badges.error.no_permission_edit_type",
        "translation": "You have no permissions to edit this type"
    },
    {
        "id": "badges.error.no_permission_grant_badge",
        "translation": "You have no permissions to grant this badge"
    },
    {
        "id": "badges.error.badge_not_found",
        "translation": "Badge not found"
    },
    {
        "id": "badges.error.user_not_found",
        "translation": "User not found"
    },
    {
        "id": "badges.error.cannot_find_user",
        "translation": "Cannot find user %s. Error: %v"
    },
    {
        "id": "badges.error.cannot_get_type",
        "translation": "Cannot get type"
    },
    {
        "id": "badges.error.cannot_get_badge",
        "translation": "Cannot get badge"
    },
    {
        "id": "badges.error.cannot_grant_badge",
        "translation": "Cannot grant badge"
    },
    {
        "id": "badges.error.missing_badge_type",
        "translation": "Missing badge type"
    },
    {
        "id": "badges.success.badge_created",
        "translation": "Badge `%s` created."
    },
    {
        "id": "badges.success.type_created",
        "translation": "Type `%s` created."
    },
    {
        "id": "badges.success.badge_updated",
        "translation": "Badge `%s` updated."
    },
    {
        "id": "badges.success.type_updated",
        "translation": "Type `%s` updated."
    },
    {
        "id": "badges.success.badge_granted",
        "translation": "Badge `%s` granted to @%s."
    },
    {
        "id": "badges.success.subscription_added",
        "translation": "Subscription added"
    },
    {
        "id": "badges.success.subscription_removed",
        "translation": "Subscription removed"
    },
    {
        "id": "badges.notify.badge_received",
        "translation": "You received the badge \"%s\" from @%s!"
    },
    {
        "id": "badges.notify.badge_granted_channel",
        "translation": "@%s received the badge \"%s\" from @%s!"
    }
]
```

#### 3.1.3 `i18n/ko.json` 생성

```json
[
    {
        "id": "badges.error.type_not_exist",
        "translation": "해당 타입이 존재하지 않습니다"
    },
    {
        "id": "badges.error.no_permission_create_badge",
        "translation": "이 배지를 생성할 권한이 없습니다"
    },
    {
        "id": "badges.error.no_permission_create_type",
        "translation": "타입을 생성할 권한이 없습니다"
    },
    {
        "id": "badges.error.no_permission_edit_type",
        "translation": "이 타입을 편집할 권한이 없습니다"
    },
    {
        "id": "badges.error.no_permission_grant_badge",
        "translation": "이 배지를 부여할 권한이 없습니다"
    },
    {
        "id": "badges.error.badge_not_found",
        "translation": "배지를 찾을 수 없습니다"
    },
    {
        "id": "badges.error.user_not_found",
        "translation": "사용자를 찾을 수 없습니다"
    },
    {
        "id": "badges.error.cannot_find_user",
        "translation": "사용자 %s를 찾을 수 없습니다. 오류: %v"
    },
    {
        "id": "badges.error.cannot_get_type",
        "translation": "타입을 가져올 수 없습니다"
    },
    {
        "id": "badges.error.cannot_get_badge",
        "translation": "배지를 가져올 수 없습니다"
    },
    {
        "id": "badges.error.cannot_grant_badge",
        "translation": "배지를 부여할 수 없습니다"
    },
    {
        "id": "badges.error.missing_badge_type",
        "translation": "배지 타입이 누락되었습니다"
    },
    {
        "id": "badges.success.badge_created",
        "translation": "배지 `%s`가 생성되었습니다."
    },
    {
        "id": "badges.success.type_created",
        "translation": "타입 `%s`가 생성되었습니다."
    },
    {
        "id": "badges.success.badge_updated",
        "translation": "배지 `%s`가 업데이트되었습니다."
    },
    {
        "id": "badges.success.type_updated",
        "translation": "타입 `%s`가 업데이트되었습니다."
    },
    {
        "id": "badges.success.badge_granted",
        "translation": "배지 `%s`가 @%s에게 부여되었습니다."
    },
    {
        "id": "badges.success.subscription_added",
        "translation": "구독이 추가되었습니다"
    },
    {
        "id": "badges.success.subscription_removed",
        "translation": "구독이 제거되었습니다"
    },
    {
        "id": "badges.notify.badge_received",
        "translation": "@%s님으로부터 \"%s\" 배지를 받았습니다!"
    },
    {
        "id": "badges.notify.badge_granted_channel",
        "translation": "@%s님이 @%s님으로부터 \"%s\" 배지를 받았습니다!"
    }
]
```

### 3.2 파일 수정

#### 3.2.1 `go.mod` 의존성 추가

```go
require (
    // 기존 의존성...
    github.com/nicksnyder/go-i18n/v2 v2.2.1
    golang.org/x/text v0.14.0
)
```

#### 3.2.2 `server/plugin.go` 수정

```go
import (
    // 기존 import...
    "github.com/larkox/mattermost-plugin-badges/i18n"
)

type Plugin struct {
    // 기존 필드...
    i18nBundle *i18n.Bundle  // 추가
}

func (p *Plugin) OnActivate() error {
    // 기존 코드...
    p.i18nBundle = i18n.Init()  // 추가
    return nil
}

// 헬퍼 함수 추가
func (p *Plugin) getTranslationFunc(userID string) i18n.TranslationFunc {
    locale := "en"
    if user, err := p.API.GetUser(userID); err == nil && user.Locale != "" {
        locale = user.Locale
    }
    return i18n.LocalizerFunc(p.i18nBundle, locale)
}
```

#### 3.2.3 `server/api.go` 수정 예시

**변경 전:**

```go
func (p *Plugin) dialogCreateBadge(w http.ResponseWriter, r *http.Request, userID string) {
    // ...
    if !canCreateBadge(user, p.badgeAdminUserID, t) {
        dialogError(w, "you have no permissions to create this badge", nil)
        return
    }
    // ...
    p.mm.Post.SendEphemeralPost(userID, &model.Post{
        UserId:    p.BotUserID,
        ChannelId: req.ChannelId,
        Message:   fmt.Sprintf("Badge `%s` created.", toCreate.Name),
    })
}
```

**변경 후:**

```go
func (p *Plugin) dialogCreateBadge(w http.ResponseWriter, r *http.Request, userID string) {
    T := p.getTranslationFunc(userID)  // 번역 함수 획득
    // ...
    if !canCreateBadge(user, p.badgeAdminUserID, t) {
        dialogError(w, T("badges.error.no_permission_create_badge", "You have no permissions to create this badge"), nil)
        return
    }
    // ...
    p.mm.Post.SendEphemeralPost(userID, &model.Post{
        UserId:    p.BotUserID,
        ChannelId: req.ChannelId,
        Message:   T("badges.success.badge_created", "Badge `%s` created.", toCreate.Name),
    })
}
```

---

## 4. 웹앱 측 i18n 구현 작업

### 4.1 패키지 설치

```bash
cd webapp
npm install react-intl
npm install --save-dev @formatjs/cli babel-plugin-formatjs
```

### 4.2 파일 생성

#### 4.2.1 `webapp/i18n/en.json` 수정

```json
{
    "badges.loading": "Loading...",
    "badges.no_badges_yet": "No badges yet.",
    "badges.all_badges": "All badges",
    "badges.my_badges": "My badges",
    "badges.user_badges": "@{username}'s badges",
    "badges.user_not_found": "User not found.",
    "badges.badge_not_found": "Badge not found.",
    "badges.badge_details": "Badge Details",
    "badges.type_label": "Type: {typeName}",
    "badges.created_by": "Created by: {username}",
    "badges.granted_to": "Granted to:",
    "badges.granted_by": "Granted by: {username}",
    "badges.granted_at": "Granted at: {date}",
    "badges.why_reason": "Why? {reason}",
    "badges.and_more": "and {count} more. Click to see all.",
    "badges.grant_badge": "Grant badge",
    "badges.popover_title": "Badges"
}
```

#### 4.2.2 `webapp/i18n/ko.json` 생성

```json
{
    "badges.loading": "로딩 중...",
    "badges.no_badges_yet": "아직 배지가 없습니다.",
    "badges.all_badges": "전체 배지",
    "badges.my_badges": "내 배지",
    "badges.user_badges": "@{username}님의 배지",
    "badges.user_not_found": "사용자를 찾을 수 없습니다.",
    "badges.badge_not_found": "배지를 찾을 수 없습니다.",
    "badges.badge_details": "배지 상세",
    "badges.type_label": "타입: {typeName}",
    "badges.created_by": "생성자: {username}",
    "badges.granted_to": "부여 대상:",
    "badges.granted_by": "부여자: {username}",
    "badges.granted_at": "부여일: {date}",
    "badges.why_reason": "사유: {reason}",
    "badges.and_more": "외 {count}개 더 보기",
    "badges.grant_badge": "배지 부여",
    "badges.popover_title": "배지"
}
```

#### 4.2.3 `webapp/i18n/index.ts` 생성

```typescript
import en from "./en.json";
import ko from "./ko.json";

export const messages: Record<string, Record<string, string>> = {
    en,
    ko,
};

export function getMessages(locale: string): Record<string, string> {
    return messages[locale] || messages.en;
}
```

### 4.3 파일 수정

#### 4.3.1 `webapp/package.json` 수정

```json
{
    "scripts": {
        // 기존 스크립트...
        "i18n-extract": "formatjs extract 'src/**/*.{ts,tsx}' --out-file i18n/en.json --format simple"
    },
    "dependencies": {
        // 기존 의존성...
        "react-intl": "^6.6.2"
    },
    "devDependencies": {
        // 기존 의존성...
        "@formatjs/cli": "^6.6.3",
        "babel-plugin-formatjs": "^10.5.37"
    }
}
```

#### 4.3.2 `webapp/babel.config.js` 수정

```javascript
module.exports = {
    presets: [
        // 기존 presets...
    ],
    plugins: [
        // 기존 plugins...
        [
            "formatjs",
            {
                idInterpolationPattern: "[sha512:contenthash:base64:6]",
                ast: true,
            },
        ],
    ],
};
```

#### 4.3.3 `webapp/src/index.tsx` 수정

```tsx
import { IntlProvider } from "react-intl";
import { getMessages } from "../i18n";

// 플러그인 초기화에서 IntlProvider 래핑 추가
// 또는 Mattermost의 IntlProvider 활용
```

#### 4.3.4 컴포넌트 수정 예시

**`webapp/src/components/rhs/all_badges.tsx` 변경 전:**

```tsx
render() {
    if (this.state.loading) {
        return (<div className='AllBadges'>{'Loading...'}</div>);
    }

    if (!this.state.badges || this.state.badges.length === 0) {
        return (<div className='AllBadges'>{'No badges yet.'}</div>);
    }

    return (
        <div className='AllBadges'>
            <div><b>{'All badges'}</b></div>
            {/* ... */}
        </div>
    );
}
```

**변경 후:**

```tsx
import {FormattedMessage} from 'react-intl';

render() {
    if (this.state.loading) {
        return (
            <div className='AllBadges'>
                <FormattedMessage
                    id='badges.loading'
                    defaultMessage='Loading...'
                />
            </div>
        );
    }

    if (!this.state.badges || this.state.badges.length === 0) {
        return (
            <div className='AllBadges'>
                <FormattedMessage
                    id='badges.no_badges_yet'
                    defaultMessage='No badges yet.'
                />
            </div>
        );
    }

    return (
        <div className='AllBadges'>
            <div>
                <b>
                    <FormattedMessage
                        id='badges.all_badges'
                        defaultMessage='All badges'
                    />
                </b>
            </div>
            {/* ... */}
        </div>
    );
}
```

**동적 값이 있는 경우:**

```tsx
// 변경 전
<div>{`Granted by: ${badge.granted_by_name}`}</div>

// 변경 후
<FormattedMessage
    id='badges.granted_by'
    defaultMessage='Granted by: {username}'
    values={{username: badge.granted_by_name}}
/>
```

---

## 5. 번역 문자열 목록

### 5.1 서버 측 번역 대상 (24개)

| 위치              | 원본 문자열                                    | 번역 ID                                 |
| ----------------- | ---------------------------------------------- | --------------------------------------- |
| api.go:151        | "this type does not exist"                     | badges.error.type_not_exist             |
| api.go:156        | "you have no permissions to create this badge" | badges.error.no_permission_create_badge |
| api.go:169        | "Badge `%s` created."                          | badges.success.badge_created            |
| api.go:189        | "you have no permissions to create a type"     | badges.error.no_permission_create_type  |
| api.go:217        | "Cannot find user"                             | badges.error.cannot_find_user           |
| api.go:250        | "Type `%s` created."                           | badges.success.type_created             |
| api.go:272        | "Cannot get type"                              | badges.error.cannot_get_type            |
| api.go:283        | "You cannot edit this type"                    | badges.error.no_permission_edit_type    |
| api.go:319        | "you have no permissions to edit this type"    | badges.error.no_permission_edit_type    |
| api.go:383        | "Type `%s` updated."                           | badges.success.type_updated             |
| api.go:405        | "cannot get badge"                             | badges.error.cannot_get_badge           |
| api.go:416        | "You cannot edit this badge"                   | badges.error.no_permission_edit_badge   |
| api.go:512        | "Badge `%s` updated."                          | badges.success.badge_updated            |
| api.go:535        | "badge not found"                              | badges.error.badge_not_found            |
| api.go:552        | "you have no permissions to grant this badge"  | badges.error.no_permission_grant_badge  |
| api.go:590        | "Badge `%s` granted to @%s."                   | badges.success.badge_granted            |
| api.go:628        | "Subscription added"                           | badges.success.subscription_added       |
| api.go:664        | "Subscription removed"                         | badges.success.subscription_removed     |
| store.go:121      | "missing badge type"                           | badges.error.missing_badge_type         |
| command.go (다수) | 대화상자 필드 레이블                           | badges.dialog.\*                        |

### 5.2 웹앱 측 번역 대상 (18개)

| 파일                  | 원본 문자열            | 번역 ID                |
| --------------------- | ---------------------- | ---------------------- |
| all_badges.tsx:65     | "Loading..."           | badges.loading         |
| all_badges.tsx:69     | "No badges yet."       | badges.no_badges_yet   |
| all_badges.tsx:83     | "All badges"           | badges.all_badges      |
| user_badges.tsx:87    | "User not found."      | badges.user_not_found  |
| user_badges.tsx:91    | "Loading..."           | badges.loading         |
| user_badges.tsx:95    | "No badges yet."       | badges.no_badges_yet   |
| user_badges.tsx:109   | "My badges"            | badges.my_badges       |
| user_badges.tsx:111   | "@{username}'s badges" | badges.user_badges     |
| badge_details.tsx:90  | "Badge not found."     | badges.badge_not_found |
| badge_details.tsx:94  | "Loading..."           | badges.loading         |
| badge_details.tsx:98  | "Badge not found."     | badges.badge_not_found |
| badge_details.tsx:112 | "Badge Details"        | badges.badge_details   |
| badge_details.tsx:123 | "Type: "               | badges.type_label      |
| badge_details.tsx:124 | "Created by: "         | badges.created_by      |
| badge_details.tsx:127 | "Granted to:"          | badges.granted_to      |
| badge_list.tsx:116    | "Why? "                | badges.why_reason      |
| badge_list.tsx:124    | "Granted by: "         | badges.granted_by      |
| badge_list.tsx:125    | "Granted at: "         | badges.granted_at      |
| badge_list.tsx:145    | "and {n} more..."      | badges.and_more        |
| badge_list.tsx:170    | "Badges"               | badges.popover_title   |
| badge_list.tsx:181    | "Grant badge"          | badges.grant_badge     |

---

## 6. 작업 체크리스트

### 6.1 서버 측 작업

0-5(`specs/005-server-i18n/`)에서 마쳤다. 실제 구조는 이 문서 맨 앞의 "실제 서버 구조" 절을 따른다. 아래 항목 이름은 원래 계획의 것이고, 괄호에 실제로 한 일을 적었다.

-   [x] **S1**: go.mod에 go-i18n, golang.org/x/text 의존성 추가(go-i18n v2.7.0, x/text v0.43.0 직접 의존성)
-   [x] **S2**: i18n 폴더 생성(`server/i18n/`)
-   [x] **S3**: i18n/i18n.go 파일 생성(`Translator`·`For(locale)`·`Func`)
-   [x] **S4**: i18n/en.json 영어 번역 파일 생성
-   [x] **S5**: i18n/ko.json 한국어 번역 파일 생성
-   [x] **S6**: server/plugin.go에 i18nBundle 필드 추가(`p.i18n`)
-   [x] **S7**: server/plugin.go OnActivate()에서 i18n.Init() 호출(`i18n.New()`, 봇·명령 등록보다 먼저)
-   [x] **S8**: server/plugin.go에 getTranslationFunc() 헬퍼 추가(`server/i18n_helpers.go`의 `userT`·`tForUser`·`serverT`)
-   [x] **S9**: server/api.go 에러 메시지 번역 적용(다이얼로그 제출 오류 전부. JSON API 오류는 FR-014에 따라 그대로)
-   [x] **S10**: server/api.go 성공 메시지 번역 적용(7종)
-   [x] **S11**: server/command.go 대화상자 레이블 번역 적용(명령 응답·자동완성 포함)
-   [x] 알림(`server/utils.go`): DM은 받는 사람 언어, 채널 공지는 서버 기본 언어
-   [x] 남은 예외: `plugin.json`의 이름·설명과 시스템 콘솔 설정 문구는 영어로 둔다(매니페스트는 번역 경로가 없다). 서버 기본 언어를 바꾸면 명령 설명·봇 프로필은 플러그인을 다시 활성화해야 바뀐다

### 6.2 웹앱 측 작업

-   [ ] **W1**: package.json에 react-intl 의존성 추가
-   [ ] **W2**: package.json에 @formatjs/cli, babel-plugin-formatjs 추가
-   [ ] **W3**: package.json에 i18n-extract 스크립트 추가
-   [ ] **W4**: babel.config.js에 formatjs 플러그인 추가
-   [ ] **W5**: webapp/i18n/en.json 영어 번역 파일 작성
-   [ ] **W6**: webapp/i18n/ko.json 한국어 번역 파일 생성
-   [ ] **W7**: webapp/i18n/index.ts 유틸리티 파일 생성
-   [ ] **W8**: components/rhs/all_badges.tsx 번역 적용
-   [ ] **W9**: components/rhs/user_badges.tsx 번역 적용
-   [ ] **W10**: components/rhs/badge_details.tsx 번역 적용
-   [ ] **W11**: components/user_popover/badge_list.tsx 번역 적용
-   [ ] **W12**: IntlProvider 설정 (Mattermost 로케일 연동)

### 6.3 테스트 작업

-   [x] **T1**: 서버 번역 함수 단위 테스트 추가(`server/i18n/*_test.go`)
-   [x] **T2**: 한국어 로케일에서 메시지 확인(명령·다이얼로그·알림 흐름 테스트)
-   [x] **T3**: 영어 로케일에서 메시지 확인 (폴백)(빈 값·지원하지 않는 언어 → 영어)
-   [x] **T4**: 없는 번역 키에 대한 기본값 동작 확인(영어 → 키. 카탈로그 테스트가 누락을 먼저 막는다)

### 6.4 문서화 작업

-   [ ] **D1**: README.md에 다국어 지원 섹션 추가
-   [ ] **D2**: 번역 기여 가이드 작성

---

## 예상 작업량

| 영역     | 작업 수  |   예상 시간   |
| -------- | :------: | :-----------: |
| 서버 측  |   11개   |    4~6시간    |
| 웹앱 측  |   12개   |    4~6시간    |
| 테스트   |   4개    |    2~3시간    |
| 문서화   |   2개    |     1시간     |
| **합계** | **29개** | **11~16시간** |

---

## 참고 자료

-   [go-i18n 공식 문서](https://github.com/nicksnyder/go-i18n)
-   [react-intl 공식 문서](https://formatjs.io/docs/react-intl/)
-   [Mattermost Plugin i18n Guide](https://developers.mattermost.com/integrate/plugins/best-practices/#localization)
-   okrbest-plugin-agents i18n 구현: `/home/sdh/okrbest/okrbest-plugin-agents/i18n/`

---

## 부록 A: okrbest-plugin-newboards vs okrbest-plugin-agents i18n 비교 분석

### A.1 프로젝트 개요

| 항목           | okrbest-plugin-newboards |    okrbest-plugin-agents    |
| -------------- | :----------------------: | :-------------------------: |
| 프로젝트 규모  | 대형 (칸반 보드 시스템)  | 중형 (AI 에이전트 플러그인) |
| 번역 문자열 수 |           500+           |  9개 (서버), ~50개 (웹앱)   |
| 지원 언어 수   |        38개 언어         |  2개 언어 (영어/스페인어)   |

### A.2 서버 측 (Go) 비교

#### okrbest-plugin-newboards

```
서버 측 i18n: ❌ 없음
```

-   서버 메시지가 코드에 하드코딩됨
-   에러 메시지, 알림 등이 영어로 고정
-   서버 측 다국어 지원 불가

#### okrbest-plugin-agents

```
i18n/
├── i18n.go      # 초기화 및 헬퍼 함수
├── en.json      # 영어 번역 (기본값)
└── es.json      # 스페인어 번역
```

**i18n.go 구현 방식:**

```go
package i18n

import (
    "embed"
    "github.com/nicksnyder/go-i18n/v2/i18n"
    "golang.org/x/text/language"
)

//go:embed *.json
var i18nFiles embed.FS

func Init() *Bundle {
    bundle := i18n.NewBundle(language.English)
    _, _ = bundle.LoadMessageFileFS(i18nFiles, "i18n/es.json")
    return (*Bundle)(bundle)
}

func LocalizerFunc(bundle *Bundle, lang string) TranslationFunc {
    localizer := i18n.NewLocalizer((*i18n.Bundle)(bundle), lang)
    return func(translationId string, defaultMessage string, params ...any) string {
        // fmt.Sprintf 스타일 파라미터 지원
    }
}
```

**JSON 형식 (배열 형태):**

```json
[
    {
        "id": "agents.summarize_thread",
        "translation": "Sure, I will summarize this thread: %s/_redirect/pl/%s\n"
    }
]
```

### A.3 웹앱 측 (React/TypeScript) 비교

#### okrbest-plugin-newboards

| 특징           | 설명                 |
| -------------- | -------------------- |
| 라이브러리     | react-intl ^5.20.0   |
| 번역 파일 위치 | `webapp/i18n/*.json` |
| 번역 파일 수   | 38개 언어 파일       |
| JSON 형식      | 단순 key-value       |
| 추출 도구      | @formatjs/cli        |

**i18n.tsx 구현:**

```tsx
import messages_en from "../i18n/en.json";
import messages_ko from "../i18n/ko.json";
// ... 38개 언어 import

export function getMessages(lang: string): { [key: string]: string } {
    switch (lang) {
        case "ko":
            return messages_ko;
        case "en":
            return messages_en;
        // ... 모든 언어 case문
    }
    return messages_en;
}

export function getCurrentLanguage(): string {
    let lang = UserSettings.language;
    if (!lang) {
        // navigator.language 기반 자동 감지
        lang = "ko"; // 기본 언어: 한국어
    }
    return lang;
}
```

**JSON 형식 (단순 key-value):**

```json
{
    "AdminBadge.SystemAdmin": "관리자",
    "BoardComponent.add-a-group": "+ 그룹 추가하기",
    "BoardComponent.no-property": "{property} 속성 없음"
}
```

**컴포넌트 사용 방식:**

```tsx
import { useIntl } from "react-intl";

const intl = useIntl();
const text = intl.formatMessage({
    id: "PropertyMenu.Delete",
    defaultMessage: "Delete",
});
```

#### okrbest-plugin-agents

| 특징           | 설명                                 |
| -------------- | ------------------------------------ |
| 라이브러리     | react-intl ^6.6.2                    |
| 번역 파일 위치 | `webapp/i18n/en.json`                |
| 번역 파일 수   | 1개 (빈 파일)                        |
| JSON 형식      | 빈 객체 `{}`                         |
| 추출 도구      | @formatjs/cli, babel-plugin-formatjs |

**특징:**

-   웹앱 i18n 파일이 비어있음 (실제 번역 미적용)
-   `FormattedMessage` 및 `useIntl` 사용하지만 defaultMessage만 표시
-   번역 ID 없이 defaultMessage만 사용하는 경우가 많음

**컴포넌트 사용 방식:**

```tsx
import { FormattedMessage, useIntl } from "react-intl";

// defaultMessage만 사용 (ID 없음)
<FormattedMessage defaultMessage="Ask Agents anything" />;

// intl.formatMessage
const intl = useIntl();
const placeholder = intl.formatMessage({
    defaultMessage: "Brainstorm ideas about ",
});
```

### A.4 핵심 차이점 요약

| 항목               |    newboards     |           agents           | badges (현재) |
| ------------------ | :--------------: | :------------------------: | :-----------: |
| **서버 i18n**      |     ❌ 없음      |         ✅ go-i18n         |    ❌ 없음    |
| **웹앱 i18n**      |  ✅ react-intl   |       ✅ react-intl        |    ❌ 없음    |
| **서버 JSON 형식** |        -         | 배열 `[{id, translation}]` |       -       |
| **웹앱 JSON 형식** |    key-value     |          빈 파일           |    빈 파일    |
| **언어 전환**      | ✅ UserSettings  |    ✅ Mattermost 로케일    |    ❌ 없음    |
| **ID 네이밍**      | Component.action |    plugin.message_type     |       -       |
| **파라미터 형식**  | ICU `{variable}` |        printf `%s`         |       -       |

### A.5 각 방식의 장단점

#### 방식 1: newboards 스타일 (웹앱 중심)

**장점:**

-   38개 언어 지원으로 검증된 구조
-   대규모 번역 관리에 적합
-   formatjs CLI를 통한 자동 추출
-   명시적인 ID로 번역 추적 용이

**단점:**

-   서버 메시지는 번역 불가
-   switch-case 기반 언어 선택 (확장 시 수정 필요)
-   수동 import 관리 필요

#### 방식 2: agents 스타일 (서버 + 웹앱)

**장점:**

-   서버/웹앱 모두 i18n 지원
-   go:embed로 빌드 시 번역 파일 포함
-   사용자 로케일 기반 자동 언어 선택
-   defaultMessage 폴백으로 번역 누락 방지

**단점:**

-   웹앱 번역이 실제로 비어있음 (미완성)
-   서버/웹앱 JSON 형식이 다름
-   printf 스타일 파라미터로 복잡한 메시지 처리 어려움

---

## 부록 B: Badges 플러그인 권장 구현 방안

### B.1 권장 방식: 하이브리드 접근법

**결론: agents 스타일의 서버 i18n + newboards 스타일의 웹앱 i18n 조합 권장**

| 영역 | 권장 방식                     | 이유                                      |
| ---- | ----------------------------- | ----------------------------------------- |
| 서버 | agents 스타일 (go-i18n)       | Slash 명령, 알림 등 서버 메시지 번역 필수 |
| 웹앱 | newboards 스타일 (react-intl) | 검증된 구조, 명시적 ID 사용               |

### B.2 권장 구조

```
okrbest-plugin-badges/
├── i18n/                          # 서버 번역 (agents 스타일)
│   ├── i18n.go                    # go-i18n 초기화
│   ├── en.json                    # 영어 (배열 형식)
│   └── ko.json                    # 한국어 (배열 형식)
│
└── webapp/
    └── i18n/                      # 웹앱 번역 (newboards 스타일)
        ├── index.ts               # 언어 로더
        ├── en.json                # 영어 (key-value 형식)
        └── ko.json                # 한국어 (key-value 형식)
```

### B.3 서버 측 구현 (go-i18n)

#### i18n/i18n.go

```go
package i18n

import (
    "embed"
    "fmt"

    "github.com/nicksnyder/go-i18n/v2/i18n"
    "golang.org/x/text/language"
)

//go:embed *.json
var i18nFiles embed.FS

type TranslationFunc func(translationId string, defaultMessage string, params ...any) string
type Bundle i18n.Bundle

func Init() *Bundle {
    bundle := i18n.NewBundle(language.English)
    // 한국어 번역 파일 로드
    _, _ = bundle.LoadMessageFileFS(i18nFiles, "ko.json")
    return (*Bundle)(bundle)
}

func LocalizerFunc(bundle *Bundle, lang string) TranslationFunc {
    localizer := i18n.NewLocalizer((*i18n.Bundle)(bundle), lang)

    return func(translationId string, defaultMessage string, params ...any) string {
        msg := localizer.MustLocalize(&i18n.LocalizeConfig{
            DefaultMessage: &i18n.Message{
                ID:    translationId,
                Other: defaultMessage,
            },
        })
        if len(params) > 0 {
            return fmt.Sprintf(msg, params...)
        }
        return msg
    }
}
```

#### i18n/en.json (서버 기본 번역)

```json
[
    {
        "id": "badges.error.type_not_exist",
        "translation": "This type does not exist"
    },
    {
        "id": "badges.error.no_permission_create_badge",
        "translation": "You have no permissions to create this badge"
    },
    {
        "id": "badges.success.badge_created",
        "translation": "Badge `%s` created."
    },
    {
        "id": "badges.success.badge_granted",
        "translation": "Badge `%s` granted to @%s."
    },
    {
        "id": "badges.notify.badge_received",
        "translation": "You received the badge \"%s\" from @%s!"
    }
]
```

#### i18n/ko.json (한국어 번역)

```json
[
    {
        "id": "badges.error.type_not_exist",
        "translation": "해당 타입이 존재하지 않습니다"
    },
    {
        "id": "badges.error.no_permission_create_badge",
        "translation": "이 배지를 생성할 권한이 없습니다"
    },
    {
        "id": "badges.success.badge_created",
        "translation": "배지 `%s`가 생성되었습니다."
    },
    {
        "id": "badges.success.badge_granted",
        "translation": "배지 `%s`가 @%s에게 부여되었습니다."
    },
    {
        "id": "badges.notify.badge_received",
        "translation": "@%s님으로부터 \"%s\" 배지를 받았습니다!"
    }
]
```

### B.4 웹앱 측 구현 (react-intl)

#### webapp/i18n/en.json

```json
{
    "badges.loading": "Loading...",
    "badges.no_badges_yet": "No badges yet.",
    "badges.all_badges": "All badges",
    "badges.my_badges": "My badges",
    "badges.user_badges": "@{username}'s badges",
    "badges.badge_details": "Badge Details",
    "badges.type_label": "Type: {typeName}",
    "badges.granted_by": "Granted by: {username}",
    "badges.grant_badge": "Grant badge",
    "badges.popover_title": "Badges"
}
```

#### webapp/i18n/ko.json

```json
{
    "badges.loading": "로딩 중...",
    "badges.no_badges_yet": "아직 배지가 없습니다.",
    "badges.all_badges": "전체 배지",
    "badges.my_badges": "내 배지",
    "badges.user_badges": "@{username}님의 배지",
    "badges.badge_details": "배지 상세",
    "badges.type_label": "타입: {typeName}",
    "badges.granted_by": "부여자: {username}",
    "badges.grant_badge": "배지 부여",
    "badges.popover_title": "배지"
}
```

#### webapp/i18n/index.ts

```typescript
import en from "./en.json";
import ko from "./ko.json";

const messages: Record<string, Record<string, string>> = {
    en,
    ko,
};

export function getMessages(locale: string): Record<string, string> {
    // 'ko-KR' -> 'ko' 변환
    const lang = locale.split(/[-_]/)[0];
    return messages[lang] || messages.en;
}

export function getSupportedLocales(): string[] {
    return Object.keys(messages);
}
```

### B.5 컴포넌트 사용 예시

#### 웹앱 컴포넌트 (권장)

```tsx
import { FormattedMessage, useIntl } from "react-intl";

// JSX 내에서 텍스트 표시
<FormattedMessage
    id="badges.user_badges"
    defaultMessage="@{username}'s badges"
    values={{ username: user.username }}
/>;

// 속성값이나 변수로 사용
const intl = useIntl();
const placeholder = intl.formatMessage({
    id: "badges.loading",
    defaultMessage: "Loading...",
});
```

### B.6 구현 우선순위

| 순위 | 작업                       | 이유                                   |
| :--: | -------------------------- | -------------------------------------- |
|  1   | 서버 i18n 기반 구축        | Slash 명령 응답이 사용자에게 직접 노출 |
|  2   | 서버 에러/성공 메시지 번역 | 사용자 경험에 직접적 영향              |
|  3   | 웹앱 i18n 기반 구축        | UI 텍스트 번역 준비                    |
|  4   | 웹앱 컴포넌트 번역 적용    | RHS, 팝오버 등 UI 요소                 |
|  5   | 추가 언어 지원             | 필요에 따라 확장                       |

### B.7 주의사항

1. **JSON 형식 일관성**

    - 서버: 배열 형식 `[{id, translation}]` (go-i18n 요구사항)
    - 웹앱: key-value 형식 `{id: message}` (react-intl 표준)

2. **ID 네이밍 컨벤션**

    - `badges.` 접두사 사용
    - 카테고리별 구분: `badges.error.*`, `badges.success.*`, `badges.ui.*`

3. **파라미터 형식 차이**

    - 서버: printf 스타일 `%s`, `%d`
    - 웹앱: ICU 형식 `{variable}`

4. **Mattermost 로케일 연동**
    - 사용자의 Mattermost 설정 로케일 우선 적용
    - 서버: `p.API.GetUser(userID).Locale`
    - 웹앱: Mattermost IntlProvider 활용 또는 Redux state에서 로케일 획득
