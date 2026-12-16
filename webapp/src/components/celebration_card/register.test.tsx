import React, {act} from 'react';
import {Provider} from 'react-redux';
import {createStore} from 'redux';

import type {Post} from '@mattermost/types/posts';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {registerCelebrationCards} from './register';

import {deferred, mountUI} from '../recognition_card/test_mount';

// mountUI already provides the Korean messages.
jest.mock('../intl_provider_wrapper', () => ({__esModule: true, default: ({children}: {children: unknown}) => children}));
const mockGetUser = jest.fn();
jest.mock('mattermost-redux/client', () => ({Client4: {getUser: (id: string) => mockGetUser(id)}}));

const post = {
    id: 'p1',
    type: 'custom_rr_celebration',
    message: '오늘은 @minji 님의 생일이에요! 모두 함께 축하해 주세요.',
    props: {rr_celebration_user_id: 'minji_id', rr_celebration_kind: 'birthday', rr_celebration_date: '2026-12-16'},
} as unknown as Post;

function registeredCard(): React.ElementType {
    const registry = {registerPostTypeComponent: jest.fn()} as unknown as PluginRegistry;
    registerCelebrationCards(registry);
    const [type, component] = (registry.registerPostTypeComponent as jest.Mock).mock.calls[0];
    expect(type).toBe('custom_rr_celebration');
    return component;
}

function mount(profiles: Record<string, {id: string; username: string}>) {
    const Card = registeredCard();
    const store = createStore(() => ({entities: {users: {currentUserId: 'me', profiles}}}));
    return mountUI(
        <Provider store={store}>
            <Card post={post}/>
        </Provider>,
    );
}

beforeEach(() => mockGetUser.mockReset());

describe('celebration card registration', () => {
    test('names the person from the users the app has loaded', () => {
        const ui = mount({minji_id: {id: 'minji_id', username: 'minji'}});
        expect(ui.container.querySelector('article')?.getAttribute('aria-label')).toBe('오늘은 @minji 님의 생일이에요!');
        expect(mockGetUser).not.toHaveBeenCalled();
        ui.unmount();
    });

    test('shows the posted message until it has loaded an unknown person', async () => {
        const user = deferred<{username: string}>();
        mockGetUser.mockReturnValue(user.promise);
        const ui = mount({});
        expect(mockGetUser).toHaveBeenCalledWith('minji_id');
        expect(ui.container.textContent).toBe(post.message);
        await act(async () => user.resolve({username: 'minji'}));
        expect(ui.container.querySelector('article')?.getAttribute('aria-label')).toBe('오늘은 @minji 님의 생일이에요!');
        ui.unmount();
    });

    test('keeps the posted message when the person cannot be loaded', async () => {
        mockGetUser.mockRejectedValue(new Error('gone'));
        const ui = mount({});
        await act(async () => undefined);
        expect(ui.container.textContent).toBe(post.message);
        ui.unmount();
    });
});
