import React, {act} from 'react';

import AdminView from 'components/recognition_admin/admin_view';
import {CardView} from 'components/recognition_card/card_view';
import {cardState} from 'components/recognition_card/test_fixtures';
import {mountUI} from 'components/recognition_card/test_mount';

jest.mock('utils/history', () => ({navigateTo: jest.fn()}));
jest.mock('components/utils/emoji', () => ({
    __esModule: true,
    default: ({emojiName}: {emojiName: string}) => <i data-emoji={emojiName}/>,
}));

// The screens keep the focus when what held it goes away (specs/034-a11y-followup FR-001).
// The watcher itself is tested in components/utils/keep_focus.test.tsx; here the screens that
// use it.
describe('focus is not lost', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const settle = () => act(async () => {
        await Promise.resolve();
        await new Promise((r) => setTimeout(r, 0));
    });
    const inScreen = () => document.activeElement !== document.body && ui.container.contains(document.activeElement);

    const admin = (status: 'loading' | 'error' | 'ready', onRetry = jest.fn()) => (
        <AdminView
            teamDisplayName='개발팀'
            channelsPath='/dev'
            status={status}
            tab='settings'
            onTabChange={jest.fn()}
            onRetry={onRetry}
            settingsPanel={<p>{'설정 내용'}</p>}
            valuesPanel={null}
        />
    );

    test('recognition settings: after "try again" the focus is still in the screen', async () => {
        ui = mountUI(admin('error'));
        const retry = ui.buttonNamed('다시 시도') as HTMLButtonElement;
        act(() => retry.focus());
        ui.show(admin('loading'));
        await settle();
        expect(ui.buttonNamed('다시 시도')).toBeUndefined();
        expect(inScreen()).toBe(true);

        ui.show(admin('ready'));
        await settle();
        expect(inScreen()).toBe(true);
    });

    test('a card: when the time to edit ends under the focus, the focus stays in the card and it is said', async () => {
        jest.useFakeTimers({now: Date.UTC(2026, 11, 10, 12, 20), doNotFake: ['setTimeout', 'queueMicrotask']});
        try {
            const until = Date.UTC(2026, 11, 10, 12, 29);
            let now = Date.UTC(2026, 11, 10, 12, 20);
            jest.spyOn(Date, 'now').mockImplementation(() => now);
            const state = cardState({viewer: {cosigned: false, can_cosign: false, editable_until: until}});
            const view = () => (
                <CardView
                    state={state}
                    currentUserId='jihoon'
                    onEdit={jest.fn()}
                    onCancel={jest.fn(() => Promise.resolve())}
                />
            );
            ui = mountUI(view());
            const status = () => ui.container.querySelector('[role="status"]');
            expect(status()).not.toBeNull();
            expect(status()?.textContent).toBe('');
            act(() => (ui.buttonNamed('수정') as HTMLButtonElement).focus());

            // The deadline passes: the card is drawn again without the two buttons.
            now = until + 1;
            ui.show(
                <CardView
                    state={{...state, viewer: {...state.viewer, editable_until: until - 60000}}}
                    currentUserId='jihoon'
                    onEdit={jest.fn()}
                    onCancel={jest.fn(() => Promise.resolve())}
                />,
            );
            await settle();
            expect(ui.buttonNamed('수정')).toBeUndefined();
            expect(inScreen()).toBe(true);
            expect(status()?.textContent).toBe('보낸 지 15분이 지나 이제 수정하거나 취소할 수 없어요.');
        } finally {
            jest.restoreAllMocks();
            jest.useRealTimers();
        }
    });

    // Going between the first-time steps and the tabs: the focus goes to the tab panel, and to
    // the title of the steps on the way back (US1 scenario 5).
    test('recognition settings: the steps end and the focus is on the tab panel; reopened, on their title', async () => {
        const steps = (
            <section aria-labelledby='rr-setup-title'>
                <h2 id='rr-setup-title'>{'칭찬 시작하기'}</h2>
                <button id='later'>{'나중에 하기'}</button>
            </section>
        );
        const withSteps = (on: boolean) => (
            <AdminView
                teamDisplayName='개발팀'
                channelsPath='/dev'
                status='ready'
                tab='settings'
                onTabChange={jest.fn()}
                onRetry={jest.fn()}
                settingsPanel={<button id='reopen'>{'시작하기 화면 열기'}</button>}
                valuesPanel={null}
                setupPanel={on ? steps : undefined}
            />
        );
        ui = mountUI(withSteps(true));
        act(() => (document.getElementById('later') as HTMLElement).focus());
        ui.show(withSteps(false));
        await settle();
        expect(document.activeElement?.getAttribute('role')).toBe('tabpanel');

        act(() => (document.getElementById('reopen') as HTMLElement).focus());
        ui.show(withSteps(true));
        await settle();
        expect(document.activeElement?.id).toBe('rr-setup-title');
    });

    // The screen has one status region, there from the start, and loading is said through it
    // (FR-002, FR-003).
    test('recognition settings: loading is said through the region of the screen', async () => {
        ui = mountUI(admin('ready'));
        const regions = () => Array.from(ui.container.querySelectorAll('[role="status"].sr-only'));
        expect(regions()).toHaveLength(1);
        expect(regions()[0].textContent).toBe('');

        ui.show(admin('loading'));
        await settle();
        expect(regions()).toHaveLength(1);
        expect(regions()[0].textContent).toBe('불러오는 중…');
        expect(ui.container.querySelector('.RecognitionLoading')?.textContent).toBe('불러오는 중…');
    });
});
