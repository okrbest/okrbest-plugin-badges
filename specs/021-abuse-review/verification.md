# 검증 기록: 상호 지급 검토 목록

## 작업 격리와 기준선(T001)

- 분류: 전체 결합 흐름. 사용자가 설계 판단을 맡겨 clarify는 건너뛰었다.
- worktree `.worktrees/021-abuse-review`, 브랜치 `021-abuse-review`, 시작 `master` `52a9cdc`
- 기준선(2026-12-20): Go 1,026 통과·실패 0·건너뜀 0(PostgreSQL 15, `-race`), jest 47 suites·526 통과, 타입·lint 통과
- 실행 방식: executing-plans(순차, TDD)

## 태스크 기록

| 태스크 | RED | GREEN |
|---|---|---|
| T002·T003 | 새 시험 11개 실패(표 없음, CHECK 위반, 빈 목록) | `Mutual\|Audit\|Settlement` 91개 통과. 칭찬 10,000건 시험은 준비를 포함해 0.72초(SC-004 2초) |
| T007 | 새 시험 5개 실패(저장·감사 없음) | `Review\|Mutual` 32개 통과. 동시 확인 8건에 감사 줄 1개 |
| T004·T008 | 라우트가 없어 404로 실패, i18n 키 대조 실패 | API·감사·포인트 관리 관련 105개 통과 |
| T005·T006·T009·T010 | 새 시험 20개 실패(클라이언트·구획·문장 없음) | jest 48 suites·545개 통과, 타입·lint 통과. 기존 시험은 가짜 클라이언트에 새 메서드를 더하고 감사 칩 목록에 "검토"를 더한 것만 바뀌었다 |

## 무변경 확인(T011)

`52a9cdc`와 비교했다.

- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 칭찬 보내기(`server/recognition_send.go`), 포인트 저장소, `000001`~`000013`은 diff가 없다.
- 기존 시험에서 바뀐 줄은 둘이다. 오류 키 개수(58 → 62)와 감사 칩 목록에 "검토"를 더한 줄이다.
- 새 서버 파일에는 로그 호출이 없고 오류 문자열에 사용자 ID가 없다.
- 확인할 때 게시물과 DM을 만들지 않는 것은 `TestMutualReviewMark`가 본다.

## 다국어(T012)

- 웹앱 619개, 서버 333개 키가 ko·en에서 같다. 새 키의 자리표시자가 같고 쓰이지 않는 새 키는 없다.

## 리뷰(T013)

독립 서브에이전트가 `52a9cdc..2841839`를 검토했다. Critical 0, Important 0, Minor 5, "병합 가능"이다. 영향을 기준으로 다시 판정했다.

| 지적 | 판정 | 처리 |
|---|---|---|
| 보내는 중에 취소해도 확인이 기록되고, 그사이 연 다른 짝의 대화상자가 닫힘 | Important로 올림(취소했는데 되돌릴 수 없는 기록이 남는다) | 답이 올 때까지 취소·닫기를 막음. `a review that is on its way cannot be cancelled` RED → GREEN |
| 패닉 로그의 URL에 두 사람의 ID가 들어감 | 고침(FR-014 위반) | `server/api.go`는 원본 소유라 그대로 두고, 핸들러가 쿼리를 읽은 뒤 요청에서 지움. `TestMutualReviewKeepsThePairOutOfAPanicLog` RED → GREEN |
| 이미 확인한 짝의 한국어 문구가 "다른 관리자"라고 단정함 | 고침(다시 시도한 본인일 수 있다) | 문구를 "이미 확인한 기록이에요."로 바꿈. `TestMutualReviewDoesNotBlameAnotherAdmin` RED → GREEN |
| 목록을 다시 읽을 때 [다시 시도] 단추의 초점이 사라짐 | Minor | deferred |
| 줄마다 단추 이름이 같아 낭독기에서 어느 짝인지 알기 어려움 | Minor | deferred |

앞단 프록시가 쿼리까지 기록하면 두 사람의 ID가 그 기록에 남는다. 플러그인이 막을 수 없다.

web-design-guidelines(`references/command.md`)로 `mutual_review_section.tsx`, `mutual_review_dialog.tsx`, `card_link.tsx`, `recognition_admin.scss`의 새 부분을 작성자가 직접 검토했다. 위의 Minor 둘 말고 찾은 문제는 없다. 실제 브라우저 확인은 T014에서 한다.

수정 뒤 전체 시험: Go 1,068 통과·실패 0·건너뜀 0(`-race`), jest 48 suites·546 통과, 타입·lint·`go vet` 통과.

## 품질 게이트(T012, `399b29c`)

- `go vet` 0, `make check-style` 0(golangci-lint 0 issues), `make dist` 0
- Go 전체 시험은 `make test` 대신 같은 시험을 나눠 동시에 돌렸다(`-race`, PostgreSQL 15): 1,068 통과·실패 0·건너뜀 0(SC-006)
- jest 48 suites·546 통과
