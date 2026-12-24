import React from 'react';

import AdminView from './admin_view';
import {render} from './test_utils';

jest.mock('utils/history', () => ({navigateTo: jest.fn()}));

type Props = React.ComponentProps<typeof AdminView>;

const view = (props: Partial<Props> = {}) => render(
    <AdminView
        teamDisplayName='개발팀'
        channelsPath='/dev'
        status='ready'
        tab='settings'
        onTabChange={jest.fn()}
        onRetry={jest.fn()}
        settingsPanel={<p>{'설정 내용'}</p>}
        valuesPanel={null}
        {...props}
    />,
);

// The first-time setup steps take the place of the tabs (specs/031-onboarding FR-001).
describe('AdminView with the setup steps', () => {
    test('shows the steps instead of the tabs', () => {
        const html = view({setupPanel: <p>{'시작하기 화면'}</p>});
        expect(html).toContain('시작하기 화면');
        expect(html).not.toContain('role="tablist"');
        expect(html).not.toContain('설정 내용');
        expect(html).toContain('칭찬 관리');
    });

    test('shows the tabs without them', () => {
        const html = view();
        expect(html).toContain('role="tablist"');
        expect(html).toContain('설정 내용');
    });

    test('waits for the settings, and says so when they cannot be read', () => {
        expect(view({status: 'loading', setupPanel: <p>{'시작하기 화면'}</p>})).not.toContain('시작하기 화면');
        expect(view({status: 'forbidden', setupPanel: <p>{'시작하기 화면'}</p>})).not.toContain('시작하기 화면');
    });
});
