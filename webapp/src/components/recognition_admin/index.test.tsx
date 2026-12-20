import React from 'react';

import AdminView from './admin_view';
import {adminTabs, readTab, shownTab} from './tabs';
import {render} from './test_utils';

function view(props: Partial<React.ComponentProps<typeof AdminView>> = {}) {
    return render(
        <AdminView
            teamDisplayName='개발팀'
            channelsPath='/dev'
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

    test('links back to the team channels', () => {
        const html = view();
        expect(html).toMatch(/<a[^>]*href="\/dev"[^>]*>[^]*?채널로 돌아가기<\/a>/);
        expect(view({status: 'forbidden'})).toContain('채널로 돌아가기');
        expect(view({status: 'error'})).toContain('채널로 돌아가기');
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
                channelsPath='/dev'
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
        expect(html).toContain('Back to channels');
    });
});

describe('celebrations tab', () => {
    test('is a third tab when the team lets the person manage celebrations', () => {
        const html = view({tabs: adminTabs(true), tab: 'celebrations', celebrationsPanel: <p>{'celebrations-panel'}</p>});
        expect(html.match(/role="tab"/g)).toHaveLength(3);
        expect(html).toMatch(/aria-selected="true"[^>]*>축하<\/button>/);
        expect(html).toContain('celebrations-panel');
        expect(html).not.toContain('settings-panel');
        expect(render(
            <AdminView
                teamDisplayName='Dev'
                channelsPath='/dev'
                status='ready'
                tab='celebrations'
                tabs={adminTabs(true)}
                onTabChange={jest.fn()}
                onRetry={jest.fn()}
                settingsPanel={null}
                valuesPanel={null}
            />,
            'en',
        )).toContain('>Celebrations</button>');
    });

    test('is hidden from everyone else, who land on the settings tab instead', () => {
        expect(adminTabs(false)).toEqual(['settings', 'values']);
        expect(adminTabs(true)).toEqual(['settings', 'values', 'celebrations']);
        expect(view({tabs: adminTabs(false)}).match(/role="tab"/g)).toHaveLength(2);
        expect(shownTab('celebrations', adminTabs(false))).toBe('settings');
        expect(shownTab('celebrations', adminTabs(true))).toBe('celebrations');
        expect(shownTab('values', adminTabs(false))).toBe('values');
    });
});

describe('readTab', () => {
    test('reads the tab from the query and defaults to settings', () => {
        expect(readTab('?tab=celebrations')).toBe('celebrations');
        expect(readTab('?tab=values')).toBe('values');
        expect(readTab('?tab=settings')).toBe('settings');
        expect(readTab('')).toBe('settings');
        expect(readTab('?tab=unknown')).toBe('settings');
    });
});

describe('settlement tab in the shell', () => {
    test('shows its panel', () => {
        const html = view({tabs: adminTabs(false, false, false, true), tab: 'settlement', settlementPanel: <p>{'settlement-panel'}</p>});
        expect(html).toMatch(/aria-selected="true"[^>]*>정산<\/button>/);
        expect(html).toContain('settlement-panel');
    });
});
