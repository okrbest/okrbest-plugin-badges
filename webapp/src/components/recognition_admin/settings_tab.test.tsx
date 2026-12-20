import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import SettingsTab, {SettingsForm, filterChannels, matchTimezones, timezoneLabel, timezoneOptions} from './settings_tab';
import {render} from './test_utils';
import {weeklyIds} from './weekly_fields';

import {mountUI} from '../recognition_card/test_mount';

const mockGetProfilesByIds = jest.fn();
const mockAutocompleteUsers = jest.fn();
jest.mock('mattermost-redux/client', () => ({Client4: {
    getUser: jest.fn(),
    autocompleteChannels: jest.fn(),
    getProfilesByIds: (ids: string[]) => mockGetProfilesByIds(ids),
    autocompleteUsers: (name: string, teamId: string, channelId: string) => mockAutocompleteUsers(name, teamId, channelId),
}}));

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

describe('settings form: weekly thanks time and summary', () => {
    const value = {
        thanks_time: {enabled: true, weekday: 5, start_minute: 900, end_minute: 1080},
        weekly_summary: {enabled: true},
    };
    const weekly = (more: Partial<NonNullable<FormProps['weekly']>> = {}) => ({value, onChange: jest.fn(), noChannel: false, ...more});

    test('an admin gets two fieldsets after the other fields, with labelled selects', () => {
        const html = form({weekly: weekly()});
        expect(html).toMatch(/<fieldset class="RecognitionAdmin__field"[^>]*><legend class="RecognitionAdmin__label">주간 감사 타임<\/legend>/);
        expect(html).toMatch(/<fieldset class="RecognitionAdmin__field"[^>]*><legend class="RecognitionAdmin__label">개인 주간 요약<\/legend>/);
        expect(html).toContain('매주 감사 타임 열기');
        expect(html).toContain('칭찬 채널에 시작 안내, 2시간 뒤 참여 수, 마감 때 이번 주 요약을 올려요.');
        expect(html).toContain('월요일 오전 9시에 지난주 받은 칭찬을 DM으로 보내기');
        expect(html).toContain('받은 칭찬이 있는 사람에게만 가요. 구성원은 설정 &gt; 칭찬에서 끌 수 있어요.');
        for (const [id, label] of [['rr-settings-thanks-weekday', '요일'], ['rr-settings-thanks-start', '시작'], ['rr-settings-thanks-end', '마감']]) {
            expect(html).toContain(`<label for="${id}"`);
            expect(html).toContain(`>${label}</label>`);
            expect(html).toMatch(new RegExp(`<select[^>]*id="${id}"`));
        }
        expect(html).toMatch(/<option value="5" selected="">금요일<\/option>/);
        expect(html).toMatch(/<option value="900" selected="">15:00<\/option>/);
        expect(html).toMatch(/<option value="1080" selected="">18:00<\/option>/);
        expect(html.indexOf('주간 감사 타임')).toBeLessThan(html.indexOf('type="submit"'));
        expect(html.indexOf('표준 시간대')).toBeLessThan(html.indexOf('주간 감사 타임'));
    });

    test('offers every half hour, plus a saved time between them', () => {
        const html = form({weekly: weekly({value: {...value, thanks_time: {...value.thanks_time, start_minute: 905}}})});
        const start = html.match(/<select[^>]*id="rr-settings-thanks-start"[^>]*>(.*?)<\/select>/)?.[1] ?? '';
        expect(start.match(/<option/g)).toHaveLength(49);
        expect(start).toMatch(/<option value="0">00:00<\/option>/);
        expect(start).toMatch(/<option value="1410">23:30<\/option>/);
        expect(start).toMatch(/<option value="900">15:00<\/option><option value="905" selected="">15:05<\/option><option value="930">15:30<\/option>/);
    });

    test('keeps the day and times visible but off while the thanks time is off', () => {
        const html = form({weekly: weekly({value: {...value, thanks_time: {...value.thanks_time, enabled: false}}})});
        for (const id of ['rr-settings-thanks-weekday', 'rr-settings-thanks-start', 'rr-settings-thanks-end']) {
            expect(html).toMatch(new RegExp(`<select[^>]*id="${id}"[^>]*disabled=""|<select[^>]*disabled=""[^>]*id="${id}"`));
        }
    });

    test('says a recognition channel is needed', () => {
        expect(form({weekly: weekly({noChannel: true})})).toContain('칭찬 채널을 정해야 감사 타임이 올라가요.');
        expect(form({weekly: weekly()})).not.toContain('칭찬 채널을 정해야');
    });

    test('shows a time error under the times and marks the end time', () => {
        const html = form({dirty: true, weekly: weekly(), fieldErrors: {thanks: '마감 시각은 시작 시각보다 늦어야 해요.'}});
        expect(html).toMatch(/id="rr-settings-thanks-error"[^>]*>.*마감 시각은 시작 시각보다 늦어야 해요\./);
        expect(html).toMatch(/<select[^>]*id="rr-settings-thanks-end"[^>]*aria-invalid="true"|<select[^>]*aria-invalid="true"[^>]*id="rr-settings-thanks-end"/);
        expect(html).toContain('aria-describedby="rr-settings-thanks-error"');
    });

    test('a member reads both settings', () => {
        let html = form({canManage: false, weekly: weekly()});
        expect(html).toContain('주간 감사 타임');
        expect(html).toContain('매주 금요일 15:00~18:00');
        expect(html).toContain('개인 주간 요약');
        expect(html).toContain('켜짐');
        expect(html).not.toContain('<select');

        html = form({canManage: false, weekly: weekly({value: {thanks_time: {...value.thanks_time, enabled: false}, weekly_summary: {enabled: false}}})});
        expect(html).not.toContain('매주 금요일');
        expect(html.match(/꺼짐/g)).toHaveLength(2);
    });

    test('shows nothing without the weekly prop, as with an older server', () => {
        const html = form();
        expect(html).not.toContain('주간 감사 타임');
        expect(html).not.toContain('개인 주간 요약');
    });

    test('renders in English', () => {
        const html = form({weekly: weekly()}, 'en');
        expect(html).toContain('Weekly thanks time');
        expect(html).toContain('Personal weekly summary');
        expect(html).toMatch(/<option value="5" selected="">Friday<\/option>/);
        expect(form({canManage: false, weekly: weekly()}, 'en')).toContain('Every Friday, 15:00–18:00');
    });
});

describe('settings tab: weekly thanks time and summary', () => {
    const settings = {
        team_id: 'team1',
        recognition_channel: null,
        timezone: 'Asia/Seoul',
        updated_by: '',
        updated_at: 0,
        can_manage: true,
        leader_duty_ids: [],
        org: {available: false, duties: []},
        thanks_time: {enabled: true, weekday: 5, start_minute: 900, end_minute: 1080},
        weekly_summary: {enabled: true},
    };

    function mountTab(saveTeamRecognitionSettings: jest.Mock, given: Partial<typeof settings> | Record<string, unknown> = settings) {
        const client = {saveTeamRecognitionSettings} as unknown as React.ComponentProps<typeof SettingsTab>['client'];
        const ui = mountUI(
            <SettingsTab
                client={client}
                settings={given as React.ComponentProps<typeof SettingsTab>['settings']}
                orgEnabled={false}
                onSaved={jest.fn()}
            />,
        );
        const select = (id: string) => ui.container.querySelector<HTMLSelectElement>(`#${id}`)!;
        const choose = (id: string, v: string) => act(() => {
            select(id).value = v;
            select(id).dispatchEvent(new Event('change', {bubbles: true}));
        });
        const submit = () => act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        return {...ui, select, choose, submit};
    }

    test('saves the changed day, times and summary switch', async () => {
        const save = jest.fn().mockResolvedValue(settings);
        const ui = mountTab(save);
        ui.choose('rr-settings-thanks-weekday', '4');
        ui.choose('rr-settings-thanks-start', '960');
        ui.choose('rr-settings-thanks-end', '1050');
        act(() => ui.container.querySelector<HTMLInputElement>('#rr-settings-summary-enabled')?.click());
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {
            recognition_channel_id: null,
            timezone: 'Asia/Seoul',
            thanks_time: {enabled: true, weekday: 4, start_minute: 960, end_minute: 1050},
            weekly_summary: {enabled: false},
        });
        ui.unmount();
    });

    test('turning the thanks time off disables the times and saves', async () => {
        const save = jest.fn().mockResolvedValue(settings);
        const ui = mountTab(save);
        act(() => ui.container.querySelector<HTMLInputElement>('#rr-settings-thanks-enabled')?.click());
        expect(ui.select('rr-settings-thanks-start').disabled).toBe(true);
        await ui.submit();
        expect(save.mock.calls[0][1].thanks_time).toEqual({enabled: false, weekday: 5, start_minute: 900, end_minute: 1080});
        ui.unmount();
    });

    test('turning the thanks time off after picking times out of order still saves, with the saved times', async () => {
        const save = jest.fn().mockResolvedValue(settings);
        const ui = mountTab(save);
        ui.choose('rr-settings-thanks-end', '900');
        act(() => ui.container.querySelector<HTMLInputElement>('#rr-settings-thanks-enabled')?.click());
        await ui.submit();
        expect(ui.container.querySelector('#rr-settings-thanks-error')).toBeNull();
        expect(save.mock.calls[0][1].thanks_time).toEqual({enabled: false, weekday: 5, start_minute: 900, end_minute: 1080});
        ui.unmount();
    });

    test('stops a save whose end is not after the start, and focuses the end time', async () => {
        const frame = jest.spyOn(window, 'requestAnimationFrame').mockImplementation((cb) => {
            cb(0);
            return 0;
        });
        const save = jest.fn();
        const ui = mountTab(save);
        ui.choose('rr-settings-thanks-end', '900');
        await ui.submit();
        expect(save).not.toHaveBeenCalled();
        expect(ui.container.querySelector('#rr-settings-thanks-error')?.textContent).toContain('마감 시각은 시작 시각보다 늦어야 해요.');
        expect(document.activeElement).toBe(ui.select('rr-settings-thanks-end'));
        frame.mockRestore();
        ui.unmount();
    });

    test('shows the server message for the thanks time under the times', async () => {
        const frame = jest.spyOn(window, 'requestAnimationFrame').mockImplementation((cb) => {
            cb(0);
            return 0;
        });
        const save = jest.fn().mockRejectedValue(new RecognitionApiError({id: 'rr.settings.thanks_time_invalid', message: '감사 타임의 요일이나 시각이 올바르지 않아요.', status_code: 400, field: 'thanks_time'}));
        const ui = mountTab(save);
        ui.choose('rr-settings-thanks-weekday', '1');
        await ui.submit();
        expect(ui.container.querySelector('#rr-settings-thanks-error')?.textContent).toContain('감사 타임의 요일이나 시각이 올바르지 않아요.');
        expect(document.activeElement).toBe(ui.select('rr-settings-thanks-end'));
        frame.mockRestore();
        ui.unmount();
    });

    test('an older server without the fields shows neither and saves without them', async () => {
        const older: Record<string, unknown> = {...settings};
        delete older.thanks_time;
        delete older.weekly_summary;
        const save = jest.fn().mockResolvedValue(older);
        const ui = mountTab(save, older);
        expect(ui.container.textContent).not.toContain('주간 감사 타임');
        expect(ui.container.querySelector('#rr-settings-thanks-start')).toBeNull();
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

describe('settings form: leader nudge', () => {
    const value = {
        thanks_time: {enabled: true, weekday: 5, start_minute: 900, end_minute: 1080},
        weekly_summary: {enabled: true},
    };
    const weekly = {value, onChange: jest.fn(), noChannel: false};
    const nudge = (more: Partial<NonNullable<FormProps['nudge']>> = {}) => ({enabled: true, onChange: jest.fn(), noLeaders: false, ...more});

    test('an admin gets a fieldset with a labelled checkbox after the weekly summary', () => {
        const html = form({weekly, nudge: nudge()});
        expect(html).toMatch(/<fieldset class="RecognitionAdmin__field"[^>]*><legend class="RecognitionAdmin__label">리더 독려<\/legend>/);
        expect(html).toContain('격주 월요일 오전 10시에 리더에게 칭찬을 받지 못한 팀원 알려 주기');
        expect(html).toContain('리더 직책을 가진 사람에게만 가요. 리더는 설정 &gt; 칭찬에서 끌 수 있어요.');
        expect(html).toMatch(/<input id="rr-settings-nudge-enabled" type="checkbox"[^>]*aria-describedby="rr-settings-nudge-help"[^>]*checked=""/);
        expect(html.indexOf('개인 주간 요약')).toBeLessThan(html.indexOf('리더 독려'));
        expect(html.indexOf('리더 독려')).toBeLessThan(html.indexOf('type="submit"'));
    });

    test('says a leader role is needed, without blocking the save', () => {
        const html = form({dirty: true, nudge: nudge({noLeaders: true})});
        expect(html).toContain('리더 직책을 정해야 리더 독려가 가요.');
        expect(saveButton(html)).not.toContain('disabled');
        expect(form({nudge: nudge()})).not.toContain('리더 직책을 정해야');
    });

    test('a member reads whether it is on', () => {
        let html = form({canManage: false, nudge: nudge()});
        expect(html).toContain('리더 독려');
        expect(html).toContain('켜짐');
        expect(html).not.toContain('type="checkbox"');
        html = form({canManage: false, nudge: nudge({enabled: false})});
        expect(html).toContain('꺼짐');
    });

    test('shows nothing without the nudge prop, as with an older server', () => {
        expect(form({weekly})).not.toContain('리더 독려');
    });

    test('renders in English', () => {
        const html = form({nudge: nudge({noLeaders: true})}, 'en');
        expect(html).toContain('Leader nudge');
        expect(html).toContain('Choose a leader role for the leader nudge to be sent.');
    });
});

describe('settings tab: leader nudge', () => {
    const settings = {
        team_id: 'team1',
        recognition_channel: null,
        timezone: 'Asia/Seoul',
        updated_by: '',
        updated_at: 0,
        can_manage: true,
        leader_duty_ids: ['lead'],
        org: {available: true, duties: [{id: 'lead', name: '팀장'}]},
        leader_nudge: {enabled: true},
    };

    function mountTab(saveTeamRecognitionSettings: jest.Mock, given: Record<string, unknown> = settings, orgEnabled = true) {
        const client = {saveTeamRecognitionSettings} as unknown as React.ComponentProps<typeof SettingsTab>['client'];
        const ui = mountUI(
            <SettingsTab
                client={client}
                settings={given as React.ComponentProps<typeof SettingsTab>['settings']}
                orgEnabled={orgEnabled}
                onSaved={jest.fn()}
            />,
        );
        const submit = () => act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        const nudgeBox = () => ui.container.querySelector<HTMLInputElement>('#rr-settings-nudge-enabled');
        return {...ui, submit, nudgeBox};
    }

    test('turning it off makes the form dirty and saves it (SC-005)', async () => {
        const save = jest.fn().mockResolvedValue({...settings, leader_nudge: {enabled: false}});
        const ui = mountTab(save);
        expect(ui.nudgeBox()?.checked).toBe(true);
        act(() => ui.nudgeBox()?.click());
        expect(ui.container.querySelector<HTMLButtonElement>('button[type="submit"]')?.disabled).toBe(false);
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', expect.objectContaining({leader_nudge: {enabled: false}}));
        expect(ui.nudgeBox()?.checked).toBe(false);
        ui.unmount();
    });

    test('says a leader role is needed when none is chosen in the form', () => {
        const ui = mountTab(jest.fn());
        expect(ui.container.textContent).not.toContain('리더 직책을 정해야 리더 독려가 가요.');
        act(() => ui.container.querySelector<HTMLInputElement>('input[type="checkbox"][value="lead"]')?.click());
        expect(ui.container.textContent).toContain('리더 직책을 정해야 리더 독려가 가요.');
        ui.unmount();
    });

    test('says a leader role is needed without org data or with org management off', () => {
        let ui = mountTab(jest.fn(), {...settings, org: {available: false, duties: []}});
        expect(ui.container.textContent).toContain('리더 직책을 정해야 리더 독려가 가요.');
        ui.unmount();
        ui = mountTab(jest.fn(), settings, false);
        expect(ui.container.textContent).toContain('리더 직책을 정해야 리더 독려가 가요.');
        ui.unmount();
    });

    test('an older server without the field shows nothing and saves without it', async () => {
        const older: Record<string, unknown> = {...settings};
        delete older.leader_nudge;
        const save = jest.fn().mockResolvedValue(older);
        const ui = mountTab(save, older);
        expect(ui.nudgeBox()).toBeNull();
        expect(ui.container.textContent).not.toContain('리더 독려');
        act(() => ui.container.querySelector<HTMLInputElement>('input[type="checkbox"][value="lead"]')?.click());
        await ui.submit();
        expect(save.mock.calls[0][1]).not.toHaveProperty('leader_nudge');
        ui.unmount();
    });
});

describe('settings tab: HR managers', () => {
    const settings = {
        team_id: 'team1',
        recognition_channel: null,
        timezone: 'Asia/Seoul',
        updated_by: '',
        updated_at: 0,
        can_manage: true,
        leader_duty_ids: [],
        org: {available: false, duties: []},
        celebration_managers: [{user_id: 'u1', active: true}, {user_id: 'u2', active: false}],
        can_manage_celebrations: true,
    };
    const profiles = [
        {id: 'u1', username: 'minji', first_name: '민지', last_name: '김', nickname: '', roles: 'system_user'},
        {id: 'u2', username: 'junho', first_name: '', last_name: '', nickname: '', roles: 'system_user'},
    ];

    beforeAll(() => {
        Element.prototype.scrollIntoView = jest.fn();
    });

    beforeEach(() => {
        mockGetProfilesByIds.mockReset().mockResolvedValue(profiles);
        mockAutocompleteUsers.mockReset().mockResolvedValue({users: [
            profiles[0],
            {id: 'u3', username: 'sora', first_name: '', last_name: '', nickname: '소라', roles: 'system_user'},
            {id: 'g1', username: 'guest', first_name: '', last_name: '', nickname: '', roles: 'system_guest'},
            {id: 'b1', username: 'helper', first_name: '', last_name: '', nickname: '', roles: 'system_user', is_bot: true},
        ]});
    });

    async function mountTab(save: jest.Mock, given: Record<string, unknown> = settings) {
        const client = {saveTeamRecognitionSettings: save} as unknown as React.ComponentProps<typeof SettingsTab>['client'];
        let ui!: ReturnType<typeof mountUI>;
        await act(async () => {
            ui = mountUI(
                <SettingsTab
                    client={client}
                    settings={given as React.ComponentProps<typeof SettingsTab>['settings']}
                    orgEnabled={false}
                    onSaved={jest.fn()}
                />,
            );
        });
        const submit = () => act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        return {...ui, submit};
    }

    test('names the saved managers and marks who left', async () => {
        const ui = await mountTab(jest.fn());
        expect(mockGetProfilesByIds).toHaveBeenCalledWith(['u1', 'u2']);
        const text = ui.container.textContent;
        expect(text).toContain('민지 김 (@minji)');
        expect(text).toContain('junho (@junho)');
        expect(text).toContain('팀을 떠났어요');
        ui.unmount();
    });

    test('adds a person found in the team, leaving out the chosen, guests and bots, and saves the list', async () => {
        const save = jest.fn().mockResolvedValue({...settings, celebration_managers: [{user_id: 'u1', active: true}, {user_id: 'u2', active: false}, {user_id: 'u3', active: true}]});
        const ui = await mountTab(save);
        const input = ui.container.querySelector<HTMLInputElement>('#rr-settings-managers')!;
        await act(async () => {
            input.focus();
            input.click();
        });
        expect(mockAutocompleteUsers).toHaveBeenCalledWith('', 'team1', '');
        const options = () => Array.from(ui.container.querySelectorAll<HTMLElement>('#rr-settings-managers-listbox [role="option"]'));
        expect(options().map((o) => o.textContent)).toEqual(['소라@sora']);
        await act(async () => options()[0].click());
        expect(ui.container.textContent).toContain('소라 (@sora)');
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', celebration_manager_ids: ['u1', 'u2', 'u3']});
        ui.unmount();
    });

    test('removes a person and saves without them', async () => {
        const save = jest.fn().mockResolvedValue({...settings, celebration_managers: [{user_id: 'u1', active: true}]});
        const ui = await mountTab(save);
        await act(async () => ui.container.querySelector<HTMLButtonElement>('button[aria-label="junho 제거"]')!.click());
        expect(ui.container.textContent).not.toContain('junho (@junho)');
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', celebration_manager_ids: ['u1']});
        ui.unmount();
    });

    test('moves the focus to the next person, then to the search, as people are removed', async () => {
        const ui = await mountTab(jest.fn());
        const remove = (label: string) => ui.container.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
        await act(async () => {
            remove('민지 김 제거').focus();
            remove('민지 김 제거').click();
        });
        expect(document.activeElement).toBe(remove('junho 제거'));
        await act(async () => remove('junho 제거').click());
        expect(document.activeElement?.id).toBe('rr-settings-managers');
        ui.unmount();
    });

    test('shows a refused list under the field', async () => {
        const save = jest.fn().mockRejectedValue(new RecognitionApiError({id: 'rr.request.invalid', message: '요청이 올바르지 않아요.', status_code: 400, field: 'celebration_manager_ids'}));
        const ui = await mountTab(save);
        await act(async () => ui.container.querySelector<HTMLButtonElement>('button[aria-label="junho 제거"]')!.click());
        await ui.submit();
        expect(ui.container.querySelector('.RecognitionAdmin__fieldError')?.textContent).toContain('요청이 올바르지 않아요.');
        ui.unmount();
    });

    test('a member reads the names only', async () => {
        const ui = await mountTab(jest.fn(), {...settings, can_manage: false, can_manage_celebrations: false});
        expect(ui.container.querySelector('#rr-settings-managers')).toBeNull();
        expect(ui.container.textContent).toContain('민지 김, junho');
        ui.unmount();
    });

    test('saves another setting without sending the unchanged list, which keeps a manager who left', async () => {
        const given = {...settings, leader_nudge: {enabled: true}};
        const save = jest.fn().mockResolvedValue({...given, leader_nudge: {enabled: false}});
        const ui = await mountTab(save, given);
        await act(async () => ui.container.querySelector<HTMLInputElement>(`#${weeklyIds.nudgeEnabled}`)!.click());
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', leader_nudge: {enabled: false}});
        expect(ui.container.textContent).toContain('팀을 떠났어요');
        ui.unmount();
    });

    test('an older server without the field shows nothing and saves without it', async () => {
        const old: Record<string, unknown> = {...settings};
        delete old.celebration_managers;
        delete old.can_manage_celebrations;
        const given = {...old, leader_nudge: {enabled: true}};
        const save = jest.fn().mockResolvedValue(given);
        const ui = await mountTab(save, given);
        expect(ui.container.textContent).not.toContain('인사 담당자');
        expect(mockGetProfilesByIds).not.toHaveBeenCalled();
        await act(async () => ui.container.querySelector<HTMLInputElement>(`#${weeklyIds.nudgeEnabled}`)!.click());
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', leader_nudge: {enabled: false}});
        ui.unmount();
    });
});

describe('settings form: celebrations', () => {
    const celebrations = (more: Partial<NonNullable<FormProps['celebrations']>> = {}) => ({
        value: {enabled: true, anniversary_years: 'default' as const},
        onChange: jest.fn(),
        ...more,
    });
    const nudge = {enabled: true, onChange: jest.fn(), noLeaders: false};
    const managers = {chosen: [], options: [], onQuery: jest.fn(), onAdd: jest.fn(), onRemove: jest.fn()};

    test('an admin gets a fieldset with a checkbox, help and two year choices between the nudge and the managers', () => {
        const html = form({nudge, celebrations: celebrations(), managers});
        expect(html).toMatch(/<fieldset class="RecognitionAdmin__field"[^>]*><legend class="RecognitionAdmin__label">생일·입사기념일 축하<\/legend>/);
        expect(html).toContain('그날 오전 9시에 칭찬 채널에 축하 카드 올리기');
        expect(html).toContain('주말이면 금요일에 미리 올려요. 생일은 본인이 설정에서 켠 사람만 축하해요.');
        expect(html).toMatch(/<input id="rr-settings-celebrations-enabled" type="checkbox"[^>]*aria-describedby="rr-settings-celebrations-help"[^>]*checked=""/);
        expect(html).toMatch(/<fieldset class="RecognitionAdmin__field"><legend class="RecognitionAdmin__timeLabel">축하할 입사 연차<\/legend>/);
        expect(html).toMatch(/<label class="RecognitionAdmin__check"><input id="rr-settings-celebrations-years-default" type="radio" name="rr-settings-celebrations-years" checked="" value="default"\/>1·3·5·10주년, 그 뒤 5년마다<\/label>/);
        expect(html).toMatch(/<input id="rr-settings-celebrations-years-every" type="radio" name="rr-settings-celebrations-years" value="every"\/>매년/);
        expect(html.indexOf('리더 독려')).toBeLessThan(html.indexOf('생일·입사기념일 축하'));
        expect(html.indexOf('생일·입사기념일 축하')).toBeLessThan(html.indexOf('인사 담당자'));
    });

    test('marks the chosen choices', () => {
        const html = form({celebrations: celebrations({value: {enabled: false, anniversary_years: 'every'}})});
        expect(html).toMatch(/<input id="rr-settings-celebrations-enabled" type="checkbox"(?![^>]*checked)[^>]*>/);
        expect(html).toMatch(/<input id="rr-settings-celebrations-years-every" type="radio" name="rr-settings-celebrations-years" checked="" value="every"\/>/);
        expect(html).toMatch(/<input id="rr-settings-celebrations-years-default" type="radio" name="rr-settings-celebrations-years" value="default"\/>/);
    });

    test('a member reads whether it is on and which years', () => {
        let html = form({canManage: false, celebrations: celebrations()});
        expect(html).toContain('생일·입사기념일 축하');
        expect(html).toContain('켜짐 (1·3·5·10주년, 그 뒤 5년마다)');
        expect(html).not.toContain('type="checkbox"');
        expect(html).not.toContain('type="radio"');
        html = form({canManage: false, celebrations: celebrations({value: {enabled: true, anniversary_years: 'every'}})});
        expect(html).toContain('켜짐 (매년)');
        html = form({canManage: false, celebrations: celebrations({value: {enabled: false, anniversary_years: 'every'}})});
        expect(html).toMatch(/<p class="RecognitionAdmin__value">꺼짐<\/p>/);
    });

    test('shows nothing without the prop, as with an older server', () => {
        expect(form({nudge})).not.toContain('생일·입사기념일 축하');
        expect(form({canManage: false, nudge})).not.toContain('생일·입사기념일 축하');
    });

    test('renders in English', () => {
        let html = form({celebrations: celebrations()}, 'en');
        expect(html).toContain('Birthday and work anniversary celebrations');
        expect(html).toContain('Post a celebration card in the recognition channel at 9:00 on the day');
        expect(html).toContain('Every year');
        html = form({canManage: false, celebrations: celebrations({value: {enabled: true, anniversary_years: 'every'}})}, 'en');
        expect(html).toContain('On (every year)');
    });
});

describe('settings tab: celebrations', () => {
    const settings = {
        team_id: 'team1',
        recognition_channel: null,
        timezone: 'Asia/Seoul',
        updated_by: '',
        updated_at: 0,
        can_manage: true,
        leader_duty_ids: [],
        org: {available: false, duties: []},
        celebrations: {enabled: true, anniversary_years: 'default'},
    };

    function mountTab(save: jest.Mock, given: Record<string, unknown> = settings) {
        const client = {saveTeamRecognitionSettings: save} as unknown as React.ComponentProps<typeof SettingsTab>['client'];
        const ui = mountUI(
            <SettingsTab
                client={client}
                settings={given as React.ComponentProps<typeof SettingsTab>['settings']}
                orgEnabled={false}
                onSaved={jest.fn()}
            />,
        );
        const submit = () => act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        const box = () => ui.container.querySelector<HTMLInputElement>('#rr-settings-celebrations-enabled');
        const every = () => ui.container.querySelector<HTMLInputElement>('#rr-settings-celebrations-years-every');
        const blocked = () => ui.container.querySelector('button[type="submit"]')?.getAttribute('aria-disabled') === 'true';
        return {...ui, submit, box, every, blocked};
    }

    test('turning it off and choosing every year makes the form dirty and saves both', async () => {
        const saved = {enabled: false, anniversary_years: 'every'};
        const save = jest.fn().mockResolvedValue({...settings, celebrations: saved});
        const ui = mountTab(save);
        expect(ui.box()?.checked).toBe(true);
        expect(ui.blocked()).toBe(true);
        act(() => ui.box()?.click());
        expect(ui.blocked()).toBe(false);
        act(() => ui.every()?.click());
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', celebrations: saved});
        expect(ui.box()?.checked).toBe(false);
        expect(ui.every()?.checked).toBe(true);
        ui.unmount();
    });

    test('choosing the years alone makes the form dirty, and choosing back makes it clean', () => {
        const ui = mountTab(jest.fn());
        act(() => ui.every()?.click());
        expect(ui.blocked()).toBe(false);
        act(() => ui.container.querySelector<HTMLInputElement>('#rr-settings-celebrations-years-default')?.click());
        expect(ui.blocked()).toBe(true);
        ui.unmount();
    });

    test('an older server without the field shows nothing and saves without it', async () => {
        const older: Record<string, unknown> = {...settings, leader_nudge: {enabled: true}};
        delete older.celebrations;
        const save = jest.fn().mockResolvedValue(older);
        const ui = mountTab(save, older);
        expect(ui.box()).toBeNull();
        expect(ui.container.textContent).not.toContain('생일·입사기념일 축하');
        act(() => ui.container.querySelector<HTMLInputElement>(`#${weeklyIds.nudgeEnabled}`)?.click());
        await ui.submit();
        expect(save.mock.calls[0][1]).not.toHaveProperty('celebrations');
        ui.unmount();
    });

    test('a member reads the setting without controls', () => {
        const ui = mountTab(jest.fn(), {...settings, can_manage: false});
        expect(ui.box()).toBeNull();
        expect(ui.container.textContent).toContain('켜짐 (1·3·5·10주년, 그 뒤 5년마다)');
        ui.unmount();
    });
});

// specs/018-reward-redemption/contracts/ui.md §5.
describe('settings tab: reward managers', () => {
    const settings = {
        team_id: 'team1',
        recognition_channel: null,
        timezone: 'Asia/Seoul',
        updated_by: '',
        updated_at: 0,
        can_manage: true,
        leader_duty_ids: [],
        org: {available: false, duties: []},
        points: {enabled: true, monthly_allowance: 100, per_recipient_max: 30, krw_value: null, show_on_card: true},
        can_manage_rewards: true,
        reward_managers: [
            {id: 'r1', username: 'minji', display_name: '민지 김', active: true},
            {id: 'r2', username: 'junho', display_name: 'junho', active: false},
        ],
    };

    beforeAll(() => {
        Element.prototype.scrollIntoView = jest.fn();
    });

    beforeEach(() => {
        mockGetProfilesByIds.mockReset().mockResolvedValue([]);
        mockAutocompleteUsers.mockReset().mockResolvedValue({users: [
            {id: 'r1', username: 'minji', first_name: '민지', last_name: '김', nickname: '', roles: 'system_user'},
            {id: 'u3', username: 'sora', first_name: '', last_name: '', nickname: '소라', roles: 'system_user'},
            {id: 'g1', username: 'guest', first_name: '', last_name: '', nickname: '', roles: 'system_guest'},
            {id: 'b1', username: 'helper', first_name: '', last_name: '', nickname: '', roles: 'system_user', is_bot: true},
        ]});
    });

    async function mountTab(save: jest.Mock, given: Record<string, unknown> = settings) {
        const client = {saveTeamRecognitionSettings: save} as unknown as React.ComponentProps<typeof SettingsTab>['client'];
        let ui!: ReturnType<typeof mountUI>;
        await act(async () => {
            ui = mountUI(
                <SettingsTab
                    client={client}
                    settings={given as React.ComponentProps<typeof SettingsTab>['settings']}
                    orgEnabled={false}
                    onSaved={jest.fn()}
                />,
            );
        });
        const submit = () => act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        return {...ui, submit};
    }
    const removeButton = (ui: {container: HTMLElement}, name: string) => ui.container.querySelector<HTMLButtonElement>(`button[aria-label="${name} 제거"]`)!;

    test('names the saved managers below the points group, with the help, and marks who left', async () => {
        const ui = await mountTab(jest.fn());
        const text = ui.container.textContent ?? '';
        expect(text).toContain('리워드 담당자');
        expect(text.indexOf('감사 포인트 사용')).toBeLessThan(text.indexOf('리워드 담당자'));
        expect(text).toContain('리워드를 관리하고 교환 신청을 처리해요. 팀 관리자는 따로 고르지 않아도 처리할 수 있어요.');
        expect(text).toContain('민지 김 (@minji)');
        expect(text).toContain('junho (@junho)');
        expect(text).toContain('팀을 떠났어요');
        expect(mockGetProfilesByIds).not.toHaveBeenCalled();
        ui.unmount();
    });

    test('adds a person found in the team, leaving out the chosen, guests and bots, and saves the list', async () => {
        const save = jest.fn().mockResolvedValue({...settings,
            reward_managers: [
                ...settings.reward_managers,
                {id: 'u3', username: 'sora', display_name: '소라', active: true},
            ]});
        const ui = await mountTab(save);
        const input = ui.container.querySelector<HTMLInputElement>('#rr-settings-reward-managers')!;
        await act(async () => {
            input.focus();
            input.click();
        });
        expect(mockAutocompleteUsers).toHaveBeenCalledWith('', 'team1', '');
        const options = () => Array.from(ui.container.querySelectorAll<HTMLElement>('#rr-settings-reward-managers-listbox [role="option"]'));
        expect(options().map((o) => o.textContent)).toEqual(['소라@sora']);
        await act(async () => options()[0].click());
        expect(ui.container.textContent).toContain('소라 (@sora)');
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', reward_managers: ['r1', 'r2', 'u3']});
        ui.unmount();
    });

    test('removes a person, moves the focus on, and saves without them', async () => {
        const save = jest.fn().mockResolvedValue({...settings, reward_managers: [settings.reward_managers[1]]});
        const ui = await mountTab(save);
        await act(async () => {
            removeButton(ui, '민지 김').focus();
            removeButton(ui, '민지 김').click();
        });
        expect(document.activeElement).toBe(removeButton(ui, 'junho'));
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', reward_managers: ['r2']});
        expect(ui.container.textContent).not.toContain('민지 김 (@minji)');
        ui.unmount();
    });

    test('shows a refused list under the field and moves the focus to its search', async () => {
        const save = jest.fn().mockRejectedValue(new RecognitionApiError({id: 'rr.settings.reward_managers_invalid', message: '리워드 담당자는 이 팀의 활성 구성원으로 20명까지 고를 수 있어요.', status_code: 400, field: 'reward_managers'}));
        const ui = await mountTab(save);
        await act(async () => removeButton(ui, 'junho').click());
        await ui.submit();
        await act(async () => {
            await new Promise((resolve) => window.requestAnimationFrame(resolve));
        });
        const error = ui.container.querySelector('#rr-settings-reward-managers-error');
        expect(error?.textContent).toContain('20명까지');
        expect(ui.container.querySelector('#rr-settings-reward-managers')?.getAttribute('aria-describedby')).toContain('rr-settings-reward-managers-error');
        expect(document.activeElement?.id).toBe('rr-settings-reward-managers');
        ui.unmount();
    });

    test('saves another setting without sending the unchanged list, which keeps a manager who left', async () => {
        const given = {...settings, leader_nudge: {enabled: true}};
        const save = jest.fn().mockResolvedValue({...given, leader_nudge: {enabled: false}});
        const ui = await mountTab(save, given);
        await act(async () => ui.container.querySelector<HTMLInputElement>(`#${weeklyIds.nudgeEnabled}`)!.click());
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', leader_nudge: {enabled: false}});
        expect(ui.container.textContent).toContain('팀을 떠났어요');
        ui.unmount();
    });

    test('a member, a named manager and an older server see no field', async () => {
        const member: Record<string, unknown> = {...settings, can_manage: false, can_manage_rewards: false};
        delete member.reward_managers;
        const manager = {...member, can_manage_rewards: true};
        const old: Record<string, unknown> = {...settings};
        delete old.reward_managers;
        delete old.can_manage_rewards;
        for (const given of [member, manager, old]) {
            // eslint-disable-next-line no-await-in-loop
            const ui = await mountTab(jest.fn(), given);
            expect(ui.container.textContent).not.toContain('리워드 담당자');
            expect(ui.container.querySelector('#rr-settings-reward-managers')).toBeNull();
            ui.unmount();
        }
    });
});

// specs/020-krw-settlement/contracts/ui.md §2: the same field below the reward managers.
describe('settings tab: settlement managers', () => {
    const settings = {
        team_id: 'team1',
        recognition_channel: null,
        timezone: 'Asia/Seoul',
        updated_by: '',
        updated_at: 0,
        can_manage: true,
        leader_duty_ids: [],
        org: {available: false, duties: []},
        points: {enabled: true, monthly_allowance: 100, per_recipient_max: 30, krw_value: null, show_on_card: true},
        can_view_settlement: true,
        settlement_managers: [
            {id: 'r1', username: 'minji', display_name: '민지 김', active: true},
            {id: 'r2', username: 'junho', display_name: 'junho', active: false},
        ],
    };

    beforeAll(() => {
        Element.prototype.scrollIntoView = jest.fn();
    });

    beforeEach(() => {
        mockGetProfilesByIds.mockReset().mockResolvedValue([]);
        mockAutocompleteUsers.mockReset().mockResolvedValue({users: [
            {id: 'r1', username: 'minji', first_name: '민지', last_name: '김', nickname: '', roles: 'system_user'},
            {id: 'u3', username: 'sora', first_name: '', last_name: '', nickname: '소라', roles: 'system_user'},
            {id: 'g1', username: 'guest', first_name: '', last_name: '', nickname: '', roles: 'system_guest'},
            {id: 'b1', username: 'helper', first_name: '', last_name: '', nickname: '', roles: 'system_user', is_bot: true},
        ]});
    });

    async function mountTab(save: jest.Mock, given: Record<string, unknown> = settings) {
        const client = {saveTeamRecognitionSettings: save} as unknown as React.ComponentProps<typeof SettingsTab>['client'];
        let ui!: ReturnType<typeof mountUI>;
        await act(async () => {
            ui = mountUI(
                <SettingsTab
                    client={client}
                    settings={given as React.ComponentProps<typeof SettingsTab>['settings']}
                    orgEnabled={false}
                    onSaved={jest.fn()}
                />,
            );
        });
        const submit = () => act(async () => {
            ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        return {...ui, submit};
    }
    const removeButton = (ui: {container: HTMLElement}, name: string) => ui.container.querySelector<HTMLButtonElement>(`button[aria-label="${name} 제거"]`)!;

    test('names the saved managers below the points group, with the help, and marks who left', async () => {
        const ui = await mountTab(jest.fn());
        const text = ui.container.textContent ?? '';
        expect(text).toContain('정산 담당자');
        expect(text.indexOf('감사 포인트 사용')).toBeLessThan(text.indexOf('정산 담당자'));
        expect(text).toContain('정산 탭에서 지급 내역을 보고 CSV를 내려받아요. CSV에는 받은 사람의 이메일이 들어 있어요. 팀 관리자는 따로 고르지 않아도 볼 수 있어요.');
        expect(text).toContain('민지 김 (@minji)');
        expect(text).toContain('junho (@junho)');
        expect(text).toContain('팀을 떠났어요');
        expect(mockGetProfilesByIds).not.toHaveBeenCalled();
        ui.unmount();
    });

    test('adds a person found in the team, leaving out the chosen, guests and bots, and saves the list', async () => {
        const save = jest.fn().mockResolvedValue({...settings,
            settlement_managers: [
                ...settings.settlement_managers,
                {id: 'u3', username: 'sora', display_name: '소라', active: true},
            ]});
        const ui = await mountTab(save);
        const input = ui.container.querySelector<HTMLInputElement>('#rr-settings-settlement-managers')!;
        await act(async () => {
            input.focus();
            input.click();
        });
        expect(mockAutocompleteUsers).toHaveBeenCalledWith('', 'team1', '');
        const options = () => Array.from(ui.container.querySelectorAll<HTMLElement>('#rr-settings-settlement-managers-listbox [role="option"]'));
        expect(options().map((o) => o.textContent)).toEqual(['소라@sora']);
        await act(async () => options()[0].click());
        expect(ui.container.textContent).toContain('소라 (@sora)');
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', settlement_managers: ['r1', 'r2', 'u3']});
        ui.unmount();
    });

    test('removes a person, moves the focus on, and saves without them', async () => {
        const save = jest.fn().mockResolvedValue({...settings, settlement_managers: [settings.settlement_managers[1]]});
        const ui = await mountTab(save);
        await act(async () => {
            removeButton(ui, '민지 김').focus();
            removeButton(ui, '민지 김').click();
        });
        expect(document.activeElement).toBe(removeButton(ui, 'junho'));
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', settlement_managers: ['r2']});
        expect(ui.container.textContent).not.toContain('민지 김 (@minji)');
        ui.unmount();
    });

    test('shows a refused list under the field and moves the focus to its search', async () => {
        const save = jest.fn().mockRejectedValue(new RecognitionApiError({id: 'rr.settings.settlement_managers_invalid', message: '정산 담당자는 이 팀의 활성 구성원 중에서 20명까지 고를 수 있어요.', status_code: 400, field: 'settlement_managers'}));
        const ui = await mountTab(save);
        await act(async () => removeButton(ui, 'junho').click());
        await ui.submit();
        await act(async () => {
            await new Promise((resolve) => window.requestAnimationFrame(resolve));
        });
        const error = ui.container.querySelector('#rr-settings-settlement-managers-error');
        expect(error?.textContent).toContain('20명까지');
        expect(ui.container.querySelector('#rr-settings-settlement-managers')?.getAttribute('aria-describedby')).toContain('rr-settings-settlement-managers-error');
        expect(document.activeElement?.id).toBe('rr-settings-settlement-managers');
        ui.unmount();
    });

    test('saves another setting without sending the unchanged list, which keeps a manager who left', async () => {
        const given = {...settings, leader_nudge: {enabled: true}};
        const save = jest.fn().mockResolvedValue({...given, leader_nudge: {enabled: false}});
        const ui = await mountTab(save, given);
        await act(async () => ui.container.querySelector<HTMLInputElement>(`#${weeklyIds.nudgeEnabled}`)!.click());
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', leader_nudge: {enabled: false}});
        expect(ui.container.textContent).toContain('팀을 떠났어요');
        ui.unmount();
    });

    test('a member, a named manager and an older server see no field', async () => {
        const member: Record<string, unknown> = {...settings, can_manage: false, can_view_settlement: false};
        delete member.settlement_managers;
        const manager = {...member, can_view_settlement: true};
        const old: Record<string, unknown> = {...settings};
        delete old.settlement_managers;
        delete old.can_view_settlement;
        for (const given of [member, manager, old]) {
            // eslint-disable-next-line no-await-in-loop
            const ui = await mountTab(jest.fn(), given);
            expect(ui.container.textContent).not.toContain('정산 담당자');
            expect(ui.container.querySelector('#rr-settings-settlement-managers')).toBeNull();
            ui.unmount();
        }
    });

    test('comes right after the reward managers, and each list is saved on its own', async () => {
        const given = {...settings, can_manage_rewards: true, reward_managers: [{id: 'w1', username: 'hajun', display_name: '하준', active: true}]};
        const save = jest.fn().mockResolvedValue(given);
        const ui = await mountTab(save, given);
        const text = ui.container.textContent ?? '';
        expect(text.indexOf('리워드 담당자')).toBeGreaterThan(-1);
        expect(text.indexOf('리워드 담당자')).toBeLessThan(text.indexOf('정산 담당자'));
        await act(async () => removeButton(ui, 'junho').click());
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', settlement_managers: ['r1']});
        ui.unmount();
    });

    test('stops at twenty people', async () => {
        const twenty = Array.from({length: 20}, (_, i) => ({id: `p${i}`, username: `p${i}`, display_name: `p${i}`, active: true}));
        const ui = await mountTab(jest.fn(), {...settings, settlement_managers: twenty});
        expect(ui.container.textContent).toContain('정산 담당자는 20명까지 고를 수 있어요.');
        ui.unmount();
    });
});
