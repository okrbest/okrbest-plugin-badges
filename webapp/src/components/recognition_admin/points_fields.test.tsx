import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import {pointsIds} from './points_fields';
import SettingsTab from './settings_tab';

import {mountUI} from '../recognition_card/test_mount';

jest.mock('mattermost-redux/client', () => ({Client4: {
    getUser: jest.fn(),
    autocompleteChannels: jest.fn(),
    getProfilesByIds: jest.fn(),
    autocompleteUsers: jest.fn(),
}}));

// Point settings in the settings tab (specs/017-points-foundation/contracts/ui.md §5).
const defaults = {enabled: false, monthly_allowance: 100, per_recipient_max: 30, krw_value: null, show_on_card: true};

const settings = {
    team_id: 'team1',
    recognition_channel: null,
    timezone: 'Asia/Seoul',
    updated_by: '',
    updated_at: 0,
    can_manage: true,
    leader_duty_ids: [],
    org: {available: false, duties: []},
    points: defaults,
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
    const field = (id: string) => ui.container.querySelector<HTMLInputElement>(`#${id}`);
    const type = (id: string, value: string) => act(() => {
        const input = field(id)!;
        Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(input, value);
        input.dispatchEvent(new Event('input', {bubbles: true}));
    });
    const submit = () => act(async () => {
        ui.container.querySelector('form')?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
    });
    const blocked = () => ui.container.querySelector('button[type="submit"]')?.getAttribute('aria-disabled') === 'true';
    const errorOf = (id: string) => {
        const input = field(id)!;
        if (input.getAttribute('aria-invalid') !== 'true') {
            return null;
        }
        const described = (input.getAttribute('aria-describedby') ?? '').split(' ');
        const error = described.map((d) => document.getElementById(d)).find((el) => el?.classList.contains('RecognitionAdmin__fieldError'));
        return error?.textContent ?? '';
    };
    return {...ui, field, type, submit, blocked, errorOf};
}

describe('settings tab: points', () => {
    test('shows the saved values, with the number fields open while points are off', () => {
        const ui = mountTab(jest.fn());
        expect(ui.container.textContent).toContain('포인트');
        expect(ui.field(pointsIds.enabled)?.checked).toBe(false);
        expect(ui.field(pointsIds.allowance)?.value).toBe('100');
        expect(ui.field(pointsIds.allowance)?.disabled).toBe(false);
        expect(ui.field(pointsIds.allowance)?.getAttribute('inputmode')).toBe('numeric');
        expect(ui.field(pointsIds.perRecipient)?.value).toBe('30');
        expect(ui.field(pointsIds.krw)?.value).toBe('');
        expect(ui.field(pointsIds.showOnCard)?.checked).toBe(true);
        expect(ui.container.textContent).toContain('매월 1일 0시(팀 시간대)에 다시 채워져요.');
        expect(ui.blocked()).toBe(true);
        ui.unmount();
    });

    test('changing a value saves all five fields, and changing it back leaves the form clean', async () => {
        const saved = {enabled: true, monthly_allowance: 200, per_recipient_max: 50, krw_value: 100, show_on_card: false};
        const save = jest.fn().mockResolvedValue({...settings, points: saved});
        const ui = mountTab(save);
        ui.type(pointsIds.allowance, '150');
        expect(ui.blocked()).toBe(false);
        ui.type(pointsIds.allowance, '100');
        expect(ui.blocked()).toBe(true);

        act(() => ui.field(pointsIds.enabled)?.click());
        act(() => ui.field(pointsIds.showOnCard)?.click());
        ui.type(pointsIds.allowance, '200');
        ui.type(pointsIds.perRecipient, '50');
        ui.type(pointsIds.krw, '100');
        await ui.submit();
        expect(save).toHaveBeenCalledWith('team1', {recognition_channel_id: null, timezone: 'Asia/Seoul', points: saved});
        expect(ui.field(pointsIds.allowance)?.value).toBe('200');
        expect(ui.field(pointsIds.krw)?.value).toBe('100');
        ui.unmount();
    });

    test('an empty won value is saved as none', async () => {
        const save = jest.fn().mockResolvedValue({...settings, points: {...defaults, krw_value: null}});
        const ui = mountTab(save, {...settings, points: {...defaults, krw_value: 50}});
        ui.type(pointsIds.krw, '');
        await ui.submit();
        expect(save.mock.calls[0][1].points).toEqual({...defaults, krw_value: null});
        ui.unmount();
    });

    test('points are left out of a save that does not change them', async () => {
        const save = jest.fn().mockResolvedValue({...settings, timezone: 'UTC'});
        const ui = mountTab(save, {...settings, thanks_time: undefined, leader_nudge: {enabled: true}});
        act(() => ui.container.querySelector<HTMLInputElement>('#rr-settings-nudge-enabled')?.click());
        await ui.submit();
        expect(save).toHaveBeenCalledTimes(1);
        expect(save.mock.calls[0][1]).not.toHaveProperty('points');
        ui.unmount();
    });

    test('numbers out of range are named under their field and nothing is saved', async () => {
        const save = jest.fn();
        const ui = mountTab(save);
        ui.type(pointsIds.allowance, '0');
        ui.type(pointsIds.krw, '1000001');
        await ui.submit();
        expect(save).not.toHaveBeenCalled();
        expect(ui.errorOf(pointsIds.allowance)).toBe('1에서 10,000 사이의 숫자를 입력하세요.');
        expect(ui.errorOf(pointsIds.krw)).toBe('비워 두거나 1에서 1,000,000 사이의 숫자를 입력하세요.');
        expect(ui.errorOf(pointsIds.perRecipient)).toBeNull();

        // Fixing them lets the save go.
        ui.type(pointsIds.allowance, '10000');
        ui.type(pointsIds.krw, '1000000');
        expect(ui.errorOf(pointsIds.allowance)).toBeNull();
        save.mockResolvedValue(settings);
        await ui.submit();
        expect(save.mock.calls[0][1].points).toEqual({...defaults, monthly_allowance: 10000, krw_value: 1000000});
        ui.unmount();
    });

    test('a per person maximum above the allowance is named under the maximum', async () => {
        const save = jest.fn();
        const ui = mountTab(save);
        ui.type(pointsIds.perRecipient, '101');
        await ui.submit();
        expect(save).not.toHaveBeenCalled();
        expect(ui.errorOf(pointsIds.perRecipient)).toBe('월 지급 한도 이하의 숫자를 입력하세요.');
        expect(ui.errorOf(pointsIds.allowance)).toBeNull();

        ui.type(pointsIds.perRecipient, 'abc');
        await ui.submit();
        expect(ui.errorOf(pointsIds.perRecipient)).toBe('1에서 10,000 사이의 숫자를 입력하세요.');
        ui.unmount();
    });

    test('a refusal of the point setting is shown at the group', async () => {
        const save = jest.fn().mockRejectedValue(new RecognitionApiError({id: 'rr.request.invalid', message: '요청이 올바르지 않아요.', status_code: 400, field: 'points'}));
        const ui = mountTab(save);
        ui.type(pointsIds.allowance, '150');
        await ui.submit();
        expect(ui.errorOf(pointsIds.allowance)).toBe('요청이 올바르지 않아요.');
        ui.unmount();
    });

    test('a member reads one line without controls', () => {
        let ui = mountTab(jest.fn(), {...settings, can_manage: false, points: {...defaults, enabled: true, monthly_allowance: 1000}});
        expect(ui.field(pointsIds.allowance)).toBeNull();
        expect(ui.container.textContent).toContain('감사 포인트');
        expect(ui.container.textContent).toContain('사용 중 · 월 1,000P · 1인당 30P');
        ui.unmount();

        ui = mountTab(jest.fn(), {...settings, can_manage: false});
        expect(ui.container.textContent).toContain('사용 안 함');
        ui.unmount();
    });

    test('an older server without the setting shows nothing and saves without it', async () => {
        const older: Record<string, unknown> = {...settings, leader_nudge: {enabled: true}};
        delete older.points;
        const save = jest.fn().mockResolvedValue(older);
        const ui = mountTab(save, older);
        expect(ui.field(pointsIds.enabled)).toBeNull();
        act(() => ui.container.querySelector<HTMLInputElement>('#rr-settings-nudge-enabled')?.click());
        await ui.submit();
        expect(save.mock.calls[0][1]).not.toHaveProperty('points');
        ui.unmount();
    });
});

describe('points fields: form details', () => {
    test('number fields have names and the maximum error says what to enter', async () => {
        const ui = mountTab(jest.fn());
        expect(ui.field(pointsIds.allowance)?.getAttribute('name')).toBe('points_monthly_allowance');
        expect(ui.field(pointsIds.perRecipient)?.getAttribute('name')).toBe('points_per_recipient_max');
        expect(ui.field(pointsIds.krw)?.getAttribute('name')).toBe('points_krw_value');
        ui.type(pointsIds.perRecipient, '101');
        await ui.submit();
        expect(ui.errorOf(pointsIds.perRecipient)).toBe('월 지급 한도 이하의 숫자를 입력하세요.');
        ui.unmount();
    });
});
