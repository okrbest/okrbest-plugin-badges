import type {AnyAction, Store} from 'redux';

import type {GlobalState} from '@mattermost/types/store';

import {getConfig} from 'mattermost-redux/selectors/entities/general';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {NOTIFICATION_KINDS, type MessageDescriptor, type NotificationKind} from './kinds';

import manifest from '../manifest';

type FormatMessage = (descriptor: MessageDescriptor) => string;

// registerShippedNotificationSettings registers the shipped kinds with the app bar icon.
export function registerShippedNotificationSettings(registry: PluginRegistry, store: Store<GlobalState, AnyAction>, formatMessage: FormatMessage) {
    const siteUrl = getConfig(store.getState())?.SiteURL || '';
    registerNotificationSettings(registry, NOTIFICATION_KINDS, formatMessage, `${siteUrl}/plugins/${manifest.id}/public/app-bar-icon.png`);
}

// registerNotificationSettings adds the plugin to the host's settings with one section per kind,
// each an on/off choice (contracts/ui.md). The host's closed section shows only its first setting's
// value, so kinds do not share a section. The host stores each choice as the preference
// notify_<kind>. With no kinds, nothing is registered and the plugin stays hidden (FR-015).
export function registerNotificationSettings(registry: PluginRegistry, kinds: NotificationKind[], formatMessage: FormatMessage, iconURL: string) {
    if (kinds.length === 0 || !registry.registerUserSettings) {
        return;
    }

    const on = formatMessage({id: 'rr.notify.settings.on', defaultMessage: 'On'});
    const off = formatMessage({id: 'rr.notify.settings.off', defaultMessage: 'Off'});

    registry.registerUserSettings({
        id: manifest.id,
        uiName: formatMessage({id: 'rr.notify.settings.name', defaultMessage: 'Recognition'}),
        icon: iconURL,
        sections: kinds.map((kind) => ({
            title: formatMessage(kind.title),
            settings: [{
                type: 'radio' as const,
                name: `notify_${kind.id}`,

                // The host names the radio group for screen readers with this, or with the raw name.
                title: formatMessage(kind.title),
                helpText: formatMessage(kind.helpText),
                default: 'on',
                options: [
                    {value: 'on', text: on},
                    {value: 'off', text: off},
                ],
            }],
        })),
    });
}
