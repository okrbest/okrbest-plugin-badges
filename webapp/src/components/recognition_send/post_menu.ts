import type {Post} from '@mattermost/types/posts';
import type {UserProfile} from '@mattermost/types/users';

import {isGuest, postCommand} from './commands';
import type {RunCommand} from './commands';

// canRecognizePost decides whether the message menu offers "Recognize" (specs/008-recognition-send/contracts/ui.md).
export function canRecognizePost(post: Post | undefined | null, currentUser: UserProfile | undefined | null): boolean {
    if (!post || !currentUser || isGuest(currentUser)) {
        return false;
    }
    if (post.type?.startsWith('system_')) {
        return false;
    }
    const temporary = post.failed || (post.pending_post_id !== '' && post.pending_post_id === post.id);
    return !temporary;
}

// postMenuAction is the filter and action of the message menu item. The command runs in the
// message's channel, so the server reads it from there.
export function postMenuAction(
    getPost: (postId: string) => Post | undefined,
    getCurrentUser: () => UserProfile | undefined | null,
    run: RunCommand,
) {
    return {
        filter: (postId: string) => canRecognizePost(getPost(postId), getCurrentUser()),
        action: (postId: string) => {
            const post = getPost(postId);
            if (post) {
                run(postCommand(post.id), post.channel_id);
            }
        },
    };
}
