import {createIntl} from 'react-intl';

import type {AuditLine} from 'types/recognition';

import {auditActorName, auditLineText} from './audit_lines';
import {messages} from './test_utils';

// Sentences of the audit log (specs/019-audit-adjustment/contracts/ui.md §1, data-model.md).

const intl = createIntl({locale: 'ko', messages: messages('ko')});
const names: Record<string, string> = {u1: '준호', u2: '소라', a1: '하준', m1: '민지'};
const nameOf = (id: string) => names[id] ?? '';

const line = (patch: Partial<AuditLine>): AuditLine => ({
    id: 'x',
    actor_id: 'a1',
    subject_id: null,
    category: 'settings',
    action: 'points_settings_changed',
    entity_type: 'team_settings',
    entity_id: 't1',
    detail: {},
    created_at: 0,
    ...patch,
});

const text = (patch: Partial<AuditLine>) => auditLineText(line(patch), intl, nameOf);

describe('audit line sentences', () => {
    test('a balance adjustment, up and down, with its reason', () => {
        expect(text({category: 'adjustment', action: 'points_adjusted', subject_id: 'u1', detail: {delta: 10, reason: '행사 상품 누락', balance_after: 70}})).
            toBe('준호 님의 포인트를 +10P 조정했어요 · 사유: 행사 상품 누락');
        expect(text({category: 'adjustment', action: 'points_adjusted', subject_id: 'u1', detail: {delta: -5, reason: '중복 지급', balance_after: 65}})).
            toBe('준호 님의 포인트를 \u22125P 조정했어요 · 사유: 중복 지급');
    });

    test('point settings, old and new', () => {
        expect(text({detail: {changes: {monthly_allowance: {from: 100, to: 200}}}})).toBe('월 지급 한도 100P → 200P');
        expect(text({detail: {changes: {
            enabled: {from: false, to: true},
            per_recipient_max: {from: 30, to: 50},
            won_per_point: {from: null, to: 100},
            show_on_card: {from: true, to: false},
        }}})).toBe('포인트 사용 꺼짐 → 켜짐, 1인당 최대 30P → 50P, 1P의 원화 가치 없음 → 100원, 카드에 포인트 표시 켜짐 → 꺼짐');
        expect(text({detail: {changes: {won_per_point: {from: 100, to: null}}}})).toBe('1P의 원화 가치 100원 → 없음');
    });

    test('reward managers', () => {
        expect(text({action: 'reward_manager_added', subject_id: 'm1'})).toBe('리워드 담당자에 민지 님을 더했어요');
        expect(text({action: 'reward_manager_removed', subject_id: 'm1'})).toBe('리워드 담당자에서 민지 님을 뺐어요');
    });

    test('a review of two people', () => {
        const line = {category: 'review' as const, action: 'mutual_reviewed' as const, subject_id: 'm1', entity_type: 'user', entity_id: 'gone'};
        expect(text({...line, detail: {count_ab: 3, points_ab: 60, count_ba: 2, points_ba: 40, through_at: 900, note: '같은 프로젝트'}})).
            toBe('민지 님과 알 수 없는 사용자 님이 주고받은 칭찬 5회를 확인했어요 · 메모: 같은 프로젝트');
        expect(text({...line, entity_id: 'm1', detail: {count_ab: 3, count_ba: 4}})).toBe('민지 님과 민지 님이 주고받은 칭찬 7회를 확인했어요');
    });

    test('settling the points of someone who left', () => {
        const line = {category: 'departure' as const, action: 'departed_settled' as const, subject_id: 'm1', entity_type: 'departed_settlement'};
        expect(text({...line, detail: {outcome: 'paid', points: 1080, won_per_point: 100, note: '12월 급여'}})).
            toBe('민지 님의 남은 1,080P를 지급함으로 정산했어요 · 1P 100원 · 메모: 12월 급여');
        expect(text({...line, detail: {outcome: 'none', points: 5}})).toBe('민지 님의 남은 5P를 정산 없음으로 마무리했어요');
    });

    test('an award bonus names the winner, the points and the program (024)', () => {
        expect(text({category: 'award', action: 'award_bonus_paid', subject_id: 'm1', entity_type: 'award_cycle', detail: {points: 50, program: '이달의 동료'}})).
            toBe('민지 님에게 시상 보너스 50P를 줬어요(이달의 동료)');
    });

    test('settlement managers', () => {
        expect(text({action: 'settlement_manager_added', subject_id: 'm1'})).toBe('정산 담당자에 민지 님을 더했어요');
        expect(text({action: 'settlement_manager_removed', subject_id: 'm1'})).toBe('정산 담당자에서 민지 님을 뺐어요');
    });

    test('reward items', () => {
        const reward = {category: 'reward' as const, entity_type: 'reward'};
        expect(text({...reward, action: 'reward_created', detail: {name: '커피 쿠폰', price: 50, stock: null, limit: null}})).
            toBe('리워드 항목을 더했어요 · 커피 쿠폰 · 50P · 재고 무제한');
        expect(text({...reward, action: 'reward_created', detail: {name: '간식 박스', price: 30, stock: 2, limit: {count: 1, period: 'month'}}})).
            toBe('리워드 항목을 더했어요 · 간식 박스 · 30P · 재고 2개 · 월 1회');
        const changes = {
            price: {from: 50, to: 60},
            stock: {from: 3, to: null},
            limit: {from: null, to: {count: 2, period: 'quarter'}},
            active: {from: true, to: false},
        };
        expect(text({...reward, action: 'reward_updated', detail: {name: '커피 쿠폰', changes}})).toBe('리워드 항목을 고쳤어요 · 커피 쿠폰 · 가격 50P → 60P, 재고 3개 → 무제한, 1인 한도 없음 → 분기 2회, 보이기 보임 → 숨김');
        expect(text({...reward, action: 'reward_updated', detail: {name: '새 이름', changes: {name: {from: '옛 이름', to: '새 이름'}, description: {from: '', to: '설명'}}}})).
            toBe('리워드 항목을 고쳤어요 · 새 이름 · 이름 옛 이름 → 새 이름, 설명 없음 → 설명');
        expect(text({...reward, action: 'reward_hidden', detail: {name: '커피 쿠폰'}})).toBe('리워드 항목을 숨겼어요 · 커피 쿠폰');
        expect(text({...reward, action: 'reward_shown', detail: {name: '커피 쿠폰'}})).toBe('리워드 항목을 다시 보이게 했어요 · 커피 쿠폰');
        expect(text({...reward, action: 'reward_image_set', detail: {name: '커피 쿠폰'}})).toBe('리워드 항목 이미지를 올렸어요 · 커피 쿠폰');
        expect(text({...reward, action: 'reward_image_removed', detail: {name: '커피 쿠폰'}})).toBe('리워드 항목 이미지를 지웠어요 · 커피 쿠폰');
    });

    test('redemption requests, with a note or a reason when there is one', () => {
        const r = {category: 'redemption' as const, entity_type: 'redemption', subject_id: 'u2'};
        const d = {reward_name: '커피 쿠폰', price: 50};
        expect(text({...r, action: 'redemption_requested', detail: d})).toBe('소라 님이 커피 쿠폰(50P) 교환을 신청했어요');
        expect(text({...r, action: 'redemption_approved', detail: d})).toBe('소라 님의 커피 쿠폰(50P) 신청을 승인했어요');
        expect(text({...r, action: 'redemption_approved', detail: {...d, note: '금요일 지급'}})).toBe('소라 님의 커피 쿠폰(50P) 신청을 승인했어요 · 메모: 금요일 지급');
        expect(text({...r, action: 'redemption_rejected', detail: {...d, reason: '재고 없음'}})).toBe('소라 님의 커피 쿠폰(50P) 신청을 반려했어요 · 사유: 재고 없음');
        expect(text({...r, action: 'redemption_fulfilled', detail: d})).toBe('소라 님의 커피 쿠폰(50P) 지급을 마쳤어요');
        expect(text({...r, action: 'redemption_fulfilled', detail: {...d, won_per_point: 1000}})).toBe('소라 님의 커피 쿠폰(50P) 지급을 마쳤어요 · 1P 1,000원');
        expect(text({...r, action: 'redemption_fulfilled', detail: {...d, won_per_point: 100, note: '데스크에서'}})).
            toBe('소라 님의 커피 쿠폰(50P) 지급을 마쳤어요 · 1P 100원 · 메모: 데스크에서');
        expect(text({...r, action: 'redemption_cancelled', detail: d})).toBe('소라 님이 커피 쿠폰(50P) 신청을 취소했어요');
    });

    test('a hidden recognition names only its receiver', () => {
        expect(text({category: 'recognition', action: 'recognition_hidden', actor_id: null, subject_id: 'u1', entity_type: 'recognition'})).
            toBe('카드가 지워져 준호 님이 받은 칭찬을 숨겼어요');
    });

    test('someone the browser cannot name', () => {
        expect(text({action: 'reward_manager_added', subject_id: 'gone'})).toBe('리워드 담당자에 알 수 없는 사용자 님을 더했어요');
    });
});

describe('who did it', () => {
    test('a person, the system, or someone unknown', () => {
        expect(auditActorName(line({actor_id: 'a1'}), intl, nameOf)).toBe('하준');
        expect(auditActorName(line({actor_id: null}), intl, nameOf)).toBe('시스템');
        expect(auditActorName(line({actor_id: 'gone'}), intl, nameOf)).toBe('알 수 없는 사용자');
    });
});
