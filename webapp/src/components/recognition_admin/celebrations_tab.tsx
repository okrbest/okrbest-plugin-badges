import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import type {IntlShape} from 'react-intl';

import {Client4} from 'mattermost-redux/client';

import type {Birthday, CelebrationMember, CelebrationUpcoming, CelebrationsTab as TabData} from 'types/recognition';

import CelebrationImport from './celebration_import';
import CelebrationModal, {datesOf, draftOf, errorFieldID} from './celebration_modal';
import type {DatesDraft, DatesErrors} from './celebration_modal';
import Icon from './icons';
import {displayName} from './people_field';
import {focusLater} from './settings_tab';

export type Person = {name: string; username: string};

// PeopleNames maps a user id to the name shown for them.
export type PeopleNames = Record<string, Person>;

export const deleteButtonID = (userID: string) => `rr-celebrations-delete-${userID}`;

const ids = {
    members: 'rr-celebrations-members',
    left: 'rr-celebrations-left',
    search: 'rr-celebrations-search',
};

// Names are asked for in parts so a large team stays within one request's limits.
const NAMES_PER_REQUEST = 100;

const utcDay = (iso: string) => new Date(`${iso}T00:00:00Z`);

// sortedMembers orders people by name in the reader's language; unknown names go last.
export function sortedMembers(members: CelebrationMember[], names: PeopleNames, locale: string): CelebrationMember[] {
    const collator = new Intl.Collator(locale);
    return [...members].sort((a, b) => {
        const x = names[a.user_id];
        const y = names[b.user_id];
        if (!x || !y) {
            return Number(!x) - Number(!y) || a.user_id.localeCompare(b.user_id);
        }
        return collator.compare(x.name, y.name) || collator.compare(x.username, y.username);
    });
}

function matches(person: Person | undefined, query: string): boolean {
    const q = query.trim().toLowerCase();
    if (!q) {
        return true;
    }
    return Boolean(person) && (person!.name.toLowerCase().includes(q) || person!.username.toLowerCase().includes(q));
}

const birthdayText = (intl: IntlShape, b: Birthday) => intl.formatDate(Date.UTC(2000, b.month - 1, b.day), {month: 'long', day: 'numeric', timeZone: 'UTC'});

const Missing = () => {
    const intl = useIntl();
    return (
        <>
            <span aria-hidden='true'>{'—'}</span>
            <span className='sr-only'>{intl.formatMessage({id: 'rr.celebrations.empty_value', defaultMessage: 'Not entered'})}</span>
        </>
    );
};

function upcomingText(intl: IntlShape, item: CelebrationUpcoming, name: string): string {
    const values = {name, years: item.years, weekday: intl.formatDate(utcDay(item.date), {weekday: 'long', timeZone: 'UTC'})};
    if (item.skipped === 'birthday_off') {
        return intl.formatMessage({id: 'rr.celebrations.upcoming.birthday_off', defaultMessage: "{name} — not posted: this person hasn't turned on birthday cards"}, values);
    }
    if (item.skipped === 'anniversary_off') {
        return intl.formatMessage({id: 'rr.celebrations.upcoming.anniversary_off', defaultMessage: '{name} — not posted: this person turned off anniversary cards'}, values);
    }
    const early = item.date !== item.post_date;
    if (item.kind === 'birthday') {
        return early ? intl.formatMessage({id: 'rr.celebrations.upcoming.birthday_early', defaultMessage: '{name} — birthday on {weekday}'}, values) : intl.formatMessage({id: 'rr.celebrations.upcoming.birthday', defaultMessage: '{name} — birthday'}, values);
    }
    return early ? intl.formatMessage({id: 'rr.celebrations.upcoming.anniversary_early', defaultMessage: '{name} — {years, plural, one {# year} other {# years}} at work on {weekday}'}, values) : intl.formatMessage({id: 'rr.celebrations.upcoming.anniversary', defaultMessage: '{name} — {years, plural, one {# year} other {# years}} at work'}, values);
}

type ConfirmProps = {
    name: string;
    busy: boolean;
    onKeep: () => void;
    onDelete: () => void;
};

const leftConfirmQuestion = 'rr-celebrations-left-confirm';

// LeftConfirm asks before deleting the dates of someone who left. The focus starts on
// keeping them; Esc keeps them too.
const LeftConfirm = ({name, busy, onKeep, onDelete}: ConfirmProps) => {
    const keep = useRef<HTMLButtonElement>(null);
    useEffect(() => {
        keep.current?.focus();
    }, []);
    return (
        <div
            className='RecognitionAdmin__confirm'
            role='group'
            aria-labelledby={leftConfirmQuestion}
            onKeyDown={(e) => {
                if (e.key === 'Escape') {
                    e.stopPropagation();
                    onKeep();
                }
            }}
        >
            <span id={leftConfirmQuestion}>
                <FormattedMessage
                    id='rr.celebrations.left.confirm'
                    defaultMessage='Delete the birthday and hire date of {name}?'
                    values={{name}}
                />
            </span>
            <button
                ref={keep}
                type='button'
                className='btn btn-tertiary btn-sm'
                onClick={onKeep}
            >
                <FormattedMessage
                    id='rr.celebrations.left.keep'
                    defaultMessage='Cancel'
                />
            </button>
            <button
                type='button'
                className='btn btn-danger btn-sm'

                // aria-disabled, not disabled: a disabled button would drop the focus while
                // the delete runs, and keep it lost if the delete fails.
                aria-disabled={busy || undefined}
                onClick={() => {
                    if (!busy) {
                        onDelete();
                    }
                }}
            >
                <FormattedMessage
                    id='rr.celebrations.left.delete_do'
                    defaultMessage='Delete'
                />
            </button>
        </div>
    );
};

type ViewProps = {
    data: TabData;
    names: PeopleNames;
    query: string;
    onQuery: (query: string) => void;
    busy: boolean;

    // announcement is read out by screen readers after a save or a delete.
    announcement: string;

    // notice is shown when a delete fails.
    notice: string;

    // confirming is the user id of the person who left whose delete is being asked about.
    confirming: string | null;
    onEdit: (member: CelebrationMember) => void;
    onAskDelete: (member: CelebrationMember) => void;
    onKeep: () => void;
    onDelete: (member: CelebrationMember) => void;
    onImport: () => void;
};

// CelebrationsView shows the celebrations tab (contracts/ui.md 3). It holds no data of its own.
export const CelebrationsView = (props: ViewProps) => {
    const intl = useIntl();
    const {data, names} = props;
    const nameOf = (id: string) => names[id]?.name ?? intl.formatMessage({id: 'rr.celebrations.unknown_user', defaultMessage: 'Unknown user'});
    const members = sortedMembers(data.members, names, intl.locale).filter((m) => matches(names[m.user_id], props.query));
    const left = sortedMembers(data.left, names, intl.locale);

    const person = (id: string) => (
        <>
            <span className='RecognitionAdmin__personName'>{nameOf(id)}</span>
            {names[id] && <span className='RecognitionAdmin__personNote'>{`@${names[id].username}`}</span>}
        </>
    );

    let upcoming: React.ReactNode;
    if (data.upcoming.length === 0) {
        upcoming = (
            <p className='RecognitionAdmin__help'>
                <FormattedMessage
                    id='rr.celebrations.upcoming.empty'
                    defaultMessage='No celebrations in the next 7 days.'
                />
            </p>
        );
    } else {
        upcoming = (
            <ul className='RecognitionAdmin__upcoming'>
                {data.upcoming.map((item) => (
                    <li
                        key={`${item.user_id}-${item.kind}-${item.date}`}
                        className={item.skipped ? 'RecognitionAdmin__upcomingItem is-skipped' : 'RecognitionAdmin__upcomingItem'}
                    >
                        <span className='RecognitionAdmin__upcomingDay'>
                            <FormattedMessage
                                id='rr.celebrations.upcoming.day'
                                defaultMessage='{date} ({weekday})'
                                values={{
                                    date: intl.formatDate(utcDay(item.post_date), {month: 'short', day: 'numeric', timeZone: 'UTC'}),
                                    weekday: intl.formatDate(utcDay(item.post_date), {weekday: 'short', timeZone: 'UTC'}),
                                }}
                            />
                        </span>
                        <span
                            className='RecognitionAdmin__upcomingEmoji'
                            aria-hidden='true'
                        >{item.kind === 'birthday' ? '🎂' : '🎉'}</span>
                        <span>{upcomingText(intl, item, nameOf(item.user_id))}</span>
                    </li>
                ))}
            </ul>
        );
    }

    const birthdays = data.members.filter((m) => m.birthday).length;
    const hires = data.members.filter((m) => m.hire_date).length;

    return (
        <section className='RecognitionAdmin__celebrationsTab'>
            <h2 className='RecognitionAdmin__sectionTitle'>
                <FormattedMessage
                    id='rr.celebrations.upcoming.heading'
                    defaultMessage='Coming up'
                />
            </h2>
            {data.paused && (
                <p className='RecognitionAdmin__paused'>
                    <Icon name='alert'/>
                    <span>
                        {data.paused === 'disabled' ? intl.formatMessage({id: 'rr.celebrations.paused.disabled', defaultMessage: 'Celebration cards are turned off.'}) : intl.formatMessage({id: 'rr.celebrations.paused.no_channel', defaultMessage: 'Choose a recognition channel so the cards can go up.'})}
                    </span>
                </p>
            )}
            {upcoming}

            <h2
                id={ids.members}
                className='RecognitionAdmin__sectionTitle RecognitionAdmin__celebrationsMembers'
                tabIndex={-1}
            >
                <FormattedMessage
                    id='rr.celebrations.members.heading'
                    defaultMessage='Members'
                />
            </h2>
            <p className='RecognitionAdmin__count'>
                <FormattedMessage
                    id='rr.celebrations.count'
                    defaultMessage='{members, plural, one {# member} other {# members}} · {birthdays, plural, one {# birthday} other {# birthdays}} · {hires, plural, one {# hire date} other {# hire dates}} entered'
                    values={{members: data.members.length, birthdays, hires}}
                />
            </p>
            <div className='RecognitionAdmin__toolbar'>
                <input
                    id={ids.search}
                    type='search'
                    className='form-control'
                    aria-label={intl.formatMessage({id: 'rr.celebrations.search', defaultMessage: 'Find by name'})}
                    placeholder={intl.formatMessage({id: 'rr.celebrations.search_placeholder', defaultMessage: 'Find by name…'})}
                    autoComplete='off'
                    value={props.query}
                    onChange={(e) => props.onQuery(e.target.value)}
                />
                <button
                    type='button'
                    className='btn btn-tertiary'
                    disabled={props.busy}
                    onClick={props.onImport}
                >
                    <FormattedMessage
                        id='rr.celebrations.import.open'
                        defaultMessage='Import CSV'
                    />
                </button>
            </div>
            {members.length === 0 ? (
                <p className='RecognitionAdmin__help'>
                    <FormattedMessage
                        id='rr.celebrations.no_match'
                        defaultMessage='No one matches.'
                    />
                </p>
            ) : (
                <table className='RecognitionAdmin__table'>
                    <thead>
                        <tr>
                            <th scope='col'>{intl.formatMessage({id: 'rr.celebrations.column.name', defaultMessage: 'Name'})}</th>
                            <th scope='col'>{intl.formatMessage({id: 'rr.celebrations.column.birthday', defaultMessage: 'Birthday'})}</th>
                            <th scope='col'>{intl.formatMessage({id: 'rr.celebrations.column.hire_date', defaultMessage: 'Hire date'})}</th>
                            <th scope='col'>
                                <span className='sr-only'>{intl.formatMessage({id: 'rr.celebrations.column.actions', defaultMessage: 'Actions'})}</span>
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {members.map((m) => (
                            <tr key={m.user_id}>
                                <td>{person(m.user_id)}</td>
                                <td>{m.birthday ? birthdayText(intl, m.birthday) : <Missing/>}</td>
                                <td className='RecognitionAdmin__tableNumber'>{m.hire_date ?? <Missing/>}</td>
                                <td className='RecognitionAdmin__tableAction'>
                                    <button
                                        type='button'
                                        className='RecognitionAdmin__textButton'
                                        disabled={props.busy}
                                        aria-label={intl.formatMessage({id: 'rr.celebrations.edit_one', defaultMessage: 'Edit {name}'}, {name: nameOf(m.user_id)})}
                                        onClick={() => props.onEdit(m)}
                                    >
                                        <FormattedMessage
                                            id='rr.celebrations.edit'
                                            defaultMessage='Edit'
                                        />
                                    </button>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}

            {left.length > 0 && (
                <details className='RecognitionAdmin__left'>
                    <summary id={ids.left}>
                        <FormattedMessage
                            id='rr.celebrations.left.heading'
                            defaultMessage='People who left ({count})'
                            values={{count: left.length}}
                        />
                    </summary>
                    <ul className='RecognitionAdmin__people'>
                        {left.map((m) => (
                            <li
                                key={m.user_id}
                                className='RecognitionAdmin__leftPerson'
                            >
                                <span>{person(m.user_id)}</span>
                                <span>{m.birthday ? birthdayText(intl, m.birthday) : <Missing/>}</span>
                                <span className='RecognitionAdmin__tableNumber'>{m.hire_date ?? <Missing/>}</span>
                                {props.confirming === m.user_id ? (
                                    <LeftConfirm
                                        name={nameOf(m.user_id)}
                                        busy={props.busy}
                                        onKeep={props.onKeep}
                                        onDelete={() => props.onDelete(m)}
                                    />
                                ) : (
                                    <button
                                        id={deleteButtonID(m.user_id)}
                                        type='button'
                                        className='RecognitionAdmin__textButton'
                                        disabled={props.busy}
                                        aria-label={intl.formatMessage({id: 'rr.celebrations.left.delete_one', defaultMessage: 'Delete dates for {name}'}, {name: nameOf(m.user_id)})}
                                        onClick={() => props.onAskDelete(m)}
                                    >
                                        <FormattedMessage
                                            id='rr.celebrations.left.delete'
                                            defaultMessage='Delete'
                                        />
                                    </button>
                                )}
                            </li>
                        ))}
                    </ul>
                </details>
            )}

            {props.notice && (
                <p
                    className='RecognitionAdmin__help'
                    role='status'
                >{props.notice}</p>
            )}
            <p
                className='sr-only'
                aria-live='polite'
            >{props.announcement}</p>
        </section>
    );
};

type TabProps = {
    client: Client;
    teamID: string;
};

type ModalState = {
    show: boolean;
    member: CelebrationMember | null;
    draft: DatesDraft;
    saving: boolean;
    fieldErrors: DatesErrors;
    formError: string;
};

const CLOSED_MODAL: ModalState = {
    show: false,
    member: null,
    draft: {month: '', day: '', hireDate: ''},
    saving: false,
    fieldErrors: {},
    formError: '',
};

// CelebrationsTab loads a team's celebration dates and saves changes to them.
const CelebrationsTab = ({client, teamID}: TabProps) => {
    const intl = useIntl();
    const [data, setData] = useState<TabData | null>(null);
    const [loadState, setLoadState] = useState<'loading' | 'error' | 'ready'>('loading');
    const [names, setNames] = useState<PeopleNames>({});
    const known = useRef(new Set<string>());
    const [query, setQuery] = useState('');
    const [busy, setBusy] = useState(false);
    const [announcement, setAnnouncement] = useState('');
    const [notice, setNotice] = useState('');
    const [confirming, setConfirming] = useState<string | null>(null);
    const [modal, setModal] = useState<ModalState>(CLOSED_MODAL);

    // importing counts the import dialogs opened, so each one starts empty.
    const [importing, setImporting] = useState({show: false, key: 0});
    const opener = useRef<HTMLElement | null>(null);

    // focusNext names the element to focus once the screen has drawn the change.
    const [focusNext, setFocusNext] = useState<string | null>(null);
    useEffect(() => {
        if (focusNext) {
            document.getElementById(focusNext)?.focus();
            setFocusNext(null);
        }
    }, [focusNext]);

    const loadNames = useCallback(async (next: TabData) => {
        const wanted = Array.from(new Set([...next.members, ...next.left, ...next.upcoming].map((m) => m.user_id))).filter((id) => !known.current.has(id));
        if (wanted.length === 0) {
            return;
        }
        wanted.forEach((id) => known.current.add(id));
        const parts: string[][] = [];
        for (let i = 0; i < wanted.length; i += NAMES_PER_REQUEST) {
            parts.push(wanted.slice(i, i + NAMES_PER_REQUEST));
        }
        try {
            const users = (await Promise.all(parts.map((part) => Client4.getProfilesByIds(part)))).flat();
            setNames((now) => {
                const merged = {...now};
                users.forEach((u) => {
                    merged[u.id] = {name: displayName(u), username: u.username};
                });
                return merged;
            });
        } catch {
            wanted.forEach((id) => known.current.delete(id));
        }
    }, []);

    const load = useCallback(async () => {
        try {
            const next = await client.getCelebrations(teamID);
            setData(next);
            setLoadState('ready');
            await loadNames(next);
        } catch {
            setLoadState('error');
        }
    }, [client, teamID, loadNames]);

    useEffect(() => {
        setLoadState('loading');
        load();
    }, [load]);

    if (loadState !== 'ready' || !data) {
        if (loadState === 'error') {
            return (
                <div className='RecognitionAdmin__notice'>
                    <p role='alert'>
                        <FormattedMessage
                            id='rr.celebrations.load_error'
                            defaultMessage="Couldn't load the celebration dates."
                        />
                    </p>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={() => {
                            setLoadState('loading');
                            load();
                        }}
                    >
                        <FormattedMessage
                            id='rr.admin.retry'
                            defaultMessage='Try again'
                        />
                    </button>
                </div>
            );
        }
        return (
            <div
                className='RecognitionAdmin__skeleton'
                aria-busy='true'
                aria-hidden='true'
            >
                <span/>
                <span/>
                <span/>
            </div>
        );
    }

    const nameOf = (id: string) => names[id]?.name ?? intl.formatMessage({id: 'rr.celebrations.unknown_user', defaultMessage: 'Unknown user'});

    const openModal = (member: CelebrationMember) => {
        opener.current = document.activeElement as HTMLElement | null;
        setModal({...CLOSED_MODAL, show: true, member, draft: draftOf(member)});
    };

    const showErrors = (errors: DatesErrors) => {
        setModal((m) => ({...m, saving: false, fieldErrors: errors}));
        const first = (['birthday', 'hire_date'] as const).find((key) => errors[key]);
        if (first) {
            focusLater(errorFieldID[first]);
        }
    };

    const onSubmit = async () => {
        const member = modal.member;
        if (!member) {
            return;
        }
        setModal((m) => ({...m, saving: true, fieldErrors: {}, formError: ''}));
        try {
            await client.saveCelebrationDates(teamID, member.user_id, datesOf(modal.draft));
            setAnnouncement(intl.formatMessage({id: 'rr.celebrations.result.saved', defaultMessage: 'Saved the dates for {name}.'}, {name: nameOf(member.user_id)}));
            setModal((m) => ({...m, show: false}));
            await load();
        } catch (err) {
            if (err instanceof RecognitionApiError && (err.body.field === 'birthday' || err.body.field === 'hire_date')) {
                showErrors({[err.body.field]: err.body.message});
                return;
            }
            const message = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body.message : intl.formatMessage({id: 'rr.celebrations.save_error', defaultMessage: "Couldn't save. Try again."});
            setModal((m) => ({...m, saving: false, formError: message}));
        }
    };

    const onDelete = async (member: CelebrationMember) => {
        setBusy(true);
        setNotice('');
        try {
            await client.saveCelebrationDates(teamID, member.user_id, {birthday: null, hire_date: null});
            setConfirming(null);
            setAnnouncement(intl.formatMessage({id: 'rr.celebrations.result.deleted', defaultMessage: 'Deleted the dates for {name}.'}, {name: nameOf(member.user_id)}));
            await load();
            setFocusNext(data.left.length > 1 ? ids.left : ids.members);
        } catch {
            setNotice(intl.formatMessage({id: 'rr.celebrations.delete_error', defaultMessage: "Couldn't delete. Try again."}));
        } finally {
            setBusy(false);
        }
    };

    return (
        <>
            <CelebrationsView
                data={data}
                names={names}
                query={query}
                onQuery={setQuery}
                busy={busy}
                announcement={announcement}
                notice={notice}
                confirming={confirming}
                onEdit={openModal}
                onAskDelete={(m) => {
                    setNotice('');
                    setConfirming(m.user_id);
                }}
                onKeep={() => {
                    const id = confirming;
                    setConfirming(null);
                    if (id) {
                        setFocusNext(deleteButtonID(id));
                    }
                }}
                onDelete={onDelete}
                onImport={() => {
                    opener.current = document.activeElement as HTMLElement | null;
                    setImporting((i) => ({show: true, key: i.key + 1}));
                }}
            />
            <CelebrationImport
                key={importing.key}
                show={importing.show}
                client={client}
                teamID={teamID}
                onApplied={(count) => {
                    setAnnouncement(intl.formatMessage({id: 'rr.celebrations.import.done', defaultMessage: 'Applied {count, plural, one {# person} other {# people}}.'}, {count}));
                    setImporting((i) => ({...i, show: false}));
                    load();
                }}
                onCancel={() => setImporting((i) => ({...i, show: false}))}
                onExited={() => opener.current?.focus()}
            />
            <CelebrationModal
                show={modal.show}
                name={modal.member ? nameOf(modal.member.user_id) : ''}
                draft={modal.draft}
                onChange={(draft) => setModal((m) => ({...m, draft, fieldErrors: {}, formError: ''}))}
                saving={modal.saving}
                fieldErrors={modal.fieldErrors}
                formError={modal.formError}
                onSubmit={onSubmit}
                onErrors={showErrors}
                onCancel={() => setModal((m) => ({...m, show: false}))}
                onExited={() => {
                    setModal(CLOSED_MODAL);
                    opener.current?.focus();
                }}
            />
        </>
    );
};

export default CelebrationsTab;
