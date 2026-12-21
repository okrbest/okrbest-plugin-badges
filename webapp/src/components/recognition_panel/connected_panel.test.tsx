import React, {act} from 'react';
import {Provider} from 'react-redux';
import {combineReducers, createStore} from 'redux';

import {openFeedback, selectPanelTab, setRHSView} from 'actions/actions';

import {RHS_STATE_ALL, RHS_STATE_DETAIL} from '../../constants';
import {id as pluginId} from '../../manifest';
import Reducer from '../../reducers';
import {awardCycle} from '../awards/test_fixtures';
import {mountUI} from '../recognition_card/test_mount';

import RecognitionPanel from './index';

jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: unknown}) => children;
    const Modal = ({show, children}: {show: boolean; children?: unknown}) => (show ? <div data-modal='true'>{children as React.ReactNode}</div> : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

// The badge screen is the original one; the panel only decides when to show it.
jest.mock('../rhs', () => ({__esModule: true, default: () => <p id='badge-screen'/>}));

// mountUI already provides the Korean messages.
jest.mock('../intl_provider_wrapper', () => ({__esModule: true, default: ({children}: {children: unknown}) => children}));
const mockGetOrgMe = jest.fn();
const mockGetMyPoints = jest.fn();
const mockGetAwards = jest.fn();
const mockGetFeedback = jest.fn();
const mockGetFeedbackRequest = jest.fn();
const mockRequest = {id: 'd1', reward_id: 'w1', reward_name: '커피 쿠폰', price: 50, status: 'approved', requested_at: 1, mine: true};
jest.mock('client/api', () => ({
    __esModule: true,
    default: class {
        listRecognitions = () => Promise.resolve({items: [], next_cursor: ''});
        getOrgMe = (teamId: string) => mockGetOrgMe(teamId);
        getMyPoints = (teamId: string, cursor?: string) => mockGetMyPoints(teamId, cursor);
        getAwards = (teamId: string) => mockGetAwards(teamId);
        getRewards = () => Promise.resolve({krw_value: null, items: []});
        getMyRedemptions = () => Promise.resolve({items: [mockRequest], next_cursor: ''});
        getFeedback = (teamId: string) => mockGetFeedback(teamId);
        getFeedbackRequest = (teamId: string, id: string) => mockGetFeedbackRequest(teamId, id);
    },
}));
jest.mock('mattermost-redux/client', () => ({Client4: {executeCommand: jest.fn()}}));

const entities = {
    users: {currentUserId: 'me', profiles: {me: {id: 'me', locale: 'ko'}}},
    teams: {currentTeamId: 'team1'},
    preferences: {myPreferences: {}},
    general: {config: {SiteURL: 'http://site'} as Record<string, string>},
};

const noUnit = {available: true, unit: null};
const devUnit = {available: true, unit: {id: 'dev', name: '개발팀', type: 'department'}};

const pointsOn = {enabled: true, balance: 120, allowance: 100, used: 40, remaining: 60, per_recipient_max: 30, redeemable: 120, pending_recent: 0, open_redemptions: 0, entries: [], next_cursor: ''};

beforeEach(() => {
    mockGetOrgMe.mockReset();
    mockGetOrgMe.mockResolvedValue(noUnit);
    mockGetMyPoints.mockReset();
    mockGetMyPoints.mockResolvedValue({enabled: false, open_redemptions: 0});
    mockGetAwards.mockReset();
    mockGetAwards.mockResolvedValue({cycles: [], results: []});
});

function newStore(config: Record<string, string>) {
    const initial = {...entities, general: {config}};
    return createStore(combineReducers({
        [`plugins-${pluginId}`]: Reducer,
        entities: (s = initial, action: {type: string; teamId?: string}) => (
            action.type === 'TEST_SWITCH_TEAM' ? {...s, teams: {currentTeamId: action.teamId as string}} : s
        ),
    }));
}

// A store passed in stands for the panel opening again: the tab lives in the store.
function mountPanel(config: Record<string, string> = {SiteURL: 'http://site'}, store = newStore(config)) {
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

describe('recognition panel department tab', () => {
    const tabNames = (ui: ReturnType<typeof mountPanel>) => Array.from(ui.container.querySelectorAll('[role="tab"]')).map((t) => t.textContent);

    test('shows my team when the viewer has a unit in the current team', async () => {
        mockGetOrgMe.mockResolvedValue(devUnit);
        const ui = mountPanel();
        expect(tabNames(ui)).not.toContain('우리 부서');
        await act(async () => undefined);
        expect(mockGetOrgMe).toHaveBeenCalledWith('team1');
        expect(tabNames(ui)).toEqual(['전체', '우리 부서', '받은 칭찬', '보낸 칭찬', '피드백', '배지']);
        ui.unmount();
    });

    test.each([
        ['the viewer has no unit', {SiteURL: 'http://site'}, noUnit],
        ['there is no org data', {SiteURL: 'http://site'}, {available: false, unit: null}],
        ['the host turned org management off', {SiteURL: 'http://site', FeatureFlagEnableOrgRoleManagement: 'false'}, devUnit],
    ])('hides my team when %s', async (_, config, me) => {
        mockGetOrgMe.mockResolvedValue(me);
        const ui = mountPanel(config);
        await act(async () => undefined);
        expect(tabNames(ui)).not.toContain('우리 부서');
        ui.unmount();
    });

    test('a failed lookup hides my team', async () => {
        mockGetOrgMe.mockRejectedValue(new Error('offline'));
        const ui = mountPanel();
        await act(async () => undefined);
        expect(tabNames(ui)).not.toContain('우리 부서');
        ui.unmount();
    });

    test('moving to a team without a unit leaves my team for all', async () => {
        mockGetOrgMe.mockImplementation((teamId: string) => Promise.resolve(teamId === 'team1' ? devUnit : noUnit));
        const ui = mountPanel();
        await act(async () => undefined);
        act(() => ui.buttonNamed('우리 부서')?.click());
        await act(async () => undefined);
        expect(ui.selected()).toBe('우리 부서');

        act(() => {
            ui.store.dispatch({type: 'TEST_SWITCH_TEAM', teamId: 'team2'});
        });
        await act(async () => undefined);
        expect(mockGetOrgMe).toHaveBeenLastCalledWith('team2');
        expect(tabNames(ui)).not.toContain('우리 부서');
        expect(ui.selected()).toBe('전체');
        ui.unmount();
    });

    // The lookup answers again on every mount; until it does, the chosen tab stays (review T020).
    test('reopening the panel keeps my team while the lookup is pending', async () => {
        mockGetOrgMe.mockResolvedValue(devUnit);
        const first = mountPanel();
        await act(async () => undefined);
        act(() => first.buttonNamed('우리 부서')?.click());
        first.unmount();

        let answer: (me: typeof devUnit) => void = () => undefined;
        mockGetOrgMe.mockReturnValue(new Promise((resolve) => {
            answer = resolve;
        }));
        const again = mountPanel(undefined, first.store);
        expect(again.selected()).toBe('우리 부서');
        expect(again.container.querySelector('.RecognitionList')).toBeNull();
        await act(async () => answer(devUnit));
        expect(again.selected()).toBe('우리 부서');
        expect(again.container.querySelector('.RecognitionList')).not.toBeNull();
        again.unmount();
    });

    test('moving to a team where the viewer also has a unit keeps my team', async () => {
        mockGetOrgMe.mockResolvedValue(devUnit);
        const ui = mountPanel();
        await act(async () => undefined);
        act(() => ui.buttonNamed('우리 부서')?.click());
        act(() => {
            ui.store.dispatch({type: 'TEST_SWITCH_TEAM', teamId: 'team2'});
        });
        await act(async () => undefined);
        expect(mockGetOrgMe).toHaveBeenLastCalledWith('team2');
        expect(ui.selected()).toBe('우리 부서');
        ui.unmount();
    });
});

describe('recognition panel points tab', () => {
    const tabNames = (ui: ReturnType<typeof mountPanel>) => Array.from(ui.container.querySelectorAll('[role="tab"]')).map((t) => t.textContent);

    test('shows points only when the team has them on', async () => {
        const off = mountPanel();
        await act(async () => undefined);
        expect(mockGetMyPoints).toHaveBeenCalledWith('team1', undefined);
        expect(tabNames(off)).not.toContain('포인트');
        off.unmount();

        mockGetMyPoints.mockResolvedValue(pointsOn);
        const on = mountPanel();
        await act(async () => undefined);
        expect(tabNames(on)).toEqual(['전체', '받은 칭찬', '보낸 칭찬', '피드백', '포인트', '리워드', '배지']);
        on.unmount();
    });

    test('shows rewards alone with points off while a request is open (018 contracts/ui.md §1)', async () => {
        const off = mountPanel();
        await act(async () => undefined);
        expect(tabNames(off)).not.toContain('리워드');
        off.unmount();

        mockGetMyPoints.mockResolvedValue({enabled: false, open_redemptions: 1});
        const ui = mountPanel();
        await act(async () => undefined);
        expect(tabNames(ui)).toEqual(['전체', '받은 칭찬', '보낸 칭찬', '피드백', '리워드', '배지']);
        act(() => ui.buttonNamed('리워드')?.click());
        await act(async () => undefined);
        expect(ui.selected()).toBe('리워드');
        expect(ui.container.querySelector('.RewardsTab__summary')).toBeNull();
        expect(ui.container.querySelector('.RewardsTab__request .RewardsTab__name')?.textContent).toBe('커피 쿠폰');
        ui.unmount();
    });

    test('choosing points reads them again and shows the tab', async () => {
        mockGetMyPoints.mockResolvedValue(pointsOn);
        const ui = mountPanel();
        await act(async () => undefined);
        act(() => ui.buttonNamed('포인트')?.click());
        await act(async () => undefined);

        expect(ui.selected()).toBe('포인트');
        expect(mockGetMyPoints).toHaveBeenCalledTimes(2);
        expect(ui.container.querySelector('.PointsTab__balance')?.textContent).toBe('120P');
        ui.unmount();
    });

    test('points off keeps the tab for someone with points or lines left, and not the rewards tab (020 contracts/ui.md §4)', async () => {
        mockGetMyPoints.mockResolvedValue({enabled: false, open_redemptions: 0, balance: 60, entries: [], next_cursor: ''});
        const ui = mountPanel();
        await act(async () => undefined);
        expect(tabNames(ui)).toEqual(['전체', '받은 칭찬', '보낸 칭찬', '피드백', '포인트', '배지']);
        act(() => ui.buttonNamed('포인트')?.click());
        await act(async () => undefined);
        expect(ui.selected()).toBe('포인트');
        expect(ui.container.querySelector('.PointsTab__balance')?.textContent).toBe('60P');
        ui.unmount();
    });

    test('moving to a team with points off leaves points for all', async () => {
        mockGetMyPoints.mockImplementation((teamId: string) => Promise.resolve(teamId === 'team1' ? pointsOn : {enabled: false}));
        const ui = mountPanel();
        await act(async () => undefined);
        act(() => ui.buttonNamed('포인트')?.click());
        await act(async () => undefined);

        act(() => {
            ui.store.dispatch({type: 'TEST_SWITCH_TEAM', teamId: 'team2'});
        });
        await act(async () => undefined);
        expect(tabNames(ui)).not.toContain('포인트');
        expect(ui.selected()).toBe('전체');
        ui.unmount();
    });
});

// specs/023-award-programs/contracts/ui.md §5
describe('recognition panel awards tab', () => {
    const tabNames = (ui: ReturnType<typeof mountPanel>) => Array.from(ui.container.querySelectorAll('[role="tab"]')).map((t) => t.textContent);
    const some = {cycles: [awardCycle()], results: []};
    const none = {cycles: [], results: []};

    test.each([
        ['nothing is open or decided', () => Promise.resolve(none)],
        ['the lookup fails', () => Promise.reject(new Error('offline'))],
    ])('is hidden when %s', async (_, answer) => {
        mockGetAwards.mockImplementation(answer);
        const ui = mountPanel();
        await act(async () => undefined);
        expect(mockGetAwards).toHaveBeenCalledWith('team1');
        expect(tabNames(ui)).toEqual(['전체', '받은 칭찬', '보낸 칭찬', '피드백', '배지']);
        ui.unmount();
    });

    test('shows with past awards alone', async () => {
        mockGetAwards.mockResolvedValue({cycles: [], results: [{id: 'c0', name: '지난 시상', decided_at: 1, winners: []}]});
        const ui = mountPanel();
        await act(async () => undefined);
        expect(tabNames(ui)).toContain('시상');
        ui.unmount();
    });

    test('is read again when the viewer chooses it, and shows no recognition list', async () => {
        mockGetAwards.mockResolvedValue(some);
        const ui = mountPanel();
        await act(async () => undefined);
        expect(mockGetAwards).toHaveBeenCalledTimes(1);
        act(() => ui.buttonNamed('시상')?.click());
        await act(async () => undefined);
        expect(mockGetAwards).toHaveBeenCalledTimes(2);
        expect(ui.selected()).toBe('시상');
        expect(ui.container.querySelector('.AwardsTab')?.textContent).toContain('이달의 동료');
        expect(ui.container.querySelector('.RecognitionList')).toBeNull();

        // Leaving the tab does not read it.
        act(() => ui.buttonNamed('전체')?.click());
        await act(async () => undefined);
        expect(mockGetAwards).toHaveBeenCalledTimes(2);
        ui.unmount();
    });

    test('keeps what it has when reading again fails', async () => {
        mockGetAwards.mockResolvedValueOnce(some).mockRejectedValue(new Error('offline'));
        const ui = mountPanel();
        await act(async () => undefined);
        act(() => ui.buttonNamed('시상')?.click());
        await act(async () => undefined);
        expect(ui.selected()).toBe('시상');
        expect(ui.container.querySelector('.AwardsTab')?.textContent).toContain('이달의 동료');
        ui.unmount();
    });

    test('gives way to all when the awards are gone', async () => {
        mockGetAwards.mockImplementation((teamId: string) => Promise.resolve(teamId === 'team1' ? some : none));
        const ui = mountPanel();
        await act(async () => undefined);
        act(() => ui.buttonNamed('시상')?.click());
        await act(async () => undefined);
        act(() => {
            ui.store.dispatch({type: 'TEST_SWITCH_TEAM', teamId: 'team2'});
        });
        await act(async () => undefined);
        expect(tabNames(ui)).not.toContain('시상');
        expect(ui.selected()).toBe('전체');
        ui.unmount();
    });
});

// specs/025-peer-feedback/contracts/ui.md §1, research R12
describe('recognition panel feedback tab', () => {
    const tab = {today: '2027-01-01', due: {default: '2027-01-08', min: '2027-01-02', max: '2027-01-31'}, can_publish: true, to_answer: [], my_requests: [], received: [], sent: []};

    test('shows the viewer\'s feedback in its tab', async () => {
        mockGetFeedback.mockResolvedValue(tab);
        const ui = mountPanel();
        await act(async () => undefined);
        act(() => ui.buttonNamed('피드백')?.click());
        await act(async () => undefined);
        expect(ui.selected()).toBe('피드백');
        expect(mockGetFeedback).toHaveBeenCalledWith('team1');
        expect(ui.container.querySelector('.RecognitionList')).toBeNull();
        expect(ui.container.textContent).toContain('아직 주고받은 피드백이 없어요.');
        ui.unmount();
    });

    test('opens a request to answer from outside, and forgets it once open', async () => {
        mockGetFeedback.mockResolvedValue(tab);
        mockGetFeedbackRequest.mockResolvedValue({id: 'q1', requester: {id: 'u9', username: 'junho', display_name: '준호', active: true}, topic: '발표', due_on: '2027-01-08', status: 'open', source_post_id: null, open: true, is_requester: false, answered: false});
        const ui = mountPanel();
        await act(async () => undefined);
        await act(async () => {
            openFeedback({kind: 'answer', requestId: 'q1'})(ui.store.dispatch, ui.store.getState as never);
        });
        await act(async () => undefined);
        expect(ui.selected()).toBe('피드백');
        expect(mockGetFeedbackRequest).toHaveBeenCalledWith('team1', 'q1');
        expect(ui.container.textContent).toContain('준호 님의 피드백 요청');
        expect((ui.store.getState() as unknown as Record<string, {pendingFeedback: unknown}>)[`plugins-${pluginId}`].pendingFeedback).toBeNull();
        ui.unmount();
    });
});
