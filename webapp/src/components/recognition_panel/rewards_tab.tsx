import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import {Held} from 'components/utils/announcer';
import {Clamped} from 'components/utils/clamped';
import {Loading} from 'components/utils/loading';
import {rowAction} from 'components/utils/row_action';

import type {MyPoints, Redemption, RedemptionList, RedemptionStatus, Reward, RewardList} from 'types/recognition';

import {RedeemDialog} from './redeem_dialog';
import type {RedeemClient} from './redeem_dialog';

import Icon from '../recognition_admin/icons';

export type RewardsClient = RedeemClient & {
    getMyPoints: (teamId: string, cursor?: string) => Promise<MyPoints>;
    getRewards: (teamId: string, includeInactive: boolean) => Promise<RewardList>;
    getMyRedemptions: (teamId: string, cursor?: string) => Promise<RedemptionList>;
    cancelRedemption: (teamId: string, id: string) => Promise<Redemption>;
};

type Props = {
    client: RewardsClient;
    teamId: string;
    renderEmoji: (name: string) => React.ReactNode;
};

type Summary = {redeemable: number; pendingRecent: number};

type TabState = {
    status: 'loading' | 'ready' | 'failed';

    // summary and catalog are null when the team has points off: only the requests show.
    summary: Summary | null;
    catalog: RewardList | null;
    mine: Redemption[];
    cursor: string;
    moreStatus: 'idle' | 'loading' | 'failed';
};

const firstLoad: TabState = {status: 'loading', summary: null, catalog: null, mine: [], cursor: '', moreStatus: 'idle'};

const LIMIT_LABELS = {
    month: {id: 'rr.rewards.limit_month', defaultMessage: '{count} per month'},
    quarter: {id: 'rr.rewards.limit_quarter', defaultMessage: '{count} per quarter'},
    year: {id: 'rr.rewards.limit_year', defaultMessage: '{count} per year'},
};

const STATUS_LABELS: Record<RedemptionStatus, {id: string; defaultMessage: string}> = {
    requested: {id: 'rr.redeem.status_requested', defaultMessage: 'Waiting for approval'},
    approved: {id: 'rr.redeem.status_approved', defaultMessage: 'Approved'},
    fulfilled: {id: 'rr.redeem.status_fulfilled', defaultMessage: 'Delivered'},
    rejected: {id: 'rr.redeem.status_rejected', defaultMessage: 'Declined'},
    cancelled: {id: 'rr.redeem.status_cancelled', defaultMessage: 'Canceled'},
};

// unavailable is why an item cannot be asked for now, or null when it can.
function unavailable(r: Reward, redeemable: number): {id: string; defaultMessage: string} | null {
    if (r.stock !== null && r.stock <= 0) {
        return {id: 'rr.redeem.sold_out', defaultMessage: 'Sold out'};
    }
    if (r.limit_count !== null && (r.my_period_count ?? 0) >= r.limit_count) {
        return {id: 'rr.redeem.limit_reached', defaultMessage: 'Already requested this period'};
    }
    if (redeemable < r.price) {
        return {id: 'rr.redeem.short', defaultMessage: 'Not enough points'};
    }
    return null;
}

// RewardsTab is the viewer's rewards: what they can spend, the catalog and their own requests
// (specs/018-reward-redemption/contracts/ui.md §1). Nothing here shows other people's requests.
export function RewardsTab({client, teamId, renderEmoji}: Props) {
    const intl = useIntl();
    const [state, setState] = useState<TabState>(firstLoad);
    const [asking, setAsking] = useState<Reward | null>(null);
    const [announcement, setAnnouncement] = useState('');
    const generation = useRef(0);
    const opener = useRef<HTMLButtonElement | null>(null);
    const mineHeading = useRef<HTMLHeadingElement>(null);
    const focusAfterClose = useRef<'opener' | 'mine' | null>(null);

    // A waiting request asks before it is canceled (contracts/ui.md §1).
    const [confirming, setConfirming] = useState<string | null>(null);
    const [canceling, setCanceling] = useState(false);
    const [mineNotice, setMineNotice] = useState('');
    const cancelButtons = useRef<Record<string, HTMLButtonElement | null>>({});
    const question = useRef<HTMLParagraphElement>(null);
    const focusCancelOf = useRef<string | null>(null);

    const load = useCallback(async () => {
        generation.current += 1;
        const gen = generation.current;
        try {
            const me = await client.getMyPoints(teamId);
            const [catalog, mine] = await Promise.all([
                me.enabled ? client.getRewards(teamId, false) : Promise.resolve(null),
                client.getMyRedemptions(teamId, ''),
            ]);
            if (gen !== generation.current) {
                return;
            }
            setState({
                status: 'ready',
                summary: me.enabled ? {redeemable: me.redeemable, pendingRecent: me.pending_recent} : null,
                catalog,
                mine: mine.items,
                cursor: mine.next_cursor,
                moreStatus: 'idle',
            });
        } catch {
            if (gen === generation.current) {
                setState({...firstLoad, status: 'failed'});
            }
        }
    }, [client, teamId]);

    useEffect(() => {
        setState(firstLoad);
        load();
    }, [load]);

    // Focus goes back once the dialog is gone: to the button that opened it, or after a request
    // to the list it now shows in.
    useEffect(() => {
        if (asking || !focusAfterClose.current) {
            return;
        }
        const target = focusAfterClose.current === 'mine' ? mineHeading.current : opener.current;
        focusAfterClose.current = null;
        if (target?.isConnected) {
            target.focus();
        }
    });

    useEffect(() => {
        if (confirming) {
            question.current?.focus();
        } else if (focusCancelOf.current) {
            cancelButtons.current[focusCancelOf.current]?.focus();
            focusCancelOf.current = null;
        }
    }, [confirming]);

    const cancel = async (d: Redemption) => {
        if (canceling) {
            return;
        }
        setCanceling(true);
        setMineNotice('');
        try {
            await client.cancelRedemption(teamId, d.id);
            setAnnouncement(intl.formatMessage(
                {id: 'rr.redeem.cancelled', defaultMessage: 'Canceled the request for {name}. {points} came back.'},
                {name: d.reward_name, points: points(d.price)},
            ));
        } catch (err) {
            setMineNotice(err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body.message : intl.formatMessage({id: 'rr.redeem.cancel_failed', defaultMessage: "Couldn't cancel the request. Try again."}));
        }
        setCanceling(false);
        setConfirming(null);
        await load();
        mineHeading.current?.focus();
    };

    const more = async () => {
        if (state.moreStatus === 'loading' || !state.cursor) {
            return;
        }
        const gen = generation.current;
        setState((s) => ({...s, moreStatus: 'loading'}));
        try {
            const page = await client.getMyRedemptions(teamId, state.cursor);
            if (gen === generation.current) {
                setState((s) => ({...s, mine: [...s.mine, ...page.items], cursor: page.next_cursor, moreStatus: 'idle'}));
            }
        } catch {
            if (gen === generation.current) {
                setState((s) => ({...s, moreStatus: 'failed'}));
            }
        }
    };

    const points = (n: number) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(n)});
    const date = (at: number) => intl.formatDate(at, new Date(at).getFullYear() === new Date(Date.now()).getFullYear() ? {month: 'long', day: 'numeric'} : {year: 'numeric', month: 'long', day: 'numeric'});

    const thumb = (r: Reward) => {
        if (r.image_url) {
            return (
                <img
                    src={r.image_url}
                    alt={r.name}
                    width={40}
                    height={40}
                    loading='lazy'
                />
            );
        }
        return (
            <span aria-hidden='true'>
                {r.emoji ? renderEmoji(r.emoji) : <Icon name='gift'/>}
            </span>
        );
    };

    const facts = (r: Reward) => {
        const parts: string[] = [];
        if (state.catalog?.krw_value) {
            parts.push(intl.formatMessage({id: 'rr.rewards.form.price_krw', defaultMessage: 'Worth ₩{krw}'}, {krw: intl.formatNumber(r.price * state.catalog.krw_value)}));
        }
        if (r.stock !== null) {
            parts.push(intl.formatMessage({id: 'rr.rewards.stock_left', defaultMessage: '{count} left'}, {count: intl.formatNumber(r.stock)}));
        }
        if (r.limit_count !== null && r.limit_period) {
            parts.push(intl.formatMessage(LIMIT_LABELS[r.limit_period], {count: r.limit_count}));
        }
        return parts.join(' · ');
    };

    const itemRow = (r: Reward, redeemable: number) => {
        const reason = unavailable(r, redeemable);
        const line = facts(r);
        return (
            <li
                key={r.id}
                className='RewardsTab__item'
            >
                <span className='RewardsTab__thumb'>{thumb(r)}</span>
                <div className='RewardsTab__text'>
                    <span className='RewardsTab__name'>{r.name}</span>
                    {r.description && (
                        <Clamped
                            text={r.description}
                            about={r.name}
                            className='RewardsTab__description'
                        />
                    )}
                    {line && <span className='RewardsTab__facts'>{line}</span>}
                </div>
                <span className='RewardsTab__price'>{points(r.price)}</span>
                <span className='RewardsTab__action'>
                    {reason ? (
                        <span className='RewardsTab__reason'>{intl.formatMessage(reason)}</span>
                    ) : (
                        <button
                            type='button'
                            className='RewardsTab__redeem'
                            aria-label={rowAction(intl, {id: 'rr.redeem.request', defaultMessage: 'Redeem'}, r.name)}
                            onClick={(e) => {
                                opener.current = e.currentTarget;
                                setAnnouncement('');
                                setAsking(r);
                            }}
                        >
                            {intl.formatMessage({id: 'rr.redeem.request', defaultMessage: 'Redeem'})}
                        </button>
                    )}
                </span>
            </li>
        );
    };

    const requestRow = (d: Redemption) => (
        <li
            key={d.id}
            className='RewardsTab__request'
        >
            <span className='RewardsTab__name'>{d.reward_name}</span>
            <span className='RewardsTab__price'>{points(d.price)}</span>
            <span className='RewardsTab__status'>{intl.formatMessage(STATUS_LABELS[d.status])}</span>
            <time
                className='RewardsTab__when'
                dateTime={new Date(d.requested_at).toISOString()}
            >
                {date(d.requested_at)}
            </time>
            {d.status === 'rejected' && d.decision_note && (
                <span className='RewardsTab__reason'>
                    {intl.formatMessage({id: 'rr.redeem.reject_reason', defaultMessage: 'Reason: {reason}'}, {reason: d.decision_note})}
                </span>
            )}
            {d.status === 'requested' && confirming !== d.id && (
                <span className='RewardsTab__cancelRow'>
                    <button
                        ref={(el) => {
                            cancelButtons.current[d.id] = el;
                        }}
                        type='button'
                        className='RewardsTab__cancel'
                        aria-label={intl.formatMessage({id: 'rr.redeem.cancel_label', defaultMessage: 'Cancel the request for {name}'}, {name: d.reward_name})}
                        onClick={() => {
                            setMineNotice('');
                            setConfirming(d.id);
                        }}
                    >
                        {intl.formatMessage({id: 'rr.redeem.cancel', defaultMessage: 'Cancel'})}
                    </button>
                </span>
            )}
            {d.status === 'requested' && confirming === d.id && (
                <div className='RewardsTab__cancelRow'>
                    <p
                        ref={question}
                        tabIndex={-1}
                        className='RewardsTab__confirm'
                    >
                        {intl.formatMessage({id: 'rr.redeem.cancel_confirm', defaultMessage: 'Cancel this request? You get {points} back.'}, {points: points(d.price)})}
                    </p>
                    <button
                        type='button'
                        className='RewardsTab__cancel'
                        onClick={() => {
                            focusCancelOf.current = d.id;
                            setConfirming(null);
                        }}
                    >
                        {intl.formatMessage({id: 'rr.redeem.cancel_no', defaultMessage: 'Keep it'})}
                    </button>
                    <button
                        type='button'
                        className='RewardsTab__redeem'
                        disabled={canceling}
                        onClick={() => cancel(d)}
                    >
                        {intl.formatMessage({id: 'rr.redeem.cancel_yes', defaultMessage: 'Cancel request'})}
                    </button>
                </div>
            )}
        </li>
    );

    return (
        <div
            className='RewardsTab'
            aria-busy={state.status === 'loading'}
        >
            <p
                className='RewardsTab__announce'
                aria-live='polite'
            >
                <Held text={announcement}/>
            </p>
            {state.status === 'loading' && <Loading label={intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading…'})}/>}
            {state.status === 'loading' && (
                <div
                    className='RecognitionList__placeholder'
                    aria-hidden='true'
                />
            )}
            {state.status === 'failed' && (
                <div className='RecognitionList__error'>
                    <p role='alert'>{intl.formatMessage({id: 'rr.redeem.load_failed', defaultMessage: 'Rewards could not be loaded.'})}</p>
                    <button
                        type='button'
                        className='RecognitionList__retry'
                        onClick={() => {
                            setState(firstLoad);
                            load();
                        }}
                    >
                        {intl.formatMessage({id: 'rr.panel.retry', defaultMessage: 'Try again'})}
                    </button>
                </div>
            )}
            {state.summary && (
                <div className='RewardsTab__summary'>
                    <span className='RewardsTab__label'>{intl.formatMessage({id: 'rr.redeem.label', defaultMessage: 'Points you can redeem'})}</span>
                    <span className='RewardsTab__balance'>{points(state.summary.redeemable)}</span>
                    {state.summary.pendingRecent > 0 && (
                        <span className='RewardsTab__pending'>
                            {intl.formatMessage(
                                {id: 'rr.redeem.pending', defaultMessage: 'The {points}P you just got can be used in 15 minutes'},
                                {points: intl.formatNumber(state.summary.pendingRecent)},
                            )}
                        </span>
                    )}
                </div>
            )}
            {state.summary && state.catalog && state.catalog.items.length > 0 && (
                <ul
                    className='RewardsTab__items'
                    aria-label={intl.formatMessage({id: 'rr.redeem.items_label', defaultMessage: 'Rewards'})}
                >
                    {state.catalog.items.map((r) => itemRow(r, state.summary!.redeemable))}
                </ul>
            )}
            {state.status === 'ready' && state.catalog && state.catalog.items.length === 0 && (
                <p className='RewardsTab__empty'>
                    {intl.formatMessage({id: 'rr.redeem.empty', defaultMessage: 'No rewards yet.'})}
                </p>
            )}
            {state.mine.length > 0 && (
                <section className='RewardsTab__mine'>
                    <h3
                        ref={mineHeading}
                        tabIndex={-1}
                        className='RewardsTab__heading'
                    >
                        {intl.formatMessage({id: 'rr.redeem.mine', defaultMessage: 'My requests'})}
                    </h3>
                    {mineNotice && (
                        <p
                            className='RewardsTab__moreFailed'
                            role='alert'
                        >
                            {mineNotice}
                        </p>
                    )}
                    <ul className='RewardsTab__requests'>
                        {state.mine.map(requestRow)}
                    </ul>
                    {state.moreStatus === 'failed' && (
                        <p
                            className='RewardsTab__moreFailed'
                            role='alert'
                        >
                            {intl.formatMessage({id: 'rr.redeem.more_failed', defaultMessage: 'More requests could not be loaded.'})}
                        </p>
                    )}
                    {state.cursor && (
                        <button
                            type='button'
                            className='RecognitionList__more'
                            aria-disabled={state.moreStatus === 'loading'}
                            onClick={more}
                        >
                            {state.moreStatus === 'loading' ? intl.formatMessage({id: 'rr.panel.loading', defaultMessage: 'Loading'}) : intl.formatMessage({id: 'rr.panel.more', defaultMessage: 'Show more'})}
                        </button>
                    )}
                </section>
            )}
            {asking && state.summary && (
                <RedeemDialog
                    client={client}
                    teamId={teamId}
                    reward={asking}
                    redeemable={state.summary.redeemable}
                    onClose={(priceChanged) => {
                        focusAfterClose.current = 'opener';
                        setAsking(null);
                        if (priceChanged) {
                            load();
                        }
                    }}
                    onDone={() => {
                        focusAfterClose.current = 'mine';
                        setAsking(null);
                        setAnnouncement(intl.formatMessage({id: 'rr.redeem.done', defaultMessage: 'Requested'}));
                        load();
                    }}
                />
            )}
        </div>
    );
}
