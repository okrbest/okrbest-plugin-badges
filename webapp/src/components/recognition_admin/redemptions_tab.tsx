import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import {Held} from 'components/utils/announcer';
import {Modal} from 'components/utils/dialog';

import type {HandlerRedemption, HandlerRedemptionList, RedemptionAction, RedemptionView} from 'types/recognition';

import Skeleton from './skeleton';
import {SubmitHint, submitHintFor} from './submit_hint';

// Requests tab of the recognition admin screen (specs/018-reward-redemption/contracts/ui.md §4).
// It shows only who asked, from which department, for what, at what price and when, how often
// they got the same item, and what happened to the request.

const VIEWS: RedemptionView[] = ['open', 'approved', 'closed'];
const MAX_NOTE = 500;

type Page = {state: 'loading' | 'error' | 'ready'; list: HandlerRedemptionList};
type Pages = Record<RedemptionView, Page>;

const LOADING: Page = {state: 'loading', list: {items: [], next_cursor: ''}};
const START: Pages = {open: LOADING, approved: LOADING, closed: LOADING};

type Dialog = {item: HandlerRedemption; action: RedemptionAction};

type Props = {
    client: Client;
    teamID: string;

    // nameOf names the handler of a closed request; loadNames asks for the people it does not know.
    nameOf: (userID: string) => string;
    loadNames: (userIDs: string[]) => void;
};

const viewTabID = (view: RedemptionView) => `rr-redemptions-view-${view}`;
const VIEW_PANEL_ID = 'rr-redemptions-panel';

// closedBy is who closed a request, when, and the note to show with it.
function closedBy(item: HandlerRedemption): {by: string | null; at: number | null; note: string | null} {
    switch (item.status) {
    case 'fulfilled':
        return {by: item.fulfilled_by, at: item.fulfilled_at, note: item.fulfill_memo};
    case 'cancelled':
        return {by: null, at: item.cancelled_at, note: null};
    default:
        return {by: item.decided_by, at: item.decided_at, note: item.decision_note};
    }
}

const RedemptionsTab = ({client, teamID, nameOf, loadNames}: Props) => {
    const intl = useIntl();
    const [view, setView] = useState<RedemptionView>('open');
    const [pages, setPages] = useState<Pages>(START);
    const [announcement, setAnnouncement] = useState('');
    const [notice, setNotice] = useState('');
    const [dialog, setDialog] = useState<Dialog | null>(null);
    const viewRefs = useRef<Record<RedemptionView, HTMLButtonElement | null>>({open: null, approved: null, closed: null});
    const heading = useRef<HTMLHeadingElement>(null);

    // toHeading asks for the focus to go to the heading once the dialog is gone. Moving it
    // while the dialog is still there loses it: the host puts the focus back on the button
    // that opened the dialog, and the reload takes that button away.
    const toHeading = useRef(false);
    useEffect(() => {
        if (!dialog && toHeading.current) {
            toHeading.current = false;
            heading.current?.focus();
        }
    }, [dialog]);

    const loadView = useCallback(async (v: RedemptionView) => {
        setPages((p) => ({...p, [v]: {...p[v], state: p[v].state === 'ready' ? 'ready' : 'loading'}}));
        try {
            const list = await client.getTeamRedemptions(teamID, v, '');
            setPages((p) => ({...p, [v]: {state: 'ready', list}}));
        } catch {
            setPages((p) => ({...p, [v]: {...p[v], state: 'error'}}));
        }
    }, [client, teamID]);

    // The waiting and approved groups load first for their counts; the closed group loads when
    // it is opened.
    const reload = useCallback((current: RedemptionView) => {
        loadView('open');
        loadView('approved');
        if (current === 'closed') {
            loadView('closed');
        }
    }, [loadView]);

    useEffect(() => {
        reload('open');
    }, [reload]);

    const closedItems = pages.closed.list.items;
    useEffect(() => {
        const ids = Array.from(new Set(closedItems.map((i) => closedBy(i).by).filter((id): id is string => Boolean(id))));
        if (ids.length > 0) {
            loadNames(ids);
        }
    }, [closedItems, loadNames]);

    const selectView = (v: RedemptionView) => {
        setView(v);
        setNotice('');
        if (v === 'closed') {
            loadView('closed');
        }
    };

    const onViewKeyDown = (e: React.KeyboardEvent<HTMLButtonElement>) => {
        if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight' && e.key !== 'Home' && e.key !== 'End') {
            return;
        }
        e.preventDefault();
        const i = VIEWS.indexOf(view);
        let next = i;
        if (e.key === 'ArrowLeft') {
            next = ((i + VIEWS.length) - 1) % VIEWS.length;
        } else if (e.key === 'ArrowRight') {
            next = (i + 1) % VIEWS.length;
        } else {
            next = e.key === 'Home' ? 0 : VIEWS.length - 1;
        }
        selectView(VIEWS[next]);
        viewRefs.current[VIEWS[next]]?.focus();
    };

    const more = async () => {
        const page = pages[view];
        try {
            const next = await client.getTeamRedemptions(teamID, view, page.list.next_cursor);
            setPages((p) => ({...p, [view]: {state: 'ready', list: {items: [...p[view].list.items, ...next.items], next_cursor: next.next_cursor}}}));
        } catch {
            setNotice(intl.formatMessage({id: 'rr.redemptions.more_failed', defaultMessage: "Couldn't load more requests."}));
        }
    };

    const count = (v: RedemptionView) => {
        const {list} = pages[v];
        return list.next_cursor ? `${list.items.length}+` : String(list.items.length);
    };

    const viewLabel = (v: RedemptionView) => {
        if (v === 'open') {
            return intl.formatMessage({id: 'rr.redemptions.view_open', defaultMessage: 'Waiting {count}'}, {count: count(v)});
        }
        if (v === 'approved') {
            return intl.formatMessage({id: 'rr.redemptions.view_approved', defaultMessage: 'Approved {count}'}, {count: count(v)});
        }
        return intl.formatMessage({id: 'rr.redemptions.view_closed', defaultMessage: 'Closed'});
    };

    const names = (item: HandlerRedemption) => ({name: item.user.display_name, reward: item.reward_name});

    const onDone = (d: Dialog) => {
        const results = {
            approve: {id: 'rr.redemptions.result_approve', defaultMessage: "Approved {name}'s request for {reward}."},
            reject: {id: 'rr.redemptions.result_reject', defaultMessage: "Declined {name}'s request for {reward}."},
            fulfill: {id: 'rr.redemptions.result_fulfill', defaultMessage: 'Marked {reward} delivered to {name}.'},
        };
        setDialog(null);
        setNotice('');
        setAnnouncement(intl.formatMessage(results[d.action], names(d.item)));
        reload(view);
        toHeading.current = true;
    };

    // A request someone else handled first: close the dialog, say so and show the list as it is.
    const onDecided = (message: string) => {
        setDialog(null);
        setNotice(message);
        reload(view);
        toHeading.current = true;
    };

    const time = (at: number | null) => at !== null && (
        <time dateTime={new Date(at).toISOString()}>
            {intl.formatDate(at, {month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit'})}
        </time>
    );

    const row = (item: HandlerRedemption) => {
        const actions: RedemptionAction[] = item.status === 'requested' ? ['reject', 'approve'] : ['reject', 'fulfill'];
        const open = item.status === 'requested' || item.status === 'approved';
        const closed = closedBy(item);
        return (
            <li
                key={item.id}
                className='RedemptionsTab__row'
            >
                <div className='RedemptionsTab__main'>
                    <span className='RedemptionsTab__who'>
                        {item.user.org_unit_name ? `${item.user.display_name} (${item.user.org_unit_name})` : item.user.display_name}
                    </span>
                    <span className='RedemptionsTab__reward'>{item.reward_name}</span>
                    <span className='RedemptionsTab__price'>
                        {intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(item.price)})}
                    </span>
                    <span className='RedemptionsTab__time'>{time(item.requested_at)}</span>
                </div>
                {open && (
                    <div className='RedemptionsTab__detail'>
                        {item.mine ? (
                            <span className='RedemptionsTab__note'>
                                <FormattedMessage
                                    id='rr.redemptions.mine'
                                    defaultMessage='Your own request · Another manager handles it'
                                />
                            </span>
                        ) : (
                            <>
                                <span className='RedemptionsTab__note'>
                                    {item.fulfilled_count > 0 && (
                                        <FormattedMessage
                                            id='rr.redemptions.fulfilled_count'
                                            defaultMessage='Got this reward {count, plural, one {# time} other {# times}}'
                                            values={{count: item.fulfilled_count}}
                                        />
                                    )}
                                </span>
                                <span className='RedemptionsTab__actions'>
                                    {actions.map((action) => (
                                        <button
                                            key={action}
                                            type='button'
                                            className={action === 'reject' ? 'btn btn-tertiary btn-sm' : 'btn btn-primary btn-sm'}
                                            aria-label={intl.formatMessage(ACTION_LABELS[action], names(item))}
                                            onClick={() => setDialog({item, action})}
                                        >
                                            {intl.formatMessage(ACTION_TEXT[action])}
                                        </button>
                                    ))}
                                </span>
                            </>
                        )}
                    </div>
                )}
                {!open && (
                    <div className='RedemptionsTab__detail'>
                        <span className='RedemptionsTab__note'>
                            <span className='RedemptionsTab__status'>{intl.formatMessage(STATUS_TEXT[item.status] ?? STATUS_TEXT.rejected)}</span>
                            {closed.by && <span>{nameOf(closed.by) || closed.by}</span>}
                            {time(closed.at)}
                        </span>
                        {closed.note && (
                            <span className='RedemptionsTab__memo'>
                                {intl.formatMessage(item.status === 'rejected' ? {id: 'rr.redemptions.reason_line', defaultMessage: 'Reason: {note}'} : {id: 'rr.redemptions.note_line', defaultMessage: 'Note: {note}'}, {note: closed.note})}
                            </span>
                        )}
                    </div>
                )}
            </li>
        );
    };

    const page = pages[view];
    let body: React.ReactNode;
    if (page.state === 'error') {
        body = (
            <div className='RecognitionAdmin__notice'>
                <p role='alert'>
                    <FormattedMessage
                        id='rr.redemptions.load_failed'
                        defaultMessage="Couldn't load the reward requests."
                    />
                </p>
                <button
                    type='button'
                    className='btn btn-tertiary'
                    onClick={() => reload(view)}
                >
                    <FormattedMessage
                        id='rr.admin.retry'
                        defaultMessage='Try again'
                    />
                </button>
            </div>
        );
    } else if (page.state === 'loading') {
        body = (
            <Skeleton/>
        );
    } else if (page.list.items.length === 0) {
        body = <p className='RecognitionAdmin__help'>{intl.formatMessage(EMPTY_TEXT[view])}</p>;
    } else {
        body = (
            <>
                <ul className='RedemptionsTab__rows'>{page.list.items.map(row)}</ul>
                {page.list.next_cursor && (
                    <button
                        type='button'
                        className='btn btn-tertiary RedemptionsTab__more'
                        onClick={more}
                    >
                        <FormattedMessage
                            id='rr.redemptions.more'
                            defaultMessage='Show more'
                        />
                    </button>
                )}
            </>
        );
    }

    return (
        <section className='RedemptionsTab'>
            <h2
                ref={heading}
                className='RecognitionAdmin__sectionTitle'
                tabIndex={-1}
            >
                <FormattedMessage
                    id='rr.redemptions.heading'
                    defaultMessage='Reward requests'
                />
            </h2>
            <div
                className='RedemptionsTab__views'
                role='tablist'
                aria-label={intl.formatMessage({id: 'rr.redemptions.views_label', defaultMessage: 'Request groups'})}
            >
                {VIEWS.map((v) => (
                    <button
                        key={v}
                        ref={(el) => {
                            viewRefs.current[v] = el;
                        }}
                        id={viewTabID(v)}
                        type='button'
                        role='tab'
                        className='RecognitionAdmin__tab'
                        aria-selected={v === view}
                        aria-controls={VIEW_PANEL_ID}
                        tabIndex={v === view ? 0 : -1}
                        onClick={() => selectView(v)}
                        onKeyDown={onViewKeyDown}
                    >
                        {viewLabel(v)}
                    </button>
                ))}
            </div>
            <p
                className='sr-only'
                role='status'
                aria-live='polite'
            ><Held text={announcement}/></p>
            {notice && (
                <p
                    className='RecognitionAdmin__saveError'
                    role='alert'
                >{notice}</p>
            )}
            <div
                id={VIEW_PANEL_ID}
                role='tabpanel'
                aria-labelledby={viewTabID(view)}
                aria-busy={page.state === 'loading'}
            >
                {body}
            </div>
            {dialog && (
                <ActionDialog
                    client={client}
                    teamID={teamID}
                    dialog={dialog}
                    onCancel={() => setDialog(null)}
                    onDone={onDone}
                    onDecided={onDecided}
                />
            )}
        </section>
    );
};

const ACTION_TEXT: Record<RedemptionAction, {id: string; defaultMessage: string}> = {
    approve: {id: 'rr.redemptions.approve', defaultMessage: 'Approve'},
    reject: {id: 'rr.redemptions.reject', defaultMessage: 'Decline'},
    fulfill: {id: 'rr.redemptions.fulfill', defaultMessage: 'Delivered'},
};

const ACTION_LABELS: Record<RedemptionAction, {id: string; defaultMessage: string}> = {
    approve: {id: 'rr.redemptions.approve_label', defaultMessage: "Approve {name}'s request for {reward}"},
    reject: {id: 'rr.redemptions.reject_label', defaultMessage: "Decline {name}'s request for {reward}"},
    fulfill: {id: 'rr.redemptions.fulfill_label', defaultMessage: 'Mark {reward} delivered to {name}'},
};

const DIALOG_TITLES: Record<RedemptionAction, {id: string; defaultMessage: string}> = {
    approve: {id: 'rr.redemptions.title_approve', defaultMessage: "Approve {name}'s request for {reward}?"},
    reject: {id: 'rr.redemptions.title_reject', defaultMessage: "Decline {name}'s request for {reward}?"},
    fulfill: {id: 'rr.redemptions.title_fulfill', defaultMessage: 'Did {name} get {reward}?'},
};

const STATUS_TEXT: Partial<Record<HandlerRedemption['status'], {id: string; defaultMessage: string}>> & {rejected: {id: string; defaultMessage: string}} = {
    fulfilled: {id: 'rr.redemptions.status_fulfilled', defaultMessage: 'Delivered'},
    rejected: {id: 'rr.redemptions.status_rejected', defaultMessage: 'Declined'},
    cancelled: {id: 'rr.redemptions.status_cancelled', defaultMessage: 'Canceled by the requester'},
};

const EMPTY_TEXT: Record<RedemptionView, {id: string; defaultMessage: string}> = {
    open: {id: 'rr.redemptions.empty_open', defaultMessage: 'No requests are waiting.'},
    approved: {id: 'rr.redemptions.empty_approved', defaultMessage: 'No approved requests are waiting for delivery.'},
    closed: {id: 'rr.redemptions.empty_closed', defaultMessage: 'No requests are closed yet.'},
};

type DialogProps = {
    client: Client;
    teamID: string;
    dialog: Dialog;
    onCancel: () => void;
    onDone: (d: Dialog) => void;
    onDecided: (message: string) => void;
};

// ActionDialog confirms one action with an optional note, or a required reason to decline.
const ActionDialog = ({client, teamID, dialog, onCancel, onDone, onDecided}: DialogProps) => {
    const intl = useIntl();
    const {item, action} = dialog;
    const [text, setText] = useState('');
    const [sending, setSending] = useState(false);
    const [error, setError] = useState('');
    const title = useRef<HTMLSpanElement>(null);
    const reject = action === 'reject';
    const titleID = `rr-redemption-title-${item.id}`;
    const hintID = 'rr-redemption-hint';

    const submit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sending || (reject && !text.trim())) {
            return;
        }
        setSending(true);
        setError('');
        const note = text.trim();
        let body: {note?: string; reason?: string} = {};
        if (reject) {
            body = {reason: note};
        } else if (note) {
            body = {note};
        }
        try {
            await client.handleRedemption(teamID, item.id, action, body);
            onDone(dialog);
        } catch (err) {
            setSending(false);
            if (err instanceof RecognitionApiError && err.body.id === 'rr.redemptions.already_decided') {
                onDecided(err.body.message);
                return;
            }
            setError(err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body.message : intl.formatMessage({id: 'rr.redemptions.failed', defaultMessage: "Couldn't handle the request. Try again."}));
        }
    };

    return (
        <Modal
            show={true}
            onHide={onCancel}
            onEntered={() => title.current?.focus()}
            aria-labelledby={titleID}
            className='RedemptionDialog'
        >
            <form onSubmit={submit}>
                <Modal.Header closeButton={true}>
                    <Modal.Title id={titleID}>
                        <span
                            ref={title}
                            tabIndex={-1}
                        >
                            {intl.formatMessage(DIALOG_TITLES[action], {name: item.user.display_name, reward: item.reward_name})}
                        </span>
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <label
                        className='RecognitionAdmin__label'
                        htmlFor='rr-redemption-note'
                    >
                        {reject ? intl.formatMessage({id: 'rr.redemptions.reason_label', defaultMessage: 'Reason'}) : intl.formatMessage({id: 'rr.redemptions.note_label', defaultMessage: 'Note (optional)'})}
                    </label>
                    <textarea
                        id='rr-redemption-note'
                        name='note'
                        aria-required={reject || undefined}
                        className='form-control'
                        rows={3}
                        maxLength={MAX_NOTE}
                        value={text}
                        required={reject}
                        aria-describedby={hintID}
                        aria-invalid={error ? true : undefined}
                        onChange={(e) => setText(e.target.value)}
                    />
                    <p
                        id={hintID}
                        className='RecognitionAdmin__help'
                    >
                        {reject ? intl.formatMessage({id: 'rr.redemptions.reason_hint', defaultMessage: 'The requester gets it in a DM, and their points come back. It is also kept in the audit log.'}) : intl.formatMessage({id: 'rr.redemptions.note_hint', defaultMessage: 'The requester gets it in a DM. It is also kept in the audit log, so leave out addresses and contact details.'})}
                    </p>
                    {error && (
                        <p
                            className='RecognitionAdmin__fieldError'
                            role='alert'
                        >{error}</p>
                    )}
                </Modal.Body>
                <Modal.Footer>
                    <SubmitHint
                        form='redemption'
                        show={reject && !sending && !text.trim()}
                    />
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={onCancel}
                    >
                        <FormattedMessage
                            id='rr.redemptions.dialog_cancel'
                            defaultMessage='Cancel'
                        />
                    </button>
                    <button
                        type='submit'
                        className={reject ? 'btn btn-danger' : 'btn btn-primary'}
                        disabled={sending || (reject && !text.trim())}
                        aria-describedby={submitHintFor('redemption', reject && !sending && !text.trim())}
                    >
                        {intl.formatMessage(ACTION_TEXT[action])}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
};

export default RedemptionsTab;
