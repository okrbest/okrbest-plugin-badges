import React from 'react';
import {useDispatch, useSelector} from 'react-redux';
import type {AnyAction, Store} from 'redux';

import type {GlobalState} from '@mattermost/types/store';
import type {UserProfile} from '@mattermost/types/users';

import {getPost} from 'mattermost-redux/selectors/entities/posts';
import {getCurrentUser} from 'mattermost-redux/selectors/entities/users';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {runCommand} from './commands';
import {postMenuAction} from './post_menu';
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
    registry.registerPopoverUserActionsComponent(ConnectedProfileButton);
}
