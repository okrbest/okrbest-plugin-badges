import ActionTypes from 'action_types/';
import type {AnyAction, Dispatch} from 'redux';

import {IntegrationTypes} from 'mattermost-redux/action_types';
import {Client4} from 'mattermost-redux/client';
import {getCurrentChannel} from 'mattermost-redux/selectors/entities/channels';
import {getCurrentTeamId} from 'mattermost-redux/selectors/entities/teams';
import type {GetStateFunc} from 'mattermost-redux/types/actions';

import {getShowRHS} from 'selectors';

import type {BadgeID} from 'types/badges';
import type {PanelTab, PendingFeedback, RHSState} from 'types/general';

/**
 * Stores`showRHSPlugin` action returned by
 * registerRightHandSidebarComponent in plugin initialization.
 */
export function setShowRHSAction(showRHSPluginAction: () => void) {
    return {
        type: ActionTypes.RECEIVED_SHOW_RHS_ACTION,
        showRHSPluginAction,
    };
}

// recognitionChanged turns the rr_recognition_changed websocket event into an action that asks
// the cards of that recognition to fetch it again.
export function recognitionChanged(msg: {event?: string; data?: {recognition_id?: unknown}}) {
    return {
        type: ActionTypes.RECOGNITION_CHANGED,
        data: typeof msg.data?.recognition_id === 'string' ? msg.data.recognition_id : '',
    };
}

// selectPanelTab switches the recognition panel to a tab.
export function selectPanelTab(tab: PanelTab) {
    return {
        type: ActionTypes.PANEL_TAB_SELECTED,
        data: tab,
    };
}

// openFeedback shows the feedback tab, opens the panel and keeps what the tab opens first
// (specs/025-peer-feedback/research.md R12).
export function openFeedback(pending: PendingFeedback) {
    return (dispatch: Dispatch<AnyAction>, getState: GetStateFunc) => {
        dispatch({type: ActionTypes.FEEDBACK_OPENED, data: pending});
        const show = getShowRHS(getState());
        if (show) {
            show();
        }
    };
}

// clearPendingFeedback forgets what the feedback tab was asked to open, once it opened it.
export function clearPendingFeedback() {
    return {type: ActionTypes.FEEDBACK_PENDING_CLEARED};
}

export function setRHSUser(userID: string | null) {
    return {
        type: ActionTypes.RECEIVED_RHS_USER,
        data: userID,
    };
}

export function setRHSBadge(badgeID: BadgeID | null) {
    return {
        type: ActionTypes.RECEIVED_RHS_BADGE,
        data: badgeID,
    };
}

export function setRHSView(view: RHSState) {
    return {
        type: ActionTypes.RECEIVED_RHS_VIEW,
        data: view,
    };
}

export function setTriggerId(triggerId: string) {
    return {
        type: IntegrationTypes.RECEIVED_DIALOG_TRIGGER_ID,
        data: triggerId,
    };
}

export function openGrant(user?: string, badge?: string) {
    return (dispatch: Dispatch<AnyAction>, getState: GetStateFunc) => {
        let command = '/badges grant';
        if (user) {
            command += ` --user ${user}`;
        }

        if (badge) {
            command += ` --badge ${badge}`;
        }

        clientExecuteCommand(dispatch, getState, command);

        return {data: true};
    };
}

export function openCreateType() {
    return (dispatch: Dispatch<AnyAction>, getState: GetStateFunc) => {
        const command = '/badges create type';
        clientExecuteCommand(dispatch, getState, command);

        return {data: true};
    };
}

export function openCreateBadge() {
    return (dispatch: Dispatch<AnyAction>, getState: GetStateFunc) => {
        const command = '/badges create badge';
        clientExecuteCommand(dispatch, getState, command);

        return {data: true};
    };
}

export function openAddSubscription() {
    return (dispatch: Dispatch<AnyAction>, getState: GetStateFunc) => {
        const command = '/badges subscription create';
        clientExecuteCommand(dispatch, getState, command);

        return {data: true};
    };
}

export function openRemoveSubscription() {
    return (dispatch: Dispatch<AnyAction>, getState: GetStateFunc) => {
        const command = '/badges subscription remove';
        clientExecuteCommand(dispatch, getState, command);

        return {data: true};
    };
}

export async function clientExecuteCommand(dispatch: Dispatch<AnyAction>, getState: GetStateFunc, command: string) {
    let currentChannel = getCurrentChannel(getState());
    const currentTeamId = getCurrentTeamId(getState());

    // Default to town square if there is no current channel (i.e., if Mattermost has not yet loaded)
    if (!currentChannel) {
        currentChannel = await Client4.getChannelByName(currentTeamId, 'town-square');
    }

    const args = {
        channel_id: currentChannel?.id,
        team_id: currentTeamId,
    };

    try {
        const data = await Client4.executeCommand(command, args);
        dispatch(setTriggerId(data?.trigger_id));
    } catch (error) {
        console.error(error); //eslint-disable-line no-console
    }
}
