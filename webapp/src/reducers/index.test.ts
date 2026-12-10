import {recognitionChanged} from 'actions/actions';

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
