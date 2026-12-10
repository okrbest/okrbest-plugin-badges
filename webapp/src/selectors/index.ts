import type {GlobalState} from '@mattermost/types/store';

import {createSelector} from 'mattermost-redux/selectors/create_selector';
import {getCustomEmojisByName} from 'mattermost-redux/selectors/entities/emojis';

import type {PluginState} from 'types/general';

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
