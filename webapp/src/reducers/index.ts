import {combineReducers} from 'redux';
import type {AnyAction} from 'redux';

import type {PanelTab, PendingFeedback} from 'types/general';

import ActionTypes from '../action_types';
import {PANEL_TAB_ALL, PANEL_TAB_BADGES, PANEL_TAB_FEEDBACK, RHS_STATE_MY} from '../constants';

function showRHS(state = null, action: AnyAction) {
    switch (action.type) {
    case ActionTypes.RECEIVED_SHOW_RHS_ACTION:
        return action.showRHSPluginAction;
    default:
        return state;
    }
}

function rhsView(state = RHS_STATE_MY, action: AnyAction) {
    switch (action.type) {
    case ActionTypes.RECEIVED_RHS_VIEW:
        return action.data;
    default:
        return state;
    }
}

function rhsUser(state = null, action: AnyAction) {
    switch (action.type) {
    case ActionTypes.RECEIVED_RHS_USER:
        return action.data;
    default:
        return state;
    }
}

function rhsBadge(state = null, action: AnyAction) {
    switch (action.type) {
    case ActionTypes.RECEIVED_RHS_BADGE:
        return action.data;
    default:
        return state;
    }
}

// recognitionRefresh counts change events per recognition; a card fetches its state again
// when its counter moves.
function recognitionRefresh(state: Record<string, number> = {}, action: AnyAction) {
    switch (action.type) {
    case ActionTypes.RECOGNITION_CHANGED:
        if (!action.data) {
            return state;
        }
        return {...state, [action.data]: (state[action.data] ?? 0) + 1};
    default:
        return state;
    }
}

// panelTab is the recognition panel's tab. Any change of the badge view (the popover's links, moves
// inside the badge screen) shows the badges tab, so original code needs no change.
function panelTab(state: PanelTab = PANEL_TAB_ALL, action: AnyAction): PanelTab {
    switch (action.type) {
    case ActionTypes.PANEL_TAB_SELECTED:
        return action.data;
    case ActionTypes.FEEDBACK_OPENED:
        return PANEL_TAB_FEEDBACK;
    case ActionTypes.RECEIVED_RHS_VIEW:
        return PANEL_TAB_BADGES;
    default:
        return state;
    }
}

// pendingFeedback is what the feedback tab opens once it shows (specs/025-peer-feedback/research.md R12).
function pendingFeedback(state: PendingFeedback | null = null, action: AnyAction): PendingFeedback | null {
    switch (action.type) {
    case ActionTypes.FEEDBACK_OPENED:
        return action.data;
    case ActionTypes.FEEDBACK_PENDING_CLEARED:
        return null;
    default:
        return state;
    }
}

export default combineReducers({
    showRHS,
    rhsView,
    rhsUser,
    rhsBadge,
    recognitionRefresh,
    panelTab,
    pendingFeedback,
});
