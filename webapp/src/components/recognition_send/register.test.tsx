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
            posts: {posts: {post1: {id: 'post1', channel_id: 'ch1', type: '', pending_post_id: ''} as Post}},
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

        const formatMessage = ({id}: {id: string}) => ({'rr.send.post_menu': '칭찬하기'} as Record<string, string>)[id] ?? id;
        registerRecognitionSend(registry, store, formatMessage);

        expect(registry.registerPostDropdownMenuAction).toHaveBeenCalledTimes(1);
        const [text, action, filter] = (registry.registerPostDropdownMenuAction as jest.Mock).mock.calls[0];
        expect(text).toBe('칭찬하기');
        expect(filter('post1')).toBe(true);
        expect(filter('missing')).toBe(false);
        action('post1');
        expect(store.dispatch).toHaveBeenCalledWith(expect.any(Function));

        expect(registry.registerPopoverUserActionsComponent).toHaveBeenCalledWith(expect.any(Function));
    });
});
