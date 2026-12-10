import React, {act} from 'react';
import {Provider} from 'react-redux';
import {combineReducers, createStore} from 'redux';

import {selectPanelTab, setRHSView} from 'actions/actions';

import {RHS_STATE_ALL, RHS_STATE_DETAIL} from '../../constants';
import {id as pluginId} from '../../manifest';
import Reducer from '../../reducers';
import {mountUI} from '../recognition_card/test_mount';

import RecognitionPanel from './index';

// The badge screen is the original one; the panel only decides when to show it.
jest.mock('../rhs', () => ({__esModule: true, default: () => <p id='badge-screen'/>}));

// mountUI already provides the Korean messages.
jest.mock('../intl_provider_wrapper', () => ({__esModule: true, default: ({children}: {children: unknown}) => children}));
jest.mock('client/api', () => ({
    __esModule: true,
    default: class {
        listRecognitions = () => Promise.resolve({items: [], next_cursor: ''});
    },
}));
jest.mock('mattermost-redux/client', () => ({Client4: {executeCommand: jest.fn()}}));

const entities = {
    users: {currentUserId: 'me', profiles: {me: {id: 'me', locale: 'ko'}}},
    teams: {currentTeamId: 'team1'},
    general: {config: {SiteURL: 'http://site'}},
};

function mountPanel() {
    const store = createStore(combineReducers({
        [`plugins-${pluginId}`]: Reducer,
        entities: (s = entities) => s,
    }));
    const ui = mountUI(
        <Provider store={store}>
            <RecognitionPanel/>
        </Provider>,
    );
    const selected = () => ui.container.querySelector('[role="tab"][aria-selected="true"]')?.textContent;
    const badgeScreen = () => ui.container.querySelector('#badge-screen');
    return {...ui, store, selected, badgeScreen};
}

describe('recognition panel badges tab', () => {
    test('opens on the all tab with the list, not the badge screen', async () => {
        const ui = mountPanel();
        await act(async () => undefined);
        expect(ui.selected()).toBe('전체');
        expect(ui.badgeScreen()).toBeNull();
        expect(ui.container.querySelector('.RecognitionList')).not.toBeNull();
        ui.unmount();
    });

    test('a popover link to a badge shows the badge screen in the badges tab', async () => {
        const ui = mountPanel();
        act(() => {
            ui.store.dispatch(setRHSView(RHS_STATE_DETAIL));
        });
        expect(ui.selected()).toBe('배지');
        expect(ui.badgeScreen()).not.toBeNull();
        expect(ui.container.querySelector('.RecognitionList')).toBeNull();

        // Opening the panel again from the header starts on the all tab.
        act(() => {
            ui.store.dispatch(selectPanelTab('all'));
        });
        await act(async () => undefined);
        expect(ui.selected()).toBe('전체');
        expect(ui.badgeScreen()).toBeNull();
        ui.unmount();
    });

    test('choosing the badges tab opens the full badge list', async () => {
        const ui = mountPanel();
        await act(async () => undefined);
        act(() => ui.buttonNamed('배지')?.click());
        const state = (ui.store.getState() as Record<string, {rhsView: string; panelTab: string}>)[`plugins-${pluginId}`];
        expect(state.rhsView).toBe(RHS_STATE_ALL);
        expect(state.panelTab).toBe('badges');
        expect(ui.badgeScreen()).not.toBeNull();
        ui.unmount();
    });
});
