# Quickstart: OKR.BEST 디자인 정렬 검증

로컬 서버 주소·소켓·계정·DSN은 기록하지 않는다. 테스트 DB 환경 변수는 명령줄에만 둔다.

## 1. 기준선

```bash
go vet ./server/... ./badgesmodel/...
make check-style
make test
make dist
```

## 2. 규칙 검사

```bash
cd webapp
npx jest src/styles
```

결과:

- `design_rules.test.ts`: 규칙마다 위반 예가 잡히고 통과 예는 통과한다.
- `design_scan.test.ts`: 위반 0건이고, 제외 목록 7개 파일이 모두 있다.

일부러 실패시켜 본다. 확인한 뒤 되돌린다.

- `components/recognition_card/recognition_card.scss`에 `font-size: 11px;`을 넣으면 `recognition_card.scss:<줄> font-size …`로 실패한다.

## 3. 원본 파일 불변

```bash
git diff --stat master -- webapp/src/components/rhs webapp/src/components/user_popover
```

출력이 없어야 한다.

## 4. 품질 게이트

1절과 같다. 기준선 대비 새 실패가 0이어야 한다.

## 5. 로컬 서버 브라우저 확인

`make deploy`로 로컬 12.2 서버에 올린다. 배지 유형과 배지 두 개를 만들고, 한 사람에게 사유를 붙여 부여한다. 배지가 6개 이상인 사람도 하나 만든다.

1. **칭찬 패널 "배지" 탭**
   - 배지 목록, 배지 상세, 사람별 배지에서 보이는 모든 글자 요소의 계산된 `font-size`를 모은다.
   - 12px 미만이 0개이고 6단 밖이 0개여야 한다(SC-002).
   - 행의 패딩·테두리·모서리가 contracts/ui.md와 같아야 한다.
2. **배지 행 호버:** 마우스를 올리면 배경이 바뀌고 커서가 손가락이 된다.
3. **설명이 두 문단인 배지:** 문단 사이 여백이 0이다.
4. **프로필 팝오버**
   - "더 보기" 버튼의 계산된 배경이 호버 전후로 다르다(SC-004).
   - "배지 주기" 줄 높이가 18이다.
   - 제목이 12/600이다.
5. **칭찬 관리 → 설정 → 채널 칸:** 목록에 테두리가 없고, box-shadow에 헤어라인이 있으며, 행 글자가 15px이다.
6. **칭찬 카드와 칭찬 패널:** 이 기능 전과 계산값이 같다. 칭찬 하나와 패널 첫 항목의 주요 요소 값을 비교한다.
7. **어두운 테마(Onyx):** 글자와 배경이 읽히는지 눈으로 본다. 대비 측정은 하지 않고 미검증으로 적는다.
8. **정리:** 시험 계정·팀·배지를 지운다.
