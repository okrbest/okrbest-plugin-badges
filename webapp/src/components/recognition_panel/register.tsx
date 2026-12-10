import React from 'react';
import type {AnyAction, Store} from 'redux';

import type {GlobalState} from '@mattermost/types/store';

import {getConfig} from 'mattermost-redux/selectors/entities/general';

import {selectPanelTab, setShowRHSAction} from 'actions/actions';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {PANEL_TAB_ALL} from '../../constants';
import manifest from '../../manifest';
import ChannelHeaderButton from '../channel_header_button';

import RecognitionPanel from './index';

// OKR.BEST finish for the original badge screens shown in the badges tab and the profile popover.
import 'styles/okrbest_overrides.scss';

type FormatMessage = (descriptor: {id: string; defaultMessage?: string}) => string;

// registerRecognitionPanel makes the recognition panel the plugin's one right-hand sidebar and
// points the channel header button and the app bar at it (contracts/ui.md "등록").
export function registerRecognitionPanel(registry: PluginRegistry, store: Store<GlobalState, AnyAction>, formatMessage: FormatMessage) {
    const title = formatMessage({id: 'rr.panel.title', defaultMessage: 'Recognition'});
    const open = formatMessage({id: 'rr.panel.open', defaultMessage: 'Open the recognition panel'});

    const {showRHSPlugin, toggleRHSPlugin} = registry.registerRightHandSidebarComponent(RecognitionPanel, title);
    store.dispatch(setShowRHSAction(() => store.dispatch(showRHSPlugin)));

    const toggleRHS = () => {
        store.dispatch(selectPanelTab(PANEL_TAB_ALL));
        store.dispatch(toggleRHSPlugin);
    };

    registry.registerChannelHeaderButtonAction(<ChannelHeaderButton/>, toggleRHS, title, open);

    if (registry.registerAppBarComponent) {
        const siteUrl = getConfig(store.getState())?.SiteURL || '';
        registry.registerAppBarComponent(`${siteUrl}/plugins/${manifest.id}/public/app-bar-icon.png`, toggleRHS, open);
    }
}
