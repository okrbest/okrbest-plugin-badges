import type Client from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import {focusInside, focusLost} from 'components/utils/focus';

import type {PendingFeedback} from 'types/general';
import type {FeedbackItem, FeedbackMyRequest, FeedbackTab as TabData, FeedbackToAnswer} from 'types/recognition';

import {FeedbackAnswerDialog, sourceLink} from './answer_dialog';
import {feedbackDay, feedbackWhen, personName, publishState} from './format';
import {FeedbackGiveDialog} from './give_dialog';
import {FeedbackPublishDialog} from './publish_dialog';
import {FeedbackRequestDialog} from './request_dialog';

import './feedback.scss';

export type FeedbackClient = Pick<Client, 'getFeedback' | 'requestFeedback' | 'getFeedbackRequest' | 'answerFeedback' | 'giveFeedback' | 'askToPublishFeedback'>;

type Props = {
    client: FeedbackClient;
    teamID: string;
    currentUserID: string;
    siteURL: string;
    navigate: (path: string) => void;

    // pending is what the tab was asked to open from outside the panel (research R12).
    pending: PendingFeedback | null;
    onPendingDone: () => void;
};

type Dialog = {kind: 'answer'; requestID: string; teamID?: string} | {kind: 'request'; source?: {id: string; preview: string}} | {kind: 'give'} | {kind: 'publish'; feedback: FeedbackItem};

type Load = {status: 'loading'} | {status: 'failed'} | {status: 'ready'; data: TabData};

// FeedbackTab is the viewer's own feedback: requests to answer, their requests with who
// answered, what they got and what they gave (specs/025-peer-feedback/contracts/ui.md §2).
export function FeedbackTab({client, teamID, currentUserID, siteURL, navigate, pending, onPendingDone}: Props) {
    const intl = useIntl();
    const [load, setLoad] = useState<Load>({status: 'loading'});
    const [dialog, setDialog] = useState<Dialog | null>(null);
    const [notice, setNotice] = useState('');
    const generation = useRef(0);
    const opener = useRef<HTMLElement | null>(null);
    const told = useRef<HTMLParagraphElement>(null);
    const focusNext = useRef<HTMLElement | null>(null);
    const root = useRef<HTMLDivElement>(null);

    const read = useCallback(async () => {
        generation.current += 1;
        const gen = generation.current;
        try {
            const data = await client.getFeedback(teamID);
            if (gen === generation.current) {
                setLoad({status: 'ready', data});
            }
        } catch {
            if (gen === generation.current) {
                setLoad({status: 'failed'});
            }
        }
    }, [client, teamID]);

    useEffect(() => {
        setLoad({status: 'loading'});
        read();
    }, [read]);

    // What was asked from outside opens once the lists are read; the request dialog needs the
    // due dates they bring.
    useEffect(() => {
        if (!pending || load.status === 'loading') {
            return;
        }
        if (pending.kind === 'answer') {
            setDialog({kind: 'answer', requestID: pending.requestId, teamID: pending.teamId});
        } else if (pending.kind === 'request' && load.status === 'ready') {
            setDialog({kind: 'request', source: pending.sourcePostId ? {id: pending.sourcePostId, preview: pending.sourcePreview ?? ''} : undefined});
        } else if (pending.kind === 'give') {
            setDialog({kind: 'give'});
        }
        onPendingDone();
    }, [pending, load.status, onPendingDone]);

    // The dialog keeps the focus while it is there, so it moves once the dialog is gone.
    // A dialog opened from outside the panel (a card, a post menu) may have nowhere to go back
    // to: the focus then goes into the tab instead of falling to the page.
    const hadDialog = useRef(false);
    useEffect(() => {
        if (dialog) {
            hadDialog.current = true;
            return;
        }
        if (focusNext.current) {
            if (focusNext.current.isConnected) {
                focusNext.current.focus();
            }
            focusNext.current = null;
        }
        if (hadDialog.current && focusLost()) {
            focusInside(root.current);
        }
        hadDialog.current = false;
    }, [dialog]);

    const open = (next: Dialog) => {
        opener.current = document.activeElement as HTMLElement | null;
        setNotice('');
        setDialog(next);
    };
    const close = (stale = false) => {
        focusNext.current = opener.current;
        setDialog(null);
        if (stale) {
            read();
        }
    };
    const done = (message: string) => {
        focusNext.current = told.current;
        setDialog(null);
        setNotice(message);
        read();
    };

    const requestButton = (
        <button
            type='button'
            className='RecognitionList__retry'
            disabled={load.status !== 'ready'}
            onClick={() => open({kind: 'request'})}
        >
            {intl.formatMessage({id: 'rr.feedback.tab.request', defaultMessage: 'Ask for feedback'})}
        </button>
    );
    const giveButton = (
        <button
            type='button'
            className='RecognitionList__retry'
            onClick={() => open({kind: 'give'})}
        >
            {intl.formatMessage({id: 'rr.feedback.tab.give', defaultMessage: 'Give feedback'})}
        </button>
    );

    const section = (id: string, title: string, rows: React.ReactNode[]) => rows.length > 0 && (
        <section aria-labelledby={id}>
            <h3
                id={id}
                className='AwardsTab__heading'
            >{title}</h3>
            <ul className='AwardsTab__list'>{rows}</ul>
        </section>
    );

    const toAnswerRow = (q: FeedbackToAnswer) => (
        <li
            key={q.id}
            className='FeedbackTab__item'
        >
            <p
                id={`rr-feedback-ask-${q.id}`}
                className='FeedbackTab__line'
            >
                {[personName(q.requester), q.topic, intl.formatMessage({id: 'rr.feedback.tab.until', defaultMessage: 'by {day}'}, {day: feedbackDay(intl, q.due_on)})].join(' · ')}
            </p>
            <div className='AwardsTab__actions'>
                <button
                    type='button'
                    className='RecognitionList__retry'
                    aria-describedby={`rr-feedback-ask-${q.id}`}
                    onClick={() => open({kind: 'answer', requestID: q.id})}
                >
                    {intl.formatMessage({id: 'rr.feedback.tab.answer', defaultMessage: 'Answer'})}
                </button>
            </div>
        </li>
    );

    const myRequestRow = (q: FeedbackMyRequest) => {
        const answered = q.asks.filter((a) => a.answered).length;
        return (
            <li
                key={q.id}
                className='FeedbackTab__item'
            >
                <p className='FeedbackTab__line'>
                    {[
                        q.topic,
                        intl.formatMessage({id: 'rr.feedback.tab.until', defaultMessage: 'by {day}'}, {day: feedbackDay(intl, q.due_on)}),
                        intl.formatMessage({id: 'rr.feedback.tab.answered_count', defaultMessage: '{answered}/{total} answered'}, {answered, total: q.asks.length}),
                    ].join(' · ')}
                </p>
                <ul className='FeedbackTab__asks'>
                    {q.asks.map((a) => (
                        <li
                            key={a.user.id}
                            className='FeedbackTab__ask'
                        >
                            {`${personName(a.user)} `}
                            <span className={a.answered ? 'FeedbackTab__done' : 'FeedbackTab__waiting'}>
                                {a.answered ?
                                    intl.formatMessage({id: 'rr.feedback.tab.ask_answered', defaultMessage: 'answered'}) :
                                    intl.formatMessage({id: 'rr.feedback.tab.ask_waiting', defaultMessage: 'not yet'})}
                            </span>
                        </li>
                    ))}
                </ul>
            </li>
        );
    };

    // publishLine says where feedback stands on going public, with a link to the card once it is
    // out, and offers the receiver to ask for it while nothing was asked.
    const publishLine = (f: FeedbackItem, sent: boolean, canPublish: boolean) => {
        if (f.publish === 'none') {
            return !sent && canPublish && (
                <div className='AwardsTab__actions'>
                    <button
                        type='button'
                        className='RecognitionList__retry'
                        aria-describedby={`rr-feedback-item-${f.id}`}
                        onClick={() => open({kind: 'publish', feedback: f})}
                    >
                        {intl.formatMessage({id: 'rr.feedback.tab.publish', defaultMessage: 'Make it public'})}
                    </button>
                </div>
            );
        }
        const state = publishState(intl, f.publish);
        if (f.publish === 'published' && f.recognition_post_id) {
            const path = `/_redirect/pl/${f.recognition_post_id}`;
            return (
                <p className='FeedbackTab__publish'>
                    <a
                        href={sourceLink(siteURL, f.recognition_post_id)}
                        onClick={(e) => {
                            if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) {
                                return;
                            }
                            e.preventDefault();
                            navigate(path);
                        }}
                    >{state}</a>
                </p>
            );
        }
        return <p className='FeedbackTab__publish'>{state}</p>;
    };

    const feedbackRow = (f: FeedbackItem, sent: boolean, canPublish: boolean) => {
        const who = sent ? intl.formatMessage({id: 'rr.feedback.tab.to', defaultMessage: 'To {name}'}, {name: personName(f.receiver)}) : personName(f.giver);
        const what = f.topic || (f.request_id ? '' : intl.formatMessage({id: 'rr.feedback.tab.first', defaultMessage: 'Sent first'}));
        return (
            <li
                key={f.id}
                className='FeedbackTab__item'
            >
                <p
                    id={`rr-feedback-item-${f.id}`}
                    className='FeedbackTab__line'
                >
                    {[who, what, feedbackWhen(intl, f.created_at)].filter(Boolean).join(' · ')}
                </p>
                <div className='FeedbackTab__strengths'>
                    <span className='FeedbackTab__label'>
                        {intl.formatMessage({id: 'rr.feedback.item.strengths', defaultMessage: 'What went well'})}
                    </span>
                    <p className='FeedbackTab__text'>{f.strengths}</p>
                </div>
                {f.suggestions && (
                    <div className='FeedbackTab__suggestions'>
                        <span className='FeedbackTab__label'>
                            {intl.formatMessage({id: 'rr.feedback.item.suggestions', defaultMessage: 'What could be even better'})}
                        </span>
                        <p className='FeedbackTab__text'>{f.suggestions}</p>
                    </div>
                )}
                {publishLine(f, sent, canPublish)}
            </li>
        );
    };

    let content: React.ReactNode;
    if (load.status === 'loading') {
        content = (
            <p
                className='FeedbackTab__state'
                role='status'
            >
                {intl.formatMessage({id: 'rr.feedback.tab.loading', defaultMessage: 'Loading feedback…'})}
            </p>
        );
    } else if (load.status === 'failed') {
        content = (
            <div
                className='FeedbackTab__state'
                role='alert'
            >
                <p>{intl.formatMessage({id: 'rr.feedback.tab.failed', defaultMessage: "Couldn't load feedback."})}</p>
                <button
                    type='button'
                    className='RecognitionList__retry'
                    onClick={() => {
                        setLoad({status: 'loading'});
                        read();
                    }}
                >
                    {intl.formatMessage({id: 'rr.feedback.tab.retry', defaultMessage: 'Try again'})}
                </button>
            </div>
        );
    } else {
        const {data} = load;
        const empty = !data.to_answer.length && !data.my_requests.length && !data.received.length && !data.sent.length;
        content = empty ? (
            <p className='FeedbackTab__state'>
                {intl.formatMessage({id: 'rr.feedback.tab.empty', defaultMessage: 'No feedback yet. Ask a colleague for some.'})}
            </p>
        ) : (
            <>
                {section('rr-feedback-to-answer', intl.formatMessage({id: 'rr.feedback.tab.to_answer', defaultMessage: 'Requests to answer ({count})'}, {count: data.to_answer.length}), data.to_answer.map(toAnswerRow))}
                {section('rr-feedback-mine', intl.formatMessage({id: 'rr.feedback.tab.my_requests', defaultMessage: 'My requests'}), data.my_requests.map(myRequestRow))}
                {section('rr-feedback-received', intl.formatMessage({id: 'rr.feedback.tab.received', defaultMessage: 'Feedback received'}), data.received.map((f) => feedbackRow(f, false, data.can_publish)))}
                {section('rr-feedback-sent', intl.formatMessage({id: 'rr.feedback.tab.sent', defaultMessage: 'Feedback sent'}), data.sent.map((f) => feedbackRow(f, true, false)))}
            </>
        );
    }

    return (
        <div
            ref={root}
            className='AwardsTab FeedbackTab'
        >
            <p
                ref={told}
                className='AwardsTab__notice'
                role='status'
                tabIndex={-1}
            >{notice}</p>
            <div className='FeedbackTab__actions'>{requestButton}{giveButton}</div>
            {content}
            {dialog?.kind === 'answer' && (
                <FeedbackAnswerDialog
                    client={client}
                    teamID={dialog.teamID || teamID}
                    requestID={dialog.requestID}
                    siteURL={siteURL}
                    navigate={navigate}
                    onClose={close}
                    onDone={() => done(intl.formatMessage({id: 'rr.feedback.tab.answered', defaultMessage: 'Feedback sent'}))}
                />
            )}
            {dialog?.kind === 'request' && load.status === 'ready' && (
                <FeedbackRequestDialog
                    client={client}
                    teamID={teamID}
                    currentUserID={currentUserID}
                    due={load.data.due}
                    source={dialog.source}
                    onClose={() => close()}
                    onDone={() => done(intl.formatMessage({id: 'rr.feedback.tab.requested', defaultMessage: 'Request sent'}))}
                />
            )}
            {dialog?.kind === 'publish' && (
                <FeedbackPublishDialog
                    client={client}
                    teamID={teamID}
                    feedback={dialog.feedback}
                    onClose={close}
                    onDone={() => done(intl.formatMessage({id: 'rr.feedback.tab.publish_asked', defaultMessage: 'Asked for consent'}))}
                />
            )}
            {dialog?.kind === 'give' && (
                <FeedbackGiveDialog
                    client={client}
                    teamID={teamID}
                    currentUserID={currentUserID}
                    onClose={() => close()}
                    onDone={() => done(intl.formatMessage({id: 'rr.feedback.tab.answered', defaultMessage: 'Feedback sent'}))}
                />
            )}
        </div>
    );
}
