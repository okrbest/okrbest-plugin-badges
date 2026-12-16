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
const mockCheer = jest.fn();
jest.mock('client/api', () => ({
    ...jest.requireActual('client/api'),
    __esModule: true,
    default: jest.fn().mockImplementation(() => ({cheerCelebration: (postID: string, message: string) => mockCheer(postID, message)})),
}));
jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: unknown}) => children;
    const Modal = ({show, children}: {show: boolean; children?: unknown}) => (show ? <div data-modal='true'>{children as React.ReactNode}</div> : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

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

function mount(profiles: Record<string, {id: string; username: string; roles?: string}>, currentUserId = 'me') {
    const Card = registeredCard();
    const store = createStore(() => ({entities: {users: {currentUserId, profiles}}}));
    return mountUI(
        <Provider store={store}>
            <Card post={post}/>
        </Provider>,
    );
}

beforeEach(() => {
    mockGetUser.mockReset();
    mockCheer.mockReset();
});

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

describe('celebration card cheering', () => {
    const minji = {id: 'minji_id', username: 'minji', roles: 'system_user'};
    const me = {id: 'me', username: 'me', roles: 'system_user'};

    test('sends a note as a reply from the dialog and closes it', async () => {
        mockCheer.mockResolvedValue({post_id: 'r1'});
        const ui = mount({minji_id: minji, me});
        act(() => {
            ui.buttonNamed('축하하기')?.click();
        });
        expect(ui.container.querySelector('#rr-cheer-title')?.textContent).toBe('@minji 님에게 축하 한마디');
        act(() => {
            const field = ui.container.querySelector('#rr-cheer-message') as HTMLInputElement;
            Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(field, '생일 축하해요!');
            field.dispatchEvent(new Event('input', {bubbles: true}));
        });
        act(() => {
            ui.buttonNamed('보내기')?.click();
        });
        await act(async () => undefined);
        expect(mockCheer).toHaveBeenCalledWith('p1', '생일 축하해요!');
        expect(ui.container.querySelector('[data-modal]')).toBeNull();
        ui.unmount();
    });

    test('tells the celebrated person to reply instead', () => {
        const ui = mount({minji_id: minji}, 'minji_id');
        expect(ui.buttonNamed('축하하기')).toBeUndefined();
        expect(ui.container.textContent).toContain('댓글로 인사해 보세요');
        ui.unmount();
    });

    test('shows no button to a guest', () => {
        const ui = mount({minji_id: minji, me: {...me, roles: 'system_guest'}});
        expect(ui.buttonNamed('축하하기')).toBeUndefined();
        ui.unmount();
    });
});
