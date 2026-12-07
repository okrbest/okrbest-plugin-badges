import React from 'react';

import type {CompanyValue} from 'types/recognition';

import {render} from './test_utils';
import {ValuesList, objectParticle} from './values_tab';

// The host provides react-bootstrap at runtime (webpack external); it is not installed for tests.
jest.mock('react-bootstrap', () => ({Modal: () => null}), {virtual: true});

function value(id: string, name: string, extra: Partial<CompanyValue> = {}): CompanyValue {
    return {
        id,
        team_id: 't1',
        name,
        description: '',
        emoji: '',
        sort_order: 0,
        active: true,
        created_by: 'u',
        created_at: 1,
        updated_by: 'u',
        updated_at: 1,
        ...extra,
    };
}

const examples = [
    {key: 'customer', emoji: 'handshake', name: '고객 중심', description: '고객의 문제에서 출발해 끝까지 책임진다'},
    {key: 'ownership', emoji: 'rocket', name: '주도성', description: '시키기 전에 먼저 움직이고 결과를 만든다'},
    {key: 'collaboration', emoji: 'jigsaw', name: '협업', description: '정보를 나누고 동료의 성공을 돕는다'},
    {key: 'challenge', emoji: 'fire', name: '도전', description: '어려운 목표를 세우고 실패에서 배운다'},
    {key: 'growth', emoji: 'seedling', name: '성장', description: '어제보다 나은 방법을 찾고 배운 것을 나눈다'},
];

type ListProps = React.ComponentProps<typeof ValuesList>;

function list(props: Partial<ListProps> = {}, locale = 'ko') {
    return render(
        <ValuesList
            canManage={true}
            values={[]}
            activeCount={0}
            activeLimit={20}
            examples={examples}
            busy={false}
            announcement=''
            notice=''
            onAdd={jest.fn()}
            onEdit={jest.fn()}
            onMove={jest.fn()}
            onAddExample={jest.fn()}
            onAddAllExamples={jest.fn()}
            renderEmoji={(name) => <i data-emoji={name}/>}
            {...props}
        />,
        locale,
    );
}

const button = (html: string, label: string) => html.match(new RegExp(`<button[^>]*aria-label="${label}"[^>]*>`))?.[0] ?? '';

describe('values list for admins', () => {
    const values = [
        value('v1', '주도성', {emoji: 'rocket', description: '시키기 전에 먼저 움직인다'}),
        value('v2', '도전', {emoji: 'fire', active: false}),
        value('v3', '협업'),
    ];

    test('shows each value with its emoji, name, description and state in words', () => {
        const html = list({values, activeCount: 2});
        expect(html).toContain('<ul');
        expect(html.match(/<li/g)).toHaveLength(3);
        expect(html).toContain('data-emoji="rocket"');
        expect(html).toContain('주도성');
        expect(html).toContain('시키기 전에 먼저 움직인다');
        expect(html).toContain('사용 중');
        expect(html).toContain('사용 안 함');
        expect(html).toContain('사용 중 2/20');
        expect(html).toContain('is-inactive');
    });

    test('names the value on each order and edit button and disables the ends', () => {
        const html = list({values, activeCount: 2});
        expect(button(html, '주도성을 위로 옮기기')).toContain('disabled');
        expect(button(html, '주도성을 아래로 옮기기')).not.toContain('disabled');
        expect(button(html, '협업을 아래로 옮기기')).toContain('disabled');
        expect(button(html, '도전을 위로 옮기기')).not.toContain('disabled');
        expect(button(html, '주도성 편집')).toBeTruthy();
    });

    test('keeps an announcement region for order changes', () => {
        const html = list({values, activeCount: 2, announcement: '주도성을 2번째로 옮겼어요'});
        expect(html).toMatch(/aria-live="polite"[^>]*>주도성을 2번째로 옮겼어요/);
    });

    test('stops adding at the active limit and says why', () => {
        const many = Array.from({length: 20}, (_, i) => value(`v${i}`, `가치 ${i}`));
        const html = list({values: many, activeCount: 20});
        expect(html).toMatch(/<button[^>]*disabled=""[^>]*>[^]*?가치 추가/);
        expect(html).toContain('사용 중인 가치는 20개까지예요');

        expect(list({values, activeCount: 2})).not.toContain('사용 중인 가치는 20개까지예요');
    });

    test('offers the five examples when the team has no values', () => {
        const html = list();
        expect(html).toContain('아직 회사 가치가 없어요. 예시에서 골라 시작하거나 직접 추가하세요.');
        for (const e of examples) {
            expect(html).toContain(e.name);
            expect(html).toContain(e.description);
            expect(button(html, `${e.name} 예시 추가`)).toBeTruthy();
        }
        expect(html).toContain('예시 모두 추가');
        expect(html).toContain('직접 추가');
    });

    test('shows notices and disables actions while busy', () => {
        const html = list({notice: '고객 중심은 이미 있어서 건너뛰었어요', busy: true});
        expect(html).toContain('고객 중심은 이미 있어서 건너뛰었어요');
        expect(html).toMatch(/<button[^>]*disabled=""[^>]*>예시 모두 추가/);
    });

    test('renders in English', () => {
        const html = list({values, activeCount: 2}, 'en');
        expect(html).toContain('Active 2/20');
        expect(button(html, 'Move 주도성 up')).toBeTruthy();
    });
});

describe('values list for members', () => {
    test('shows the values without order, edit, add or counts', () => {
        const html = list({canManage: false, values: [value('v1', '주도성', {emoji: 'rocket', description: '먼저 움직인다'})], activeCount: 1});
        expect(html).toContain('주도성');
        expect(html).toContain('먼저 움직인다');
        expect(html).toContain('data-emoji="rocket"');
        expect(html).not.toContain('<button');
        expect(html).not.toContain('사용 중 1/20');
        expect(html).not.toContain('가치 추가');
        expect(html).not.toContain('사용 안 함');
    });

    test('says there are no values without offering examples', () => {
        const html = list({canManage: false});
        expect(html).toContain('아직 회사 가치가 없어요.');
        expect(html).not.toContain('예시');
        expect(html).not.toContain('<button');
    });
});

describe('objectParticle', () => {
    test('picks the Korean object particle by the final sound', () => {
        expect(objectParticle('주도성')).toBe('을');
        expect(objectParticle('도전')).toBe('을');
        expect(objectParticle('협업')).toBe('을');
        expect(objectParticle('고객 중심')).toBe('을');
        expect(objectParticle('성장')).toBe('을');
        expect(objectParticle('오너')).toBe('를');
        expect(objectParticle('Ownership')).toBe('을(를)');
    });
});
