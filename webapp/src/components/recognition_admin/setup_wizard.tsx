import React, {useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import type {TeamRecognitionSettings} from 'types/recognition';

import Combobox from './combobox';
import type {ComboboxOption} from './combobox';
import Icon from './icons';
import {rowState, setupFailed, setupFinished} from './setup_plan';
import type {SetupChoices, SetupProblems, SetupProgress, SetupRow, SetupTask, SetupValue, TaskState} from './setup_plan';
import type {AdminTab} from './tabs';

// The setup screen: five steps a team admin walks the first time, in place of the tabs
// (specs/031-onboarding). Nothing is saved until the last step; closing it changes nothing.

export type StarterBadge = {
    key: string;
    emoji: string;
    name: string;
    description: string;
    exists: boolean;
};

// StarterState is the starter badge set as far as it could be read.
export type StarterState = {
    state: 'loading' | 'ready' | 'failed';
    badges: StarterBadge[];
};

export type SetupExample = SetupValue & {

    // exists says the team already has a value of this name.
    exists: boolean;
};

type Props = {
    settings: TeamRecognitionSettings;
    channelOptions: ComboboxOption[];
    onChannelQuery: (query: string) => void;
    examples: SetupExample[];
    starter: StarterState;
    renderEmoji: (name: string) => React.ReactNode;

    // progress is null until the admin finishes; then it follows the saving.
    progress: SetupProgress | null;

    // problems says why a task failed, when the server gave a reason.
    problems?: SetupProblems;

    // onEdit goes back to the choices after a failure.
    onEdit?: () => void;

    // onFinish saves the choices, or tries again what failed.
    onFinish: (choices: SetupChoices) => void;
    onLater: () => void;
    onOpenTab: (tab: AdminTab) => void;
};

const STEPS: SetupRow[] = ['channel', 'values', 'points', 'badges'];
const TOTAL = STEPS.length + 1;

const NAMES: Record<SetupRow | 'confirm', {id: string; defaultMessage: string}> = {
    channel: {id: 'rr.setup.channel.name', defaultMessage: 'Recognition channel'},
    values: {id: 'rr.setup.values.name', defaultMessage: 'Company values'},
    points: {id: 'rr.setup.points.name', defaultMessage: 'Points'},
    badges: {id: 'rr.setup.badges.name', defaultMessage: 'Badges'},
    confirm: {id: 'rr.setup.confirm.name', defaultMessage: 'Review'},
};

const QUESTIONS: Record<SetupRow | 'confirm', {id: string; defaultMessage: string}> = {
    channel: {id: 'rr.setup.channel.question', defaultMessage: 'Which channel should public recognitions go to?'},
    values: {id: 'rr.setup.values.question', defaultMessage: 'Which values should people attach to a recognition?'},
    points: {id: 'rr.setup.points.question', defaultMessage: 'Use points?'},
    badges: {id: 'rr.setup.badges.question', defaultMessage: 'Add the starter badges?'},
    confirm: {id: 'rr.setup.confirm.question', defaultMessage: 'Save these?'},
};

const HELPS: Record<SetupRow | 'confirm', {id: string; defaultMessage: string}> = {
    channel: {id: 'rr.setup.channel.help', defaultMessage: 'Pick a public channel everyone reads. If you skip this, a recognition is posted where it was sent.'},
    values: {id: 'rr.setup.values.help', defaultMessage: 'Pick from the examples. You can edit them and add your own in the Company values tab.'},
    points: {id: 'rr.setup.points.help', defaultMessage: 'Lets people send points with a recognition and exchange them for rewards.'},
    badges: {id: 'rr.setup.badges.help', defaultMessage: 'Badges people can attach to a recognition. Every team on the server shares them.'},
    confirm: {id: 'rr.setup.confirm.help', defaultMessage: 'You can change all of it in the tabs afterwards.'},
};

const STATES: Partial<Record<TaskState, {id: string; defaultMessage: string}>> = {
    saving: {id: 'rr.setup.state.saving', defaultMessage: 'Saving…'},
    done: {id: 'rr.setup.state.done', defaultMessage: 'Saved'},
    failed: {id: 'rr.setup.state.failed', defaultMessage: "Couldn't save"},
};

// ROW_TASK is the task that saves a summary line.
const ROW_TASK: Record<SetupRow, SetupTask> = {channel: 'settings', values: 'values', points: 'settings', badges: 'badges'};

const CHANNEL_ID = 'rr-setup-channel';
const TITLE_ID = 'rr-setup-title';
const HELP_ID = 'rr-setup-help';
const HINT_ID = 'rr-setup-hint';

const SetupWizard = ({settings, channelOptions, onChannelQuery, examples, starter, renderEmoji, progress, problems, onEdit, onFinish, onLater, onOpenTab}: Props) => {
    const intl = useIntl();
    const [step, setStep] = useState(0);
    const [skipped, setSkipped] = useState<Set<SetupRow>>(() => new Set());
    const [channel, setChannel] = useState<{id: string; label: string} | null>(() => {
        const saved = settings.recognition_channel;
        return saved ? {id: saved.id, label: saved.display_name || saved.id} : null;
    });
    const [valueKeys, setValueKeys] = useState<Set<string>>(() => new Set(examples.filter((e) => !e.exists).map((e) => e.key)));
    const [points, setPoints] = useState(Boolean(settings.points?.enabled));
    const [addBadges, setAddBadges] = useState(true);
    const question = useRef<HTMLHeadingElement>(null);

    const missingBadges = starter.badges.filter((b) => !b.exists);
    const finished = progress !== null && setupFinished(progress);
    const failed = progress !== null && setupFailed(progress);
    const saving = progress !== null && Object.values(progress).includes('saving');
    const current = (step < STEPS.length ? STEPS[step] : 'confirm') as SetupRow | 'confirm';

    // Reading follows the steps: each one starts at its question.
    const firstRender = useRef(true);
    useEffect(() => {
        if (firstRender.current) {
            firstRender.current = false;
            return;
        }
        question.current?.focus();
    }, [step, finished]);

    const choices: SetupChoices = {
        channel: skipped.has('channel') ? null : channel,
        values: skipped.has('values') ? [] : examples.filter((e) => !e.exists && valueKeys.has(e.key)).map(({key, emoji, name, description}) => ({key, emoji, name, description})),
        points: skipped.has('points') || !settings.points ? null : points,
        badges: !skipped.has('badges') && addBadges && missingBadges.length > 0,
    };

    const go = (row: SetupRow, skip: boolean) => {
        setSkipped((now) => {
            const next = new Set(now);
            if (skip) {
                next.add(row);
            } else {
                next.delete(row);
            }
            return next;
        });
        setStep((s) => s + 1);
    };

    const canGoOn: Record<SetupRow, boolean> = {
        channel: channel !== null,
        values: true,
        points: true,
        badges: starter.state === 'ready',
    };

    const header = (
        <div className='RecognitionAdmin__setupHeader'>
            <div>
                <h2
                    id={TITLE_ID}
                    className='RecognitionAdmin__setupTitle'
                >
                    <FormattedMessage
                        id='rr.setup.title'
                        defaultMessage='Set up recognition'
                    />
                </h2>
                <p className='RecognitionAdmin__setupIntro'>
                    <FormattedMessage
                        id='rr.setup.intro'
                        defaultMessage='Five steps. Everything is saved at the end, and you can change it all later.'
                    />
                </p>
            </div>
            {!finished && !saving && (
                <button
                    type='button'
                    className='btn btn-tertiary btn-sm'
                    onClick={onLater}
                >
                    <FormattedMessage
                        id='rr.setup.later'
                        defaultMessage='Do this later'
                    />
                </button>
            )}
        </div>
    );

    if (finished) {
        const more: Array<{tab: AdminTab; id: string; defaultMessage: string}> = [
            {tab: 'settings', id: 'rr.setup.done.settings', defaultMessage: 'Set notifications and managers'},
            {tab: 'celebrations', id: 'rr.setup.done.celebrations', defaultMessage: 'Birthdays and work anniversaries'},
            {tab: 'awards', id: 'rr.setup.done.awards', defaultMessage: 'Set up awards'},
            {tab: 'rewards', id: 'rr.setup.done.rewards', defaultMessage: 'Add rewards'},
        ];
        return (
            <section
                className='RecognitionAdmin__setup'
                aria-labelledby={TITLE_ID}
            >
                {header}
                <h3
                    ref={question}
                    tabIndex={-1}
                    className='RecognitionAdmin__setupQuestion'
                >
                    <FormattedMessage
                        id='rr.setup.done.title'
                        defaultMessage='Setup is done'
                    />
                </h3>
                <p className='RecognitionAdmin__setupHelp'>
                    <FormattedMessage
                        id='rr.setup.done.send'
                        defaultMessage='Send the first recognition: type {command} in a channel.'
                        values={{
                            command: (
                                <code
                                    key='command'
                                    translate='no'
                                >
                                    {intl.locale.startsWith('ko') ? '/칭찬 @이름 내용' : '/kudos @name message'}
                                </code>
                            ),
                        }}
                    />
                </p>
                <p className='RecognitionAdmin__setupHelp'>
                    <FormattedMessage
                        id='rr.setup.done.more'
                        defaultMessage='There is more you can set.'
                    />
                </p>
                <ul className='RecognitionAdmin__setupNext'>
                    {more.map((m) => (
                        <li key={m.tab}>
                            <button
                                type='button'
                                className='btn btn-tertiary'
                                onClick={() => onOpenTab(m.tab)}
                            >
                                <FormattedMessage
                                    id={m.id}
                                    defaultMessage={m.defaultMessage}
                                />
                            </button>
                        </li>
                    ))}
                </ul>
                <div className='RecognitionAdmin__setupActions'>
                    <button
                        type='button'
                        className='btn btn-primary'
                        onClick={() => onOpenTab('settings')}
                    >
                        <FormattedMessage
                            id='rr.setup.done.open'
                            defaultMessage='Go to recognition settings'
                        />
                    </button>
                </div>
            </section>
        );
    }

    let body: React.ReactNode;
    if (current === 'channel') {
        body = (
            <div className='RecognitionAdmin__setupField'>
                <label
                    className='RecognitionAdmin__label'
                    htmlFor={CHANNEL_ID}
                >
                    <FormattedMessage {...NAMES.channel}/>
                </label>
                <Combobox
                    id={CHANNEL_ID}
                    selectedLabel={channel?.label ?? ''}
                    selectedValue={channel?.id ?? ''}
                    options={channelOptions}
                    onQueryChange={onChannelQuery}
                    onSelect={(value) => {
                        const option = channelOptions.find((o) => o.value === value);
                        setChannel(option ? {id: option.value, label: option.label} : null);
                    }}
                    emptyText={intl.formatMessage({id: 'rr.setup.channel.empty', defaultMessage: 'No public channel matches.'})}
                    describedBy={HELP_ID}
                />
                {channel === null && (
                    <p
                        id={HINT_ID}
                        className='RecognitionAdmin__setupHint'
                    >
                        <FormattedMessage
                            id='rr.setup.channel.pick'
                            defaultMessage='Pick a channel to go on. To decide later, press Skip.'
                        />
                    </p>
                )}
            </div>
        );
    } else if (current === 'values') {
        body = (
            <ul className='RecognitionAdmin__setupChoices'>
                {examples.map((e) => (
                    <li key={e.key}>
                        <label className={e.exists ? 'RecognitionAdmin__setupChoice is-there' : 'RecognitionAdmin__setupChoice'}>
                            <input
                                type='checkbox'
                                checked={!e.exists && valueKeys.has(e.key)}
                                disabled={e.exists}
                                onChange={() => setValueKeys((now) => {
                                    const next = new Set(now);
                                    if (next.has(e.key)) {
                                        next.delete(e.key);
                                    } else {
                                        next.add(e.key);
                                    }
                                    return next;
                                })}
                            />
                            <span
                                className='RecognitionAdmin__setupEmoji'
                                aria-hidden='true'
                            >{renderEmoji(e.emoji)}</span>
                            <span className='RecognitionAdmin__setupChoiceText'>
                                <span className='RecognitionAdmin__setupChoiceName'>{e.name}</span>
                                <span className='RecognitionAdmin__setupChoiceDetail'>
                                    {e.exists ? (
                                        <FormattedMessage
                                            id='rr.setup.values.exists'
                                            defaultMessage='Already there'
                                        />
                                    ) : e.description}
                                </span>
                            </span>
                        </label>
                    </li>
                ))}
            </ul>
        );
    } else if (current === 'points') {
        body = (
            <div
                className='RecognitionAdmin__setupChoices'
                role='radiogroup'
                aria-labelledby='rr-setup-question'
            >
                <label className='RecognitionAdmin__setupChoice'>
                    <input
                        type='radio'
                        name='rr-setup-points'
                        checked={!points}
                        onChange={() => setPoints(false)}
                    />
                    <span className='RecognitionAdmin__setupChoiceText'>
                        <span className='RecognitionAdmin__setupChoiceName'>
                            <FormattedMessage
                                id='rr.setup.points.off'
                                defaultMessage="Don't use points"
                            />
                        </span>
                    </span>
                </label>
                <label className='RecognitionAdmin__setupChoice'>
                    <input
                        type='radio'
                        name='rr-setup-points'
                        checked={points}
                        onChange={() => setPoints(true)}
                    />
                    <span className='RecognitionAdmin__setupChoiceText'>
                        <span className='RecognitionAdmin__setupChoiceName'>
                            <FormattedMessage
                                id='rr.setup.points.on'
                                defaultMessage='Use points'
                            />
                        </span>
                        {points && (
                            <span className='RecognitionAdmin__setupChoiceDetail'>
                                <FormattedMessage
                                    id='rr.setup.points.on_help'
                                    defaultMessage='The monthly allowance and the won value are set in the Settings tab. It starts with the defaults.'
                                />
                            </span>
                        )}
                    </span>
                </label>
            </div>
        );
    } else if (current === 'badges') {
        let state: React.ReactNode = null;
        if (starter.state === 'loading') {
            state = (
                <p className='RecognitionAdmin__setupHelp'>
                    <FormattedMessage
                        id='rr.setup.badges.loading'
                        defaultMessage='Loading the badges…'
                    />
                </p>
            );
        } else if (starter.state === 'failed') {
            state = (
                <p
                    className='RecognitionAdmin__setupHelp'
                    role='alert'
                >
                    <FormattedMessage
                        id='rr.setup.badges.load_failed'
                        defaultMessage="Couldn't load the badges. Skip this step and try again later."
                    />
                </p>
            );
        } else if (missingBadges.length === 0) {
            state = (
                <p className='RecognitionAdmin__setupHelp'>
                    <FormattedMessage
                        id='rr.setup.badges.all_exist'
                        defaultMessage='The starter badges are already there.'
                    />
                </p>
            );
        } else {
            state = (
                <label className='RecognitionAdmin__setupChoice'>
                    <input
                        type='checkbox'
                        checked={addBadges}
                        onChange={() => setAddBadges((now) => !now)}
                    />
                    <span className='RecognitionAdmin__setupChoiceText'>
                        <span className='RecognitionAdmin__setupChoiceName'>
                            <FormattedMessage
                                id='rr.setup.badges.add'
                                defaultMessage='Add starter badges ({count, number})'
                                values={{count: missingBadges.length}}
                            />
                        </span>
                    </span>
                </label>
            );
        }
        body = (
            <>
                {starter.badges.length > 0 && (
                    <ul className='RecognitionAdmin__setupBadges'>
                        {starter.badges.map((b) => (
                            <li
                                key={b.key}
                                className={b.exists ? 'RecognitionAdmin__setupBadge is-there' : 'RecognitionAdmin__setupBadge'}
                            >
                                <span
                                    className='RecognitionAdmin__setupEmoji'
                                    aria-hidden='true'
                                >{renderEmoji(b.emoji)}</span>
                                <span className='RecognitionAdmin__setupChoiceText'>
                                    <span className='RecognitionAdmin__setupChoiceName'>{b.name}</span>
                                    <span className='RecognitionAdmin__setupChoiceDetail'>
                                        {b.exists ? (
                                            <FormattedMessage
                                                id='rr.setup.values.exists'
                                                defaultMessage='Already there'
                                            />
                                        ) : b.description}
                                    </span>
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
                {state}
            </>
        );
    } else {
        const later = (
            <FormattedMessage
                id='rr.setup.confirm.later'
                defaultMessage='Later'
            />
        );
        let pointsText: React.ReactNode = later;
        if (choices.points === true) {
            pointsText = (
                <FormattedMessage
                    id='rr.setup.confirm.points_on'
                    defaultMessage='Use points'
                />
            );
        } else if (choices.points === false) {
            pointsText = (
                <FormattedMessage
                    id='rr.setup.confirm.points_off'
                    defaultMessage="Don't use points"
                />
            );
        }
        let badgesText: React.ReactNode = later;
        if (choices.badges) {
            badgesText = (
                <FormattedMessage
                    id='rr.setup.confirm.badges'
                    defaultMessage='Add starter badges ({count, number})'
                    values={{count: missingBadges.length}}
                />
            );
        } else if (starter.state === 'ready' && missingBadges.length === 0) {
            badgesText = (
                <FormattedMessage
                    id='rr.setup.badges.all_exist'
                    defaultMessage='The starter badges are already there.'
                />
            );
        }
        let valuesText: React.ReactNode = later;
        if (choices.values.length > 0) {
            valuesText = (
                <FormattedMessage
                    id='rr.setup.confirm.values'
                    defaultMessage='Add {count, number}: {names}'
                    values={{count: choices.values.length, names: choices.values.map((v) => v.name).join(', ')}}
                />
            );
        } else if (examples.length > 0 && examples.every((e) => e.exists)) {
            valuesText = (
                <FormattedMessage
                    id='rr.setup.values.all_exist'
                    defaultMessage='The example values are already there.'
                />
            );
        }

        // A reason is shown once, on the first line its task saves.
        const told = new Set<SetupTask>();
        const rows: Array<{row: SetupRow; text: React.ReactNode}> = [
            {
                row: 'channel',
                text: choices.channel ? (
                    <FormattedMessage
                        id='rr.setup.confirm.channel'
                        defaultMessage='Post in {name}'
                        values={{name: choices.channel.label}}
                    />
                ) : later,
            },
            {row: 'values', text: valuesText},
            {row: 'points', text: pointsText},
            {row: 'badges', text: badgesText},
        ];
        body = (
            <ul className='RecognitionAdmin__setupRows'>
                {rows.map(({row, text}) => {
                    const state = progress ? rowState(row, choices, progress) : 'idle';
                    const label = STATES[state];
                    const task = ROW_TASK[row];
                    const why = state === 'failed' && !told.has(task) ? problems?.[task] : undefined;
                    if (why) {
                        told.add(task);
                    }
                    return (
                        <li
                            key={row}
                            className='RecognitionAdmin__setupRow'
                        >
                            <span className='RecognitionAdmin__setupRowName'>
                                <FormattedMessage {...NAMES[row]}/>
                            </span>
                            <span className='RecognitionAdmin__setupRowValue'>{text}</span>
                            <span
                                className={`RecognitionAdmin__setupState is-${state}`}
                                aria-live='polite'
                            >
                                {state === 'done' && <Icon name='check'/>}
                                {state === 'failed' && <Icon name='alert'/>}
                                {label && <span><FormattedMessage {...label}/></span>}
                            </span>
                            {why && <span className='RecognitionAdmin__setupWhy'>{why}</span>}
                        </li>
                    );
                })}
            </ul>
        );
    }

    let actions: React.ReactNode;
    if (current === 'confirm') {
        let finishLabel = (
            <FormattedMessage
                id='rr.setup.finish'
                defaultMessage='Finish setup'
            />
        );
        if (saving) {
            finishLabel = (
                <FormattedMessage
                    id='rr.setup.saving'
                    defaultMessage='Saving…'
                />
            );
        } else if (failed) {
            finishLabel = (
                <FormattedMessage
                    id='rr.setup.retry'
                    defaultMessage='Try the failed ones again'
                />
            );
        }
        actions = (
            <>
                <button
                    type='button'
                    className='btn btn-primary'
                    disabled={saving}
                    onClick={() => onFinish(choices)}
                >
                    {finishLabel}
                </button>
                {!saving && (progress === null || failed) && (
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={() => {
                            if (progress !== null) {
                                onEdit?.();
                            }
                            setStep((s) => s - 1);
                        }}
                    >
                        <FormattedMessage
                            id='rr.setup.back'
                            defaultMessage='Back'
                        />
                    </button>
                )}
            </>
        );
    } else {
        actions = (
            <>
                <button
                    type='button'
                    className='btn btn-primary'
                    disabled={!canGoOn[current]}
                    aria-describedby={current === 'channel' && channel === null ? HINT_ID : undefined}
                    onClick={() => go(current, false)}
                >
                    <FormattedMessage
                        id='rr.setup.next'
                        defaultMessage='Next'
                    />
                </button>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={() => go(current, true)}
                >
                    <FormattedMessage
                        id='rr.setup.skip'
                        defaultMessage='Skip'
                    />
                </button>
                {step > 0 && (
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={() => setStep((s) => s - 1)}
                    >
                        <FormattedMessage
                            id='rr.setup.back'
                            defaultMessage='Back'
                        />
                    </button>
                )}
            </>
        );
    }

    return (
        <section
            className='RecognitionAdmin__setup'
            aria-labelledby={TITLE_ID}
        >
            {header}
            <p className='RecognitionAdmin__setupStep'>
                <span>
                    <FormattedMessage
                        id='rr.setup.step'
                        defaultMessage='{current} / {total}'
                        values={{current: step + 1, total: TOTAL}}
                    />
                </span>
                <span><FormattedMessage {...NAMES[current]}/></span>
            </p>
            <div
                className='RecognitionAdmin__setupBar'
                aria-hidden='true'
            >
                {Array.from({length: TOTAL}, (_, i) => (
                    <span
                        key={i}
                        className={i <= step ? 'is-done' : undefined}
                    />
                ))}
            </div>
            <h3
                id='rr-setup-question'
                ref={question}
                tabIndex={-1}
                className='RecognitionAdmin__setupQuestion'
            >
                <FormattedMessage {...QUESTIONS[current]}/>
            </h3>
            <p
                id={HELP_ID}
                className='RecognitionAdmin__setupHelp'
            >
                <FormattedMessage {...HELPS[current]}/>
            </p>
            <div className='RecognitionAdmin__setupBody'>
                {body}
            </div>
            {failed && !saving && (
                <p
                    className='RecognitionAdmin__setupFailed'
                    role='alert'
                >
                    <FormattedMessage
                        id='rr.setup.failed'
                        defaultMessage="Some of it couldn't be saved. What was saved stays."
                    />
                </p>
            )}
            <div className='RecognitionAdmin__setupActions'>
                {actions}
            </div>
        </section>
    );
};

// SetupReopen is shown over the settings while they were never saved: the way back to the steps.
export const SetupReopen = ({onOpen}: {onOpen: () => void}) => (
    <div className='RecognitionAdmin__setupReopen'>
        <span>
            <FormattedMessage
                id='rr.setup.reopen'
                defaultMessage="The settings haven't been saved yet."
            />
        </span>
        <button
            type='button'
            className='btn btn-tertiary btn-sm'
            onClick={onOpen}
        >
            <FormattedMessage
                id='rr.setup.reopen.open'
                defaultMessage='Open the setup steps'
            />
        </button>
    </div>
);

export default SetupWizard;
