import type {TeamRecognitionSettings} from 'types/recognition';

import {initialProgress, nextGate, rowState, runSetup, settingsRequest} from './setup_plan';
import type {SetupChoices, SetupIO} from './setup_plan';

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

const value = (name: string) => ({key: name, emoji: 'fire', name, description: `${name} 설명`});

const choices = (over: Partial<SetupChoices> = {}): SetupChoices => ({
    channel: {id: 'ch1', label: '칭찬'},
    values: [value('협업'), value('도전')],
    points: true,
    badges: true,
    ...over,
});

function fakeIO(fail: Partial<Record<'settings' | 'badges' | string, boolean>> = {}) {
    const calls: string[] = [];
    const io: SetupIO = {
        saveSettings: async (body) => {
            calls.push(`settings ${JSON.stringify(body)}`);
            if (fail.settings) {
                throw new Error('no');
            }
        },
        addValue: async (v) => {
            calls.push(`value ${v.name}`);
            if (fail[v.name]) {
                throw new Error('no');
            }
        },
        addStarterBadges: async () => {
            calls.push('badges');
            if (fail.badges) {
                throw new Error('no');
            }
        },
    };
    return {io, calls};
}

describe('settingsRequest', () => {
    test('sends the chosen channel and turns points on, keeping the other point settings', () => {
        expect(settingsRequest(settings, choices())).toEqual({
            recognition_channel_id: 'ch1',
            timezone: 'Asia/Seoul',
            points: {enabled: true, monthly_allowance: 100, per_recipient_max: 20, krw_value: null, show_on_card: true},
        });
    });

    test('leaves a skipped channel and skipped points as they are', () => {
        expect(settingsRequest(settings, choices({channel: null, points: null}))).toEqual({recognition_channel_id: null, timezone: 'Asia/Seoul'});
        const saved = {...settings, recognition_channel: {id: 'old', display_name: '예전', name: 'old', valid: true, invalid_reason: ''}} as TeamRecognitionSettings;
        expect(settingsRequest(saved, choices({channel: null, points: null})).recognition_channel_id).toBe('old');
    });

    test('says nothing about points to a server that does not know them', () => {
        const old = {...settings, points: undefined} as TeamRecognitionSettings;
        expect(settingsRequest(old, choices())).toEqual({recognition_channel_id: 'ch1', timezone: 'Asia/Seoul'});
    });
});

describe('initialProgress and rowState', () => {
    test('what was skipped is not done later', () => {
        const progress = initialProgress(choices({values: [], badges: false}));
        expect(progress).toEqual({settings: 'idle', values: 'skipped', badges: 'skipped'});
    });

    test('the channel and points rows follow the settings save unless they were skipped', () => {
        const progress = {settings: 'done', values: 'idle', badges: 'failed'} as const;
        expect(rowState('channel', choices(), progress)).toBe('done');
        expect(rowState('points', choices(), progress)).toBe('done');
        expect(rowState('channel', choices({channel: null}), progress)).toBe('skipped');
        expect(rowState('points', choices({points: null}), progress)).toBe('skipped');
        expect(rowState('values', choices(), progress)).toBe('idle');
        expect(rowState('badges', choices(), progress)).toBe('failed');
    });
});

describe('runSetup', () => {
    test('saves the settings, then each value, then the badges, and reports each step', async () => {
        const {io, calls} = fakeIO();
        const seen: string[] = [];
        const picked = choices();
        const end = await runSetup(io, settings, picked, initialProgress(picked), new Set(), (p) => seen.push(JSON.stringify(p)));

        expect(calls.map((c) => c.split(' ')[0])).toEqual(['settings', 'value', 'value', 'badges']);
        expect(calls[1]).toBe('value 협업');
        expect(end).toEqual({settings: 'done', values: 'done', badges: 'done'});
        expect(seen[0]).toBe(JSON.stringify({settings: 'saving', values: 'idle', badges: 'idle'}));
        expect(seen[seen.length - 1]).toBe(JSON.stringify(end));
    });

    test('goes on after a failure and marks only what failed', async () => {
        const {io, calls} = fakeIO({도전: true});
        const picked = choices();
        const end = await runSetup(io, settings, picked, initialProgress(picked), new Set(), () => undefined);

        expect(end).toEqual({settings: 'done', values: 'failed', badges: 'done'});
        expect(calls).toContain('badges');
    });

    test('trying again does only what failed, and no value twice', async () => {
        const first = fakeIO({도전: true, badges: true});
        const picked = choices();
        const added = new Set<string>();
        const failed = await runSetup(first.io, settings, picked, initialProgress(picked), added, () => undefined);
        expect(failed).toEqual({settings: 'done', values: 'failed', badges: 'failed'});

        const second = fakeIO();
        const end = await runSetup(second.io, settings, picked, failed, added, () => undefined);
        expect(second.calls).toEqual(['value 도전', 'badges']);
        expect(end).toEqual({settings: 'done', values: 'done', badges: 'done'});
    });

    test('skips what was not chosen', async () => {
        const {io, calls} = fakeIO();
        const picked = choices({values: [], badges: false, channel: null, points: null});
        const end = await runSetup(io, settings, picked, initialProgress(picked), new Set(), () => undefined);

        expect(calls).toEqual(['settings {"recognition_channel_id":null,"timezone":"Asia/Seoul"}']);
        expect(end).toEqual({settings: 'done', values: 'skipped', badges: 'skipped'});
    });
});

describe('runSetup when something is in the way', () => {
    test('a value the team already has counts as added', async () => {
        const {io} = fakeIO({도전: true});
        const picked = choices();
        const added = new Set<string>();
        const end = await runSetup({...io, alreadyThere: () => true}, settings, picked, initialProgress(picked), added, () => undefined);

        expect(end).toEqual({settings: 'done', values: 'done', badges: 'done'});
        expect(added.has('도전')).toBe(true);
    });

    test('says why a step failed, and no longer once it went through', async () => {
        const first = fakeIO({settings: true, 도전: true});
        const picked = choices();
        const added = new Set<string>();
        const seen: Array<Record<string, string | undefined>> = [];
        const reason = (err: unknown) => `이유: ${(err as Error).message}`;
        const failed = await runSetup({...first.io, reason}, settings, picked, initialProgress(picked), added, (_p, problems) => seen.push({...problems}));
        expect(seen[seen.length - 1]).toEqual({settings: '이유: no', values: '이유: no'});

        const second = fakeIO();
        await runSetup({...second.io, reason}, settings, picked, failed, added, (_p, problems) => seen.push({...problems}));
        expect(seen[seen.length - 1]).toEqual({});
    });
});

// When the first-time steps take the place of the tabs (FR-001, FR-009, FR-010).
describe('nextGate', () => {
    const fresh = settings;
    const saved = {...settings, updated_at: 5} as TeamRecognitionSettings;
    const member = {...settings, can_manage: false} as TeamRecognitionSettings;

    test('opens for an admin of a team that was never set up, and for no one else', () => {
        expect(nextGate('unknown', {type: 'settings', settings: fresh})).toBe('open');
        expect(nextGate('unknown', {type: 'settings', settings: saved})).toBe('closed');
        expect(nextGate('unknown', {type: 'settings', settings: member})).toBe('closed');
    });

    test('stays open when the steps save the settings, so they can say what is next', () => {
        expect(nextGate('open', {type: 'settings', settings: saved})).toBe('open');
    });

    test('stays closed once closed, until it is opened again', () => {
        expect(nextGate('open', {type: 'close'})).toBe('closed');
        expect(nextGate('closed', {type: 'settings', settings: fresh})).toBe('closed');
        expect(nextGate('closed', {type: 'reopen'})).toBe('open');
    });

    test('another team starts over', () => {
        expect(nextGate('open', {type: 'team'})).toBe('unknown');
        expect(nextGate('closed', {type: 'team'})).toBe('unknown');
    });
});
