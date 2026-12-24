# Implementation Plan: 접근성 점검

**Branch**: `032-accessibility` | **Date**: 2026-12-24 | **Spec**: [spec.md](spec.md)

## Summary

자체 화면을 세 겹으로 점검하고 하한에 못 미치는 곳을 고친다.

1. **훑기 시험**(`webapp/src/a11y/`): 기존 화면 시험이 그리는 상태를 모아 axe-core를 돌린다. 화면 파일이 그리는 시험에 닿는지 보는 지킴이를 둔다.
2. **소스 검사**(`webapp/src/a11y/`): 컴파일한 스타일에서 포커스 테두리를 지운 선택자, 움직임 줄이기 없는 전환.
3. **브라우저 측정**(로컬 서버, Playwright와 axe-core): 대비(밝은·어두운 테마), 대상 크기, 키보드 흐름, 다이얼로그의 포커스.

## Technical Context

- 웹앱: TypeScript, React 19, jest 30(jsdom). axe-core 4.14.1은 이미 잠금 파일에 있다(lint 플러그인의 의존). 시험에서 직접 쓰므로 `webapp/package.json`의 devDependencies에 같은 판을 적는다.
- jsdom은 배치와 색을 계산하지 않는다. 그래서 대비·크기·보이는 포커스는 브라우저에서만 잰다. 훑기 시험에서는 `color-contrast`를 끈다.
- 다이얼로그는 react-bootstrap `Modal`이다(호스트의 GenericModal은 플러그인에 내보내지 않는다). 포커스 가두기와 되돌리기는 그 컴포넌트가 한다. 브라우저에서 확인한다.
- 서버 코드는 바꾸지 않는다.

## Constitution Check

- 원본 소유 파일, `server/api.go`, `badgesmodel/`, 배포한 마이그레이션: 바꾸지 않는다.
- 디자인 시스템: 값은 `spec-docs/design.md`의 토큰만 쓴다. 대비를 올리려 색을 새로 만들지 않고 투명도·테마 변수 선택을 바꾼다.
- 검증: 고치는 것마다 실패를 먼저 본다(훑기 시험, 소스 검사). 브라우저에서만 보이는 것(대비, 크기)은 잰 값의 전후를 적는다.

## Project Structure

```text
webapp/src/a11y/
  sweep.ts               # 시험이 그린 상태를 모아 axe-core로 훑음. 끈 규칙과 자체 검사
  sweep.test.ts          # 훑기가 잡아야 할 것을 잡는지
  coverage.test.ts       # 화면 파일이 그리는 시험에 닿는지
  style_rules.ts, styles.test.ts  # 움직임, 포커스 테두리, 두 링크의 크기
  dialogs.test.ts        # 다이얼로그는 공용 Modal만
  announce.test.ts       # 불러오기 실패 문구는 alert
webapp/tests/setup.tsx   # 시험 파일 끝의 훑기, 누르기 전 상태 모으기
webapp/src/components/utils/dialog.tsx  # Tab을 가두는 공용 Modal
spec-docs/recognition/accessibility.md  # 기준, 방법, 잰 값, 미검증
```

## 진행

조사(research.md)에 훑기와 측정에서 나온 것을 번호로 적고, 고칠 것을 tasks.md에 더한다. 고칠 범위는 점검 결과가 정한다.
