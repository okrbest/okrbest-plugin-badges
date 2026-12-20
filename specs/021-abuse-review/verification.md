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

## 로컬 서버 확인(T014)

사용자 승인(2026-12-20)을 받아 로컬 서버에 배포했다. 스키마는 14이고 `rr_mutual_reviews`와 제약이 생겼다. 시험 팀 하나, 팀 관리자 한 명, 구성원 두 명으로 헤드리스 Chromium에서 봤다.

| 확인 | 결과 |
|---|---|
| 기준 | 3회일 때 목록이 비었고, 3회+2회가 되자 한 줄이 나왔다(30P, 20P) |
| 근거 | 펼치면 다섯 칭찬과 카드 링크 다섯 개가 보인다 |
| 권한 | 시스템 권한이 없는 팀 관리자로 보고 확인했다. 일반 구성원의 목록 요청은 403 |
| 확인함으로 표시 | 메모와 함께 저장했다. 줄이 빠지고 완료 문구가 상태 영역에 나오고 초점이 구획 제목으로 간다. 감사 기록 "검토"에 메모가 든 한 줄이 보인다 |
| Escape | 대화상자가 닫히고 초점이 연 단추로 돌아간다 |
| DM 없음 | 확인 앞뒤로 두 사람의 DM 채널이 0개다. 같은 방법이 대조용 DM은 찾아냈다 |
| 어두운 테마, 375px | 읽히고 가로로 넘치지 않는다 |
| 콘솔 | 페이지 오류 0건 |

SC-003: 스크립트로 탭을 열어 근거 다섯 줄이 보이기까지 0.3초다. 확인은 단추 두 번과 선택 메모다. 사람이 직접 잰 시간은 미검증이다.

정리: 시험 사용자·팀은 API로 지웠고, 그 팀의 `rr_` 행은 승인을 받아 팀 ID로만 골라 SQL로 지웠다. 남은 행 0, 다른 팀의 행 수는 앞뒤가 같다. 로컬 서버에는 021 판 플러그인이 남아 있다.

## 수렴 확인(T015)

speckit-converge로 FR 15개, SC 6개, 수용 시나리오 16개와 원칙을 코드와 대조했다. 남은 일이 없어 태스크를 더하지 않았다.

| 기준 | 결과 | 근거 |
|---|---|---|
| SC-001 | 통과 | `TestMutualPairsMeetTheCriteria` 등 저장소 시험, 로컬 서버의 횟수와 합 일치 |
| SC-002 | 통과 | `TestMutualPairsCountOnlyPublicRecognitionsWithPoints`, `TestMutualRecognitions` |
| SC-003 | 스크립트로만 확인 | T014. 사람이 잰 시간은 미검증 |
| SC-004 | 통과 | `TestMutualPairsAreFastEnough`: 10,000건, 준비 포함 0.72초. 운영 크기의 실제 DB에서는 재지 않았다 |
| SC-005 | 통과 | `TestMutualReviewChecksTheCaller`, `TestMutualReviewRefusals` |
| SC-006 | 통과 | 새 실패 0건. 보내기·장부·교환·알림 코드는 diff가 없다 |

## 마무리(T017)

사용자 승인(2026-12-20)을 받아 push하고 PR #25를 만들었다. 병합은 rebase merge로 하고 사용자가 정한다.
