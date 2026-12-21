import type {GlobalState} from '@mattermost/types/store';

import {createSelector} from 'mattermost-redux/selectors/create_selector';
import {getCustomEmojisByName} from 'mattermost-redux/selectors/entities/emojis';

import type {PanelTab, PendingFeedback, PluginState} from 'types/general';

import {initialState} from '../constants';
import {id as pluginId} from '../manifest';
import EmojiMap from '../utils/emoji_map';

const getPluginState = (state: any): PluginState => state['plugins-' + pluginId] || initialState;

export const getEmojiMap = createSelector(
    'getEmojiMap',
    getCustomEmojisByName,
    (customEmojisByName) => {
        return new EmojiMap(customEmojisByName);
    },
);

export const getShowRHS = createSelector(
    'getShowRHS',
    getPluginState,
    (state) => {
        return state.showRHS;
    },
);

export const getRHSView = createSelector(
    'getRHSView',
    getPluginState,
    (state) => {
        return state.rhsView;
    },
);

export const getRHSUser = createSelector(
    'getRHSUser',
    getPluginState,
    (state) => {
        return state.rhsUser;
    },
);

export const getRHSBadge = createSelector(
    'getRHSBadge',
    getPluginState,
    (state) => {
        return state.rhsBadge;
    },
);

// getRecognitionRefresh is the change counter of one recognition; 0 before any change event.
export const getRecognitionRefresh = (state: GlobalState, recognitionID: string): number => getPluginState(state).recognitionRefresh?.[recognitionID] ?? 0;

// getPanelTab is the recognition panel's tab.
// getPendingFeedback is what the feedback tab opens once it shows (specs/025-peer-feedback/research.md R12).
export const getPendingFeedback = (state: GlobalState): PendingFeedback | null => getPluginState(state).pendingFeedback ?? null;

export const getPanelTab = (state: GlobalState): PanelTab => getPluginState(state).panelTab ?? initialState.panelTab;
