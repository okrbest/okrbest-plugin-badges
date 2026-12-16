import type {PluginRegistry} from 'types/mattermost-webapp';

import {CELEBRATION_CHOICES, NOTIFICATION_KINDS, type NotificationKind} from './kinds';
import {registerNotificationSettings} from './register';

const names: Record<string, string> = {
    'rr.notify.settings.name': '칭찬',
    'rr.notify.settings.on': '받기',
    'rr.notify.settings.off': '받지 않기',
    'test.kind.title': '주간 요약',
    'test.kind.help': '매주 월요일 받은 칭찬을 모아 보내요.',
};
const formatMessage = ({id}: {id: string}) => names[id] ?? id;

const testKind: NotificationKind = {
    id: 'weekly_test',
    title: {id: 'test.kind.title', defaultMessage: 'Weekly summary'},
    helpText: {id: 'test.kind.help', defaultMessage: 'Recognition you got, every Monday.'},
};

function registryWithSettings() {
    return {registerUserSettings: jest.fn()} as unknown as PluginRegistry & {registerUserSettings: jest.Mock};
}

describe('notification settings registration', () => {
    // Only personal notifications are listed; the thanks time posts in a channel (014).
    test('ships the weekly summary and the leader nudge', () => {
        const registry = registryWithSettings();
        registerNotificationSettings(registry, NOTIFICATION_KINDS, ({id}) => id, 'http://site/icon.png');

        const sections = registry.registerUserSettings.mock.calls[0][0].sections;
        expect(sections).toHaveLength(2);
        expect(sections[0].title).toBe('rr.notify.weekly_summary.title');
        expect(sections[0].settings[0].name).toBe('notify_weekly_summary');
        expect(sections[0].settings[0].helpText).toBe('rr.notify.weekly_summary.help');

        // The leader nudge goes to leaders only, but the host shows every section to everyone (015).
        expect(sections[1].title).toBe('rr.notify.leader_nudge.title');
        expect(sections[1].settings[0].name).toBe('notify_leader_nudge');
        expect(sections[1].settings[0].helpText).toBe('rr.notify.leader_nudge.help');
    });

    test('registers nothing when there are no kinds, so the section stays hidden', () => {
        const registry = registryWithSettings();
        registerNotificationSettings(registry, [], formatMessage, 'http://site/icon.png');
        expect(registry.registerUserSettings).not.toHaveBeenCalled();
    });

    test('registers nothing on a host without user settings', () => {
        const registry = {} as PluginRegistry;
        expect(() => registerNotificationSettings(registry, [testKind], formatMessage, 'http://site/icon.png')).not.toThrow();
    });

    test('registers one section per kind, on by default, in the viewer language', () => {
        const registry = registryWithSettings();
        registerNotificationSettings(registry, [testKind], formatMessage, 'http://site/icon.png');

        expect(registry.registerUserSettings).toHaveBeenCalledTimes(1);
        expect(registry.registerUserSettings.mock.calls[0][0]).toEqual({
            id: 'com.okrbest.badges',
            uiName: '칭찬',
            icon: 'http://site/icon.png',
            sections: [{
                title: '주간 요약',
                settings: [{
                    type: 'radio',
                    name: 'notify_weekly_test',

                    // The host names the radio group with the title, or with the raw name without one.
                    title: '주간 요약',
                    helpText: '매주 월요일 받은 칭찬을 모아 보내요.',
                    default: 'on',
                    options: [
                        {value: 'on', text: '받기'},
                        {value: 'off', text: '받지 않기'},
                    ],
                }],
            }],
        });
    });

    // The host's closed section shows only its first setting's value, so each kind gets its own
    // section and its own summary.
    test('gives every kind its own section and summary', () => {
        const registry = registryWithSettings();
        const second: NotificationKind = {
            id: 'leader_nudge',
            title: {id: 'test.kind2.title', defaultMessage: 'Leader nudge'},
            helpText: {id: 'test.kind2.help', defaultMessage: 'A reminder for leaders.'},
        };
        registerNotificationSettings(registry, [testKind, second], formatMessage, 'http://site/icon.png');

        const sections = registry.registerUserSettings.mock.calls[0][0].sections;
        expect(sections.map((s: {title: string}) => s.title)).toEqual(['주간 요약', 'test.kind2.title']);
        expect(sections.map((s: {settings: Array<{name: string}>}) => s.settings.map((x) => x.name))).toEqual([['notify_weekly_test'], ['notify_leader_nudge']]);
    });
});

describe('celebration settings registration', () => {
    const Dates = () => null;

    test('adds the two card choices and the dates after the notification kinds', () => {
        const registry = registryWithSettings();
        registerNotificationSettings(registry, NOTIFICATION_KINDS, ({id}) => id, 'http://site/icon.png', {
            choices: CELEBRATION_CHOICES,
            custom: [{title: 'rr.notify.celebrate.dates.title', component: Dates}],
        });

        const sections = registry.registerUserSettings.mock.calls[0][0].sections;
        expect(sections.map((s: {title: string}) => s.title)).toEqual([
            'rr.notify.weekly_summary.title',
            'rr.notify.leader_nudge.title',
            'rr.notify.celebrate.birthday.title',
            'rr.notify.celebrate.anniversary.title',
            'rr.notify.celebrate.dates.title',
        ]);
        expect(sections[2].settings[0]).toEqual({
            type: 'radio',
            name: 'celebrate_birthday',
            title: 'rr.notify.celebrate.birthday.title',
            helpText: 'rr.notify.celebrate.birthday.help',
            default: 'off',
            options: [{value: 'on', text: 'rr.notify.settings.on'}, {value: 'off', text: 'rr.notify.settings.off'}],
        });
        expect(sections[3].settings[0]).toMatchObject({name: 'celebrate_anniversary', default: 'on', helpText: 'rr.notify.celebrate.anniversary.help'});
        expect(sections[4]).toEqual({title: 'rr.notify.celebrate.dates.title', component: Dates});
    });

    test('keeps the notification kinds as they were', () => {
        const registry = registryWithSettings();
        registerNotificationSettings(registry, NOTIFICATION_KINDS, ({id}) => id, 'http://site/icon.png', {choices: CELEBRATION_CHOICES});
        const sections = registry.registerUserSettings.mock.calls[0][0].sections;
        expect(sections.slice(0, 2).map((s: {settings: Array<{name: string; default: string}>}) => [s.settings[0].name, s.settings[0].default])).toEqual([
            ['notify_weekly_summary', 'on'],
            ['notify_leader_nudge', 'on'],
        ]);
    });
});
