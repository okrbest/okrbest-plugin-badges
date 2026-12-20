import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useEffect, useMemo, useRef, useState} from 'react';
import {FormattedDate, FormattedMessage, FormattedTime, useIntl} from 'react-intl';

import {Client4} from 'mattermost-redux/client';

import type {CelebrationsSetting, OrgDuty, PointSettings, RecognitionChannel, TeamRecognitionSettings, WeeklySettings} from 'types/recognition';

import {CelebrationsFields, CelebrationsValue, ManagersFields, ManagersValue, managerIds} from './celebration_fields';
import type {CelebrationsField, ManagerChoice, ManagersField} from './celebration_fields';
import Combobox from './combobox';
import type {ComboboxOption} from './combobox';
import Icon from './icons';
import {displayName, managerChoice, peopleField, usePeopleSearch} from './people_field';
import type {PointsDraft, PointsErrors, PointsField} from './points_fields';
import {PointsFields, PointsValue, pointsDraft, pointsIds, readPoints, samePoints} from './points_fields';
import {RewardManagersFields, rewardManagerChoices, rewardManagerIds} from './reward_manager_fields';
import {SettlementManagersFields, settlementManagerIds} from './settlement_manager_fields';
import {NudgeFields, NudgeValue, WeeklyFields, WeeklyValues, weeklyIds} from './weekly_fields';
import type {NudgeField, WeeklyField} from './weekly_fields';

export type SaveState = 'idle' | 'saving' | 'saved' | 'error';

export type ChannelChoice = {
    id: string;
    label: string;
};

type FieldErrors = {
    channel?: string;
    timezone?: string;
    leader?: string;
    thanks?: string;
    managers?: string;
    rewardManagers?: string;
    settlementManagers?: string;
};

// LeaderField is the leader roles field (specs/012-org-adapter/contracts/ui.md "리더 직책").
export type LeaderField = {

    // available is false when the host has no org data.
    available: boolean;
    duties: OrgDuty[];

    // chosen lists the chosen role IDs.
    chosen: string[];
    onToggle: (id: string) => void;
};

const DEFAULT_TIMEZONE = 'Asia/Seoul';
const MAX_TIMEZONE_OPTIONS = 100;

// timezoneLabel shows a zone with its current offset, like "(UTC+09:00) Asia/Seoul".
export function timezoneLabel(zone: string, at: Date = new Date()): string {
    let offset = '+00:00';
    try {
        const part = new Intl.DateTimeFormat('en-US', {timeZone: zone, timeZoneName: 'longOffset'}).
            formatToParts(at).
            find((p) => p.type === 'timeZoneName')?.value ?? '';
        const match = part.match(/[+-]\d{2}:\d{2}/);
        if (match) {
            offset = match[0];
        }
    } catch {
        return zone;
    }
    return `(UTC${offset}) ${zone}`;
}

// timezoneOptions lists the zones to offer. Without the browser's list it offers the
// saved zone, Seoul and UTC (research R5); the server checks the name either way.
export function timezoneOptions(saved: string, supported: (() => string[]) | undefined): string[] {
    const zones = supported ? supported() : [DEFAULT_TIMEZONE];
    const out = zones.includes(saved) ? [...zones] : [saved, ...zones];
    if (!out.includes('UTC')) {
        out.push('UTC');
    }
    return out.filter((z, i) => z && out.indexOf(z) === i);
}

// matchTimezones lists the zones to show for what was typed. With nothing typed the chosen
// zone comes first, so the cut to MAX_TIMEZONE_OPTIONS never hides it. Zone names that
// match come before zones found only by their offset: every label contains "UTC".
export function matchTimezones(zones: string[], chosen: string, query: string, at: Date = new Date()): string[] {
    const ordered = [chosen, ...zones.filter((z) => z !== chosen)];
    const q = query.trim().toLowerCase();
    if (!q) {
        return ordered;
    }
    const rank = (zone: string) => {
        const name = zone.toLowerCase();
        if (name === q) {
            return 0;
        }
        return name.slice(name.lastIndexOf('/') + 1).startsWith(q) ? 1 : 2;
    };
    const byName = ordered.filter((z) => z.toLowerCase().includes(q));
    byName.sort((a, b) => rank(a) - rank(b));
    const byOffset = ordered.filter((z) => !byName.includes(z) && timezoneLabel(z, at).toLowerCase().includes(q));
    return [...byName, ...byOffset];
}

function browserTimezones(): (() => string[]) | undefined {
    const intl = Intl as unknown as {supportedValuesOf?: (key: string) => string[]};
    if (typeof intl.supportedValuesOf !== 'function') {
        return undefined;
    }
    return () => intl.supportedValuesOf!('timeZone');
}

const INVALID_CHANNEL: Record<Exclude<RecognitionChannel['invalid_reason'], ''>, {id: string; defaultMessage: string}> = {
    not_found: {id: 'rr.settings.channel.invalid.not_found', defaultMessage: "This channel can't be found. Choose another channel."},
    other_team: {id: 'rr.settings.channel.invalid.other_team', defaultMessage: 'This channel belongs to another team. Choose a channel in this team.'},
    not_public: {id: 'rr.settings.channel.invalid.not_public', defaultMessage: "This channel is private, so it can't be used. Choose a public channel."},
    archived: {id: 'rr.settings.channel.invalid.archived', defaultMessage: "This channel is archived, so it can't be used. Choose another channel."},
};

type FormProps = {
    canManage: boolean;

    // channel is the channel picked in the form, or null for none.
    channel: ChannelChoice | null;

    // savedChannel is the saved channel as the server describes it.
    savedChannel: RecognitionChannel | null;
    channelOptions: ComboboxOption[];
    onChannelQuery: (query: string) => void;
    onChannelSelect: (choice: ChannelChoice | null) => void;
    timezone: string;
    timezoneChoices: string[];
    onTimezoneSelect: (zone: string) => void;
    dirty: boolean;
    saveState: SaveState;
    fieldErrors: FieldErrors;
    lastChanged: {by: string; at: number} | null;
    onSave: () => void;

    // leader is the leader roles field; without it the field is not shown.
    leader?: LeaderField;

    // weekly is the weekly thanks time and summary; without it, as with an older server, they are not shown.
    weekly?: WeeklyField;

    // nudge is the leader nudge; without it, as with an older server, it is not shown.
    nudge?: NudgeField;

    // celebrations is the celebration card setting; without it, as with an older server, it is not shown.
    celebrations?: CelebrationsField;

    // managers are the HR managers; without them, as with an older server, they are not shown.
    managers?: ManagersField;

    // points is the point setting; without it, as with an older server, it is not shown.
    points?: PointsField;

    // savedPoints is the saved point setting a member reads.
    savedPoints?: PointSettings;

    // rewardManagers are the reward managers; only a team admin gets them (018 contracts/ui.md §5).
    rewardManagers?: ManagersField;

    // settlementManagers are the settlement managers; only a team admin gets them (020 contracts/ui.md §2).
    settlementManagers?: ManagersField;
};

const ids = {
    channel: 'rr-settings-channel',
    channelHelp: 'rr-settings-channel-help',
    channelError: 'rr-settings-channel-error',
    timezone: 'rr-settings-timezone',
    timezoneHelp: 'rr-settings-timezone-help',
    timezoneError: 'rr-settings-timezone-error',
    leaderHelp: 'rr-settings-leader-help',
    leaderError: 'rr-settings-leader-error',
    leaderFirst: 'rr-settings-leader-first',
};

const leaderUnavailable = (
    <p className='RecognitionAdmin__note'>
        <FormattedMessage
            id='rr.settings.leader.unavailable'
            defaultMessage='Your organization has no roles yet. Add roles in OKR.BEST organization settings to choose them here.'
        />
    </p>
);

const leaderLabel = (
    <FormattedMessage
        id='rr.settings.leader.label'
        defaultMessage='Leader roles'
    />
);

// LeaderRoles lists the chosen roles for a member, who cannot change them.
const LeaderRoles = ({leader}: {leader: LeaderField}) => {
    const names = leader.duties.filter((d) => leader.chosen.includes(d.id)).map((d) => d.name);
    return (
        <div className='RecognitionAdmin__field'>
            <p className='RecognitionAdmin__label'>{leaderLabel}</p>
            {leader.available && leader.duties.length > 0 ? (
                <p className='RecognitionAdmin__value'>
                    {names.length > 0 ? names.join(', ') : (
                        <FormattedMessage
                            id='rr.settings.leader.none'
                            defaultMessage='No roles chosen'
                        />
                    )}
                </p>
            ) : leaderUnavailable}
        </div>
    );
};

// focusLater moves focus to a field after the error under it has rendered.
export const focusLater = (id: string) => window.requestAnimationFrame(() => document.getElementById(id)?.focus());

const FieldError = ({id, children}: {id: string; children: React.ReactNode}) => (
    <p
        id={id}
        className='RecognitionAdmin__fieldError'
    >
        <Icon name='alert'/>
        <span>{children}</span>
    </p>
);

type ChannelLike = {
    id: string;
    type: string;
    delete_at: number;
    display_name: string;
    name: string;
};

// filterChannels keeps the public, unarchived channels whose display name or name contains
// the text, ignoring case.
export function filterChannels(channels: ChannelLike[], text: string): ComboboxOption[] {
    const q = text.trim().toLowerCase();
    return channels.
        filter((c) => c.type === 'O' && c.delete_at === 0).
        filter((c) => !q || c.display_name.toLowerCase().includes(q) || c.name.toLowerCase().includes(q)).
        map((c) => ({value: c.id, label: c.display_name, detail: `~${c.name}`}));
}

// SettingsForm shows a team's recognition settings. It holds no data of its own.
export const SettingsForm = (props: FormProps) => {
    const intl = useIntl();
    const [timezoneQuery, setTimezoneQuery] = useState('');

    const timezoneComboOptions = useMemo(() => {
        return matchTimezones(props.timezoneChoices, props.timezone, timezoneQuery).
            slice(0, MAX_TIMEZONE_OPTIONS).
            map((z) => ({value: z, label: timezoneLabel(z)}));
    }, [props.timezone, props.timezoneChoices, timezoneQuery]);

    if (!props.canManage) {
        return (
            <>
                <p className='RecognitionAdmin__notice'>
                    <FormattedMessage
                        id='rr.settings.admin_only'
                        defaultMessage='Only team admins can change the recognition settings.'
                    />
                </p>
                {props.leader && <LeaderRoles leader={props.leader}/>}
                {props.weekly && <WeeklyValues value={props.weekly.value}/>}
                {props.nudge && <NudgeValue enabled={props.nudge.enabled}/>}
                {props.celebrations && <CelebrationsValue value={props.celebrations.value}/>}
                {props.managers && <ManagersValue chosen={props.managers.chosen}/>}
                {props.savedPoints && <PointsValue value={props.savedPoints}/>}
            </>
        );
    }

    const noneLabel = intl.formatMessage({id: 'rr.settings.channel.none', defaultMessage: 'None'});
    const channelOptions: ComboboxOption[] = [{value: '', label: noneLabel}, ...props.channelOptions];

    const saved = props.savedChannel;
    const invalidReason = saved && !saved.valid && saved.invalid_reason && props.channel?.id === saved.id ? saved.invalid_reason : '';
    const channelError = props.fieldErrors.channel;
    const channelDescribedBy = [ids.channelHelp, (invalidReason || channelError) && ids.channelError].filter(Boolean).join(' ');
    const timezoneDescribedBy = [ids.timezoneHelp, props.fieldErrors.timezone && ids.timezoneError].filter(Boolean).join(' ');
    const leaderDescribedBy = [ids.leaderHelp, props.fieldErrors.leader && ids.leaderError].filter(Boolean).join(' ');
    const leader = props.leader;
    const cannotSave = !props.dirty || props.saveState === 'saving';

    let status: React.ReactNode = null;
    if (props.saveState === 'saving') {
        status = (
            <FormattedMessage
                id='rr.settings.saving'
                defaultMessage='Saving…'
            />
        );
    } else if (props.saveState === 'saved') {
        status = (
            <span className='RecognitionAdmin__saved'>
                <Icon name='check'/>
                <FormattedMessage
                    id='rr.settings.saved'
                    defaultMessage='Saved'
                />
            </span>
        );
    } else if (props.saveState === 'error') {
        status = (
            <span className='RecognitionAdmin__saveError'>
                <Icon name='alert'/>
                <FormattedMessage
                    id='rr.settings.save_error'
                    defaultMessage="Couldn't save. Try again."
                />
            </span>
        );
    }

    return (
        <form
            className='RecognitionAdmin__form'
            noValidate={true}
            onSubmit={(e) => {
                e.preventDefault();
                if (!cannotSave) {
                    props.onSave();
                }
            }}
        >
            <div className='RecognitionAdmin__field'>
                <label
                    htmlFor={ids.channel}
                    className='RecognitionAdmin__label'
                >
                    <FormattedMessage
                        id='rr.settings.channel.label'
                        defaultMessage='Recognition channel'
                    />
                </label>
                <Combobox
                    id={ids.channel}
                    selectedLabel={props.channel ? props.channel.label : noneLabel}
                    selectedValue={props.channel?.id ?? ''}
                    options={channelOptions}
                    onQueryChange={props.onChannelQuery}
                    onSelect={(value) => {
                        const option = channelOptions.find((o) => o.value === value);
                        props.onChannelSelect(value && option ? {id: value, label: option.label} : null);
                    }}
                    emptyText={intl.formatMessage({id: 'rr.settings.no_results', defaultMessage: 'No matches.'})}
                    describedBy={channelDescribedBy}
                    invalid={Boolean(invalidReason || channelError)}
                />
                <p
                    id={ids.channelHelp}
                    className='RecognitionAdmin__help'
                >
                    <FormattedMessage
                        id='rr.settings.channel.help'
                        defaultMessage='Leave it empty to post recognition in the channel it was sent from.'
                    />
                </p>
                {channelError && <FieldError id={ids.channelError}>{channelError}</FieldError>}
                {!channelError && invalidReason && (
                    <FieldError id={ids.channelError}>
                        <FormattedMessage {...INVALID_CHANNEL[invalidReason]}/>
                    </FieldError>
                )}
            </div>

            <div className='RecognitionAdmin__field'>
                <label
                    htmlFor={ids.timezone}
                    className='RecognitionAdmin__label'
                >
                    <FormattedMessage
                        id='rr.settings.timezone.label'
                        defaultMessage='Time zone'
                    />
                </label>
                <Combobox
                    id={ids.timezone}
                    selectedLabel={timezoneLabel(props.timezone)}
                    selectedValue={props.timezone}
                    options={timezoneComboOptions}
                    onQueryChange={setTimezoneQuery}
                    onSelect={props.onTimezoneSelect}
                    emptyText={intl.formatMessage({id: 'rr.settings.no_results', defaultMessage: 'No matches.'})}
                    describedBy={timezoneDescribedBy}
                    invalid={Boolean(props.fieldErrors.timezone)}
                />
                <p
                    id={ids.timezoneHelp}
                    className='RecognitionAdmin__help'
                >
                    <FormattedMessage
                        id='rr.settings.timezone.help'
                        defaultMessage='Scheduled notices such as the weekly summary follow this time zone.'
                    />
                </p>
                {props.fieldErrors.timezone && <FieldError id={ids.timezoneError}>{props.fieldErrors.timezone}</FieldError>}
            </div>

            {leader && leader.available && leader.duties.length > 0 && (
                <fieldset
                    className='RecognitionAdmin__field'
                    aria-describedby={leaderDescribedBy}
                >
                    <legend className='RecognitionAdmin__label'>{leaderLabel}</legend>
                    <p
                        id={ids.leaderHelp}
                        className='RecognitionAdmin__help'
                    >
                        <FormattedMessage
                            id='rr.settings.leader.help'
                            defaultMessage='People with these roles lead their own department. Used to tell upward and downward recognition apart.'
                        />
                    </p>
                    <ul className='RecognitionAdmin__checks'>
                        {leader.duties.map((d, i) => (
                            <li key={d.id}>
                                <label className='RecognitionAdmin__check'>
                                    <input
                                        id={i === 0 ? ids.leaderFirst : undefined}
                                        type='checkbox'
                                        aria-invalid={props.fieldErrors.leader ? true : undefined}
                                        aria-describedby={props.fieldErrors.leader ? ids.leaderError : undefined}
                                        value={d.id}
                                        checked={leader.chosen.includes(d.id)}
                                        onChange={() => leader.onToggle(d.id)}
                                    />
                                    {d.name}
                                </label>
                            </li>
                        ))}
                    </ul>
                    {props.fieldErrors.leader && <FieldError id={ids.leaderError}>{props.fieldErrors.leader}</FieldError>}
                </fieldset>
            )}
            {leader && !(leader.available && leader.duties.length > 0) && (
                <div className='RecognitionAdmin__field'>
                    <p className='RecognitionAdmin__label'>{leaderLabel}</p>
                    {leaderUnavailable}
                </div>
            )}

            {props.weekly && (
                <WeeklyFields
                    weekly={props.weekly}
                    error={props.fieldErrors.thanks}
                />
            )}
            {props.nudge && <NudgeFields nudge={props.nudge}/>}
            {props.celebrations && <CelebrationsFields celebrations={props.celebrations}/>}
            {props.managers && (
                <ManagersFields
                    managers={props.managers}
                    error={props.fieldErrors.managers}
                />
            )}
            {props.points && <PointsFields points={props.points}/>}
            {props.rewardManagers && (
                <RewardManagersFields
                    managers={props.rewardManagers}
                    error={props.fieldErrors.rewardManagers}
                />
            )}
            {props.settlementManagers && (
                <SettlementManagersFields
                    managers={props.settlementManagers}
                    error={props.fieldErrors.settlementManagers}
                />
            )}

            {props.lastChanged && (
                <p className='RecognitionAdmin__caption'>
                    <FormattedMessage
                        id='rr.settings.last_changed'
                        defaultMessage='Last changed by {name} on {date} {time}'
                        values={{
                            name: props.lastChanged.by,
                            date: (
                                <FormattedDate
                                    key='date'
                                    value={props.lastChanged.at}
                                    month='long'
                                    day='numeric'
                                />
                            ),
                            time: (
                                <FormattedTime
                                    key='time'
                                    value={props.lastChanged.at}
                                    hour='2-digit'
                                    minute='2-digit'
                                />
                            ),
                        }}
                    />
                </p>
            )}

            <div className='RecognitionAdmin__actions'>
                <span
                    role='status'
                    className='RecognitionAdmin__status'
                >
                    {status}
                </span>
                {/* aria-disabled, not disabled: a disabled button drops keyboard focus to the
                    page when a save finishes. The form's submit handler does the guarding. */}
                <button
                    type='submit'
                    className={cannotSave ? 'btn btn-primary disabled' : 'btn btn-primary'}
                    aria-disabled={cannotSave || undefined}
                >
                    <FormattedMessage
                        id='rr.settings.save'
                        defaultMessage='Save'
                    />
                </button>
            </div>
        </form>
    );
};

type TabProps = {
    client: Client;
    settings: TeamRecognitionSettings;

    // orgEnabled is false when the host turned org management off; the leader roles hide.
    orgEnabled: boolean;
    onSaved: (settings: TeamRecognitionSettings) => void;
};

const sameSet = (a: string[], b: string[]) => a.length === b.length && a.every((id) => b.includes(id));

// savedWeekly reads the weekly settings from the server's answer; an older server has none.
function savedWeekly(settings: TeamRecognitionSettings): WeeklySettings | null {
    if (!settings.thanks_time || !settings.weekly_summary) {
        return null;
    }
    return {thanks_time: settings.thanks_time, weekly_summary: settings.weekly_summary};
}

const sameWeekly = (a: WeeklySettings, b: WeeklySettings) =>
    a.thanks_time.enabled === b.thanks_time.enabled && a.thanks_time.weekday === b.thanks_time.weekday &&
    a.thanks_time.start_minute === b.thanks_time.start_minute && a.thanks_time.end_minute === b.thanks_time.end_minute &&
    a.weekly_summary.enabled === b.weekly_summary.enabled;

function channelChoice(channel: RecognitionChannel | null): ChannelChoice | null {
    if (!channel) {
        return null;
    }
    return {id: channel.id, label: channel.display_name || channel.id};
}

// SettingsTab loads channel and user names and saves the team's recognition settings.
const SettingsTab = ({client, settings, orgEnabled, onSaved}: TabProps) => {
    const intl = useIntl();
    const [channel, setChannel] = useState<ChannelChoice | null>(() => channelChoice(settings.recognition_channel));
    const [weekly, setWeekly] = useState<WeeklySettings | null>(() => savedWeekly(settings));
    const [nudge, setNudge] = useState<boolean | null>(() => settings.leader_nudge?.enabled ?? null);
    const [celebrations, setCelebrations] = useState<CelebrationsSetting | null>(() => settings.celebrations ?? null);
    const [timezone, setTimezone] = useState(settings.timezone);

    // points is null when the server does not know points (an older server).
    const [points, setPoints] = useState<PointsDraft | null>(() => (settings.points ? pointsDraft(settings.points) : null));
    const [pointsErrors, setPointsErrors] = useState<PointsErrors>({});
    const [leaders, setLeaders] = useState<string[]>(() => settings.leader_duty_ids ?? []);

    // managers is null when the server does not know HR managers (an older server).
    const savedManagers = settings.celebration_managers;
    const [managers, setManagers] = useState<ManagerChoice[] | null>(() => savedManagers?.map((m) => ({id: m.user_id, name: m.user_id, label: m.user_id, active: m.active})) ?? null);
    const managerSearch = usePeopleSearch(settings.team_id);

    // rewardManagers is null unless the server sends them, which it does for a team admin only.
    const savedRewardManagers = settings.reward_managers;
    const [rewardManagers, setRewardManagers] = useState<ManagerChoice[] | null>(() => (savedRewardManagers ? rewardManagerChoices(savedRewardManagers) : null));
    const rewardManagerSearch = usePeopleSearch(settings.team_id);

    // settlementManagers works the same way.
    const savedSettlementManagers = settings.settlement_managers;
    const [settlementManagers, setSettlementManagers] = useState<ManagerChoice[] | null>(() => (savedSettlementManagers ? rewardManagerChoices(savedSettlementManagers) : null));
    const settlementManagerSearch = usePeopleSearch(settings.team_id);
    const org = settings.org ?? {available: false, duties: []};
    const showLeaders = orgEnabled;
    const editLeaders = showLeaders && org.available && org.duties.length > 0;
    const [channelOptions, setChannelOptions] = useState<ComboboxOption[]>([]);
    const [saveState, setSaveState] = useState<SaveState>('idle');
    const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
    const [changedBy, setChangedBy] = useState('');
    const query = useRef(0);
    const allChannels = useRef<ChannelLike[]>([]);

    const timezoneChoices = useMemo(() => timezoneOptions(settings.timezone, browserTimezones()), [settings.timezone]);

    // Name the saved managers; until then the list shows their ids.
    useEffect(() => {
        const ids = savedManagers?.map((m) => m.user_id) ?? [];
        if (ids.length === 0) {
            return undefined;
        }
        let live = true;
        Client4.getProfilesByIds(ids).
            then((users) => {
                if (!live) {
                    return;
                }
                const byID = new Map(users.map((u) => [u.id, u]));
                setManagers((now) => now && now.map((m) => {
                    const user = byID.get(m.id);
                    return user ? managerChoice(user, m.active) : m;
                }));
            }).
            catch(() => undefined);
        return () => {
            live = false;
        };
    }, [savedManagers]);

    useEffect(() => {
        let live = true;
        if (settings.updated_by) {
            Client4.getUser(settings.updated_by).
                then((user) => live && setChangedBy(displayName(user))).
                catch(() => live && setChangedBy(''));
        } else {
            setChangedBy('');
        }
        return () => {
            live = false;
        };
    }, [settings.updated_by]);

    // managersChanged leaves an unchanged list out of the save, so a named manager who left
    // stays shown until an admin takes them off (research R6).
    const managersChanged = managers !== null && !sameSet(managers.map((m) => m.id), savedManagers?.map((m) => m.user_id) ?? []);

    // pointsChanged leaves an unchanged setting out of the save (contracts/ui.md §5).
    const pointsChanged = points !== null && settings.points !== undefined && !samePoints(points, pointsDraft(settings.points));

    // Like the HR managers, an unchanged list stays out of the save (018 contracts/ui.md §5).
    const rewardManagersChanged = rewardManagers !== null && !sameSet(rewardManagers.map((m) => m.id), savedRewardManagers?.map((m) => m.id) ?? []);
    const settlementManagersChanged = settlementManagers !== null && !sameSet(settlementManagers.map((m) => m.id), savedSettlementManagers?.map((m) => m.id) ?? []);
    const dirty = (channel?.id ?? '') !== (settings.recognition_channel?.id ?? '') || timezone !== settings.timezone ||
        (editLeaders && !sameSet(leaders, settings.leader_duty_ids ?? [])) ||
        (weekly !== null && savedWeekly(settings) !== null && !sameWeekly(weekly, savedWeekly(settings)!)) ||
        (nudge !== null && settings.leader_nudge !== undefined && nudge !== settings.leader_nudge.enabled) ||
        (celebrations !== null && settings.celebrations !== undefined &&
            (celebrations.enabled !== settings.celebrations.enabled || celebrations.anniversary_years !== settings.celebrations.anniversary_years)) ||
        managersChanged || pointsChanged || rewardManagersChanged || settlementManagersChanged;

    const edited = () => {
        setSaveState('idle');
        setFieldErrors({});
    };

    const onChannelQuery = async (text: string) => {
        const n = ++query.current;
        try {
            const found = await Client4.autocompleteChannels(settings.team_id, text);
            if (text === '') {
                allChannels.current = found;
            }
            if (n === query.current) {
                setChannelOptions(filterChannels(found, ''));
            }
        } catch {
            // The host's channel search can fail, for example when its database lacks the
            // configured text search language. Narrow the list fetched without a term instead.
            if (n === query.current) {
                setChannelOptions(filterChannels(allChannels.current, text));
            }
        }
    };

    const onSave = async () => {
        let toSave = weekly;
        const saved = savedWeekly(settings);
        const outOfOrder = (w: WeeklySettings) => w.thanks_time.end_minute <= w.thanks_time.start_minute;

        // A thanks time that is off cannot have its times edited, so times left out of order
        // there give way to the saved ones instead of blocking the save.
        if (toSave && !toSave.thanks_time.enabled && outOfOrder(toSave) && saved) {
            toSave = {...toSave, thanks_time: {...toSave.thanks_time, start_minute: saved.thanks_time.start_minute, end_minute: saved.thanks_time.end_minute}};
        }
        if (toSave && outOfOrder(toSave)) {
            setFieldErrors({thanks: intl.formatMessage({id: 'rr.settings.thanks.order_error', defaultMessage: 'The end time must be after the start time.'})});
            focusLater(weeklyIds.end);
            return;
        }
        const message = (id: string, defaultMessage: string) => intl.formatMessage({id, defaultMessage});
        const read: {points?: PointSettings; errors: PointsErrors} = points !== null && pointsChanged ? readPoints(points, message) : {errors: {}};
        if (points !== null && pointsChanged && !read.points) {
            setPointsErrors(read.errors);
            const first = [
                [read.errors.allowance, pointsIds.allowance],
                [read.errors.perRecipient, pointsIds.perRecipient],
                [read.errors.krw, pointsIds.krw],
            ].find(([error]) => error);
            focusLater(first?.[1] ?? pointsIds.allowance);
            return;
        }
        setPointsErrors({});
        setSaveState('saving');
        setFieldErrors({});
        try {
            const next = await client.saveTeamRecognitionSettings(settings.team_id, {
                recognition_channel_id: channel?.id ?? null,
                timezone,
                ...(editLeaders ? {leader_duty_ids: leaders} : {}),
                ...(toSave ?? {}),
                ...(nudge === null ? {} : {leader_nudge: {enabled: nudge}}),
                ...(celebrations === null ? {} : {celebrations}),
                ...(managers !== null && managersChanged ? {celebration_manager_ids: managers.map((m) => m.id)} : {}),
                ...(read.points ? {points: read.points} : {}),
                ...(rewardManagers !== null && rewardManagersChanged ? {reward_managers: rewardManagers.map((m) => m.id)} : {}),
                ...(settlementManagers !== null && settlementManagersChanged ? {settlement_managers: settlementManagers.map((m) => m.id)} : {}),
            });
            setChannel(channelChoice(next.recognition_channel));
            setTimezone(next.timezone);
            setLeaders(next.leader_duty_ids ?? []);
            setWeekly(savedWeekly(next));
            setNudge(next.leader_nudge?.enabled ?? null);
            setCelebrations(next.celebrations ?? null);
            setPoints(next.points ? pointsDraft(next.points) : null);
            if (managers && next.celebration_managers) {
                const known = new Map(managers.map((m) => [m.id, m]));
                setManagers(next.celebration_managers.map((m) => ({...(known.get(m.user_id) ?? {id: m.user_id, name: m.user_id, label: m.user_id}), active: m.active})));
            }
            setRewardManagers(next.reward_managers ? rewardManagerChoices(next.reward_managers) : null);
            setSettlementManagers(next.settlement_managers ? rewardManagerChoices(next.settlement_managers) : null);
            setSaveState('saved');
            onSaved(next);
        } catch (err) {
            if (err instanceof RecognitionApiError && err.body.field === 'recognition_channel_id') {
                setFieldErrors({channel: err.body.message});
                setSaveState('idle');
                focusLater(ids.channel);
            } else if (err instanceof RecognitionApiError && err.body.field === 'timezone') {
                setFieldErrors({timezone: err.body.message});
                setSaveState('idle');
                focusLater(ids.timezone);
            } else if (err instanceof RecognitionApiError && err.body.field === 'leader_duty_ids') {
                setFieldErrors({leader: err.body.message});
                setSaveState('idle');
                focusLater(ids.leaderFirst);
            } else if (err instanceof RecognitionApiError && err.body.field === 'celebration_manager_ids') {
                setFieldErrors({managers: err.body.message});
                setSaveState('idle');
                focusLater(managerIds.search);
            } else if (err instanceof RecognitionApiError && err.body.field === 'reward_managers') {
                setFieldErrors({rewardManagers: err.body.message});
                setSaveState('idle');
                focusLater(rewardManagerIds.search);
            } else if (err instanceof RecognitionApiError && err.body.field === 'settlement_managers') {
                setFieldErrors({settlementManagers: err.body.message});
                setSaveState('idle');
                focusLater(settlementManagerIds.search);
            } else if (err instanceof RecognitionApiError && err.body.field === 'points') {
                setPointsErrors({allowance: err.body.message});
                setSaveState('idle');
                focusLater(pointsIds.allowance);
            } else if (err instanceof RecognitionApiError && err.body.field === 'thanks_time') {
                setFieldErrors({thanks: err.body.message});
                setSaveState('idle');
                focusLater(weeklyIds.end);
            } else {
                setSaveState('error');
            }
        }
    };

    return (
        <SettingsForm
            canManage={settings.can_manage}
            channel={channel}
            savedChannel={settings.recognition_channel}
            channelOptions={channelOptions}
            onChannelQuery={onChannelQuery}
            onChannelSelect={(choice) => {
                setChannel(choice);
                edited();
            }}
            timezone={timezone}
            timezoneChoices={timezoneChoices}
            onTimezoneSelect={(zone) => {
                setTimezone(zone);
                edited();
            }}
            dirty={dirty}
            saveState={saveState}
            fieldErrors={fieldErrors}
            lastChanged={settings.updated_at && changedBy ? {by: changedBy, at: settings.updated_at} : null}
            onSave={onSave}
            leader={showLeaders ? {
                available: org.available,
                duties: org.duties,
                chosen: leaders,
                onToggle: (id) => {
                    setLeaders((now) => (now.includes(id) ? now.filter((x) => x !== id) : [...now, id]));
                    edited();
                },
            } : undefined}
            weekly={weekly ? {
                value: weekly,
                noChannel: !channel,
                onChange: (next) => {
                    setWeekly(next);
                    edited();
                },
            } : undefined}
            nudge={nudge === null ? undefined : {
                enabled: nudge,

                // With org management off or no org data, no one is a leader; otherwise follow the roles chosen in the form.
                noLeaders: !showLeaders || !org.available || leaders.length === 0,
                onChange: (enabled) => {
                    setNudge(enabled);
                    edited();
                },
            }}
            celebrations={celebrations === null ? undefined : {
                value: celebrations,
                onChange: (next) => {
                    setCelebrations(next);
                    edited();
                },
            }}
            points={points === null ? undefined : {
                value: points,
                errors: pointsErrors,
                onChange: (next) => {
                    setPoints(next);
                    setPointsErrors({});
                    edited();
                },
            }}
            savedPoints={settings.points}
            managers={managers === null ? undefined : peopleField(managers, managerSearch, setManagers, edited)}
            rewardManagers={rewardManagers === null ? undefined : peopleField(rewardManagers, rewardManagerSearch, setRewardManagers, edited)}
            settlementManagers={settlementManagers === null ? undefined : peopleField(settlementManagers, settlementManagerSearch, setSettlementManagers, edited)}
        />
    );
};

export default SettingsTab;
