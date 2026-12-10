import {combineReducers} from 'redux';
import type {AnyAction} from 'redux';

import ActionTypes from '../action_types';
import {RHS_STATE_MY} from '../constants';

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

export default combineReducers({
    showRHS,
    rhsView,
    rhsUser,
    rhsBadge,
    recognitionRefresh,
});
