import ActionTypes from 'action_types';
import React, {act} from 'react';
import {createRoot} from 'react-dom/client';
import {IntlProvider} from 'react-intl';
import type {AnyAction, Store} from 'redux';

import type {Post} from '@mattermost/types/posts';
import type {GlobalState} from '@mattermost/types/store';

import type {PluginRegistry} from 'types/mattermost-webapp';
import type {RecognitionCardState} from 'types/recognition';

import {RecognitionCard} from './recognition_card';
import {registerRecognitionCards} from './register';
import {cardState} from './test_fixtures';

import {messages} from '../recognition_admin/test_utils';

jest.mock('mattermost-redux/client', () => ({Client4: {getOptions: (o: unknown) => o}}));
jest.mock('../utils/emoji', () => ({__esModule: true, default: () => null}));

// The cheer dialog of the celebration card uses the host's react-bootstrap, not installed for tests.
jest.mock('react-bootstrap', () => ({Modal: () => null}), {virtual: true});

const post = {id: 'post1', message: '@minji @junho 님을 칭찬했어요', props: {rr_recognition_id: 'rec1'}} as unknown as Post;

function deferred<T>() {
    let resolve!: (v: T) => void;
    let reject!: (e: unknown) => void;
    const promise = new Promise<T>((res, rej) => {
        resolve = res;
        reject = rej;
    });
    return {promise, resolve, reject};
}

function mount(load: (id: string) => Promise<RecognitionCardState>, run = jest.fn(), cancel = jest.fn(() => Promise.resolve()), cosign = jest.fn()) {
    (globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;
    const container = document.createElement('div');
    const root = createRoot(container);
    const show = (refresh: number) => act(() => {
        root.render(
            <IntlProvider
                locale='ko'
                messages={messages('ko')}
            >
                <RecognitionCard
                    post={post}
                    currentUserId='sora'
                    refresh={refresh}
                    run={run}
                    client={{getRecognition: load, cosignRecognition: cosign, uncosignRecognition: jest.fn(), cancelRecognition: cancel}}
                />
            </IntlProvider>,
        );
    });
    show(0);
    return {container, show, unmount: () => act(() => root.unmount())};
}

describe('recognition card container', () => {
    test('shows the post text while loading, then the card', async () => {
        const answer = deferred<RecognitionCardState>();
        const load = jest.fn(() => answer.promise);
        const ui = mount(load);
        expect(load).toHaveBeenCalledWith('rec1');
        expect(ui.container.querySelector('article')).toBeNull();
        expect(ui.container.textContent).toContain('@minji @junho 님을 칭찬했어요');

        await act(async () => answer.resolve(cardState()));
        expect(ui.container.querySelector('article')).not.toBeNull();
        ui.unmount();
    });

    test('keeps the post text when the card cannot be read', async () => {
        const ui = mount(() => Promise.reject(new Error('404')));
        await act(async () => {});
        expect(ui.container.querySelector('article')).toBeNull();
        expect(ui.container.textContent).toContain('@minji @junho 님을 칭찬했어요');
        ui.unmount();
    });

    test('fetches again when its counter moves, keeping the card meanwhile', async () => {
        const first = deferred<RecognitionCardState>();
        const second = deferred<RecognitionCardState>();
        const load = jest.fn().mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
        const ui = mount(load);
        await act(async () => first.resolve(cardState()));

        ui.show(1);
        expect(load).toHaveBeenCalledTimes(2);
        expect(ui.container.querySelector('button')!.textContent).toBe('함께 칭찬 3');
        await act(async () => second.resolve(cardState({cosign_count: 4})));
        expect(ui.container.querySelector('button')!.textContent).toBe('함께 칭찬 4');
        ui.unmount();
    });

    test('announces a failed cosign', async () => {
        const ui = mount(() => Promise.resolve(cardState()), jest.fn(), jest.fn(() => Promise.resolve()), jest.fn(() => Promise.reject(new Error('down'))));
        await act(async () => {});
        await act(async () => ui.container.querySelector('button')!.click());
        expect(ui.container.querySelector('[role="alert"]')!.textContent).toBe('함께 칭찬을 반영하지 못했어요. 잠시 뒤 다시 눌러 주세요.');
        ui.unmount();
    });
});

describe('thank-you cards', () => {
    test('have no cosign, for the recipient or the sender copy', async () => {
        const thanks = cardState({visibility: 'private', channel_id: '', post_id: '', cosign_count: 2, viewer: {cosigned: false, can_cosign: false, editable_until: 0}});
        const ui = mount(() => Promise.resolve(thanks));
        await act(async () => {});
        expect(ui.container.querySelector('article')!.getAttribute('aria-label')).toBe('지훈님이 감사 메시지를 보냈어요');
        expect(ui.container.textContent).not.toContain('함께 칭찬');
        expect(ui.container.querySelector('.RecognitionCard__cosignButton')).toBeNull();
        ui.unmount();
    });
});

describe('recognition card: sender controls', () => {
    test('Edit runs the edit command in the card channel; Cancel calls the server', async () => {
        const run = jest.fn();
        const cancel = jest.fn(() => Promise.resolve());
        const editable = cardState({sender: {id: 'sora', username: 'sora', display_name: '소라'}, viewer: {cosigned: false, can_cosign: false, editable_until: Date.now() + 60_000}});
        const ui = mount(() => Promise.resolve(editable), run, cancel);
        await act(async () => {});
        const named = (text: string) => Array.from(ui.container.querySelectorAll('button')).find((b) => b.textContent === text)!;

        act(() => named('수정').click());
        expect(run).toHaveBeenCalledWith('/kudos --edit rec1');
        act(() => named('취소').click());
        await act(async () => named('칭찬 취소').click());
        expect(cancel).toHaveBeenCalledWith('rec1');
        ui.unmount();
    });
});

describe('recognition card registration', () => {
    test('draws recognition posts and turns change events into refreshes', () => {
        const registry = {
            registerPostTypeComponent: jest.fn(),
            registerWebSocketEventHandler: jest.fn(),
        } as unknown as PluginRegistry;
        const store = {getState: jest.fn(), dispatch: jest.fn()} as unknown as Store<GlobalState, AnyAction> & {dispatch: jest.Mock};

        registerRecognitionCards(registry, store);

        expect(registry.registerPostTypeComponent).toHaveBeenCalledWith('custom_rr_recognition', expect.any(Function));
        expect(registry.registerPostTypeComponent).toHaveBeenCalledWith('custom_rr_celebration', expect.any(Function));
        const [event, handler] = (registry.registerWebSocketEventHandler as jest.Mock).mock.calls[0];
        expect(event).toBe('custom_com.okrbest.badges_rr_recognition_changed');
        handler({event, data: {recognition_id: 'rec1'}});
        expect(store.dispatch).toHaveBeenCalledWith({type: ActionTypes.RECOGNITION_CHANGED, data: 'rec1'});
    });
});
