import React from 'react';

import AdminView from './admin_view';
import {readTab} from './tabs';
import {render} from './test_utils';

function view(props: Partial<React.ComponentProps<typeof AdminView>> = {}) {
    return render(
        <AdminView
            teamDisplayName='개발팀'
            status='ready'
            tab='settings'
            onTabChange={jest.fn()}
            onRetry={jest.fn()}
            settingsPanel={<p>{'settings-panel'}</p>}
            valuesPanel={<p>{'values-panel'}</p>}
            {...props}
        />,
    );
}

describe('recognition admin shell', () => {
    test('shows the title, the team and two tabs', () => {
        const html = view();
        expect(html).toContain('칭찬 관리');
        expect(html).toContain('개발팀');
        expect(html).toContain('role="tablist"');
        expect(html.match(/role="tab"/g)).toHaveLength(2);
        expect(html).toContain('설정');
        expect(html).toContain('회사 가치');
    });

    test('selects the tab it is given and shows its panel only', () => {
        let html = view({tab: 'settings'});
        expect(html).toMatch(/aria-selected="true"[^>]*>설정|>설정<\/button>/);
        expect(html).toContain('settings-panel');
        expect(html).not.toContain('values-panel');

        html = view({tab: 'values'});
        expect(html).toContain('values-panel');
        expect(html).not.toContain('settings-panel');
    });

    test('marks the panel busy while loading', () => {
        const html = view({status: 'loading'});
        expect(html).toContain('aria-busy="true"');
        expect(html).not.toContain('settings-panel');
    });

    test('offers a retry when loading failed', () => {
        const html = view({status: 'error'});
        expect(html).toContain('칭찬 설정을 불러오지 못했어요.');
        expect(html).toContain('다시 시도');
    });

    test('tells a non-member they cannot see the team', () => {
        const html = view({status: 'forbidden'});
        expect(html).toContain('이 팀의 칭찬 설정을 볼 권한이 없어요.');
        expect(html).not.toContain('role="tablist"');
    });

    test('renders in English', () => {
        const html = render(
            <AdminView
                teamDisplayName='Dev'
                status='ready'
                tab='values'
                onTabChange={jest.fn()}
                onRetry={jest.fn()}
                settingsPanel={null}
                valuesPanel={null}
            />,
            'en',
        );
        expect(html).toContain('Recognition settings');
        expect(html).toContain('Company values');
    });
});

describe('readTab', () => {
    test('reads the tab from the query and defaults to settings', () => {
        expect(readTab('?tab=values')).toBe('values');
        expect(readTab('?tab=settings')).toBe('settings');
        expect(readTab('')).toBe('settings');
        expect(readTab('?tab=rewards')).toBe('settings');
    });
});
