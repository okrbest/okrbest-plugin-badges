# Implementation Plan: 접근성 후속 수정

**Branch**: `034-a11y-followup` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

## Summary

032가 넘긴 결함을 묶음별로 고친다. 같은 일을 화면마다 따로 하지 않도록 작은 공용 조각을 먼저 둔다.

## 공용 조각(`webapp/src/components/utils/`)

- `announcer.tsx`: `useAnnouncer()`가 `[region, announce]`를 준다. `region`은 늘 그려 두는 보이지 않는 `role="status"` 영역이고 `announce(text)`가 글자를 바꾼다. 같은 글자를 다시 알릴 수 있게 번갈아 쓰는 두 칸을 둔다.
- `loading.tsx`: `<Loading label>`은 보이지 않는 "불러오는 중…" 상태 글자다. 뼈대(장식)는 그대로 `aria-hidden`이다.
- `focus.ts`: `focusFirst(container)`, `useFocusWhen(condition, target)` 같은 작은 도우미. 포커스를 받는 제목·영역은 `tabIndex={-1}`이다.
- 보이지 않는 글자는 호스트의 `sr-only` 클래스를 쓴다(호스트의 다이얼로그가 쓰는 것과 같다).

## Technical Context

- 웹앱만 바뀐다. 서버, API, 마이그레이션은 바뀌지 않는다.
- 032의 검사가 그대로 지킨다: 훑기(`webapp/src/a11y/sweep.ts`), 스타일, 다이얼로그, 알림.
- 새 문구는 `webapp/i18n/{ko,en}.json`에 넣는다.

## Constitution Check

- 원본 소유 파일은 바꾸지 않는다.
- 디자인 토큰만 쓴다. 새 스타일을 더하면 `webapp/src/a11y/styles.test.ts`와 `src/styles` 검사가 본다.
- 고치는 것마다 실패하는 시험을 먼저 본다.

## 묶음과 파일

| 묶음 | 파일 |
|---|---|
| A 포커스 | `feedback/feedback_tab.tsx`, `recognition_panel/recognition_list.tsx`·`points_tab.tsx`·`rewards_tab.tsx`, `recognition_admin/index.tsx`·`admin_view.tsx`와 "더 보기"·"다시 시도"가 있는 탭 |
| B 알림 | 불러오는 중이 있는 탭과 목록, 결과 알림이 있는 `values_tab.tsx`·`celebrations_tab.tsx`·`rewards_tab.tsx`, 카드(`award_cycle_card.tsx`, `request_card.tsx`, `publish_card.tsx`), `cheer_modal.tsx` |
| C 폼 | 다이얼로그들의 제출 버튼과 필수 입력, `combobox.tsx` |
| D 그 밖 | `mutual_review_section.tsx`, 패널 `rewards_tab.tsx`, `card_view.tsx`, `analytics_parts.tsx`, `celebrations_tab.tsx`, 잘린 글의 스타일 |
