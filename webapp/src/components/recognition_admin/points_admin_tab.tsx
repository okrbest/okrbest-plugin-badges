import type Client from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import {navigateTo} from 'utils/history';

import type {AdjustmentResult, AdminPointEntry, PersonPoints} from 'types/recognition';

import {AdjustDialog} from './adjust_dialog';
import Combobox from './combobox';
import {displayName, managerOptions, usePeopleSearch} from './people_field';
import type {UserLike} from './people_field';

import {sitePath} from '../recognition_panel/panel_item';

// Points tab of the recognition admin screen (specs/019-audit-adjustment/contracts/ui.md §1).
// A team admin finds one member first; there is no ranking or summary of the whole team.

type Person = {id: string; name: string; username: string};

type History = {
    state: 'loading' | 'error' | 'ready';
    points: PersonPoints | null;
    moreFailed: boolean;
};

type Props = {
    client: Client;
    teamID: string;

    // nameOf names a sender or an admin; loadNames asks for the people it does not know.
    nameOf: (userID: string) => string;
    loadNames: (userIDs: string[]) => void;
};

const PERSON_INPUT_ID = 'rr-points-person';

// showsName says whether an entry's line names its actor: an admin adjustment, or a recognition
// or its cancel when it is not a thank-you message (FR-004).
const showsName = (e: AdminPointEntry) => e.kind === 'adjustment' ||
    ((e.kind === 'recognition' || e.kind === 'recognition_cancel') && !e.private);

const PointsAdminTab = ({client, teamID, nameOf, loadNames}: Props) => {
    const intl = useIntl();
    const search = usePeopleSearch(teamID);
    const [person, setPerson] = useState<Person | null>(null);
    const [history, setHistory] = useState<History>({state: 'loading', points: null, moreFailed: false});
    const latest = useRef(0);
    const [adjusting, setAdjusting] = useState(false);
    const [announcement, setAnnouncement] = useState('');
    const opener = useRef<HTMLButtonElement>(null);
    const wasAdjusting = useRef(false);

    // The dialog gives focus back to the button that opened it (018 dialog rule).
    useEffect(() => {
        if (wasAdjusting.current && !adjusting) {
            opener.current?.focus();
        }
        wasAdjusting.current = adjusting;
    }, [adjusting]);

    const adjusted = (result: AdjustmentResult, message: string) => {
        setHistory((h) => (h.points ? {
            ...h,
            points: {...h.points, balance: result.balance, redeemable: result.redeemable, entries: [result.entry, ...h.points.entries]},
        } : h));
        setAdjusting(false);
        setAnnouncement(message);
    };

    const load = useCallback(async (p: Person) => {
        const n = ++latest.current;
        setHistory({state: 'loading', points: null, moreFailed: false});
        try {
            const points = await client.getPersonPoints(teamID, p.id, '');
            if (n === latest.current) {
                setHistory({state: 'ready', points, moreFailed: false});
            }
        } catch {
            if (n === latest.current) {
                setHistory({state: 'error', points: null, moreFailed: false});
            }
        }
    }, [client, teamID]);

    const entries = history.points?.entries;
    useEffect(() => {
        const ids = Array.from(new Set((entries ?? []).filter(showsName).map((e) => e.actor_id).filter((id): id is string => Boolean(id))));
        if (ids.length > 0) {
            loadNames(ids.sort());
        }
    }, [entries, loadNames]);

    const choose = (userID: string) => {
        const user = search.found.find((u: UserLike) => u.id === userID);
        if (!user) {
            return;
        }
        const next = {id: user.id, name: displayName(user), username: user.username};
        setPerson(next);
        load(next);
    };

    const more = async () => {
        const points = history.points;
        if (!person || !points) {
            return;
        }
        const n = latest.current;
        try {
            const next = await client.getPersonPoints(teamID, person.id, points.next_cursor);
            if (n === latest.current) {
                setHistory({state: 'ready', points: {...next, entries: [...points.entries, ...next.entries]}, moreFailed: false});
            }
        } catch {
            if (n === latest.current) {
                setHistory((h) => ({...h, moreFailed: true}));
            }
        }
    };

    const pointsText = (n: number) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(n)});
    const unknown = () => intl.formatMessage({id: 'rr.points.unknown_person', defaultMessage: 'Unknown user'});
    const nameFor = (id: string | null) => (id && nameOf(id)) || unknown();

    const entryText = (e: AdminPointEntry): string => {
        switch (e.kind) {
        case 'redemption':
            return intl.formatMessage({id: 'rr.points.entry_redemption', defaultMessage: 'Reward: {name}'}, {name: e.reward_name ?? ''});
        case 'redemption_refund':
            return intl.formatMessage({id: 'rr.points.entry_refund', defaultMessage: 'Refund: {name}'}, {name: e.reward_name ?? ''});
        case 'adjustment':
            return intl.formatMessage({id: 'rr.points_admin.entry_adjustment', defaultMessage: 'Admin adjustment · {name}'}, {name: nameFor(e.actor_id)});
        case 'recognition_cancel':
            if (e.private) {
                return intl.formatMessage({id: 'rr.points_admin.entry_thanks_cancel', defaultMessage: 'Thank-you message canceled'});
            }
            return intl.formatMessage({id: 'rr.points_admin.entry_cancel', defaultMessage: 'Recognition canceled · {name}'}, {name: nameFor(e.actor_id)});
        default:
            if (e.private) {
                return intl.formatMessage({id: 'rr.points_admin.entry_thanks', defaultMessage: 'Thank-you message'});
            }
            return intl.formatMessage({id: 'rr.points_admin.entry_recognition', defaultMessage: 'Recognition · {name}'}, {name: nameFor(e.actor_id)});
        }
    };

    const entryRow = (e: AdminPointEntry) => {
        const sign = e.delta < 0 ? '\u2212' : '+';
        const link = e.permalink;
        return (
            <li
                key={e.id}
                className='PointsAdminTab__entry'
            >
                <time
                    className='PointsAdminTab__time'
                    dateTime={new Date(e.created_at).toISOString()}
                >
                    {intl.formatDate(e.created_at, {month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit'})}
                </time>
                <span className='PointsAdminTab__what'>
                    <span>{entryText(e)}</span>
                    {link && (
                        <a
                            href={link}
                            onClick={(ev) => {
                                if (ev.button !== 0 || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) {
                                    return;
                                }
                                ev.preventDefault();
                                navigateTo(sitePath(link, ''));
                            }}
                        >
                            {intl.formatMessage({id: 'rr.points_admin.view_card', defaultMessage: 'View card'})}
                        </a>
                    )}
                    {e.kind === 'adjustment' && e.reason && (
                        <span className='PointsAdminTab__reason'>
                            {intl.formatMessage({id: 'rr.points_admin.reason', defaultMessage: 'Reason: {reason}'}, {reason: e.reason})}
                        </span>
                    )}
                </span>
                <span className='PointsAdminTab__delta'>{sign + pointsText(Math.abs(e.delta))}</span>
            </li>
        );
    };

    let body: React.ReactNode;
    if (!person) {
        body = (
            <p className='RecognitionAdmin__help'>
                <FormattedMessage
                    id='rr.points_admin.pick_first'
                    defaultMessage='Find a member to see their balance and point history.'
                />
            </p>
        );
    } else if (history.state === 'loading') {
        body = (
            <div
                className='RecognitionAdmin__skeleton'
                aria-hidden='true'
            >
                <span/>
                <span/>
                <span/>
            </div>
        );
    } else if (history.state === 'error' || !history.points) {
        body = (
            <div className='RecognitionAdmin__notice'>
                <p>
                    <FormattedMessage
                        id='rr.points_admin.load_failed'
                        defaultMessage="Couldn't load the point history."
                    />
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={() => load(person)}
                >
                    <FormattedMessage
                        id='rr.admin.retry'
                        defaultMessage='Try again'
                    />
                </button>
            </div>
        );
    } else {
        const points = history.points;
        body = (
            <>
                <div className='PointsAdminTab__summary'>
                    <span className='PointsAdminTab__person'>{`${person.name} (@${person.username})`}</span>
                    <span className='PointsAdminTab__balance'>
                        {intl.formatMessage(
                            {id: 'rr.points_admin.balance', defaultMessage: 'Balance {balance} · Available now {redeemable}'},
                            {balance: pointsText(points.balance), redeemable: pointsText(points.redeemable)},
                        )}
                    </span>
                    <button
                        ref={opener}
                        type='button'
                        className='btn btn-tertiary PointsAdminTab__adjust'
                        onClick={() => setAdjusting(true)}
                    >
                        <FormattedMessage
                            id='rr.points_admin.adjust'
                            defaultMessage='Adjust points'
                        />
                    </button>
                </div>
                {adjusting && (
                    <AdjustDialog
                        client={client}
                        teamID={teamID}
                        person={{id: person.id, name: person.name}}
                        balance={points.balance}
                        redeemable={points.redeemable}
                        onClose={() => setAdjusting(false)}
                        onDone={adjusted}
                    />
                )}
                {points.entries.length === 0 ? (
                    <p className='RecognitionAdmin__help'>
                        <FormattedMessage
                            id='rr.points_admin.empty'
                            defaultMessage='No point history yet.'
                        />
                    </p>
                ) : (
                    <ul
                        className='PointsAdminTab__entries'
                        aria-label={intl.formatMessage({id: 'rr.points_admin.entries_label', defaultMessage: 'Point history of {name}'}, {name: person.name})}
                    >
                        {points.entries.map(entryRow)}
                    </ul>
                )}
                {history.moreFailed && (
                    <p
                        className='RecognitionAdmin__fieldError'
                        role='alert'
                    >
                        <FormattedMessage
                            id='rr.points_admin.more_failed'
                            defaultMessage="Couldn't load more history."
                        />
                    </p>
                )}
                {points.next_cursor && (
                    <button
                        type='button'
                        className='btn btn-tertiary PointsAdminTab__more'
                        onClick={more}
                    >
                        <FormattedMessage
                            id='rr.points_admin.more'
                            defaultMessage='Show more'
                        />
                    </button>
                )}
            </>
        );
    }

    return (
        <div className='PointsAdminTab'>
            <p
                className='sr-only'
                role='status'
                aria-live='polite'
            >{announcement}</p>
            <section
                className='PointsAdminTab__section'
                aria-labelledby='rr-points-person-heading'
            >
                <h2
                    id='rr-points-person-heading'
                    className='RecognitionAdmin__sectionTitle'
                >
                    <FormattedMessage
                        id='rr.points_admin.person_heading'
                        defaultMessage='Member points'
                    />
                </h2>
                <div className='RecognitionAdmin__field'>
                    <label
                        className='RecognitionAdmin__label'
                        htmlFor={PERSON_INPUT_ID}
                    >
                        <FormattedMessage
                            id='rr.points_admin.person_label'
                            defaultMessage='Find a member'
                        />
                    </label>
                    <Combobox
                        id={PERSON_INPUT_ID}
                        selectedLabel={person ? `${person.name} (@${person.username})` : ''}
                        selectedValue={person?.id ?? ''}
                        options={managerOptions(search.found, [])}
                        onQueryChange={search.onQuery}
                        onSelect={choose}
                        emptyText={intl.formatMessage({id: 'rr.points_admin.person_empty', defaultMessage: 'No matching members.'})}
                    />
                </div>
                {body}
            </section>
        </div>
    );
};

export default PointsAdminTab;
