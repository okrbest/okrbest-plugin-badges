import type {AnyAction, Dispatch} from 'redux';

import {clearPendingFeedback, openFeedback, recognitionChanged, selectPanelTab, setRHSView} from 'actions/actions';
import {getPanelTab} from 'selectors';

import {PANEL_TAB_ALL, PANEL_TAB_BADGES, PANEL_TAB_RECEIVED, PANEL_TAB_SENT, RHS_STATE_ALL, RHS_STATE_DETAIL} from '../constants';
import {id as pluginId} from '../manifest';

import reducer from './index';

describe('recognition refresh counters', () => {
    test('each change event bumps the counter of its recognition only', () => {
        let state = reducer(undefined, {type: '@@INIT'});
        expect(state.recognitionRefresh).toEqual({});

        const event = (id: string) => recognitionChanged({event: 'custom_com.okrbest.badges_rr_recognition_changed', data: {recognition_id: id}});
        state = reducer(state, event('rec1'));
        state = reducer(state, event('rec1'));
        state = reducer(state, event('rec2'));
        expect(state.recognitionRefresh).toEqual({rec1: 2, rec2: 1});
    });

    test('an event without an ID changes nothing', () => {
        const before = reducer(undefined, {type: '@@INIT'});
        const after = reducer(before, recognitionChanged({event: 'x', data: {}}));
        expect(after.recognitionRefresh).toBe(before.recognitionRefresh);
    });
});

describe('recognition panel tab', () => {
    test('starts on the all tab', () => {
        expect(reducer(undefined, {type: '@@INIT'}).panelTab).toBe(PANEL_TAB_ALL);
    });

    test('follows the selected tab', () => {
        let state = reducer(undefined, {type: '@@INIT'});
        state = reducer(state, selectPanelTab(PANEL_TAB_SENT));
        expect(state.panelTab).toBe(PANEL_TAB_SENT);
        state = reducer(state, selectPanelTab(PANEL_TAB_RECEIVED));
        expect(state.panelTab).toBe(PANEL_TAB_RECEIVED);
    });

    test('moves to the badges tab whenever the badge view changes', () => {
        let state = reducer(undefined, {type: '@@INIT'});
        state = reducer(state, setRHSView(RHS_STATE_DETAIL));
        expect(state.panelTab).toBe(PANEL_TAB_BADGES);
        expect(state.rhsView).toBe(RHS_STATE_DETAIL);

        state = reducer(state, selectPanelTab(PANEL_TAB_ALL));
        state = reducer(state, setRHSView(RHS_STATE_ALL));
        expect(state.panelTab).toBe(PANEL_TAB_BADGES);
    });

    test('selecting a tab leaves the refresh counters alone', () => {
        const before = reducer(undefined, {type: '@@INIT'});
        const after = reducer(before, selectPanelTab(PANEL_TAB_SENT));
        expect(after.recognitionRefresh).toBe(before.recognitionRefresh);
    });

    test('the selector reads the tab, and all before the plugin state exists', () => {
        expect(getPanelTab({} as never)).toBe(PANEL_TAB_ALL);
        const state = reducer(undefined, selectPanelTab(PANEL_TAB_RECEIVED));
        expect(getPanelTab({[`plugins-${pluginId}`]: state} as never)).toBe(PANEL_TAB_RECEIVED);
    });
});

describe('feedback opened from outside the panel', () => {
    test('openFeedback keeps what to open, shows the feedback tab and opens the panel', () => {
        const showRHS = jest.fn();
        let state = reducer(undefined, {type: '@@INIT'});
        expect(state.pendingFeedback).toBeNull();
        const dispatch = (<T extends AnyAction>(a: T): T => {
            state = reducer(state, a);
            return a;
        }) as Dispatch<AnyAction>;
        const getState = () => ({['plugins-' + pluginId]: {...state, showRHS}});
        openFeedback({kind: 'answer', requestId: 'q1'})(dispatch, getState as never);
        expect(state.pendingFeedback).toEqual({kind: 'answer', requestId: 'q1'});
        expect(state.panelTab).toBe('feedback');
        expect(showRHS).toHaveBeenCalledTimes(1);
        state = reducer(state, clearPendingFeedback());
        expect(state.pendingFeedback).toBeNull();
        expect(state.panelTab).toBe('feedback');
    });
});
