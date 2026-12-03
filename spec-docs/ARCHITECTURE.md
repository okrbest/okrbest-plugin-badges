# Mattermost Badges 플러그인 아키텍처 문서

## 목차

1. [개요](#1-개요)
2. [저장소/빌드/실행 정보](#2-저장소빌드실행-정보)
3. [디렉터리 구조 맵](#3-디렉터리-구조-맵)
4. [실행 흐름 (런타임 플로우)](#4-실행-흐름-런타임-플로우)
5. [핵심 모듈/컴포넌트 설명](#5-핵심-모듈컴포넌트-설명)
6. [데이터 모델/저장소 접근](#6-데이터-모델저장소-접근)
7. [외부 연동/인터페이스](#7-외부-연동인터페이스)
8. [설정/구성 (Configurability)](#8-설정구성-configurability)
9. [권한 체계](#9-권한-체계)
10. [UI 확장 포인트](#10-ui-확장-포인트)
11. [알림 시스템](#11-알림-시스템)
12. [테스트 구조](#12-테스트-구조)

---

## 1. 개요

**Badges 플러그인**은 Mattermost 사용자들이 동료에게 배지를 부여하여 감사나 인정을 표시할 수 있는 기능을 제공하는 플러그인입니다.

### 주요 기능
- 배지 타입(Type) 생성 및 관리
- 배지(Badge) 생성 및 관리
- 사용자에게 배지 부여(Grant)
- 채널별 배지 알림 구독(Subscription)
- 다른 플러그인과의 API 연동

### 기술 스택
- **백엔드**: Go 1.12+
- **프론트엔드**: React 17, TypeScript, Redux
- **빌드**: Make, Webpack
- **테스트**: Go test, Jest + Enzyme

---

## 2. 저장소/빌드/실행 정보

### 2.1 저장소 정보

| 항목 | 값 |
|------|-----|
| Plugin ID | `com.mattermost.badges` |
| 버전 | 0.2.1 |
| 최소 서버 버전 | 5.12.0 |

### 2.2 빌드 요구사항

- **Go**: 1.12 이상
- **Node.js/npm**: webapp 빌드용
- **Make**: 빌드 자동화

### 2.3 주요 빌드 명령어

```bash
# 전체 빌드 (스타일 체크 + 테스트 + 배포판 생성)
make all

# 스타일 검사
make check-style

# 테스트 실행
make test

# 배포판 생성 (dist/ 폴더에 .tar.gz 생성)
make dist

# 서버에 배포
make deploy

# 개발 모드로 빌드 및 감시
make watch

# 정리
make clean
```

### 2.4 빌드 산출물

```
dist/
├── com.mattermost.badges-0.2.1.tar.gz   # 배포용 플러그인 번들
└── com.mattermost.badges/
    ├── plugin.json
    ├── assets/
    ├── server/dist/
    │   ├── plugin-linux-amd64
    │   ├── plugin-darwin-amd64
    │   └── plugin-windows-amd64.exe
    └── webapp/dist/
        └── main.js
```

---

## 3. 디렉터리 구조 맵

```
okrbest-plugin-badges/
├── server/                    # Go 백엔드
│   ├── main.go               # 엔트리포인트
│   ├── plugin.go             # 플러그인 핵심 구조체 및 라이프사이클
│   ├── api.go                # HTTP API 라우터 및 핸들러
│   ├── command.go            # 슬래시 명령어 처리
│   ├── store.go              # 데이터 저장소 (KV Store 추상화)
│   ├── store_atomic.go       # 원자적 저장소 연산
│   ├── configuration.go      # 플러그인 설정 관리
│   ├── constants.go          # 상수 정의
│   ├── suggestions.go        # 자동완성 제안
│   ├── utils.go              # 유틸리티 함수
│   └── command_parser/       # 명령어 파싱 유틸리티
│
├── webapp/                    # React/TypeScript 프론트엔드
│   ├── src/
│   │   ├── index.tsx         # 플러그인 엔트리포인트
│   │   ├── manifest.ts       # 플러그인 매니페스트
│   │   ├── constants.ts      # 프론트엔드 상수
│   │   ├── client/           # API 클라이언트
│   │   │   └── api.ts
│   │   ├── actions/          # Redux 액션
│   │   │   └── actions.ts
│   │   ├── reducers/         # Redux 리듀서
│   │   │   └── index.ts
│   │   ├── selectors/        # Redux 셀렉터
│   │   ├── components/       # React 컴포넌트
│   │   │   ├── rhs/          # Right-Hand Sidebar
│   │   │   ├── user_popover/ # 사용자 팝오버 확장
│   │   │   └── channel_header_button/
│   │   ├── types/            # TypeScript 타입 정의
│   │   ├── action_types/     # 액션 타입 상수
│   │   └── utils/            # 유틸리티
│   ├── tests/                # 테스트 설정
│   ├── package.json
│   ├── tsconfig.json
│   └── webpack.config.js
│
├── badgesmodel/               # 공유 데이터 모델 (Go 패키지)
│   ├── model.go              # 핵심 데이터 구조체
│   └── constants.go          # 모델 관련 상수
│
├── build/                     # 빌드 도구
│   ├── setup.mk              # 빌드 환경 설정
│   ├── custom.mk             # 커스텀 빌드 설정
│   ├── manifest/             # 매니페스트 처리 도구
│   └── pluginctl/            # 플러그인 제어 도구
│
├── assets/                    # 정적 리소스 (아이콘 등)
├── public/                    # 공개 에셋 (app-bar-icon 등)
├── plugin.json               # 플러그인 매니페스트
├── Makefile                  # 빌드 자동화
├── go.mod                    # Go 모듈 정의
└── go.sum                    # Go 의존성 체크섬
```

---

## 4. 실행 흐름 (런타임 플로우)

### 4.1 플러그인 활성화 흐름

```
Mattermost Server
       │
       ▼
┌──────────────────┐
│  OnActivate()    │  ← server/plugin.go
│  - Bot 생성      │
│  - Store 초기화  │
│  - API 라우터 설정│
│  - 슬래시 명령 등록│
└────────┬─────────┘
         │
         ▼
┌──────────────────┐
│  Webapp 로드     │  ← webapp/src/index.tsx
│  - Reducer 등록  │
│  - RHS 등록      │
│  - 메뉴 등록     │
└──────────────────┘
```

### 4.2 배지 부여 흐름

```
사용자 액션
    │
    ├─► 슬래시 명령어 (/badges grant)
    │         │
    │         ▼
    │   ┌─────────────────┐
    │   │ ExecuteCommand  │ command.go
    │   │ → runGrant()    │
    │   └────────┬────────┘
    │            │
    │            ▼
    │   ┌─────────────────┐
    │   │ 대화상자 열기    │ Interactive Dialog
    │   └────────┬────────┘
    │            │
    └─► 프로필 팝오버 "배지 부여" 클릭
              │
              ▼
    ┌─────────────────────┐
    │ dialogGrant()       │ api.go
    │ → store.GrantBadge()│
    └─────────┬───────────┘
              │
              ▼
    ┌─────────────────────┐
    │ notifyGrant()       │ 알림 발송
    │ - DM 발송           │
    │ - 채널 알림 (선택)  │
    │ - 구독 채널 알림    │
    └─────────────────────┘
```

### 4.3 API 요청 처리 흐름

```
HTTP Request
     │
     ▼
┌────────────────────┐
│ ServeHTTP()        │ plugin.go
│ → mux.Router       │
└─────────┬──────────┘
          │
          ├─► /api/v1/*          (사용자 API)
          │   └─► extractUserMiddleware
          │       └─► getUserBadges, getBadgeDetails, getAllBadges
          │
          ├─► /papi/v1/*         (플러그인 API)
          │   └─► checkPluginRequest
          │       └─► ensureBadges, grantBadge
          │
          ├─► /autocomplete/*    (자동완성)
          │   └─► getBadgeSuggestions, getBadgeTypeSuggestions
          │
          └─► /dialog/*          (대화상자 제출)
              └─► dialogCreateBadge, dialogGrant, ...
```

---

## 5. 핵심 모듈/컴포넌트 설명

### 5.1 서버 모듈

#### Plugin 구조체 (`server/plugin.go`)

```go
type Plugin struct {
    plugin.MattermostPlugin
    configurationLock sync.RWMutex
    configuration     *configuration
    mm                *pluginapi.Client  // Mattermost API 클라이언트
    BotUserID         string             // 봇 사용자 ID
    store             Store              // 데이터 저장소
    router            *mux.Router        // HTTP 라우터
    badgeAdminUserID  string             // 배지 관리자 ID
}
```

**주요 메서드:**
- `OnActivate()`: 플러그인 활성화 시 초기화
- `ServeHTTP()`: HTTP 요청 처리
- `ExecuteCommand()`: 슬래시 명령어 실행
- `OnConfigurationChange()`: 설정 변경 처리

#### Store 인터페이스 (`server/store.go`)

```go
type Store interface {
    // 조회
    GetUserBadges(userID string) ([]*badgesmodel.UserBadge, error)
    GetAllBadges() ([]*badgesmodel.AllBadgesBadge, error)
    GetBadgeDetails(badgeID BadgeID) (*BadgeDetails, error)
    
    // 배지 관리
    AddBadge(badge *Badge) (*Badge, error)
    GrantBadge(badgeID BadgeID, userID, grantedBy, reason string) (bool, error)
    UpdateBadge(b *Badge) error
    DeleteBadge(bID BadgeID) error
    
    // 타입 관리
    AddType(t *BadgeTypeDefinition) (*BadgeTypeDefinition, error)
    GetType(tID BadgeType) (*BadgeTypeDefinition, error)
    UpdateType(t *BadgeTypeDefinition) error
    DeleteType(tID BadgeType) error
    
    // 구독 관리
    AddSubscription(tID BadgeType, cID string) error
    RemoveSubscriptions(tID BadgeType, cID string) error
    
    // 플러그인 API
    EnsureBadges(badges []*Badge, pluginID, botID string) ([]*Badge, error)
}
```

#### API 라우터 (`server/api.go`)

| 경로 | 메서드 | 핸들러 | 설명 |
|------|--------|--------|------|
| `/api/v1/getUserBadges/{userID}` | GET | getUserBadges | 사용자 배지 조회 |
| `/api/v1/getBadgeDetails/{badgeID}` | GET | getBadgeDetails | 배지 상세 조회 |
| `/api/v1/getAllBadges` | GET | getAllBadges | 전체 배지 목록 |
| `/papi/v1/ensure` | POST | ensureBadges | 배지 확보 (플러그인용) |
| `/papi/v1/grant` | POST | grantBadge | 배지 부여 (플러그인용) |
| `/dialog/*` | POST | dialog* | 대화상자 제출 처리 |

### 5.2 웹앱 모듈

#### 플러그인 초기화 (`webapp/src/index.tsx`)

```typescript
class Plugin {
    async initialize(registry: PluginRegistry, store: Store) {
        // Redux 리듀서 등록
        registry.registerReducer(Reducer);
        
        // 사용자 팝오버에 배지 목록 추가
        registry.registerPopoverUserAttributesComponent(BadgeList);
        
        // RHS (Right-Hand Sidebar) 등록
        const {showRHSPlugin, toggleRHSPlugin} = 
            registry.registerRightHandSidebarComponent(UserBadges, 'Badges');
        
        // 채널 헤더 버튼 등록
        registry.registerChannelHeaderButtonAction(...);
        
        // 앱바 컴포넌트 등록
        registry.registerAppBarComponent(...);
        
        // 메인 메뉴 액션 등록
        registry.registerMainMenuAction('Create badge', ...);
        registry.registerMainMenuAction('Create badge type', ...);
        
        // 채널 헤더 메뉴 등록
        registry.registerChannelHeaderMenuAction('Add badge subscription', ...);
    }
}
```

#### API 클라이언트 (`webapp/src/client/api.ts`)

```typescript
class Client {
    async getUserBadges(userID: string): Promise<UserBadge[]>
    async getBadgeDetails(badgeID: BadgeID): Promise<BadgeDetails|null>
    async getAllBadges(): Promise<AllBadgesBadge[]>
}
```

#### Redux 상태 구조

```typescript
{
    'plugins-com.mattermost.badges': {
        showRHS: Function,      // RHS 표시 액션
        rhsView: RHSState,      // 현재 RHS 뷰 상태
        rhsUser: string | null, // 선택된 사용자 ID
        rhsBadge: BadgeID | null // 선택된 배지 ID
    }
}
```

---

## 6. 데이터 모델/저장소 접근

### 6.1 핵심 데이터 모델

#### Badge (배지)

```go
type Badge struct {
    ID          BadgeID   `json:"id"`          // 고유 식별자
    Name        string    `json:"name"`        // 이름 (최대 20자)
    Description string    `json:"description"` // 설명 (최대 120자)
    Image       string    `json:"image"`       // 이모지 이름
    ImageType   ImageType `json:"image_type"`  // 이미지 타입 (emoji)
    Multiple    bool      `json:"multiple"`    // 다중 부여 가능 여부
    Type        BadgeType `json:"type"`        // 배지 타입 ID
    CreatedBy   string    `json:"created_by"`  // 생성자 사용자 ID
}
```

#### BadgeTypeDefinition (배지 타입)

```go
type BadgeTypeDefinition struct {
    ID        BadgeType        `json:"id"`         // 고유 식별자
    Name      string           `json:"name"`       // 타입 이름
    Frame     string           `json:"frame"`      // 프레임 (미사용)
    CreatedBy string           `json:"created_by"` // 생성자
    CanGrant  PermissionScheme `json:"can_grant"`  // 부여 권한
    CanCreate PermissionScheme `json:"can_create"` // 생성 권한
}

type PermissionScheme struct {
    Everyone  bool            `json:"everyone"`   // 모든 사용자 허용
    Roles     map[string]bool `json:"roles"`      // 역할별 허용
    AllowList map[string]bool `json:"allow_list"` // 허용 목록
    BlockList map[string]bool `json:"block_list"` // 차단 목록
}
```

#### Ownership (소유권/부여 기록)

```go
type Ownership struct {
    User      string    `json:"user"`       // 수신자 사용자 ID
    GrantedBy string    `json:"granted_by"` // 부여자 사용자 ID
    Badge     BadgeID   `json:"badge"`      // 배지 ID
    Reason    string    `json:"reason"`     // 부여 사유
    Time      time.Time `json:"time"`       // 부여 시간
}
```

#### Subscription (구독)

```go
type Subscription struct {
    TypeID    BadgeType // 배지 타입 ID
    ChannelID string    // 채널 ID
}
```

### 6.2 KV Store 키 구조

> 2026-12-03부터 데이터는 PostgreSQL(`server/sqlstore/`)에 저장한다. 이 절의 KV 구조는 이전 판의 구조이며, 처음 활성화할 때 SQL로 한 번 옮기는 원본 데이터 형식으로만 남아 있다.

Mattermost의 KV Store를 사용하여 데이터를 저장합니다.

| 키 | 타입 | 설명 |
|----|------|------|
| `badges` | `[]*Badge` | 전체 배지 목록 |
| `types` | `[]*BadgeTypeDefinition` | 전체 배지 타입 목록 |
| `ownership` | `[]Ownership` | 전체 배지 소유권 기록 |
| `subs` | `[]Subscription` | 전체 구독 목록 |

### 6.3 원자적 연산 패턴

동시성 문제를 방지하기 위해 Compare-And-Set 패턴을 사용합니다:

```go
func (s *store) doAtomic(f func() (bool, error)) error {
    // 최대 5회 재시도
    for i := 0; i < 5; i++ {
        done, err := f()
        if err != nil {
            return err
        }
        if done {
            return nil
        }
    }
    return errors.New("atomic operation failed after retries")
}
```

---

## 7. 외부 연동/인터페이스

### 7.1 Plugin API (다른 플러그인용)

다른 Mattermost 플러그인에서 배지 기능을 활용할 수 있는 API를 제공합니다.

#### 배지 확보 (Ensure)

새 배지를 생성하거나 기존 배지를 반환합니다.

**URL**: `POST /plugins/com.mattermost.badges/papi/v1/ensure`

**요청 본문**:
```json
{
    "Badges": [
        {
            "name": "Achievement Badge",
            "description": "For great achievements",
            "image": "smile",
            "image_type": "emoji",
            "multiple": true
        }
    ],
    "BotID": "bot_user_id"
}
```

#### 배지 부여 (Grant)

**URL**: `POST /plugins/com.mattermost.badges/papi/v1/grant`

**요청 본문**:
```json
{
    "BadgeID": "badge_id",
    "UserID": "user_id",
    "BotID": "bot_user_id",
    "Reason": "Great work on the project!"
}
```

### 7.2 사용 예시 (Go 플러그인)

```go
import "github.com/larkox/mattermost-plugin-badges/badgesmodel"

// 배지 확보
req := &badgesmodel.EnsureBadgesRequest{
    Badges: []*badgesmodel.Badge{{
        Name:      "My Badge",
        Image:     "star",
        ImageType: badgesmodel.ImageTypeEmoji,
    }},
    BotID: botID,
}

resp, err := p.API.PluginHTTP(&model.PluginHTTPRequest{
    Method: http.MethodPost,
    URL:    badgesmodel.PluginPath + badgesmodel.PluginAPIPath + badgesmodel.PluginAPIPathEnsure,
    Body:   reqBytes,
})
```

---

## 8. 설정/구성 (Configurability)

### 8.1 플러그인 설정

`plugin.json`의 `settings_schema`에 정의된 설정:

| 설정 키 | 타입 | 설명 |
|---------|------|------|
| `BadgesAdmin` | text | 배지 관리자 사용자명. 시스템 관리자 외에 추가로 배지 관리 권한을 부여할 사용자 |

### 8.2 설정 적용 흐름

```go
// server/configuration.go
func (p *Plugin) OnConfigurationChange() error {
    var configuration = new(configuration)
    
    // 설정 로드
    p.API.LoadPluginConfiguration(configuration)
    
    // 배지 관리자 사용자 ID 조회
    if configuration.BadgesAdmin != "" {
        u, _ := p.API.GetUserByUsername(configuration.BadgesAdmin)
        p.badgeAdminUserID = u.Id
    }
    
    p.setConfiguration(configuration)
    return nil
}
```

### 8.3 시스템 관리자 콘솔

**시스템 콘솔 > 플러그인 > Badges** 에서 설정 가능:

- Badges admin: 배지 관리자로 지정할 사용자명

---

## 9. 권한 체계

### 9.1 권한 계층

```
시스템 관리자 (System Admin)
    │
    ├── 모든 타입 생성/편집/삭제
    ├── 모든 배지 생성/편집/삭제
    └── 모든 배지 부여

배지 관리자 (BadgesAdmin 설정)
    │
    ├── 모든 타입 생성/편집/삭제
    ├── 모든 배지 생성/편집/삭제
    └── 모든 배지 부여

배지 생성자 (Badge Creator)
    │
    └── 자신이 생성한 배지 부여

일반 사용자
    │
    ├── BadgeType.CanCreate 권한에 따라 배지 생성
    └── BadgeType.CanGrant 권한에 따라 배지 부여
```

### 9.2 권한 검사 함수

```go
// 타입 생성 권한
func canCreateType(user *model.User, badgeAdminID string, isPlugin bool) bool

// 배지 생성 권한
func canCreateBadge(user *model.User, badgeAdminID string, t *BadgeTypeDefinition) bool

// 배지 부여 권한
func canGrantBadge(user *model.User, badgeAdminID string, badge *Badge, t *BadgeTypeDefinition) bool

// 타입 편집 권한
func canEditType(user *model.User, badgeAdminID string, t *BadgeTypeDefinition) bool

// 배지 편집 권한
func canEditBadge(user *model.User, badgeAdminID string, badge *Badge) bool
```

### 9.3 권한 설정 예시

| 시나리오 | Everyone Can Create | Can Create Allowlist | Everyone Can Grant | Can Grant Allowlist |
|----------|---------------------|----------------------|--------------------|---------------------|
| 관리자만 생성/부여 | false | 비움 | false | 비움 |
| 특정 사용자만 생성, 모두 부여 | false | user1 | true | 비움 |
| 모두 생성, 자신이 만든 것만 부여 | true | 비움 | false | 비움 |
| 모두 생성/부여 | true | 비움 | true | 비움 |

---

## 10. UI 확장 포인트

### 10.1 Mattermost 플러그인 레지스트리 활용

```typescript
// webapp/src/index.tsx

// 1. 사용자 팝오버 확장
registry.registerPopoverUserAttributesComponent(BadgeList);

// 2. RHS (Right-Hand Sidebar) 등록
registry.registerRightHandSidebarComponent(UserBadges, 'Badges');

// 3. 채널 헤더 버튼
registry.registerChannelHeaderButtonAction(
    <ChannelHeaderButton/>,
    toggleRHS,
    'Badges',
    'Open the list of all badges.'
);

// 4. 앱바 컴포넌트 (Mattermost v6+)
registry.registerAppBarComponent(iconURL, toggleRHS, 'tooltip');

// 5. 메인 메뉴 액션
registry.registerMainMenuAction('Create badge', callback, null);

// 6. 채널 헤더 메뉴
registry.registerChannelHeaderMenuAction('Add badge subscription', callback);
```

### 10.2 컴포넌트 구조

```
components/
├── rhs/                      # Right-Hand Sidebar
│   ├── index.tsx            # RHS 메인 컴포넌트
│   ├── all_badges.tsx       # 전체 배지 목록
│   ├── user_badges.tsx      # 사용자 배지 목록
│   └── badge_details.tsx    # 배지 상세 정보
│
├── user_popover/            # 사용자 프로필 팝오버
│   └── index.tsx            # 배지 목록 표시
│
└── channel_header_button/   # 채널 헤더 버튼
    └── index.tsx            # 배지 아이콘 버튼
```

---

## 11. 알림 시스템

### 11.1 알림 흐름

```
배지 부여
    │
    ▼
┌──────────────────────┐
│ notifyGrant()        │
└──────────┬───────────┘
           │
           ├─► 수신자에게 DM 발송
           │   "You received the badge..."
           │
           ├─► [선택] 현재 채널에 알림
           │   "Notify on this channel" 체크 시
           │
           └─► 구독 채널들에 알림
               해당 타입을 구독한 모든 채널에 발송
```

### 11.2 알림 메시지 형식

**DM 메시지:**
```
You received the badge "감사합니다" from @username!
Reason: 프로젝트에 큰 기여를 해주셔서 감사합니다.
```

**채널 알림:**
```
@recipient received the badge "감사합니다" from @grantor!
Reason: 프로젝트에 큰 기여를 해주셔서 감사합니다.
```

---

## 12. 테스트 구조

### 12.1 서버 테스트

**위치**: `server/*_test.go`

**실행**:
```bash
make test
# 또는
go test -v -race ./server/...
```

**커버리지 리포트**:
```bash
make coverage
```

### 12.2 웹앱 테스트

**위치**: `webapp/tests/`, `webapp/src/**/*.test.tsx`

**설정**: `webapp/package.json` 의 jest 설정

**실행**:
```bash
cd webapp
npm run test

# 감시 모드
npm run test:watch

# CI 모드
npm run test-ci
```

**테스트 환경**:
- Jest 26.6.3
- Enzyme 3.11.0 + enzyme-adapter-react-16
- jest-canvas-mock

### 12.3 테스트 설정

```typescript
// webapp/tests/setup.tsx
import Adapter from 'enzyme-adapter-react-16';
import {configure} from 'enzyme';

configure({adapter: new Adapter()});
```

---

## 부록: 슬래시 명령어 레퍼런스

| 명령어 | 설명 |
|--------|------|
| `/badges grant` | 배지 부여 대화상자 열기 |
| `/badges grant --user @username --badge badgeID` | 직접 배지 부여 |
| `/badges create badge` | 배지 생성 대화상자 열기 |
| `/badges create type` | 배지 타입 생성 대화상자 열기 |
| `/badges edit badge --id badgeID` | 배지 편집 대화상자 열기 |
| `/badges edit type --type typeID` | 타입 편집 대화상자 열기 |
| `/badges subscription create` | 구독 생성 대화상자 열기 |
| `/badges subscription remove` | 구독 제거 대화상자 열기 |

