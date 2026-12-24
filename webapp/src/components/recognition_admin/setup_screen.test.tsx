import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {TeamRecognitionSettings} from 'types/recognition';

import {needsSetup} from './setup_plan';
import SetupScreen from './setup_screen';

import {mountUI} from '../recognition_card/test_mount';

type Props = React.ComponentProps<typeof SetupScreen>;

const settings = {
    team_id: 'team1',
    recognition_channel: null,
    timezone: 'Asia/Seoul',
    updated_by: '',
    updated_at: 0,
    can_manage: true,
    leader_duty_ids: [],
    org: {available: false, duties: []},
    points: {enabled: false, monthly_allowance: 100, per_recipient_max: 20, krw_value: null, show_on_card: true},
} as unknown as TeamRecognitionSettings;

const starter = (exists: boolean) => ({
    existing: exists ? 2 : 0,
    badges: [
        {key: 'helper', emoji: 'handshake', name: '든든한 동료', description: '먼저 손을 내밀어 줬어요', exists},
        {key: 'solver', emoji: 'hammer_and_wrench', name: '해결사', description: '끝까지 풀어냈어요', exists},
    ],
});

function fakeClient(fail: {values?: string[]; badges?: boolean; settings?: boolean} = {}) {
    const calls: string[] = [];
    const client = {
        getCompanyValues: jest.fn(async () => ({values: [{id: 'v1', team_id: 'team1', name: '협업', description: '', emoji: '', active: true, sort_order: 0}], active_limit: 20})),
        getStarterBadges: jest.fn(async () => starter(false)),
        saveTeamRecognitionSettings: jest.fn(async (_team: string, body: unknown) => {
            calls.push(`settings ${JSON.stringify(body)}`);
            if (fail.settings) {
                throw new Error('no');
            }
            return {...settings, updated_at: 5};
        }),
        addCompanyValue: jest.fn(async (v: {name: string}) => {
            calls.push(`value ${v.name}`);
            if (fail.values?.includes(v.name)) {
                throw new Error('no');
            }
            return {};
        }),
        addStarterBadges: jest.fn(async () => {
            calls.push('badges');
            if (fail.badges) {
                throw new Error('no');
            }
            return starter(true);
        }),
    };
    return {client: client as unknown as Props['client'], calls, raw: client};
}

const channels = [
    {id: 'ch1', type: 'O', delete_at: 0, display_name: '칭찬', name: 'kudos'},
    {id: 'ch2', type: 'P', delete_at: 0, display_name: '비공개', name: 'private'},
];

describe('needsSetup', () => {
    test('is for an admin of a team whose settings were never saved', () => {
        expect(needsSetup(settings)).toBe(true);
        expect(needsSetup({...settings, updated_at: 3})).toBe(false);
        expect(needsSetup({...settings, can_manage: false})).toBe(false);
    });
});

describe('SetupScreen', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const settle = () => act(async () => {
        await Promise.resolve();
        await Promise.resolve();
        await Promise.resolve();
    });
    const press = async (name: string) => {
        await act(async () => {
            const button = ui.buttonNamed(name);
            if (!button) {
                throw new Error(`no button named ${name}: ${Array.from(ui.container.querySelectorAll('button')).map((b) => b.textContent).join(' | ')}`);
            }
            button.click();
        });
        await settle();
    };

    const mount = async (props: Partial<Props>) => {
        ui = mountUI(
            <SetupScreen
                client={fakeClient().client}
                settings={settings}
                searchChannels={async () => channels}
                renderEmoji={() => null}
                onSaved={jest.fn()}
                onLater={jest.fn()}
                onOpenTab={jest.fn()}
                {...props}
            />,
        );
        await settle();
    };

    test('offers the public channels, the examples the team lacks and the starter badges', async () => {
        await mount({});
        const options = Array.from(ui.container.querySelectorAll('[role="option"]')).map((o) => o.textContent);
        expect(options).toEqual(['칭찬~kudos']);

        await press('건너뛰기');
        const rows = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__setupChoice')).map((l) => [l.textContent, (l.querySelector('input') as HTMLInputElement).disabled]);
        expect(rows).toHaveLength(5);
        expect(rows.find(([text]) => (text as string).startsWith('협업'))).toEqual(['협업이미 있어요', true]);

        await press('건너뛰기');
        await press('건너뛰기');
        expect(ui.container.textContent).toContain('든든한 동료');
        expect(ui.container.textContent).toContain('기본 배지 2개 더하기');
    });

    test('saves the settings, the chosen values and the badges, then hands the saved settings over', async () => {
        const fake = fakeClient();
        const onSaved = jest.fn();
        await mount({client: fake.client, onSaved});
        await act(async () => {
            (ui.container.querySelector('[role="option"]') as HTMLElement).click();
        });
        for (let i = 0; i < 4; i++) {
            // eslint-disable-next-line no-await-in-loop
            await press('다음');
        }
        await press('설정 마치기');

        expect(fake.calls[0]).toBe('settings {"recognition_channel_id":"ch1","timezone":"Asia/Seoul","points":{"enabled":false,"monthly_allowance":100,"per_recipient_max":20,"krw_value":null,"show_on_card":true}}');
        expect(fake.calls.slice(1)).toEqual(['value 고객 중심', 'value 주도성', 'value 도전', 'value 성장', 'badges']);
        expect(fake.raw.addCompanyValue).toHaveBeenCalledWith(expect.objectContaining({team_id: 'team1', name: '고객 중심', emoji: 'handshake'}));
        expect(onSaved).toHaveBeenCalledWith(expect.objectContaining({updated_at: 5}));
        expect(ui.container.querySelector('h3')?.textContent).toBe('설정을 마쳤어요');
    });

    test('keeps what was saved and tries again only what failed', async () => {
        const fake = fakeClient({values: ['도전'], badges: true});
        await mount({client: fake.client});
        for (let i = 0; i < 4; i++) {
            // eslint-disable-next-line no-await-in-loop
            await press(i === 0 ? '건너뛰기' : '다음');
        }
        await press('설정 마치기');
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toContain('저장하지 못한 것이 있어요');
        const before = fake.calls.length;

        fake.raw.addCompanyValue.mockImplementation(async (v: {name: string}) => {
            fake.calls.push(`value ${v.name}`);
            return {};
        });
        fake.raw.addStarterBadges.mockImplementation(async () => {
            fake.calls.push('badges');
            return starter(true);
        });
        await press('안 된 것 다시 시도');
        expect(fake.calls.slice(before)).toEqual(['value 도전', 'badges']);
        expect(ui.container.querySelector('h3')?.textContent).toBe('설정을 마쳤어요');
    });

    test('a value someone added in the meantime counts as done', async () => {
        const fake = fakeClient();
        fake.raw.addCompanyValue.mockImplementation(async (v: {name: string}) => {
            fake.calls.push(`value ${v.name}`);
            if (v.name === '도전') {
                throw new RecognitionApiError({id: 'rr.values.name_taken', message: '같은 이름의 가치가 이미 있어요.', status_code: 409} as never);
            }
            return {};
        });
        await mount({client: fake.client});
        for (let i = 0; i < 4; i++) {
            // eslint-disable-next-line no-await-in-loop
            await press(i === 0 ? '건너뛰기' : '다음');
        }
        await press('설정 마치기');
        expect(ui.container.querySelector('h3')?.textContent).toBe('설정을 마쳤어요');
    });

    test('after a failure the admin goes back, chooses again and saves without repeating the values', async () => {
        const fake = fakeClient();
        fake.raw.saveTeamRecognitionSettings.mockImplementationOnce(async () => {
            fake.calls.push('settings refused');
            throw new RecognitionApiError({id: 'rr.settings.channel_invalid', message: '이 채널에는 올릴 수 없어요.', status_code: 400} as never);
        });
        await mount({client: fake.client});
        for (let i = 0; i < 4; i++) {
            // eslint-disable-next-line no-await-in-loop
            await press(i === 0 ? '건너뛰기' : '다음');
        }
        await press('설정 마치기');
        expect(ui.container.querySelector('.RecognitionAdmin__setupRow')?.textContent).not.toContain('이 채널에는');
        expect(ui.container.textContent).toContain('이 채널에는 올릴 수 없어요.');
        const before = fake.calls.length;

        await press('이전');
        expect(ui.container.querySelector('h3')?.textContent).toBe('기본 배지를 더할까요?');
        await press('이전');
        await press('이전');
        expect(ui.container.querySelector('h3')?.textContent).toBe('어떤 가치를 칭찬에 붙일까요?');
        expect((Array.from(ui.container.querySelectorAll('input[type="checkbox"]')) as HTMLInputElement[]).every((b) => b.disabled)).toBe(true);
        for (let i = 0; i < 3; i++) {
            // eslint-disable-next-line no-await-in-loop
            await press('다음');
        }
        await press('설정 마치기');
        expect(fake.calls.slice(before).map((c) => c.split(' ')[0])).toEqual(['settings', 'badges']);
        expect(ui.container.querySelector('h3')?.textContent).toBe('설정을 마쳤어요');
    });

    test('goes on without the badges when they cannot be read', async () => {
        const fake = fakeClient();
        fake.raw.getStarterBadges.mockRejectedValue(new Error('no'));
        await mount({client: fake.client});
        for (let i = 0; i < 3; i++) {
            // eslint-disable-next-line no-await-in-loop
            await press('건너뛰기');
        }
        expect(ui.container.textContent).toContain('배지를 불러오지 못했어요.');
        await press('건너뛰기');
        await press('설정 마치기');
        expect(fake.calls).toHaveLength(1);
        expect(fake.raw.addStarterBadges).not.toHaveBeenCalled();
    });
});
