import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import {Loading} from 'components/utils/loading';

import type {MyPoints, PointEntry} from 'types/recognition';

import {sitePath} from './panel_item';

export type PointsClient = {
    getMyPoints: (teamId: string, cursor?: string) => Promise<MyPoints>;
};

type Props = {
    client: PointsClient;
    teamId: string;

    // siteURL and navigate open a recognition inside the app.
    siteURL: string;
    navigate: (path: string) => void;

    // nameOf names a sender; loadNames asks for the people it does not know yet.
    nameOf: (userId: string) => string;
    loadNames: (userIds: string[]) => void;
};

// Summary has no month when the team has points off: there is no allowance to spend.
type Summary = {balance: number; month: {allowance: number; remaining: number} | null};

type Status = 'loading' | 'ready' | 'loadingMore' | 'failed' | 'moreFailed';

type TabState = {
    summary: Summary | null;
    entries: PointEntry[];
    cursor: string;
    status: Status;
    reason: string;
};

const firstLoad: TabState = {summary: null, entries: [], cursor: '', status: 'loading', reason: ''};

function reasonOf(err: unknown): string {
    const message = (err as {body?: {message?: unknown}})?.body?.message;
    return typeof message === 'string' ? message : '';
}

// PointsTab is the reader's own points: the balance, what is left of this month's allowance and
// the entries that changed the balance, newest first (specs/017-points-foundation/contracts/ui.md
// §4). With points off it is read-only: a notice, the balance and the entries
// (specs/020-krw-settlement/contracts/ui.md §4). Gains and losses differ by sign and words, never by color, and nothing counts down.
export function PointsTab({client, teamId, siteURL, navigate, nameOf, loadNames}: Props) {
    const intl = useIntl();
    const [state, setState] = useState<TabState>(firstLoad);
    const generation = useRef(0);
    const inFlight = useRef(false);

    const read = useCallback(async (gen: number, cursor?: string) => {
        try {
            const page = await client.getMyPoints(teamId, cursor);
            if (gen !== generation.current) {
                return;
            }
            inFlight.current = false;
            const entries = page.entries;
            if (!entries) {
                setState({...firstLoad, status: 'ready'});
                return;
            }

            // Recognition and adjustment lines name a person; exchange lines name the item.
            const fromPeople = entries.filter((e) => e.kind === 'recognition' || e.kind === 'recognition_cancel' || e.kind === 'adjustment');
            const actors = Array.from(new Set(fromPeople.map((e) => e.actor_id).filter((id): id is string => Boolean(id))));
            if (actors.length > 0) {
                loadNames(actors);
            }
            setState((s) => ({
                summary: {
                    balance: page.balance ?? 0,
                    month: page.enabled ? {allowance: page.allowance, remaining: page.remaining} : null,
                },
                entries: cursor ? [...s.entries, ...entries] : entries,
                cursor: page.next_cursor ?? '',
                status: 'ready',
                reason: '',
            }));
        } catch (err) {
            if (gen !== generation.current) {
                return;
            }
            inFlight.current = false;
            setState((s) => ({...s, status: cursor ? 'moreFailed' : 'failed', reason: reasonOf(err)}));
        }
    }, [client, teamId, loadNames]);

    const start = useCallback(() => {
        generation.current += 1;
        inFlight.current = true;
        setState(firstLoad);
        read(generation.current);
    }, [read]);

    useEffect(start, [start]);

    const more = () => {
        if (inFlight.current || !state.cursor) {
            return;
        }
        inFlight.current = true;
        setState((s) => ({...s, status: 'loadingMore'}));
        read(generation.current, state.cursor);
    };

    const pointsText = (n: number) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(n)});
    const failed = state.status === 'failed' || state.status === 'moreFailed';

    const entryText = (e: PointEntry) => {
        // 018 contracts/ui.md §2: an exchange and its refund name the item, not a person.
        if (e.kind === 'redemption') {
            return intl.formatMessage({id: 'rr.points.entry_redemption', defaultMessage: 'Reward: {name}'}, {name: e.reward_name ?? ''});
        }
        if (e.kind === 'redemption_refund') {
            return intl.formatMessage({id: 'rr.points.entry_refund', defaultMessage: 'Refund: {name}'}, {name: e.reward_name ?? ''});
        }
        if (e.kind === 'departed_settlement') {
            return intl.formatMessage({id: 'rr.points.entry_departed', defaultMessage: 'Settled when you left'});
        }
        if (e.kind === 'award_bonus') {
            return intl.formatMessage({id: 'rr.points.entry_award_bonus', defaultMessage: 'Award bonus · {name}'}, {name: e.award_name ?? ''});
        }
        const name = (e.actor_id && nameOf(e.actor_id)) || intl.formatMessage({id: 'rr.points.unknown_person', defaultMessage: 'Unknown user'});
        if (e.kind === 'adjustment') {
            return intl.formatMessage({id: 'rr.points.entry.adjustment', defaultMessage: 'Admin adjustment · {name}'}, {name});
        }
        if (e.kind === 'recognition_cancel') {
            return intl.formatMessage({id: 'rr.points.entry_cancel', defaultMessage: 'Recognition from {name} canceled'}, {name});
        }
        return intl.formatMessage({id: 'rr.points.entry_recognition', defaultMessage: 'Recognition from {name}'}, {name});
    };

    const entryRow = (e: PointEntry) => {
        const what = entryText(e);
        const sign = e.delta < 0 ? '\u2212' : '+';
        const content = (
            <>
                <span className='PointsTab__what'>{what}</span>
                {e.kind === 'adjustment' && e.reason && (
                    <span className='PointsTab__reason'>
                        {intl.formatMessage({id: 'rr.points.entry.adjustment_reason', defaultMessage: 'Reason: {reason}'}, {reason: e.reason})}
                    </span>
                )}
                <time
                    className='PointsTab__when'
                    dateTime={new Date(e.created_at).toISOString()}
                >
                    {intl.formatDate(e.created_at, new Date(e.created_at).getFullYear() === new Date(Date.now()).getFullYear() ? {month: 'long', day: 'numeric'} : {year: 'numeric', month: 'long', day: 'numeric'})}
                </time>
                <span className='PointsTab__delta'>{sign + pointsText(Math.abs(e.delta))}</span>
            </>
        );
        if (!e.permalink) {
            return <div className='PointsTab__entry'>{content}</div>;
        }
        const link = e.permalink;
        return (
            <a
                className='PointsTab__entry'
                href={link}
                onClick={(ev) => {
                    if (ev.button !== 0 || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) {
                        return;
                    }
                    ev.preventDefault();
                    navigate(sitePath(link, siteURL));
                }}
            >
                {content}
            </a>
        );
    };

    return (
        <div
            className='PointsTab'
            aria-busy={state.status === 'loading'}
        >
            {state.status === 'loading' && <Loading label={intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading…'})}/>}
            {state.status === 'loading' && (
                <div
                    className='RecognitionList__placeholder'
                    aria-hidden='true'
                />
            )}
            {state.summary && !state.summary.month && (
                <p className='PointsTab__notice'>
                    {intl.formatMessage({id: 'rr.points.off_notice', defaultMessage: 'Points are turned off. Your balance and history are still here.'})}
                </p>
            )}
            {state.summary && (
                <div className='PointsTab__summary'>
                    <span className='PointsTab__label'>{intl.formatMessage({id: 'rr.points.balance_label', defaultMessage: 'My balance'})}</span>
                    <span className='PointsTab__balance'>{pointsText(state.summary.balance)}</span>
                    {state.summary.month && (
                        <span className='PointsTab__remaining'>
                            {intl.formatMessage(
                                {id: 'rr.points.remaining', defaultMessage: '{remaining}P of {allowance}P left this month'},
                                {remaining: intl.formatNumber(state.summary.month.remaining), allowance: intl.formatNumber(state.summary.month.allowance)},
                            )}
                        </span>
                    )}
                </div>
            )}
            {state.entries.length > 0 && (
                <ul
                    className='PointsTab__entries'
                    aria-label={intl.formatMessage({id: 'rr.points.entries_label', defaultMessage: 'Point history'})}
                >
                    {state.entries.map((e) => <li key={e.id}>{entryRow(e)}</li>)}
                </ul>
            )}
            {state.status === 'ready' && state.summary?.month && state.entries.length === 0 && (
                <p className='PointsTab__empty'>
                    {intl.formatMessage({id: 'rr.points.empty', defaultMessage: "You haven't received points yet. You can send points along when you recognize a teammate."})}
                </p>
            )}
            {failed && (
                <div className='RecognitionList__error'>
                    <p role='alert'>
                        {[intl.formatMessage({id: 'rr.points.load_failed', defaultMessage: 'Points could not be loaded.'}), state.reason].filter(Boolean).join(' ')}
                    </p>
                    <button
                        type='button'
                        className='RecognitionList__retry'
                        onClick={() => (state.status === 'failed' ? start() : more())}
                    >
                        {intl.formatMessage({id: 'rr.panel.retry', defaultMessage: 'Try again'})}
                    </button>
                </div>
            )}
            {state.cursor && (state.status === 'ready' || state.status === 'loadingMore') && (
                <button
                    type='button'
                    className='RecognitionList__more'
                    aria-disabled={state.status === 'loadingMore'}
                    onClick={more}
                >
                    {state.status === 'loadingMore' ? intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading'}) : intl.formatMessage({id: 'rr.panel.more', defaultMessage: 'Show more'})}
                </button>
            )}
        </div>
    );
}
