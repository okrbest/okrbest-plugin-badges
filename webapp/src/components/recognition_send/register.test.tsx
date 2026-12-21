import type {AnyAction, Store} from 'redux';

import type {Post} from '@mattermost/types/posts';
import type {GlobalState} from '@mattermost/types/store';
import type {UserProfile} from '@mattermost/types/users';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {registerRecognitionSend} from './register';

jest.mock('mattermost-redux/client', () => ({Client4: {executeCommand: jest.fn()}}));

const me = {id: 'me', username: 'me', roles: 'system_user'} as UserProfile;

function fakeStore() {
    const state = {
        entities: {
            users: {currentUserId: 'me', profiles: {me}},
            posts: {posts: {post1: {id: 'post1', channel_id: 'ch1', type: '', pending_post_id: '', message: '배포 장애를 밤새 막았어요'} as Post}},
        },
    };
    return {getState: () => state, dispatch: jest.fn()} as unknown as Store<GlobalState, AnyAction> & {dispatch: jest.Mock};
}

describe('recognition entry points', () => {
    test('registers the message menu item and the profile popover button', () => {
        const registry = {
            registerPostDropdownMenuAction: jest.fn(),
            registerPopoverUserActionsComponent: jest.fn(),
        } as unknown as PluginRegistry;
        const store = fakeStore();

        const formatMessage = ({id}: {id: string}) => ({'rr.send.post_menu': '칭찬하기', 'rr.feedback.post_menu': '피드백 요청'} as Record<string, string>)[id] ?? id;
        registerRecognitionSend(registry, store, formatMessage);

        expect(registry.registerPostDropdownMenuAction).toHaveBeenCalledTimes(2);
        const [text, action, filter] = (registry.registerPostDropdownMenuAction as jest.Mock).mock.calls[0];
        expect(text).toBe('칭찬하기');
        expect(filter('post1')).toBe(true);
        expect(filter('missing')).toBe(false);
        action('post1');
        expect(store.dispatch).toHaveBeenCalledWith(expect.any(Function));

        expect(registry.registerPopoverUserActionsComponent).toHaveBeenCalledWith(expect.any(Function));
    });

    // specs/025-peer-feedback/contracts/ui.md §1
    test('the message menu asks for feedback on the message', () => {
        const registry = {
            registerPostDropdownMenuAction: jest.fn(),
            registerPopoverUserActionsComponent: jest.fn(),
        } as unknown as PluginRegistry;
        const store = fakeStore();
        registerRecognitionSend(registry, store, ({id}) => (id === 'rr.feedback.post_menu' ? '피드백 요청' : id));

        const [text, action, filter] = (registry.registerPostDropdownMenuAction as jest.Mock).mock.calls[1];
        expect(text).toBe('피드백 요청');
        expect(filter('post1')).toBe(true);
        expect(filter('missing')).toBe(false);
        action('post1');
        const thunk = store.dispatch.mock.calls[0][0];
        const dispatch = jest.fn();
        thunk(dispatch, () => ({}));
        expect(dispatch).toHaveBeenCalledWith(expect.objectContaining({data: {kind: 'request', sourcePostId: 'post1', sourcePreview: '배포 장애를 밤새 막았어요'}}));
    });
});
