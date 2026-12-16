import type React from 'react';
import type {Reducer, AnyAction} from 'redux';

import type {Channel, ChannelMembership} from '@mattermost/types/channels';

export interface PluginRegistry {
    registerPostTypeComponent(typeName: string, component: React.ElementType);
    registerPopoverUserAttributesComponent(component: React.ElementType);
    registerRightHandSidebarComponent(component: React.ElementType, name: string): RegisterRightHandSidebarComponentReturn;
    registerReducer(reducer: Reducer);
    registerChannelHeaderButtonAction(icon: React.ReactNode, action: () => void, dropdownText: string, tooltip: string);
    registerMainMenuAction(text: React.ReactNode, action: () => void, mobileIcon: React.ReactNode);
    registerChannelHeaderMenuAction(text: string, action: (channelID: string) => void);
    registerNeedsTeamRoute(route: string, component: React.ElementType);
    registerAppBarComponent(iconURL: string, action: (channel: Channel, member: ChannelMembership) => void, tooltipText: React.ReactNode);
    registerPostDropdownMenuAction(text: React.ReactNode, action: (postId: string) => void, filter?: (postId: string) => boolean);
    registerPopoverUserActionsComponent(component: React.ElementType);
    registerWebSocketEventHandler(event: string, handler: (msg: {event: string; data: Record<string, unknown>}) => void);

    // Absent on hosts without plugin user settings.
    registerUserSettings?(setting: PluginUserSettings): void;

    // Add more if needed from https://developers.mattermost.com/extend/plugins/webapp/reference
}

// The radio form of the host's plugin user settings (webapp/channels/src/types/plugins/user_settings.ts in the host).
export type PluginUserSettings = {
    id: string;
    uiName: string;
    icon?: string;
    sections: Array<{
        title: string;
        settings: Array<{
            type: 'radio';
            name: string;
            title?: string;
            helpText?: string;
            default: string;
            options: Array<{value: string; text: string; helpText?: string}>;
        }>;
    } | {

        // A section the plugin draws itself; the host draws no title for it.
        title: string;
        component: React.ComponentType;
    }>;
}

type RegisterRightHandSidebarComponentReturn = {
    id: string;
    showRHSPlugin: AnyAction;
    hideRHSPlugin: AnyAction;
    toggleRHSPlugin: AnyAction;
}
