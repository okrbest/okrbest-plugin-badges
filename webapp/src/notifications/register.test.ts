import type {PluginRegistry} from 'types/mattermost-webapp';

import {NOTIFICATION_KINDS, type NotificationKind} from './kinds';
import {registerNotificationSettings} from './register';

const names: Record<string, string> = {
    'rr.notify.settings.name': '칭찬',
    'rr.notify.settings.section': '정기 알림',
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
    test('ships no kinds yet', () => {
        expect(NOTIFICATION_KINDS).toEqual([]);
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

    test('registers one on/off choice per kind, on by default, in the viewer language', () => {
        const registry = registryWithSettings();
        registerNotificationSettings(registry, [testKind], formatMessage, 'http://site/icon.png');

        expect(registry.registerUserSettings).toHaveBeenCalledTimes(1);
        expect(registry.registerUserSettings.mock.calls[0][0]).toEqual({
            id: 'com.okrbest.badges',
            uiName: '칭찬',
            icon: 'http://site/icon.png',
            sections: [{
                title: '정기 알림',
                settings: [{
                    type: 'radio',
                    name: 'notify_weekly_test',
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
});
