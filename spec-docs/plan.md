# Badges 플러그인 구현 방안 문서

> Mattermost 공식 기술 문서를 참고하여 사용자 요구사항 대비 구현 방안을 정리한 문서입니다.

## 목차

1. [기능 요구사항 체크리스트](#1-기능-요구사항-체크리스트)
2. [Mattermost 모범 사례 대비 분석](#2-mattermost-모범-사례-대비-분석)
3. [상세 구현 방안](#3-상세-구현-방안)
4. [기술 부채 및 개선 로드맵](#4-기술-부채-및-개선-로드맵)
5. [신규 기능 제안](#5-신규-기능-제안)

---

## 1. 기능 요구사항 체크리스트

### 1.1 핵심 기능 구현 매트릭스

README.md에 명시된 기능들의 구현 상태:

| 기능 | 구현 파일 | 상태 | API/명령어 |
|------|----------|:----:|-----------|
| 배지 타입 생성 | `server/command.go` runCreateType | ✅ 완료 | `/badges create type` |
| 배지 생성 | `server/command.go` runCreateBadge | ✅ 완료 | `/badges create badge` |
| 배지 부여 | `server/api.go` dialogGrant | ✅ 완료 | `/badges grant` |
| 배지 타입 편집 | `server/api.go` dialogEditType | ✅ 완료 | `/badges edit type --type {id}` |
| 배지 편집 | `server/api.go` dialogEditBadge | ✅ 완료 | `/badges edit badge --id {id}` |
| 배지/타입 삭제 | `server/store.go` DeleteBadge/DeleteType | ✅ 완료 | 편집 다이얼로그 내 |
| 채널 구독 생성 | `server/store.go` AddSubscription | ✅ 완료 | `/badges subscription create` |
| 채널 구독 제거 | `server/store.go` RemoveSubscriptions | ✅ 완료 | `/badges subscription remove` |
| 프로필 팝오버 배지 | `webapp/src/components/user_popover/` | ✅ 완료 | UI 컴포넌트 |
| RHS 배지 목록 | `webapp/src/components/rhs/` | ✅ 완료 | UI 컴포넌트 |
| 채널 헤더 버튼 | `webapp/src/components/channel_header_button/` | ✅ 완료 | UI 컴포넌트 |
| 앱바 아이콘 | `webapp/src/index.tsx` registerAppBarComponent | ✅ 완료 | UI 컴포넌트 |
| Plugin API (Ensure) | `server/api.go` ensureBadges | ✅ 완료 | `POST /papi/v1/ensure` |
| Plugin API (Grant) | `server/api.go` grantBadge | ✅ 완료 | `POST /papi/v1/grant` |

### 1.2 권한 체계 구현 상태

| 권한 기능 | 구현 파일 | 상태 | 설명 |
|----------|----------|:----:|------|
| 시스템 관리자 권한 | `server/utils.go` | ✅ 완료 | `user.IsSystemAdmin()` 체크 |
| 배지 관리자 권한 | `server/configuration.go` | ✅ 완료 | BadgesAdmin 설정 |
| 타입별 생성 권한 | `server/utils.go` canCreateBadge | ✅ 완료 | CanCreate.Everyone, AllowList |
| 타입별 부여 권한 | `server/utils.go` canGrantBadge | ✅ 완료 | CanGrant.Everyone, AllowList |
| 배지 생성자 권한 | `server/utils.go` canEditBadge | ✅ 완료 | CreatedBy 비교 |

### 1.3 알림 기능 구현 상태

| 알림 기능 | 구현 파일 | 상태 | 설명 |
|----------|----------|:----:|------|
| 수신자 DM 알림 | `server/utils.go` notifyGrant | ✅ 완료 | 배지 부여 시 항상 발송 |
| 현재 채널 알림 | `server/api.go` dialogGrant | ✅ 완료 | "Notify on this channel" 옵션 |
| 구독 채널 알림 | `server/utils.go` notifyGrant | ✅ 완료 | 타입별 구독 채널에 발송 |

---

## 2. Mattermost 모범 사례 대비 분석

### 2.1 Server Hooks 구현 분석

Mattermost 플러그인 서버 훅 가이드라인과 현재 구현 비교:

| Hook | 구현 상태 | 구현 위치 | 세부 사항 |
|------|:--------:|----------|----------|
| `OnActivate` | ✅ 구현됨 | `server/plugin.go:41` | Bot 생성, Store 초기화, API 라우터, 슬래시 명령어 등록 |
| `OnDeactivate` | ❌ 미구현 | - | 리소스 정리 로직 없음 (필요시 추가) |
| `OnConfigurationChange` | ✅ 구현됨 | `server/configuration.go:73` | BadgesAdmin 사용자 ID 조회 및 캐싱 |
| `ServeHTTP` | ✅ 구현됨 | `server/plugin.go:33` | gorilla/mux 라우터 사용 |
| `ExecuteCommand` | ✅ 구현됨 | `server/command.go:45` | 슬래시 명령어 파싱 및 실행 |
| `MessageWillBePosted` | ❌ 미구현 | - | 메시지 후킹 불필요 |
| `UserHasJoinedChannel` | ❌ 미구현 | - | 채널 참여 후킹 불필요 |

#### OnActivate 상세 구현

```go
// server/plugin.go
func (p *Plugin) OnActivate() error {
    // 1. Mattermost API 클라이언트 초기화
    p.mm = pluginapi.NewClient(p.API)
    
    // 2. Bot 사용자 생성/확보
    botID, err := p.Helpers.EnsureBot(&model.Bot{
        Username:    "badges",
        DisplayName: "Badges Bot",
        Description: "Created by the Badges plugin.",
    })
    
    // 3. Store 초기화
    p.store = NewStore(p.API)
    
    // 4. HTTP API 라우터 초기화
    p.initializeAPI()
    
    // 5. 슬래시 명령어 등록
    return p.mm.SlashCommand.Register(p.getCommand())
}
```

### 2.2 Webapp Registry 구현 분석

Mattermost 웹앱 플러그인 레지스트리 활용 현황:

| Registry 메서드 | 구현 상태 | 구현 위치 | 용도 |
|----------------|:--------:|----------|------|
| `registerReducer` | ✅ 구현됨 | `index.tsx:28` | Redux 상태 관리 |
| `registerRightHandSidebarComponent` | ✅ 구현됨 | `index.tsx:32` | RHS 배지 패널 |
| `registerPopoverUserAttributesComponent` | ✅ 구현됨 | `index.tsx:30` | 프로필 팝오버 배지 |
| `registerChannelHeaderButtonAction` | ✅ 구현됨 | `index.tsx:40` | 채널 헤더 배지 버튼 |
| `registerAppBarComponent` | ✅ 구현됨 | `index.tsx:47` | Mattermost v6+ 앱바 |
| `registerMainMenuAction` | ✅ 구현됨 | `index.tsx:57,64` | 메인 메뉴 액션 |
| `registerChannelHeaderMenuAction` | ✅ 구현됨 | `index.tsx:72,78` | 채널 헤더 메뉴 |
| `registerPostTypeComponent` | ❌ 미구현 | - | 커스텀 포스트 타입 불필요 |
| `registerSlashCommandWillBePostedHook` | ❌ 미구현 | - | 명령어 가로채기 불필요 |
| `registerWebSocketEventHandler` | ❌ 미구현 | - | 실시간 업데이트 미지원 |

#### Webapp 초기화 상세 구현

```typescript
// webapp/src/index.tsx
class Plugin {
    async initialize(registry: PluginRegistry, store: Store) {
        // Redux 리듀서 등록
        registry.registerReducer(Reducer);

        // 사용자 팝오버에 배지 목록 추가
        registry.registerPopoverUserAttributesComponent(BadgeList);

        // RHS 컴포넌트 등록 및 토글 함수 획득
        const {showRHSPlugin, toggleRHSPlugin} = 
            registry.registerRightHandSidebarComponent(UserBadges, 'Badges');
        
        // 채널 헤더 버튼 등록
        registry.registerChannelHeaderButtonAction(
            <ChannelHeaderButton/>,
            toggleRHS,
            'Badges',
            'Open the list of all badges.'
        );

        // 앱바 컴포넌트 등록 (Mattermost v6+)
        if (registry.registerAppBarComponent) {
            registry.registerAppBarComponent(iconURL, toggleRHS, tooltip);
        }

        // 메인 메뉴 액션
        registry.registerMainMenuAction('Create badge', ...);
        registry.registerMainMenuAction('Create badge type', ...);

        // 채널 헤더 메뉴
        registry.registerChannelHeaderMenuAction('Add badge subscription', ...);
        registry.registerChannelHeaderMenuAction('Remove badge subscription', ...);
    }
}
```

### 2.3 데이터 저장 패턴 분석

Mattermost KV Store 사용 모범 사례와 현재 구현 비교:

| 항목 | 권장 사항 | 현재 구현 | 상태 |
|------|----------|----------|:----:|
| 키 네이밍 | 플러그인 ID 프리픽스 | 단순 키 (`badges`, `types` 등) | ⚠️ 개선 권장 |
| 원자적 연산 | Compare-And-Set 사용 | `doAtomic()` 패턴 구현 | ✅ 적절함 |
| 데이터 구조 | 인덱스 분리 | 단일 배열로 저장 | ⚠️ 스케일 제한 |
| 에러 처리 | 명시적 에러 타입 | 기본 에러 사용 | ⚠️ 개선 권장 |

#### 현재 KV Store 키 구조

```go
// server/constants.go
const (
    KVKeyBadges        = "badges"        // []*Badge 전체 목록
    KVKeyOwnership     = "ownership"     // []Ownership 전체 부여 기록
    KVKeyTypes         = "types"         // []*BadgeTypeDefinition 전체 타입
    KVKeySubscriptions = "subs"          // []Subscription 전체 구독
)
```

#### 원자적 연산 패턴

```go
// server/store_atomic.go
func (s *store) doAtomic(f func() (bool, error)) error {
    for i := 0; i < 5; i++ {  // 최대 5회 재시도
        done, err := f()
        if err != nil {
            return err
        }
        if done {
            return nil
        }
    }
    return errors.New("atomic operation failed")
}

func (s *store) compareAndSet(key string, old []byte, new interface{}) (bool, error) {
    // KVCompareAndSet 사용하여 동시성 충돌 방지
}
```

### 2.4 미구현/개선 필요 항목

| 항목 | 현재 상태 | 권장 사항 | 우선순위 |
|------|----------|----------|:--------:|
| i18n 국제화 | `webapp/i18n/` 폴더만 존재 | 전체 문자열 국제화 | 중 |
| 에러 처리 표준화 | 기본 에러 메시지 | 에러 코드 체계 도입 | 중 |
| 테스트 커버리지 | 기본 테스트만 존재 | 단위/통합 테스트 확대 | 높음 |
| 테스트 어댑터 | enzyme-adapter-react-16 | enzyme-adapter-react-17 필요 | 높음 |
| WebSocket 이벤트 | 미구현 | 실시간 배지 업데이트 | 낮음 |
| 페이지네이션 | 미구현 | 대량 데이터 처리 | 중 |

---

## 3. 상세 구현 방안

### 3.1 배지 타입 생성 기능

#### 3.1.1 데이터 흐름

```
사용자 입력: /badges create type
       │
       ▼
┌──────────────────────────────────────┐
│ ExecuteCommand (command.go)          │
│ → runCreate → runCreateType          │
└──────────────────┬───────────────────┘
                   │
                   ▼
┌──────────────────────────────────────┐
│ OpenInteractiveDialog                │
│ URL: /dialog/createType              │
│ Elements: Name, CanCreate, CanGrant  │
└──────────────────┬───────────────────┘
                   │ 사용자 제출
                   ▼
┌──────────────────────────────────────┐
│ dialogCreateType (api.go)            │
│ 1. 권한 검사 (canCreateType)         │
│ 2. BadgeTypeDefinition 생성          │
│ 3. store.AddType() 호출              │
└──────────────────┬───────────────────┘
                   │
                   ▼
┌──────────────────────────────────────┐
│ store.AddType (store.go)             │
│ 1. 새 ID 생성 (model.NewId)          │
│ 2. atomicAddType 실행                │
│ 3. KV Store에 저장                   │
└──────────────────────────────────────┘
```

#### 3.1.2 구현 파일 및 함수

| 파일 | 함수 | 역할 |
|------|------|------|
| `server/command.go` | `runCreateType()` | 대화상자 열기 |
| `server/api.go` | `dialogCreateType()` | 대화상자 제출 처리 |
| `server/store.go` | `AddType()` | 데이터 저장 |
| `server/store_atomic.go` | `atomicAddType()` | 원자적 저장 |
| `server/utils.go` | `canCreateType()` | 권한 검사 |

#### 3.1.3 다이얼로그 필드 구성

```go
Elements: []model.DialogElement{
    {
        DisplayName: "Name",
        Type:        "text",
        Name:        DialogFieldTypeName,
        MaxLength:   badgesmodel.NameMaxLength,  // 20
    },
    {
        DisplayName: "Everyone can create badge",
        Type:        "bool",
        Name:        DialogFieldTypeEveryoneCanCreate,
    },
    {
        DisplayName: "Can create allowlist",
        Type:        "text",
        Name:        DialogFieldTypeAllowlistCanCreate,
        Placeholder: "user-1, user-2, user-3",
    },
    {
        DisplayName: "Everyone can grant badge",
        Type:        "bool",
        Name:        DialogFieldTypeEveryoneCanGrant,
    },
    {
        DisplayName: "Can grant allowlist",
        Type:        "text",
        Name:        DialogFieldTypeAllowlistCanGrant,
    },
}
```

### 3.2 배지 생성 기능

#### 3.2.1 데이터 흐름

```
사용자 입력: /badges create badge
       │
       ▼
┌──────────────────────────────────────┐
│ runCreateBadge (command.go)          │
│ 1. 사용자 권한 조회                  │
│ 2. 생성 가능한 타입 필터링           │
│ 3. 대화상자 열기                     │
└──────────────────┬───────────────────┘
                   │
                   ▼
┌──────────────────────────────────────┐
│ dialogCreateBadge (api.go)           │
│ 1. 폼 데이터 파싱                    │
│ 2. 이모지 이름 정규화 (:smile: → smile) │
│ 3. 타입 존재 여부 확인               │
│ 4. 권한 검사 (canCreateBadge)        │
│ 5. store.AddBadge() 호출             │
└──────────────────┬───────────────────┘
                   │
                   ▼
┌──────────────────────────────────────┐
│ store.AddBadge (store.go)            │
│ 1. 유효성 검사 (IsValid)             │
│ 2. 타입 존재 확인                    │
│ 3. 새 ID 생성                        │
│ 4. atomicAddBadge 실행               │
└──────────────────────────────────────┘
```

#### 3.2.2 Badge 유효성 검사

```go
// badgesmodel/model.go
func (b Badge) IsValid() bool {
    return len(b.Name) <= NameMaxLength &&           // 20자 이하
           len(b.Description) <= DescriptionMaxLength && // 120자 이하
           b.Image != ""                              // 이미지 필수
}
```

### 3.3 배지 부여 기능

#### 3.3.1 데이터 흐름

```
사용자 액션
    │
    ├─► 슬래시 명령어: /badges grant
    │   └─► runGrant (command.go)
    │
    └─► 프로필 팝오버: "배지 부여" 클릭
        └─► openGrant (actions.ts)
              │
              ▼
    ┌─────────────────────────────────┐
    │ Interactive Dialog 열기         │
    │ URL: /dialog/grant              │
    └──────────────┬──────────────────┘
                   │ 사용자 제출
                   ▼
    ┌─────────────────────────────────┐
    │ dialogGrant (api.go)            │
    │ 1. 배지 존재 확인               │
    │ 2. 권한 검사 (canGrantBadge)    │
    │ 3. 수신자 확인                  │
    │ 4. store.GrantBadge() 호출      │
    │ 5. notifyGrant() 알림 발송      │
    └─────────────────────────────────┘
```

#### 3.3.2 알림 발송 로직

```go
func (p *Plugin) notifyGrant(badgeID BadgeID, granterID string, 
                             grantee *model.User, notifyHere bool, 
                             channelID, reason string) {
    // 1. 수신자에게 DM 발송 (항상)
    p.mm.Post.CreatePost(&model.Post{
        UserId:    p.BotUserID,
        ChannelId: dmChannelID,
        Message:   "You received the badge...",
    })
    
    // 2. 현재 채널에 알림 (선택)
    if notifyHere && channelID != "" {
        p.mm.Post.CreatePost(&model.Post{
            ChannelId: channelID,
            Message:   "@user received the badge...",
        })
    }
    
    // 3. 구독 채널들에 알림
    channels, _ := p.store.GetTypeSubscriptions(badge.Type)
    for _, ch := range channels {
        p.mm.Post.CreatePost(&model.Post{
            ChannelId: ch,
            Message:   "@user received the badge...",
        })
    }
}
```

### 3.4 Plugin API 구현

#### 3.4.1 Ensure API

**목적**: 다른 플러그인에서 배지를 생성하거나 기존 배지 ID를 확보

```go
// POST /plugins/com.mattermost.badges/papi/v1/ensure
func (p *Plugin) ensureBadges(w http.ResponseWriter, r *http.Request, pluginID string) {
    // 1. 요청 본문 파싱
    var req *badgesmodel.EnsureBadgesRequest
    json.NewDecoder(r.Body).Decode(&req)
    
    // 2. store.EnsureBadges 호출
    badges, err := p.store.EnsureBadges(req.Badges, pluginID, req.BotID)
    
    // 3. 결과 반환 (배지 ID 포함)
    json.NewEncoder(w).Encode(badges)
}

// store.EnsureBadges 로직
func (s *store) EnsureBadges(badges []*Badge, pluginID, botID string) ([]*Badge, error) {
    // 1. 플러그인용 타입 확보 (없으면 생성)
    // 2. 각 배지에 대해:
    //    - 이름으로 기존 배지 검색
    //    - 있으면 반환, 없으면 생성
}
```

#### 3.4.2 Grant API

**목적**: 다른 플러그인에서 배지를 자동 부여

```go
// POST /plugins/com.mattermost.badges/papi/v1/grant
func (p *Plugin) grantBadge(w http.ResponseWriter, r *http.Request, pluginID string) {
    // 1. 요청 본문 파싱
    var req *badgesmodel.GrantBadgeRequest
    json.NewDecoder(r.Body).Decode(&req)
    
    // 2. 권한 검사 (Bot이 부여 권한 있는지)
    if !canGrantBadge(granter, p.badgeAdminUserID, badge, badgeType) {
        // 권한 없음 에러
    }
    
    // 3. store.GrantBadge 호출
    shouldNotify, err := p.store.GrantBadge(req.BadgeID, req.UserID, req.BotID, req.Reason)
    
    // 4. 알림 발송
    if shouldNotify {
        p.notifyGrant(...)
    }
}
```

### 3.5 웹앱 상태 관리

#### 3.5.1 Redux 상태 구조

```typescript
// webapp/src/reducers/index.ts
{
    'plugins-com.mattermost.badges': {
        showRHS: Function | null,    // RHS 표시 액션 함수
        rhsView: RHSState,           // 'my' | 'all' | 'user' | 'badge'
        rhsUser: string | null,      // 선택된 사용자 ID
        rhsBadge: BadgeID | null     // 선택된 배지 ID
    }
}
```

#### 3.5.2 액션 타입

```typescript
// webapp/src/action_types/index.ts
const ActionTypes = {
    RECEIVED_SHOW_RHS_ACTION: 'RECEIVED_SHOW_RHS_ACTION',
    RECEIVED_RHS_VIEW: 'RECEIVED_RHS_VIEW',
    RECEIVED_RHS_USER: 'RECEIVED_RHS_USER',
    RECEIVED_RHS_BADGE: 'RECEIVED_RHS_BADGE',
};
```

#### 3.5.3 API 클라이언트

```typescript
// webapp/src/client/api.ts
class Client {
    private url = '/plugins/com.mattermost.badges/api/v1';
    
    async getUserBadges(userID: string): Promise<UserBadge[]> {
        return this.doGet(`${this.url}/getUserBadges/${userID}`);
    }
    
    async getBadgeDetails(badgeID: BadgeID): Promise<BadgeDetails|null> {
        return this.doGet(`${this.url}/getBadgeDetails/${badgeID}`);
    }
    
    async getAllBadges(): Promise<AllBadgesBadge[]> {
        return this.doGet(`${this.url}/getAllBadges`);
    }
}
```

---

## 4. 기술 부채 및 개선 로드맵

### 4.1 즉시 해결 필요 (높음)

#### 4.1.1 테스트 어댑터 업그레이드

**현재 상태**: `enzyme-adapter-react-16` 사용 중, React 17과 호환 문제

**해결 방안**:

```json
// webapp/package.json 수정
{
  "devDependencies": {
    // 삭제
    // "enzyme-adapter-react-16": "1.15.6",
    
    // 추가
    "@wojtekmaj/enzyme-adapter-react-17": "^0.6.7"
  }
}
```

```typescript
// webapp/tests/setup.tsx 수정
import Adapter from '@wojtekmaj/enzyme-adapter-react-17';
```

**설치 명령**:
```bash
cd webapp
npm install --save-dev @wojtekmaj/enzyme-adapter-react-17
npm uninstall enzyme-adapter-react-16
```

#### 4.1.2 테스트 커버리지 확대

**현재 상태**: 기본 HTTP 핸들러 테스트만 존재

**목표 테스트 추가**:

| 테스트 대상 | 파일 | 테스트 케이스 |
|------------|------|--------------|
| Store | `server/store_test.go` | AddBadge, GrantBadge, DeleteBadge |
| 권한 검사 | `server/utils_test.go` | canCreateBadge, canGrantBadge |
| API 핸들러 | `server/api_test.go` | 각 엔드포인트별 |
| 컴포넌트 | `webapp/src/components/**/*.test.tsx` | 렌더링, 이벤트 |

### 4.2 단기 개선 (중간)

#### 4.2.1 i18n 국제화

**현재 상태**: `webapp/i18n/` 폴더 존재하나 실제 번역 미적용

**구현 방안**:

```typescript
// webapp/src/i18n/index.ts
import ko from './ko.json';
import en from './en.json';

export const messages = { ko, en };

// 컴포넌트에서 사용
import {FormattedMessage} from 'react-intl';

<FormattedMessage
    id="badge.grant.title"
    defaultMessage="Grant Badge"
/>
```

**번역 파일 구조**:
```json
// webapp/i18n/ko.json
{
    "badge.grant.title": "배지 부여",
    "badge.create.title": "배지 생성",
    "badge.type.create.title": "배지 타입 생성"
}
```

#### 4.2.2 에러 처리 표준화

**현재 상태**: 기본 에러 메시지 사용

**개선 방안**:

```go
// server/errors.go (신규)
type PluginError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

var (
    ErrBadgeNotFound    = &PluginError{"BADGE_NOT_FOUND", "Badge not found"}
    ErrTypeNotFound     = &PluginError{"TYPE_NOT_FOUND", "Badge type not found"}
    ErrPermissionDenied = &PluginError{"PERMISSION_DENIED", "Permission denied"}
    ErrInvalidBadge     = &PluginError{"INVALID_BADGE", "Invalid badge data"}
)
```

#### 4.2.3 페이지네이션

**현재 상태**: 전체 데이터 일괄 조회

**개선 방안**:

```go
// API 수정
// GET /api/v1/getAllBadges?page=1&per_page=20
func (p *Plugin) getAllBadges(w http.ResponseWriter, r *http.Request, userID string) {
    page, _ := strconv.Atoi(r.URL.Query().Get("page"))
    perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
    
    badges, total, err := p.store.GetAllBadgesPaginated(page, perPage)
    // ...
}
```

### 4.3 장기 개선 (낮음)

#### 4.3.1 WebSocket 실시간 업데이트

**현재 상태**: 배지 부여 후 수동 새로고침 필요

**구현 방안**:

```go
// 서버: 배지 부여 시 WebSocket 이벤트 발송
p.API.PublishWebSocketEvent(
    "badge_granted",
    map[string]interface{}{
        "badge_id": badgeID,
        "user_id":  userID,
    },
    &model.WebsocketBroadcast{UserId: userID},
)
```

```typescript
// 웹앱: WebSocket 이벤트 핸들러 등록
registry.registerWebSocketEventHandler(
    'custom_com.mattermost.badges_badge_granted',
    (event) => {
        store.dispatch(refreshUserBadges(event.data.user_id));
    }
);
```

#### 4.3.2 KV Store 키 구조 개선

**현재 문제**: 단일 키에 모든 데이터 저장 → 스케일 제한

**개선 방안**:
```go
// 기존
KVKeyBadges = "badges"  // 모든 배지

// 개선
KVKeyBadgePrefix = "badge:"  // badge:{id}
KVKeyBadgeIndex  = "badges:index"  // 배지 ID 목록만
```

---

## 5. 신규 기능 제안

### 5.1 배지 통계 대시보드

**설명**: 관리자용 배지 현황 대시보드

**기능**:
- 총 배지 수, 부여 횟수, 활성 사용자 통계
- 기간별 배지 부여 추이 그래프
- 가장 많이 부여된 배지 TOP 10
- 가장 많은 배지를 받은 사용자 TOP 10

**구현 위치**:
- 서버: `server/api.go` - `/api/v1/stats` 엔드포인트 추가
- 웹앱: `webapp/src/components/admin_dashboard/` 새 컴포넌트

### 5.2 배지 만료 기능

**설명**: 특정 기간 후 자동 만료되는 배지 지원

**데이터 모델 수정**:
```go
type Badge struct {
    // 기존 필드...
    ExpiresAfter *time.Duration `json:"expires_after,omitempty"`  // 만료 기간
}

type Ownership struct {
    // 기존 필드...
    ExpiresAt *time.Time `json:"expires_at,omitempty"`  // 만료 시점
}
```

**구현 사항**:
- 배지 생성 시 만료 기간 설정 옵션
- 만료된 배지 자동 필터링
- 정기 정리 작업 (만료된 소유권 삭제)

### 5.3 팀/채널별 배지 필터링

**설명**: 특정 팀이나 채널에서만 사용 가능한 배지

**데이터 모델 수정**:
```go
type BadgeTypeDefinition struct {
    // 기존 필드...
    TeamIDs    []string `json:"team_ids,omitempty"`    // 허용된 팀 목록
    ChannelIDs []string `json:"channel_ids,omitempty"` // 허용된 채널 목록
}
```

**구현 사항**:
- 타입 생성 시 팀/채널 제한 옵션
- 배지 부여 시 컨텍스트 검사
- 배지 목록 조회 시 팀/채널 필터링

### 5.4 Webhook 연동

**설명**: 배지 이벤트에 대한 외부 시스템 연동

**지원 이벤트**:
- `badge.created` - 새 배지 생성
- `badge.granted` - 배지 부여
- `badge.revoked` - 배지 취소 (신규 기능)

**구현 방안**:
```go
// 설정에 Webhook URL 추가
type configuration struct {
    BadgesAdmin string
    WebhookURL  string  // 새로 추가
}

// 이벤트 발생 시 Webhook 호출
func (p *Plugin) sendWebhook(event string, data interface{}) {
    payload := map[string]interface{}{
        "event":     event,
        "timestamp": time.Now().Unix(),
        "data":      data,
    }
    // HTTP POST to WebhookURL
}
```

### 5.5 배지 취소(Revoke) 기능

**설명**: 부여된 배지를 관리자가 취소할 수 있는 기능

**구현 사항**:
- 슬래시 명령어: `/badges revoke --badge {id} --user @username`
- API 엔드포인트: `POST /api/v1/revoke`
- 취소 사유 기록
- 수신자에게 취소 알림 DM

**데이터 모델**:
```go
type RevokeRequest struct {
    BadgeID BadgeID `json:"badge_id"`
    UserID  string  `json:"user_id"`
    Reason  string  `json:"reason,omitempty"`
}
```

---

## 부록: API 엔드포인트 전체 목록

### 사용자 API (`/api/v1`)

| 메서드 | 경로 | 설명 | 인증 |
|--------|------|------|------|
| GET | `/getUserBadges/{userID}` | 사용자 배지 조회 | 사용자 |
| GET | `/getBadgeDetails/{badgeID}` | 배지 상세 조회 | 사용자 |
| GET | `/getAllBadges` | 전체 배지 목록 | 사용자 |

### 플러그인 API (`/papi/v1`)

| 메서드 | 경로 | 설명 | 인증 |
|--------|------|------|------|
| POST | `/ensure` | 배지 확보 | 플러그인 |
| POST | `/grant` | 배지 부여 | 플러그인 |

### 다이얼로그 API (`/dialog`)

| 메서드 | 경로 | 설명 |
|--------|------|------|
| POST | `/createBadge` | 배지 생성 다이얼로그 제출 |
| POST | `/createType` | 타입 생성 다이얼로그 제출 |
| POST | `/editBadge` | 배지 편집 다이얼로그 제출 |
| POST | `/editType` | 타입 편집 다이얼로그 제출 |
| POST | `/grant` | 배지 부여 다이얼로그 제출 |
| POST | `/createSubscription` | 구독 생성 다이얼로그 제출 |
| POST | `/deleteSubscription` | 구독 삭제 다이얼로그 제출 |

### 자동완성 API (`/autocomplete`)

| 메서드 | 경로 | 설명 |
|--------|------|------|
| GET | `/getBadgeSuggestions` | 부여 가능한 배지 제안 |
| GET | `/getEditBadgeSuggestions` | 편집 가능한 배지 제안 |
| GET | `/getBadgeTypeSuggestions` | 생성 가능한 타입 제안 |
| GET | `/getEditTypeSuggestions` | 편집 가능한 타입 제안 |

---

## 참고 자료

- [Mattermost Plugin Development Guide](https://developers.mattermost.com/integrate/plugins/)
- [Mattermost Server Plugin API Reference](https://developers.mattermost.com/integrate/plugins/server/reference/)
- [Mattermost Webapp Plugin API Reference](https://developers.mattermost.com/integrate/plugins/webapp/reference/)
- [Mattermost Plugin Best Practices](https://developers.mattermost.com/integrate/plugins/best-practices/)

