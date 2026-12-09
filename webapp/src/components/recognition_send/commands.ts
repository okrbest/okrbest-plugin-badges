import type {AnyAction, Dispatch} from 'redux';

import type {UserProfile} from '@mattermost/types/users';

import {Client4} from 'mattermost-redux/client';
import {getCurrentChannelId} from 'mattermost-redux/selectors/entities/channels';
import {getCurrentTeamId} from 'mattermost-redux/selectors/entities/teams';
import type {GetStateFunc} from 'mattermost-redux/types/actions';

import {setTriggerId} from 'actions/actions';

// RunCommand runs a slash command in channelId, or in the current channel.
export type RunCommand = (command: string, channelId?: string) => void;

export const postCommand = (postId: string) => `/kudos --post ${postId}`;
export const userCommand = (username: string) => `/kudos @${username}`;

export const isGuest = (user: Pick<UserProfile, 'roles'>) => user.roles.split(' ').includes('system_guest');

// runCommand executes a recognition command. The server opens the dialog or answers with an
// ephemeral message, so there is no loading or error state here (contracts/ui.md).
export function runCommand(command: string, channelId?: string) {
    return async (dispatch: Dispatch<AnyAction>, getState: GetStateFunc) => {
        const state = getState();
        const args = {
            channel_id: channelId || getCurrentChannelId(state),
            team_id: getCurrentTeamId(state),
        };
        try {
            const data = await Client4.executeCommand(command, args);
            dispatch(setTriggerId(data?.trigger_id));
        } catch (error) {
            console.error(error); //eslint-disable-line no-console
        }
    };
}
