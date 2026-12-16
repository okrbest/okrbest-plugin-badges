import type React from 'react';
import type {AnyAction, Store} from 'redux';

import type {GlobalState} from '@mattermost/types/store';

import {getConfig} from 'mattermost-redux/selectors/entities/general';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {CelebrationDatesSection} from './celebration_dates';
import {CELEBRATION_CHOICES, NOTIFICATION_KINDS, type MessageDescriptor, type NotificationKind, type SettingChoice} from './kinds';

import manifest from '../manifest';

type FormatMessage = (descriptor: MessageDescriptor) => string;

// More holds the sections after the notification kinds: more on/off choices, then sections the
// plugin draws itself.
type More = {
    choices?: SettingChoice[];
    custom?: Array<{title: string; component: React.ComponentType}>;
};

// registerShippedNotificationSettings registers the shipped kinds with the app bar icon.
export function registerShippedNotificationSettings(registry: PluginRegistry, store: Store<GlobalState, AnyAction>, formatMessage: FormatMessage) {
    const siteUrl = getConfig(store.getState())?.SiteURL || '';
    registerNotificationSettings(registry, NOTIFICATION_KINDS, formatMessage, `${siteUrl}/plugins/${manifest.id}/public/app-bar-icon.png`, {
        choices: CELEBRATION_CHOICES,
        custom: [{title: formatMessage({id: 'rr.notify.celebrate.dates.title', defaultMessage: 'Dates on file'}), component: CelebrationDatesSection}],
    });
}

// registerNotificationSettings adds the plugin to the host's settings with one section per kind,
// each an on/off choice (contracts/ui.md). The host's closed section shows only its first setting's
// value, so kinds do not share a section. The host stores each choice as the preference
// notify_<kind>. More sections follow (016). With no sections, nothing is registered and the
// plugin stays hidden (FR-015).
export function registerNotificationSettings(registry: PluginRegistry, kinds: NotificationKind[], formatMessage: FormatMessage, iconURL: string, more: More = {}) {
    const choices: SettingChoice[] = [
        ...kinds.map((kind) => ({name: `notify_${kind.id}`, title: kind.title, helpText: kind.helpText, default: 'on' as const})),
        ...(more.choices ?? []),
    ];
    const custom = more.custom ?? [];
    if (choices.length + custom.length === 0 || !registry.registerUserSettings) {
        return;
    }

    const on = formatMessage({id: 'rr.notify.settings.on', defaultMessage: 'On'});
    const off = formatMessage({id: 'rr.notify.settings.off', defaultMessage: 'Off'});

    registry.registerUserSettings({
        id: manifest.id,
        uiName: formatMessage({id: 'rr.notify.settings.name', defaultMessage: 'Recognition'}),
        icon: iconURL,
        sections: [
            ...choices.map((choice) => ({
                title: formatMessage(choice.title),
                settings: [{
                    type: 'radio' as const,
                    name: choice.name,

                    // The host names the radio group for screen readers with this, or with the raw name.
                    title: formatMessage(choice.title),
                    helpText: formatMessage(choice.helpText),
                    default: choice.default,
                    options: [
                        {value: 'on', text: on},
                        {value: 'off', text: off},
                    ],
                }],
            })),
            ...custom,
        ],
    });
}
