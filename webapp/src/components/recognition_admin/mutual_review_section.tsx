import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import {rowAction} from 'components/utils/row_action';

import type {MutualPair, MutualPairsPage, MutualRecognition, MutualRecognitionsPage} from 'types/recognition';

import CardLink from './card_link';
import {MutualReviewDialog} from './mutual_review_dialog';
import Skeleton from './skeleton';

// The review list: two people who often sent each other points (specs/021-abuse-review/contracts/ui.md).
// It is a prompt to look, not a verdict, so it has no warning color, score or badge.

type Props = {
    client: Client;
    teamID: string;

    // nameOf names a person; loadNames asks for the people it does not know.
    nameOf: (userID: string) => string;
    loadNames: (userIDs: string[]) => void;

    // onReviewed gets the sentence to announce after a pair was marked as reviewed.
    onReviewed: (message: string) => void;
};

type ListState = {
    state: 'loading' | 'error' | 'ready';
    page: MutualPairsPage | null;
    moreFailed: boolean;
};

const pairKey = (p: MutualPair) => `${p.user_a}_${p.user_b}`;

const MutualReviewSection = ({client, teamID, nameOf, loadNames, onReviewed}: Props) => {
    const intl = useIntl();
    const [list, setList] = useState<ListState>({state: 'loading', page: null, moreFailed: false});
    const [reviewing, setReviewing] = useState<MutualPair | null>(null);
    const latest = useRef(0);
    const heading = useRef<HTMLHeadingElement>(null);
    const opener = useRef<HTMLButtonElement | null>(null);

    // focusNext is where focus goes once the dialog is gone.
    const focusNext = useRef<'opener' | 'heading' | null>(null);
    useEffect(() => {
        if (!reviewing && focusNext.current) {
            (focusNext.current === 'opener' ? opener : heading).current?.focus();
            focusNext.current = null;
        }
    }, [reviewing]);

    const load = useCallback(async () => {
        const n = ++latest.current;
        setList({state: 'loading', page: null, moreFailed: false});
        try {
            const page = await client.getMutualPairs(teamID, '');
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

    const items = list.page?.items;
    useEffect(() => {
        const ids = new Set((items ?? []).flatMap((p) => [p.user_a, p.user_b]));
        if (ids.size > 0) {
            loadNames(Array.from(ids).sort());
        }
    }, [items, loadNames]);

    const more = async () => {
        const page = list.page;
        if (!page) {
            return;
        }
        const n = latest.current;
        try {
            const next = await client.getMutualPairs(teamID, page.next_cursor);
            if (n === latest.current) {
                // A pair may have been reviewed or moved while the page was read.
                setList((l) => {
                    const shown = l.page?.items ?? [];
                    const known = new Set(shown.map(pairKey));
                    return {state: 'ready', page: {...next, items: [...shown, ...next.items.filter((p) => !known.has(pairKey(p)))]}, moreFailed: false};
                });
            }
        } catch {
            if (n === latest.current) {
                setList((l) => ({...l, moreFailed: true}));
            }
        }
    };

    const nameFor = (id: string) => nameOf(id) || intl.formatMessage({id: 'rr.points.unknown_person', defaultMessage: 'Unknown user'});

    const closed = (stale: boolean) => {
        focusNext.current = stale ? 'heading' : 'opener';
        setReviewing(null);
        if (stale) {
            load();
        }
    };

    const done = (pair: MutualPair) => {
        focusNext.current = 'heading';
        setReviewing(null);
        setList((l) => (l.page ? {...l, page: {...l.page, items: l.page.items.filter((p) => pairKey(p) !== pairKey(pair))}} : l));
        onReviewed(intl.formatMessage({id: 'rr.reviews.done', defaultMessage: 'Marked {a} and {b} as reviewed.'}, {a: nameFor(pair.user_a), b: nameFor(pair.user_b)}));
    };

    let body: React.ReactNode;
    if (list.state === 'loading') {
        body = <Skeleton/>;
    } else if (list.state === 'error' || !list.page) {
        body = (
            <div className='RecognitionAdmin__notice'>
                <p role='alert'>
                    <FormattedMessage
                        id='rr.reviews.load_failed'
                        defaultMessage="Couldn't load the list."
                    />
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={load}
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
                            id='rr.reviews.empty'
                            defaultMessage='No one meets the criteria right now.'
                        />
                    </p>
                )}
                {page.items.length > 0 && (
                    <ul
                        className='PointsAdminTab__entries'
                        aria-labelledby='rr-reviews-heading'
                    >
                        {page.items.map((p) => (
                            <PairRow
                                key={pairKey(p)}
                                client={client}
                                teamID={teamID}
                                pair={p}
                                nameFor={nameFor}
                                onReview={(button) => {
                                    opener.current = button;
                                    setReviewing(p);
                                }}
                                onStale={load}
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
                            id='rr.reviews.more_failed'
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
            aria-labelledby='rr-reviews-heading'
        >
            <h2
                ref={heading}
                id='rr-reviews-heading'
                className='RecognitionAdmin__sectionTitle'
                tabIndex={-1}
            >
                <FormattedMessage
                    id='rr.reviews.heading'
                    defaultMessage='Frequent exchanges'
                />
            </h2>
            <p className='RecognitionAdmin__help'>
                <FormattedMessage
                    id='rr.reviews.help'
                    defaultMessage='Two people who sent each other 5 or more public recognitions with points in the last 30 days, at least 2 each way. This is only a prompt to look, not a sign of wrongdoing.'
                />
            </p>
            <p className='RecognitionAdmin__help'>
                <FormattedMessage
                    id='rr.reviews.private_help'
                    defaultMessage="Points sent in thank-you messages aren't counted. The two people aren't notified."
                />
            </p>
            {body}
            {reviewing && (
                <MutualReviewDialog
                    client={client}
                    teamID={teamID}
                    pair={reviewing}
                    nameA={nameFor(reviewing.user_a)}
                    nameB={nameFor(reviewing.user_b)}
                    onClose={closed}
                    onDone={() => done(reviewing)}
                />
            )}
        </section>
    );
};

const MoreButton = ({onClick}: {onClick: () => void}) => (
    <button
        type='button'
        className='btn btn-tertiary PointsAdminTab__more'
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
    pair: MutualPair;
    nameFor: (userID: string) => string;
    onReview: (button: HTMLButtonElement) => void;

    // onStale reads the list again: the pair is no longer on it.
    onStale: () => void;
};

type Failure = {message: string; stale: boolean};

// PairRow is one pair: who, how often each way, and the recognitions behind it, read when opened.
const PairRow = ({client, teamID, pair, nameFor, onReview, onStale}: RowProps) => {
    const intl = useIntl();
    const [open, setOpen] = useState(false);
    const [page, setPage] = useState<MutualRecognitionsPage | null>(null);
    const [failure, setFailure] = useState<Failure | null>(null);
    const reading = useRef(false);
    const panelID = `rr-review-${pairKey(pair)}`;
    const a = nameFor(pair.user_a);
    const b = nameFor(pair.user_b);
    const points = (n: number) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(n)});

    const read = async (from: MutualRecognitionsPage | null) => {
        if (reading.current) {
            return;
        }
        reading.current = true;
        setFailure(null);
        try {
            const next = await client.getMutualRecognitions(teamID, pair, from?.next_cursor ?? '');
            setPage({...next, items: [...(from?.items ?? []), ...next.items]});
        } catch (err) {
            const stale = err instanceof RecognitionApiError && err.body.status_code === 409;
            setFailure({
                stale,
                message: stale ? err.body.message : intl.formatMessage({id: 'rr.reviews.recognitions_failed', defaultMessage: "Couldn't load the recognitions."}),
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

    const direction = (from: string, to: string, count: number, sum: number) => (
        <span>
            {intl.formatMessage({id: 'rr.reviews.direction', defaultMessage: '{from} → {to}: {count} times, {points}'}, {from, to, count: intl.formatNumber(count), points: points(sum)})}
        </span>
    );

    const recognitionRow = (r: MutualRecognition) => (
        <li
            key={r.id}
            className='PointsAdminTab__entry'
        >
            <time
                className='PointsAdminTab__time'
                dateTime={new Date(r.created_at).toISOString()}
            >
                {intl.formatDate(r.created_at, {month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit'})}
            </time>
            <span className='PointsAdminTab__what'>
                <span>{intl.formatMessage({id: 'rr.reviews.recognition', defaultMessage: '{from} → {to}'}, {from: nameFor(r.sender_id), to: nameFor(r.recipient_id)})}</span>
                {r.permalink && <CardLink link={r.permalink}/>}
            </span>
            <span className='PointsAdminTab__delta'>{points(r.points)}</span>
        </li>
    );

    return (
        <li className='PointsAdminTab__pair'>
            <div className='PointsAdminTab__pairLine'>
                <span className='PointsAdminTab__person'>
                    {intl.formatMessage({id: 'rr.reviews.pair', defaultMessage: '{a} and {b}'}, {a, b})}
                </span>
                <span className='PointsAdminTab__pairDate'>
                    {intl.formatMessage({id: 'rr.reviews.last', defaultMessage: 'Last on {date}'}, {date: intl.formatDate(pair.last_at, {month: 'long', day: 'numeric'})})}
                </span>
            </div>
            <div className='PointsAdminTab__pairLine'>
                {direction(a, b, pair.count_ab, pair.points_ab)}
                {direction(b, a, pair.count_ba, pair.points_ba)}
            </div>
            <div className='PointsAdminTab__pairLine'>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    aria-expanded={open}
                    aria-controls={panelID}
                    onClick={toggle}
                >
                    {open ? intl.formatMessage({id: 'rr.reviews.hide', defaultMessage: 'Hide recognitions'}) : intl.formatMessage({id: 'rr.reviews.show', defaultMessage: 'Show recognitions'})}
                </button>
                {pair.can_review ? (
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        aria-label={rowAction(intl, {id: 'rr.reviews.review', defaultMessage: 'Mark as reviewed'}, intl.formatMessage({id: 'rr.reviews.pair', defaultMessage: '{a} and {b}'}, {a, b}))}
                        onClick={(e) => onReview(e.currentTarget)}
                    >
                        {intl.formatMessage({id: 'rr.reviews.review', defaultMessage: 'Mark as reviewed'})}
                    </button>
                ) : (
                    <span className='RecognitionAdmin__help'>
                        {intl.formatMessage({id: 'rr.reviews.self', defaultMessage: 'Another admin has to review this because it includes you.'})}
                    </span>
                )}
            </div>
            <div
                id={panelID}
                hidden={!open}
            >
                {open && !page && !failure && <Skeleton/>}
                {open && page && (
                    <ul
                        className='PointsAdminTab__entries'
                        aria-label={intl.formatMessage({id: 'rr.reviews.recognitions_label', defaultMessage: 'Recognitions between {a} and {b}'}, {a, b})}
                    >
                        {page.items.map(recognitionRow)}
                    </ul>
                )}
                {open && failure && (
                    <div className='RecognitionAdmin__notice'>
                        <p role='alert'>{failure.message}</p>
                        <button
                            type='button'
                            className='btn btn-tertiary'
                            onClick={() => (failure.stale ? onStale() : read(page))}
                        >
                            <FormattedMessage
                                id='rr.admin.retry'
                                defaultMessage='Try again'
                            />
                        </button>
                    </div>
                )}
                {open && page?.next_cursor && !failure && <MoreButton onClick={() => read(page)}/>}
            </div>
        </li>
    );
};

export default MutualReviewSection;
