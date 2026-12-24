import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import type {DepartedPage, DepartedPerson, PersonPoints} from 'types/recognition';

import {DepartedDialog} from './departed_dialog';
import PointEntryRow, {entryNames} from './point_entry_row';

// The people whose account is off or who left the team, with the points they still have
// (specs/022-departed-points/contracts/ui.md).

type Props = {
    client: Client;
    teamID: string;

    // nameOf names a person; loadNames asks for the people it does not know.
    nameOf: (userID: string) => string;
    loadNames: (userIDs: string[]) => void;

    // onSettled gets the sentence to announce after someone's points were settled.
    onSettled: (message: string) => void;
};

type ListState = {
    state: 'loading' | 'error' | 'ready';
    page: DepartedPage | null;
    moreFailed: boolean;
};

const Skeleton = () => (
    <div
        className='RecognitionAdmin__skeleton'
        aria-hidden='true'
    >
        <span/>
        <span/>
        <span/>
    </div>
);

const DepartedSection = ({client, teamID, nameOf, loadNames, onSettled}: Props) => {
    const intl = useIntl();
    const [list, setList] = useState<ListState>({state: 'loading', page: null, moreFailed: false});
    const latest = useRef(0);
    const heading = useRef<HTMLHeadingElement>(null);
    const [settling, setSettling] = useState<DepartedPerson | null>(null);
    const opener = useRef<HTMLButtonElement | null>(null);

    // focusNext is where focus goes once the dialog is gone.
    const focusNext = useRef<'opener' | 'heading' | null>(null);
    useEffect(() => {
        if (!settling && focusNext.current) {
            (focusNext.current === 'opener' ? opener : heading).current?.focus();
            focusNext.current = null;
        }
    }, [settling]);

    const load = useCallback(async () => {
        const n = ++latest.current;
        setList({state: 'loading', page: null, moreFailed: false});
        try {
            const page = await client.getDeparted(teamID, '');
            if (n === latest.current) {
                setList({state: 'ready', page, moreFailed: false});
            }
        } catch {
            if (n === latest.current) {
                setList({state: 'error', page: null, moreFailed: false});
            }
        }
    }, [client, teamID]);

    useEffect(() => {
        load();
    }, [load]);

    // reload reads the list again. The button that asked for it goes away, so focus moves to the
    // heading rather than being lost.
    const reload = () => {
        heading.current?.focus();
        load();
    };

    const items = list.page?.items;
    useEffect(() => {
        const ids = (items ?? []).map((p) => p.user_id);
        if (ids.length > 0) {
            loadNames(ids.sort());
        }
    }, [items, loadNames]);

    const more = async () => {
        const page = list.page;
        if (!page) {
            return;
        }
        const n = latest.current;
        try {
            const next = await client.getDeparted(teamID, page.next_cursor);
            if (n === latest.current) {
                // Someone may have left or been settled while the page was read.
                setList((l) => {
                    const shown = l.page?.items ?? [];
                    const known = new Set(shown.map((p) => p.user_id));
                    return {state: 'ready', page: {...next, items: [...shown, ...next.items.filter((p) => !known.has(p.user_id))]}, moreFailed: false};
                });
            }
        } catch {
            if (n === latest.current) {
                setList((l) => ({...l, moreFailed: true}));
            }
        }
    };

    const nameFor = (id: string | null) => (id && nameOf(id)) || intl.formatMessage({id: 'rr.points.unknown_person', defaultMessage: 'Unknown user'});

    const points = (n: number) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(n)});

    // amountOf is a balance, with what it is worth when the team has a won value.
    const amountOf = (p: DepartedPerson) => (p.krw_amount === null ? points(p.balance) : `${points(p.balance)} · ${intl.formatMessage({id: 'rr.audit.value.won', defaultMessage: '₩{won}'}, {won: intl.formatNumber(p.krw_amount)})}`);

    const closed = (stale: boolean) => {
        focusNext.current = stale ? 'heading' : 'opener';
        setSettling(null);
        if (stale) {
            load();
        }
    };

    const done = (person: DepartedPerson) => {
        focusNext.current = 'heading';
        setSettling(null);
        setList((l) => (l.page ? {...l, page: {...l.page, items: l.page.items.filter((p) => p.user_id !== person.user_id)}} : l));
        onSettled(intl.formatMessage({id: 'rr.departed.done', defaultMessage: 'Settled {points} of {name}.'}, {name: nameFor(person.user_id), points: points(person.balance)}));
    };

    let body: React.ReactNode;
    if (list.state === 'loading') {
        body = <Skeleton/>;
    } else if (list.state === 'error' || !list.page) {
        body = (
            <div className='RecognitionAdmin__notice'>
                <p role='alert'>
                    <FormattedMessage
                        id='rr.departed.load_failed'
                        defaultMessage="Couldn't load the list."
                    />
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={reload}
                >
                    <FormattedMessage
                        id='rr.admin.retry'
                        defaultMessage='Try again'
                    />
                </button>
            </div>
        );
    } else {
        const page = list.page;
        body = (
            <>
                {page.items.length === 0 && !page.next_cursor && (
                    <p className='RecognitionAdmin__help'>
                        <FormattedMessage
                            id='rr.departed.empty'
                            defaultMessage='No one who left has points.'
                        />
                    </p>
                )}
                {page.items.length > 0 && (
                    <ul
                        className='PointsAdminTab__entries'
                        aria-labelledby='rr-departed-heading'
                    >
                        {page.items.map((p) => (
                            <DepartedRow
                                key={p.user_id}
                                client={client}
                                teamID={teamID}
                                person={p}
                                amount={amountOf(p)}
                                nameFor={nameFor}
                                loadNames={loadNames}
                                onSettle={(button) => {
                                    opener.current = button;
                                    setSettling(p);
                                }}
                                onStale={reload}
                            />
                        ))}
                    </ul>
                )}
                {list.moreFailed && (
                    <p
                        className='RecognitionAdmin__fieldError'
                        role='alert'
                    >
                        <FormattedMessage
                            id='rr.departed.more_failed'
                            defaultMessage="Couldn't load more of the list."
                        />
                    </p>
                )}
                {page.next_cursor && <MoreButton onClick={more}/>}
            </>
        );
    }

    return (
        <section
            className='PointsAdminTab__section'
            aria-labelledby='rr-departed-heading'
        >
            <h2
                ref={heading}
                id='rr-departed-heading'
                className='RecognitionAdmin__sectionTitle'
                tabIndex={-1}
            >
                <FormattedMessage
                    id='rr.departed.heading'
                    defaultMessage='Points of people who left'
                />
            </h2>
            <p className='RecognitionAdmin__help'>
                <FormattedMessage
                    id='rr.departed.help'
                    defaultMessage='Points left by people whose account is deactivated or who left the team. They stay until you settle them, and can be used again if the person returns.'
                />
            </p>
            {body}
            {settling && (
                <DepartedDialog
                    client={client}
                    teamID={teamID}
                    person={settling}
                    name={nameFor(settling.user_id)}
                    amount={amountOf(settling)}
                    onClose={closed}
                    onDone={() => done(settling)}
                />
            )}
        </section>
    );
};

const MoreButton = ({onClick, describedBy}: {onClick: () => void; describedBy?: string}) => (
    <button
        type='button'
        className='btn btn-tertiary PointsAdminTab__more'
        aria-describedby={describedBy}
        onClick={onClick}
    >
        <FormattedMessage
            id='rr.points_admin.more'
            defaultMessage='Show more'
        />
    </button>
);

type RowProps = {
    client: Client;
    teamID: string;
    person: DepartedPerson;
    amount: string;
    nameFor: (userID: string | null) => string;
    loadNames: (userIDs: string[]) => void;
    onSettle: (button: HTMLButtonElement) => void;

    // onStale reads the list again: the person is no longer on it.
    onStale: () => void;
};

type Failure = {message: string; stale: boolean};

// DepartedRow is one person: what they still have, and the history behind it, read when opened.
// Every row has the same buttons, so each button is described by the person's name.
const DepartedRow = ({client, teamID, person, amount, nameFor, loadNames, onSettle, onStale}: RowProps) => {
    const intl = useIntl();
    const [open, setOpen] = useState(false);
    const [page, setPage] = useState<PersonPoints | null>(null);
    const [failure, setFailure] = useState<Failure | null>(null);
    const reading = useRef(false);
    const panelID = `rr-departed-${person.user_id}`;
    const nameID = `${panelID}-name`;
    const name = nameFor(person.user_id);

    const read = async (from: PersonPoints | null) => {
        if (reading.current) {
            return;
        }
        reading.current = true;
        setFailure(null);
        try {
            const next = await client.getDepartedPoints(teamID, person.user_id, from?.next_cursor ?? '');
            setPage({...next, entries: [...(from?.entries ?? []), ...next.entries]});
            const ids = entryNames(next.entries);
            if (ids.length > 0) {
                loadNames(ids);
            }
        } catch (err) {
            const stale = err instanceof RecognitionApiError && err.body.status_code === 409;
            setFailure({
                stale,
                message: stale ? err.body.message : intl.formatMessage({id: 'rr.points_admin.load_failed', defaultMessage: "Couldn't load the point history."}),
            });
        } finally {
            reading.current = false;
        }
    };

    const toggle = () => {
        if (!open && !page) {
            read(null);
        }
        setOpen(!open);
    };

    return (
        <li className='PointsAdminTab__pair'>
            <div className='PointsAdminTab__pairLine'>
                <span
                    id={nameID}
                    className='PointsAdminTab__person'
                >{name}</span>
                {person.left_at !== null && (
                    <span className='PointsAdminTab__pairDate'>
                        {intl.formatMessage({id: 'rr.departed.left', defaultMessage: 'Left {date}'}, {date: intl.formatDate(person.left_at, {year: 'numeric', month: 'long', day: 'numeric'})})}
                    </span>
                )}
            </div>
            <div className='PointsAdminTab__pairLine'>{amount}</div>
            {person.open_requests > 0 && (
                <div className='RecognitionAdmin__help'>
                    {intl.formatMessage({id: 'rr.departed.open_requests', defaultMessage: '{count, plural, one {# open reward request} other {# open reward requests}}. If rejected, the points come back and show here again.'}, {count: person.open_requests})}
                </div>
            )}
            <div className='PointsAdminTab__pairLine'>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    aria-expanded={open}
                    aria-controls={panelID}
                    aria-describedby={nameID}
                    onClick={toggle}
                >
                    {open ? intl.formatMessage({id: 'rr.departed.hide', defaultMessage: 'Hide history'}) : intl.formatMessage({id: 'rr.departed.show', defaultMessage: 'Show history'})}
                </button>
                {person.can_settle ? (
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        aria-describedby={nameID}
                        onClick={(e) => onSettle(e.currentTarget)}
                    >
                        {intl.formatMessage({id: 'rr.departed.settle', defaultMessage: 'Settle'})}
                    </button>
                ) : (
                    <span className='RecognitionAdmin__help'>
                        {intl.formatMessage({id: 'rr.departed.self', defaultMessage: "Another admin has to settle this because it's yours."})}
                    </span>
                )}
            </div>
            <div
                id={panelID}
                hidden={!open}
            >
                {open && !page && !failure && <Skeleton/>}
                {open && page?.entries.length === 0 && (
                    <p className='RecognitionAdmin__help'>
                        <FormattedMessage
                            id='rr.points_admin.empty'
                            defaultMessage='No point history yet.'
                        />
                    </p>
                )}
                {open && page && page.entries.length > 0 && (
                    <ul
                        className='PointsAdminTab__entries'
                        aria-label={intl.formatMessage({id: 'rr.points_admin.entries_label', defaultMessage: 'Point history of {name}'}, {name})}
                    >
                        {page.entries.map((e) => (
                            <PointEntryRow
                                key={e.id}
                                entry={e}
                                nameFor={nameFor}
                            />
                        ))}
                    </ul>
                )}
                {open && failure && (
                    <div className='RecognitionAdmin__notice'>
                        <p role='alert'>{failure.message}</p>
                        <button
                            type='button'
                            className='btn btn-tertiary'
                            aria-describedby={nameID}
                            onClick={() => (failure.stale ? onStale() : read(page))}
                        >
                            <FormattedMessage
                                id='rr.admin.retry'
                                defaultMessage='Try again'
                            />
                        </button>
                    </div>
                )}
                {open && page?.next_cursor && !failure && (
                    <MoreButton
                        describedBy={nameID}
                        onClick={() => read(page)}
                    />
                )}
            </div>
        </li>
    );
};

export default DepartedSection;
