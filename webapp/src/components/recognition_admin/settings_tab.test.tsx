import React from 'react';

import {SettingsForm, filterChannels, matchTimezones, timezoneLabel, timezoneOptions} from './settings_tab';
import {render} from './test_utils';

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
