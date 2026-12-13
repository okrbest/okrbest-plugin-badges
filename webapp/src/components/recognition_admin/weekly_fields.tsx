import React from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import type {WeeklySettings} from 'types/recognition';

import Icon from './icons';

// The weekly thanks time and personal weekly summary settings
// (specs/014-weekly-thanks/contracts/ui.md "칭찬 관리 > 설정 탭"), and the leader nudge
// (specs/015-leader-nudge/contracts/ui.md).

export type WeeklyField = {
    value: WeeklySettings;
    onChange: (next: WeeklySettings) => void;

    // noChannel is true while no recognition channel is chosen: the thanks time is not posted.
    noChannel: boolean;
};

export const weeklyIds = {
    thanksEnabled: 'rr-settings-thanks-enabled',
    thanksHelp: 'rr-settings-thanks-help',
    weekday: 'rr-settings-thanks-weekday',
    start: 'rr-settings-thanks-start',
    end: 'rr-settings-thanks-end',
    thanksError: 'rr-settings-thanks-error',
    summaryEnabled: 'rr-settings-summary-enabled',
    summaryHelp: 'rr-settings-summary-help',
    nudgeEnabled: 'rr-settings-nudge-enabled',
    nudgeHelp: 'rr-settings-nudge-help',
};

export type NudgeField = {
    enabled: boolean;
    onChange: (enabled: boolean) => void;

    // noLeaders is true while no leader role is chosen or there is no org data: no one gets it.
    noLeaders: boolean;
};

const HALF_HOURS = Array.from({length: 48}, (_, i) => i * 30);

// Monday first, as the week of the thanks time runs from Monday.
const WEEKDAYS = [1, 2, 3, 4, 5, 6, 0];

// minuteLabel shows a minute of the day as 24-hour HH:MM.
export function minuteLabel(minute: number): string {
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${pad(Math.floor(minute / 60))}:${pad(minute % 60)}`;
}

// timeOptions lists every half hour of the day, with the saved time added when it falls between.
export function timeOptions(saved: number): number[] {
    return HALF_HOURS.includes(saved) ? HALF_HOURS : [...HALF_HOURS, saved].sort((a, b) => a - b);
}

// weekdayName names a weekday, 0 for Sunday, in the viewer's language.
export function weekdayName(weekday: number, locale: string): string {
    // 2026-01-04 is a Sunday.
    return new Intl.DateTimeFormat(locale, {weekday: 'long', timeZone: 'UTC'}).format(new Date(Date.UTC(2026, 0, 4 + weekday)));
}

const thanksLegend = (
    <FormattedMessage
        id='rr.settings.thanks.legend'
        defaultMessage='Weekly thanks time'
    />
);

const summaryLegend = (
    <FormattedMessage
        id='rr.settings.summary.legend'
        defaultMessage='Personal weekly summary'
    />
);

const nudgeLegend = (
    <FormattedMessage
        id='rr.settings.nudge.legend'
        defaultMessage='Leader nudge'
    />
);

const onText = (
    <FormattedMessage
        id='rr.settings.weekly.on'
        defaultMessage='On'
    />
);

const offText = (
    <FormattedMessage
        id='rr.settings.weekly.off'
        defaultMessage='Off'
    />
);

// WeeklyFields lets a team admin change the weekly settings.
export const WeeklyFields = ({weekly, error}: {weekly: WeeklyField; error?: string}) => {
    const intl = useIntl();
    const {thanks_time: thanks, weekly_summary: summary} = weekly.value;
    const setThanks = (change: Partial<WeeklySettings['thanks_time']>) => weekly.onChange({...weekly.value, thanks_time: {...thanks, ...change}});
    const off = !thanks.enabled;

    const timeSelect = (id: string, label: React.ReactNode, value: number, onPick: (m: number) => void, invalid = false) => (
        <div className='RecognitionAdmin__timeField'>
            <label
                htmlFor={id}
                className='RecognitionAdmin__timeLabel'
            >
                {label}
            </label>
            <select
                id={id}
                className='form-control'
                value={value}
                disabled={off}
                aria-invalid={invalid || undefined}
                aria-describedby={invalid ? weeklyIds.thanksError : undefined}
                onChange={(e) => onPick(Number(e.target.value))}
            >
                {timeOptions(value).map((m) => (
                    <option
                        key={m}
                        value={m}
                    >
                        {minuteLabel(m)}
                    </option>
                ))}
            </select>
        </div>
    );

    return (
        <>
            <fieldset className='RecognitionAdmin__field'>
                <legend className='RecognitionAdmin__label'>{thanksLegend}</legend>
                <label className='RecognitionAdmin__check'>
                    <input
                        id={weeklyIds.thanksEnabled}
                        type='checkbox'
                        checked={thanks.enabled}
                        aria-describedby={weeklyIds.thanksHelp}
                        onChange={(e) => setThanks({enabled: e.target.checked})}
                    />
                    <FormattedMessage
                        id='rr.settings.thanks.enable'
                        defaultMessage='Hold a thanks time every week'
                    />
                </label>
                <p
                    id={weeklyIds.thanksHelp}
                    className='RecognitionAdmin__help'
                >
                    <FormattedMessage
                        id='rr.settings.thanks.help'
                        defaultMessage='Posts a start notice in the recognition channel, the turnout two hours in, and the week in recognition at the end.'
                    />
                </p>
                <div className='RecognitionAdmin__timeRow'>
                    <div className='RecognitionAdmin__timeField'>
                        <label
                            htmlFor={weeklyIds.weekday}
                            className='RecognitionAdmin__timeLabel'
                        >
                            <FormattedMessage
                                id='rr.settings.thanks.weekday'
                                defaultMessage='Day'
                            />
                        </label>
                        <select
                            id={weeklyIds.weekday}
                            className='form-control'
                            value={thanks.weekday}
                            disabled={off}
                            onChange={(e) => setThanks({weekday: Number(e.target.value)})}
                        >
                            {WEEKDAYS.map((d) => (
                                <option
                                    key={d}
                                    value={d}
                                >
                                    {weekdayName(d, intl.locale)}
                                </option>
                            ))}
                        </select>
                    </div>
                    {timeSelect(
                        weeklyIds.start,
                        (
                            <FormattedMessage
                                id='rr.settings.thanks.start'
                                defaultMessage='Starts'
                            />
                        ),
                        thanks.start_minute,
                        (m) => setThanks({start_minute: m}),
                    )}
                    {timeSelect(
                        weeklyIds.end,
                        (
                            <FormattedMessage
                                id='rr.settings.thanks.end'
                                defaultMessage='Ends'
                            />
                        ),
                        thanks.end_minute,
                        (m) => setThanks({end_minute: m}),
                        Boolean(error),
                    )}
                </div>
                {weekly.noChannel && (
                    <p className='RecognitionAdmin__note'>
                        <FormattedMessage
                            id='rr.settings.thanks.no_channel'
                            defaultMessage='Choose a recognition channel for the thanks time to be posted.'
                        />
                    </p>
                )}
                {error && (
                    <p
                        id={weeklyIds.thanksError}
                        className='RecognitionAdmin__fieldError'
                    >
                        <Icon name='alert'/>
                        <span>{error}</span>
                    </p>
                )}
            </fieldset>

            <fieldset className='RecognitionAdmin__field'>
                <legend className='RecognitionAdmin__label'>{summaryLegend}</legend>
                <label className='RecognitionAdmin__check'>
                    <input
                        id={weeklyIds.summaryEnabled}
                        type='checkbox'
                        checked={summary.enabled}
                        aria-describedby={weeklyIds.summaryHelp}
                        onChange={(e) => weekly.onChange({...weekly.value, weekly_summary: {enabled: e.target.checked}})}
                    />
                    <FormattedMessage
                        id='rr.settings.summary.enable'
                        defaultMessage="Send last week's recognition as a DM on Monday at 9:00"
                    />
                </label>
                <p
                    id={weeklyIds.summaryHelp}
                    className='RecognitionAdmin__help'
                >
                    <FormattedMessage
                        id='rr.settings.summary.help'
                        defaultMessage='Only people who received recognition get it. Members can turn it off in Settings > Recognition.'
                    />
                </p>
            </fieldset>
        </>
    );
};

// WeeklyValues shows the weekly settings to a member, who cannot change them.
export const WeeklyValues = ({value}: {value: WeeklySettings}) => {
    const intl = useIntl();
    const thanks = value.thanks_time;
    return (
        <>
            <div className='RecognitionAdmin__field'>
                <p className='RecognitionAdmin__label'>{thanksLegend}</p>
                <p className='RecognitionAdmin__value'>
                    {thanks.enabled ? (
                        <FormattedMessage
                            id='rr.settings.thanks.every'
                            defaultMessage='Every {weekday}, {start}–{end}'
                            values={{
                                weekday: weekdayName(thanks.weekday, intl.locale),
                                start: minuteLabel(thanks.start_minute),
                                end: minuteLabel(thanks.end_minute),
                            }}
                        />
                    ) : offText}
                </p>
            </div>
            <div className='RecognitionAdmin__field'>
                <p className='RecognitionAdmin__label'>{summaryLegend}</p>
                <p className='RecognitionAdmin__value'>
                    {value.weekly_summary.enabled ? onText : offText}
                </p>
            </div>
        </>
    );
};

// NudgeFields lets a team admin turn the leader nudge on or off.
export const NudgeFields = ({nudge}: {nudge: NudgeField}) => (
    <fieldset className='RecognitionAdmin__field'>
        <legend className='RecognitionAdmin__label'>{nudgeLegend}</legend>
        <label className='RecognitionAdmin__check'>
            <input
                id={weeklyIds.nudgeEnabled}
                type='checkbox'
                checked={nudge.enabled}
                aria-describedby={weeklyIds.nudgeHelp}
                onChange={(e) => nudge.onChange(e.target.checked)}
            />
            <FormattedMessage
                id='rr.settings.nudge.enable'
                defaultMessage='Tell leaders every other Monday at 10:00 who has not been recognized'
            />
        </label>
        <p
            id={weeklyIds.nudgeHelp}
            className='RecognitionAdmin__help'
        >
            <FormattedMessage
                id='rr.settings.nudge.help'
                defaultMessage='Only people with a leader role get it. Leaders can turn it off in Settings > Recognition.'
            />
        </p>
        {nudge.noLeaders && (
            <p className='RecognitionAdmin__note'>
                <FormattedMessage
                    id='rr.settings.nudge.no_leader'
                    defaultMessage='Choose a leader role for the leader nudge to be sent.'
                />
            </p>
        )}
    </fieldset>
);

// NudgeValue shows a member whether the leader nudge is on.
export const NudgeValue = ({enabled}: {enabled: boolean}) => (
    <div className='RecognitionAdmin__field'>
        <p className='RecognitionAdmin__label'>{nudgeLegend}</p>
        <p className='RecognitionAdmin__value'>{enabled ? onText : offText}</p>
    </div>
);
