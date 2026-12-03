# 인수인계: 칭찬·시상·리워드 구현

이 문서는 칭찬·시상·리워드 기능을 이어서 구현할 작업자(사람 또는 코딩 에이전트)를 위한 시작 안내다.
작성일: 2026-12-03.

## 1. 현재 상태

| 항목 | 상태 |
|---|---|
| 설계 | [02-design.md](02-design.md)와 [03-roadmap.md](03-roadmap.md). **[결정]**은 제품 담당자가 정한 사항, **[제안]**은 검토 중 바뀔 수 있는 기본값이다 |
| 워크플로 | spec-workflow v1.4.0(spec-kit + Superpowers)을 도입했다. 정본은 [운영 문서](../workflow.md)와 [constitution](../../.specify/memory/constitution.md)이다 |
| `master` | 원본 0.2.2 + 워크플로 + PostgreSQL 저장소(develop 통합) + 웹앱 다국어(PR #1) + Node 24.13.1 빌드. 모든 새 작업은 여기서 시작한다 |
| `origin/develop` | 커밋 3개를 2026-12-03에 `master`로 옮겼다(cherry-pick이라 해시는 다르다). 새 작업에 쓰지 않는다 |
| 0단계 진행 | 0-1(브랜치 통합)과 0-7(구성 정리)은 끝났다. 0-3과 0-5는 일부 끝났다([03-roadmap.md](03-roadmap.md)). 0-2, 0-4, 0-6과 0-3·0-5의 남은 일부터 진행한다 |

## 2. 먼저 읽을 문서

1. [AGENTS.md](../../AGENTS.md) 또는 [CLAUDE.md](../../CLAUDE.md): 요청 분류와 단계별 스킬
2. [운영 문서](../workflow.md): 브랜치·선형 반영·품질 게이트·UI 작업 규칙
3. [constitution](../../.specify/memory/constitution.md): 원칙 I~IX
4. [구현 규율](../../.specify/implementation-discipline.md): 기준선과 영역별 검증 명령
5. 이 폴더의 [README](README.md) → [02-design.md](02-design.md) → [03-roadmap.md](03-roadmap.md)
6. UI 작업 전: OKR.BEST `DESIGN.md`([okrbest/okrbest](https://github.com/okrbest/okrbest))

## 3. 진행 방법

로드맵의 단계 하나를 spec-kit 기능 하나로 진행한다. 0단계부터 순서대로 한다.

```text
작업 브랜치 준비(NNN-<기능>) → speckit-specify → (speckit-clarify) → speckit-plan → speckit-tasks → (speckit-analyze)
  → speckit-implement [using-git-worktrees → subagent-driven-development 또는 executing-plans + TDD → 코드 리뷰 → 완료 전 검증]
  → speckit-converge → finishing-a-development-branch(master에 --ff-only)
```

- `speckit-specify`에는 해당 단계의 표(03-roadmap)와 관련 설계 절(02-design)을 입력으로 준다. 설계 문서를 다시 쓰지 않는다.
- 단계 안에서 설계와 다른 판단이 필요하면 구현을 멈추고 02-design을 먼저 고친다. **[결정]** 항목을 바꿔야 하면 제품 담당자에게 묻는다.
- 단계마다 `specs/NNN-<기능>/verification.md`에 실행한 명령, 종료 코드, 결과, 미검증 항목을 남긴다.

## 4. 0단계에서 주의할 점

- **저장소**: 데이터는 PostgreSQL에 있다(`server/sqlstore/`). 새 테이블은 `server/sqlstore/migrations/`에 `000002`부터 추가한다. 원본의 배지 회수는 `SQLStore.DeleteOwnershipEntry`로 옮겨 두었다.
- **플러그인 ID**: `com.okrbest.badges`로 바꾼다. 운영 중인 설치가 없으므로 데이터 이전은 하지 않는다. `plugin.json`의 `id`뿐 아니라 `badgesmodel/constants.go`의 `PluginPath`와 웹앱·문서의 경로도 함께 바꾸고, `make apply`로 생성 파일을 다시 만든다. KV→SQL 이전 코드는 테스트 데이터로만 검증한다.
- **Node·lockfile**: `.nvmrc`의 Node 24.13.1을 쓴다. `webapp/package-lock.json`은 이 판으로 다시 만들었고, 웹앱 기준선은 [구현 규율](../../.specify/implementation-discipline.md#이-프로젝트의-검증-수단)에 있다.
- **다국어**: PR #1(react-intl, en·ko 메시지)을 master에 반영했다. 0-5에서는 남은 문자열(슬래시 명령·다이얼로그 등 서버 쪽)과 서버 i18n을 이어서 한다.
- **lint**: `.golangci.yml`은 v2 형식이다. golangci-lint v2로 기준선을 측정한다.
- **원본 동기화**: `upstream-master` 브랜치는 원본만 따라가는 mirror다. 자체 커밋을 넣지 않는다. 원본은 아직 KV store를 쓰므로, 원본 커밋이 `server/store.go`를 건드리면 SQL 저장소에 맞게 adapt해야 한다(`signals`가 보호 경로로 표시한다).

## 5. 사용자(제품 담당자)에게 확인할 일

- **[결정]** 항목을 바꿔야 할 때
- 단계 완료 후 `master` 반영과 push
- 외부 서비스 연동, 고객 데이터, 배포처럼 되돌리기 어려운 작업
