import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import SettingsTab, {SettingsForm, filterChannels, matchTimezones, timezoneLabel, timezoneOptions} from './settings_tab';
import {render} from './test_utils';

import {mountUI} from '../recognition_card/test_mount';

jest.mock('mattermost-redux/client', () => ({Client4: {getUser: jest.fn(), autocompleteChannels: jest.fn()}}));

type FormProps = React.ComponentProps<typeof SettingsForm>;

function form(props: Partial<FormProps> = {}, locale = 'ko') {
    return render(
        <SettingsForm
            canManage={true}
            channel={null}
            savedChannel={null}
            channelOptions={[]}
            onChannelQuery={jest.fn()}
            onChannelSelect={jest.fn()}
            timezone='Asia/Seoul'
            timezoneChoices={['Asia/Seoul', 'UTC']}
            onTimezoneSelect={jest.fn()}
            dirty={false}
            saveState='idle'
            fieldErrors={{}}
            lastChanged={null}
            onSave={jest.fn()}
            {...props}
        />,
        locale,
    );
}

const saveButton = (html: string) => html.match(/<button[^>]*type="submit"[^>]*>/)?.[0] ?? '';

describe('settings form', () => {
    test('shows the defaults with help text tied to each field', () => {
        const html = form();
        expect(html).toContain('조직 칭찬 채널');
        expect(html).toContain('선택 안 함');
        expect(html).toContain('비워 두면 칭찬을 보낸 채널에 올라가요.');
        expect(html).toContain('표준 시간대');
        expect(html).toContain('Asia/Seoul');
        expect(html).toContain('주간 요약 같은 정기 알림의 기준 시각이에요.');
        expect(html).toMatch(/role="combobox"[^>]*aria-describedby="rr-settings-channel-help"|aria-describedby="rr-settings-channel-help"[^>]*role="combobox"/);
        expect(html).not.toContain('마지막 변경');
    });

    test('explains why a saved channel cannot be used, with an icon and words', () => {
        const reasons: Array<[string, string]> = [
            ['archived', '보관되어'],
            ['not_public', '비공개'],
            ['other_team', '다른 팀'],
            ['not_found', '찾을 수 없어요'],
        ];
        for (const [reason, words] of reasons) {
            const saved = {id: 'c1', display_name: reason === 'not_found' ? '' : '칭찬', name: 'praise', valid: false, invalid_reason: reason as 'archived'};
            const html = form({channel: {id: 'c1', label: '칭찬'}, savedChannel: saved});
            expect(html).toContain(words);
            expect(html).toContain('<svg');
            expect(html).toContain('RecognitionAdmin__fieldError');
        }
    });

    test('does not warn once another channel is chosen', () => {
        const saved = {id: 'c1', display_name: '칭찬', name: 'praise', valid: false, invalid_reason: 'archived' as const};
        const html = form({channel: {id: 'c2', label: '새 채널'}, savedChannel: saved, dirty: true});
        expect(html).not.toContain('보관되어');
    });

    test('shows who changed the settings last', () => {
        const html = form({lastChanged: {by: '민지', at: Date.UTC(2026, 11, 7, 1, 20)}});
        expect(html).toContain('마지막 변경');
        expect(html).toContain('민지');
    });

    test('allows saving only after a change', () => {
        expect(saveButton(form())).toContain('disabled');
        expect(saveButton(form({dirty: true}))).not.toContain('disabled');
    });

    // A disabled button drops keyboard focus to the page once a save finishes (T023).
    test('keeps the save button focusable while it cannot save', () => {
        for (const html of [form({saveState: 'saved'}), form({dirty: true, saveState: 'saving'})]) {
            const button = saveButton(html);
            expect(button).not.toMatch(/\sdisabled(=""|\s|>)/);
            expect(button).toContain('aria-disabled="true"');
        }
    });

    test('shows saving and saved states in a status region', () => {
        let html = form({dirty: true, saveState: 'saving'});
        expect(saveButton(html)).toContain('disabled');
        expect(html).toContain('저장 중…');
        expect(html).toContain('role="status"');

        html = form({saveState: 'saved'});
        expect(html).toContain('저장했어요');
        expect(html).toContain('<svg');

        html = form({dirty: true, saveState: 'error'});
        expect(html).toContain('저장하지 못했어요. 다시 시도하세요.');
    });

    test('marks a field the server rejected', () => {
        const html = form({dirty: true, fieldErrors: {timezone: '시간대 이름이 올바르지 않아요.'}});
        expect(html).toContain('시간대 이름이 올바르지 않아요.');
        expect(html).toMatch(/id="rr-settings-timezone"[^>]*aria-invalid="true"|aria-invalid="true"[^>]*id="rr-settings-timezone"/);
        expect(html).toContain('rr-settings-timezone-error');
    });

    test('lists the chosen time zone first so it is never cut off', () => {
        const zones = Array.from({length: 150}, (_, i) => `Zone/Z${String(i).padStart(3, '0')}`);
        const html = form({timezone: 'Zone/Z149', timezoneChoices: zones});
        expect(html).toMatch(/id="rr-settings-timezone-option-0"[^>]*aria-selected="true"[^>]*>.*?Zone\/Z149/);
    });

    test('tells a member that only team admins can change the settings', () => {
        const html = form({canManage: false});
        expect(html).toContain('팀 관리자만 칭찬 설정을 바꿀 수 있어요.');
        expect(html).not.toContain('type="submit"');
        expect(html).not.toContain('role="combobox"');
    });

    test('renders in English', () => {
        const html = form({}, 'en');
        expect(html).toContain('Recognition channel');
        expect(html).toContain('Time zone');
    });
});

describe('settings form: leader roles', () => {
    const duties = [{id: 'part', name: '파트장'}, {id: 'lead', name: '팀장'}];
    const leader = (more: Partial<NonNullable<FormProps['leader']>> = {}) => ({
        available: true,
        duties,
        chosen: ['lead'],
        onToggle: jest.fn(),
        ...more,
    });

    test('an admin chooses roles from a checkbox list in a fieldset after the time zone', () => {
        const html = form({leader: leader()});
        expect(html).toMatch(/표준 시간대.*<fieldset class="RecognitionAdmin__field" aria-describedby="rr-settings-leader-help"><legend class="RecognitionAdmin__label">리더 직책<\/legend>/);
        expect(html).toContain('이 직책을 가진 사람을 자기 부서의 리더로 봐요. 칭찬의 상향·하향 구분에 쓰여요.');
        expect(html).toContain('<label class="RecognitionAdmin__check"><input id="rr-settings-leader-first" type="checkbox" value="part"/>파트장</label>');
        expect(html).toContain('<label class="RecognitionAdmin__check"><input type="checkbox" checked="" value="lead"/>팀장</label>');
        expect(html.indexOf('리더 직책')).toBeLessThan(html.indexOf('type="submit"'));
    });

    test('a member reads the chosen roles', () => {
        expect(form({canManage: false, leader: leader({chosen: ['part', 'lead']})})).toContain('<p class="RecognitionAdmin__value">파트장, 팀장</p>');
        const html = form({canManage: false, leader: leader({chosen: []})});
        expect(html).toContain('리더 직책');
        expect(html).toContain('지정한 직책이 없어요');
        expect(html).toContain('팀 관리자만 칭찬 설정을 바꿀 수 있어요.');
        expect(html).not.toContain('type="checkbox"');
    });

    test('explains where roles come from when there are none', () => {
        for (const more of [{available: false, duties: []}, {duties: []}]) {
            const html = form({leader: leader(more)});
            expect(html).toContain('조직 정보에 직책이 없어요. OKR.BEST 조직 관리에서 직책을 만들면 여기서 고를 수 있어요.');
            expect(html).not.toContain('type="checkbox"');
        }
    });

    test('shows nothing without the leader prop, as when org management is off', () => {
        expect(form()).not.toContain('리더 직책');
    });

    test('shows the server error under the list', () => {
        const html = form({dirty: true, leader: leader(), fieldErrors: {leader: '고를 수 없는 직책이 있어요.'}});
        expect(html).toContain('aria-describedby="rr-settings-leader-help rr-settings-leader-error"');
        expect(html).toMatch(/id="rr-settings-leader-error"[^>]*>.*고를 수 없는 직책이 있어요\./);
    });

    test('renders in English', () => {
        const html = form({leader: leader({duties: []})}, 'en');
        expect(html).toContain('Leader roles');
        expect(html).toContain('Your organization has no roles yet.');
    });
});

describe('settings tab: leader roles', () => {
    const settings = {
        team_id: 'team1',
        recognition_channel: null,
        timezone: 'Asia/Seoul',
        updated_by: '',
        updated_at: 0,
        can_manage: true,
        leader_duty_ids: ['lead'],
        org: {available: true, duties: [{id: 'part', name: '파트장'}, {id: 'lead', name: '팀장'}]},
    };

    function mountTab(saveTeamRecognitionSettings: jest.Mock, orgEnabled = true) {
        const client = {saveTeamRecognitionSettings} as unknown as React.ComponentProps<typeof SettingsTab>['client'];
        const ui = mountUI(
            <SettingsTab
                client={client}
                settings={settings}
                orgEnabled={orgEnabled}
                onSaved={jest.fn()}
            />,
        );
        const box = (value: string) => ui.container.querySelector<HTMLInputElement>(`input[type="checkbox"][value="${value}"]`);
        return {...ui, box};
    }

    test('a checked role makes the form dirty and is saved with the settings', async () => {
        const save = jest.fn().mockResolvedValue({...settings, leader_duty_ids: ['lead', 'part']});
        const ui = mountTab(save);
        act(() => ui.box('part')?.click());
        expect(ui.box('part')?.checked).toBe(true);
        await act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', leader_duty_ids: ['lead', 'part']});
        ui.unmount();
    });

    test('a refused role shows the server message under the list', async () => {
        const save = jest.fn().mockRejectedValue(new RecognitionApiError({id: 'rr.leader_duty.invalid', message: '고를 수 없는 직책이 있어요.', status_code: 400, field: 'leader_duty_ids'}));
        const ui = mountTab(save);
        act(() => ui.box('lead')?.click());
        await act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        expect(ui.container.querySelector('#rr-settings-leader-error')?.textContent).toContain('고를 수 없는 직책이 있어요.');
        ui.unmount();
    });

    // The error text is not live; moving focus to the list is what reads it out, as for the other fields.
    test('a refused role moves focus to the list, which reads the error', async () => {
        const frame = jest.spyOn(window, 'requestAnimationFrame').mockImplementation((cb) => {
            cb(0);
            return 0;
        });
        const save = jest.fn().mockRejectedValue(new RecognitionApiError({id: 'rr.leader_duty.invalid', message: '고를 수 없는 직책이 있어요.', status_code: 400, field: 'leader_duty_ids'}));
        const ui = mountTab(save);
        act(() => ui.box('lead')?.click());
        await act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        expect(document.activeElement).toBe(ui.box('part'));
        expect(ui.box('part')?.getAttribute('aria-describedby')).toBe('rr-settings-leader-error');
        expect(ui.box('part')?.getAttribute('aria-invalid')).toBe('true');
        frame.mockRestore();
        ui.unmount();
    });

    test('leaves the roles out when org management is off', async () => {
        const save = jest.fn().mockResolvedValue(settings);
        const ui = mountTab(save, false);
        expect(ui.box('lead')).toBeNull();
        ui.unmount();
    });
});

describe('time zones', () => {
    test('labels a zone with its UTC offset', () => {
        expect(timezoneLabel('Asia/Seoul', new Date(Date.UTC(2026, 0, 1)))).toBe('(UTC+09:00) Asia/Seoul');
        expect(timezoneLabel('UTC', new Date(Date.UTC(2026, 0, 1)))).toBe('(UTC+00:00) UTC');
    });

    test('falls back to the saved zone, Seoul and UTC', () => {
        expect(timezoneOptions('Europe/Berlin', undefined)).toEqual(['Europe/Berlin', 'Asia/Seoul', 'UTC']);
        expect(timezoneOptions('UTC', undefined)).toEqual(['UTC', 'Asia/Seoul']);
        expect(timezoneOptions('Asia/Seoul', () => ['Asia/Seoul', 'Europe/Berlin'])).toEqual(['Asia/Seoul', 'Europe/Berlin', 'UTC']);
    });
});

describe('filterChannels', () => {
    const channels = [
        {id: 'a', type: 'O', delete_at: 0, display_name: '칭찬 게시판', name: 'praise'},
        {id: 'b', type: 'P', delete_at: 0, display_name: '비공개 칭찬', name: 'secret'},
        {id: 'c', type: 'O', delete_at: 5, display_name: '옛 칭찬', name: 'old-praise'},
        {id: 'd', type: 'O', delete_at: 0, display_name: 'Off-Topic', name: 'off-topic'},
    ];

    test('keeps public, unarchived channels', () => {
        expect(filterChannels(channels, '').map((c) => c.value)).toEqual(['a', 'd']);
    });

    test('matches the display name or the name, ignoring case', () => {
        expect(filterChannels(channels, '칭찬').map((c) => c.value)).toEqual(['a']);
        expect(filterChannels(channels, 'PRAISE').map((c) => c.value)).toEqual(['a']);
        expect(filterChannels(channels, 'topic')[0]).toEqual({value: 'd', label: 'Off-Topic', detail: '~off-topic'});
    });
});

describe('matchTimezones', () => {
    const zones = ['Asia/Seoul', 'Etc/UTC', 'Europe/Berlin', 'UTC'];

    test('puts the chosen zone first when nothing is typed', () => {
        expect(matchTimezones(zones, 'Europe/Berlin', '')).toEqual(['Europe/Berlin', 'Asia/Seoul', 'Etc/UTC', 'UTC']);
    });

    test('ranks zone names that match before offsets that match', () => {
        // Every label reads "(UTC+hh:mm) …", so "utc" must not keep the chosen zone on top.
        expect(matchTimezones(zones, 'Europe/Berlin', 'utc').slice(0, 2)).toEqual(['UTC', 'Etc/UTC']);
        expect(matchTimezones(zones, 'Europe/Berlin', 'seoul')).toEqual(['Asia/Seoul']);
    });

    test('finds zones by offset', () => {
        expect(matchTimezones(zones, 'UTC', '+09')).toEqual(['Asia/Seoul']);
    });
});
