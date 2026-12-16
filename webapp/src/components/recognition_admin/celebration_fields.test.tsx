import React from 'react';

import {ManagersFields, ManagersValue} from './celebration_fields';
import type {ManagersField} from './celebration_fields';
import {render} from './test_utils';

function field(change: Partial<ManagersField> = {}): ManagersField {
    return {
        chosen: [
            {id: 'u1', label: '김민지 (@minji)', name: '김민지', active: true},
            {id: 'u2', label: '이준호 (@junho)', name: '이준호', active: false},
        ],
        options: [],
        onQuery: jest.fn(),
        onAdd: jest.fn(),
        onRemove: jest.fn(),
        ...change,
    };
}

describe('HR managers field', () => {
    test('an admin gets a fieldset with a labelled search, the chosen people and text remove buttons', () => {
        const html = render(<ManagersFields managers={field()}/>);
        expect(html).toMatch(/<fieldset[^>]*>\s*<legend[^>]*>인사 담당자<\/legend>/);
        expect(html).toMatch(/<label for="rr-settings-managers"[^>]*>인사 담당자 추가<\/label>/);
        expect(html).toContain('role="combobox"');
        expect(html).toContain('김민지 (@minji)');
        expect(html).toContain('이준호 (@junho)');
        expect(html).toContain('팀을 떠났어요');
        expect(html).toContain('aria-label="김민지 제거"');
        expect(html).toContain('aria-label="이준호 제거"');
        expect(html).toContain('>제거</button>');
        expect(html).toContain('축하 탭에서 생일·입사일을 입력하고 CSV로 등록할 수 있어요.');
        expect(html).not.toContain('20명까지');
    });

    test('blocks the search at 20 people and says why', () => {
        const chosen = Array.from({length: 20}, (_, i) => ({id: `u${i}`, label: `사람${i}`, name: `사람${i}`, active: true}));
        const html = render(<ManagersFields managers={field({chosen})}/>);
        expect(html).toMatch(/role="combobox"[^>]*disabled=""|disabled=""[^>]*role="combobox"/);
        expect(html).toContain('인사 담당자는 20명까지 지정할 수 있어요.');
    });

    test('shows no list when no one is chosen, and the server error under the field', () => {
        const html = render(
            <ManagersFields
                managers={field({chosen: []})}
                error='고를 수 없는 사람이 있어요.'
            />,
        );
        expect(html).not.toContain('RecognitionAdmin__people');
        expect(html).toContain('RecognitionAdmin__fieldError');
        expect(html).toContain('고를 수 없는 사람이 있어요.');
        expect(html).toMatch(/role="combobox"[^>]*aria-invalid="true"|aria-invalid="true"[^>]*role="combobox"/);
    });

    test('a member reads the names', () => {
        expect(render(<ManagersValue chosen={field().chosen}/>)).toContain('김민지, 이준호');
        expect(render(<ManagersValue chosen={[]}/>)).toContain('지정된 사람이 없어요');
    });

    test('renders in English', () => {
        const html = render(<ManagersFields managers={field()}/>, 'en');
        expect(html).toContain('HR managers');
        expect(html).toContain('aria-label="Remove 김민지"');
        expect(html).toContain('Left the team');
        expect(render(<ManagersValue chosen={[]}/>, 'en')).toContain('No one named');
    });
});
