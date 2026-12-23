# Quickstart: 대시보드 연동(Culture Signals)

## 1. 자동 검사

- 서버: `BADGES_TEST_REQUIRE_DB=true`로 `go test -race ./...`
- 게이트: `make check-style`, `make test`, `make dist`

## 2. 로컬 서버(사용자 승인 뒤, 두 플러그인을 함께 올린다)

1. 시험 팀에서 공개 칭찬 몇 건(가치 있는 것 포함)과 비공개 감사를 보낸다.
2. 구성원으로 `GET /culture/summary`를 불러 수를 손으로 센 값과 대조한다. 비공개 감사는 세지 않는다(SC-001, SC-003).
3. 팀 구성원이 아닌 사람은 403, 잘못된 기간은 400이다(SC-002).
4. dashboard의 팀 대시보드를 열어 Culture Signals에 같은 값이 보이는지 본다(SC-005).
5. 대시보드를 열어 둔 채 공개 칭찬을 보내면 값이 바뀐다. 취소하면 다시 바뀐다(SC-004).
6. 시험 데이터를 API로 지우고, 남은 행은 승인 뒤 SQL로 지운다.
