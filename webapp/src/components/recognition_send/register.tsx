import React from 'react';
import {useDispatch, useSelector} from 'react-redux';
import type {AnyAction, Store} from 'redux';

import type {GlobalState} from '@mattermost/types/store';
import type {UserProfile} from '@mattermost/types/users';

import {getPost} from 'mattermost-redux/selectors/entities/posts';
import {getCurrentUser} from 'mattermost-redux/selectors/entities/users';

import {openFeedback} from 'actions/actions';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {runCommand} from './commands';
import {canRecognizePost, postMenuAction} from './post_menu';
import {ProfileButton} from './profile_button';

import IntlProviderWrapper from '../intl_provider_wrapper';

type FormatMessage = (descriptor: {id: string; defaultMessage?: string}) => string;

type PopoverProps = {
    user: UserProfile;
    hide?: () => void;
};

function ConnectedProfileButton({user, hide}: PopoverProps) {
    const currentUser = useSelector(getCurrentUser);
    const dispatch = useDispatch();
    return (
        <IntlProviderWrapper>
            <ProfileButton
                user={user}
                currentUser={currentUser}
                hide={hide}
                run={(command, channelId) => dispatch(runCommand(command, channelId) as unknown as AnyAction)}
            />
        </IntlProviderWrapper>
    );
}

// registerRecognitionSend adds the two webapp entry points of recognitions: the message menu
// item and the profile popover button (specs/008-recognition-send/contracts/ui.md).
export function registerRecognitionSend(registry: PluginRegistry, store: Store<GlobalState, AnyAction>, formatMessage: FormatMessage) {
    const menu = postMenuAction(
        (postId) => getPost(store.getState(), postId),
        () => getCurrentUser(store.getState()),
        (command, channelId) => store.dispatch(runCommand(command, channelId) as unknown as AnyAction),
    );
    registry.registerPostDropdownMenuAction(
        formatMessage({id: 'rr.send.post_menu', defaultMessage: 'Recognize'}),
        menu.action,
        menu.filter,
    );

    // Asking for feedback on a message opens the feedback tab with the message linked
    // (specs/025-peer-feedback/contracts/ui.md §1). It is offered on the same messages.
    registry.registerPostDropdownMenuAction(
        formatMessage({id: 'rr.feedback.post_menu', defaultMessage: 'Ask for feedback'}),
        (postId: string) => {
            const post = getPost(store.getState(), postId);
            if (post) {
                store.dispatch(openFeedback({kind: 'request', sourcePostId: post.id, sourcePreview: Array.from(post.message ?? '').slice(0, FEEDBACK_PREVIEW).join('')}) as unknown as AnyAction);
            }
        },
        (postId: string) => canRecognizePost(getPost(store.getState(), postId), getCurrentUser(store.getState())),
    );
    registry.registerPopoverUserActionsComponent(ConnectedProfileButton);
}

// FEEDBACK_PREVIEW is how much of a message the request dialog shows.
const FEEDBACK_PREVIEW = 100;
