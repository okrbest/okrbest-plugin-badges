import type {Post} from '@mattermost/types/posts';
import type {UserProfile} from '@mattermost/types/users';

import {canRecognizePost, postMenuAction} from './post_menu';

function post(edit: Partial<Post> = {}): Post {
    return {id: 'post1', channel_id: 'ch1', user_id: 'author', type: '', pending_post_id: '', message: 'hi', ...edit} as Post;
}

const member = {id: 'me', roles: 'system_user'} as UserProfile;
const guest = {id: 'me', roles: 'system_guest'} as UserProfile;

describe('message menu: recognize', () => {
    test('is shown on ordinary messages, including your own', () => {
        expect(canRecognizePost(post(), member)).toBe(true);
        expect(canRecognizePost(post({user_id: 'me'}), member)).toBe(true);
    });

    test('is hidden on system messages, temporary posts and missing posts', () => {
        expect(canRecognizePost(post({type: 'system_join_channel'} as Partial<Post>), member)).toBe(false);
        expect(canRecognizePost(post({type: 'system_ephemeral'} as Partial<Post>), member)).toBe(false);
        expect(canRecognizePost(post({pending_post_id: 'post1'}), member)).toBe(false);
        expect(canRecognizePost(post({failed: true}), member)).toBe(false);
        expect(canRecognizePost(undefined, member)).toBe(false);
    });

    test('is hidden from guests', () => {
        expect(canRecognizePost(post(), guest)).toBe(false);
        expect(canRecognizePost(post(), null)).toBe(false);
    });

    test('runs /kudos --post in the channel of the message', () => {
        const run = jest.fn();
        const posts: Record<string, Post> = {post1: post({channel_id: 'dm1'})};
        const menu = postMenuAction((id) => posts[id], () => member, run);

        expect(menu.filter('post1')).toBe(true);
        expect(menu.filter('missing')).toBe(false);
        menu.action('post1');
        expect(run).toHaveBeenCalledWith('/kudos --post post1', 'dm1');
    });
});
