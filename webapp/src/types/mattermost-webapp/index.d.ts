import type React from 'react';
import type {Reducer} from 'redux';

import type {GenericAction} from 'mattermost-redux/types/actions';
import type {Channel, ChannelMembership} from 'mattermost-redux/types/channels';

export interface PluginRegistry {
    registerPostTypeComponent(typeName: string, component: React.ElementType);
    registerPopoverUserAttributesComponent(component: React.ElementType);
    registerRightHandSidebarComponent(component: React.ElementType, name: string): RegisterRightHandSidebarComponentReturn;
    registerReducer(reducer: Reducer);
    registerChannelHeaderButtonAction(icon: React.ReactNode, action: () => void, dropdownText: string, tooltip: string);
    registerMainMenuAction(text: React.ReactNode, action: () => void, mobileIcon: React.ReactNode);
    registerChannelHeaderMenuAction(text: string, action: (channelID: string) => void);
    registerAppBarComponent(iconURL: string, action: (channel: Channel, member: ChannelMembership) => void, tooltipText: React.ReactNode);

    // Add more if needed from https://developers.mattermost.com/extend/plugins/webapp/reference
}

type RegisterRightHandSidebarComponentReturn = {
    id: string;
    showRHSPlugin: GenericAction;
    hideRHSPlugin: GenericAction;
    toggleRHSPlugin: GenericAction;
}
