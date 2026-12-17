import type {AnyAction, Store} from 'redux';

import type {GlobalState} from '@mattermost/types/store';

import {selectPanelTab} from 'actions/actions';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {registerRecognitionPanel} from './register';

import ActionTypes from '../../action_types';

jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: unknown}) => children;
    const Modal = ({show, children}: {show: boolean; children?: unknown}) => (show ? children : null);
    Modal.Header = pass;
    Modal.Title = pass;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

jest.mock('mattermost-redux/client', () => ({Client4: {executeCommand: jest.fn()}}));

// The badge screen pulls in modules Jest cannot load; registration does not draw it.
jest.mock('../rhs', () => ({__esModule: true, default: () => null}));

const names: Record<string, string> = {'rr.panel.title': '칭찬', 'rr.panel.open': '칭찬 패널 열기'};
const formatMessage = ({id}: {id: string}) => names[id] ?? id;

function setup() {
    const showRHSPlugin = {type: 'show'};
    const toggleRHSPlugin = {type: 'toggle'};
    const registry = {
        registerRightHandSidebarComponent: jest.fn(() => ({showRHSPlugin, toggleRHSPlugin})),
        registerChannelHeaderButtonAction: jest.fn(),
        registerAppBarComponent: jest.fn(),
    } as unknown as PluginRegistry;
    const store = {getState: () => ({entities: {general: {config: {SiteURL: 'http://site'}}}}), dispatch: jest.fn()} as unknown as Store<GlobalState, AnyAction> & {dispatch: jest.Mock};
    registerRecognitionPanel(registry, store, formatMessage);
    return {registry, store, showRHSPlugin, toggleRHSPlugin};
}

describe('recognition panel registration', () => {
    test('registers the panel as the one right-hand sidebar, titled 칭찬', () => {
        const {registry, store, showRHSPlugin} = setup();
        expect(registry.registerRightHandSidebarComponent).toHaveBeenCalledTimes(1);
        expect((registry.registerRightHandSidebarComponent as jest.Mock).mock.calls[0][1]).toBe('칭찬');

        // The popover's saved action still opens the sidebar, now the panel.
        const saved = store.dispatch.mock.calls.find(([a]) => a.type === ActionTypes.RECEIVED_SHOW_RHS_ACTION)[0];
        saved.showRHSPluginAction();
        expect(store.dispatch).toHaveBeenLastCalledWith(showRHSPlugin);
    });

    test('the header button and app bar open the panel on the all tab, without touching the badge view', () => {
        const {registry, store, toggleRHSPlugin} = setup();
        const [, headerAction, text, tooltip] = (registry.registerChannelHeaderButtonAction as jest.Mock).mock.calls[0];
        expect([text, tooltip]).toEqual(['칭찬', '칭찬 패널 열기']);
        const [iconURL, appBarAction, appBarTooltip] = (registry.registerAppBarComponent as jest.Mock).mock.calls[0];
        expect(iconURL).toBe('http://site/plugins/com.okrbest.badges/public/app-bar-icon.png');
        expect(appBarTooltip).toBe('칭찬 패널 열기');

        for (const action of [headerAction, appBarAction]) {
            store.dispatch.mockClear();
            action();
            expect(store.dispatch.mock.calls.map(([a]) => a)).toEqual([selectPanelTab('all'), toggleRHSPlugin]);
            expect(store.dispatch.mock.calls.some(([a]) => a.type === ActionTypes.RECEIVED_RHS_VIEW)).toBe(false);
        }
    });
});
