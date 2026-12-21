import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useEffect, useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

import type {FeedbackItem, FeedbackRequestView} from 'types/recognition';

import {checkTexts, FeedbackTexts, textIds} from './feedback_texts';
import type {TextErrors} from './feedback_texts';
import {feedbackDay, personName} from './format';

import {sitePath} from '../recognition_panel/panel_item';

const PREFIX = 'rr-feedback-answer';
const titleID = `${PREFIX}-title`;

type Props = {
    client: Pick<Client, 'getFeedbackRequest' | 'answerFeedback'>;
    teamID: string;
    requestID: string;
    siteURL: string;
    navigate?: (path: string) => void;

    // onClose says whether the request turned out to be out of date.
    onClose: (stale: boolean) => void;
    onDone: (feedback: FeedbackItem) => void;
};

// sourceLink is the link to a request's message, which the server finds in its team.
export const sourceLink = (siteURL: string, postID: string) => `${siteURL}/_redirect/pl/${postID}`;

// FeedbackAnswerDialog is one person's one answer to a request (specs/025-peer-feedback/contracts/ui.md §3).
export function FeedbackAnswerDialog({client, teamID, requestID, siteURL, navigate, onClose, onDone}: Props) {
    const intl = useIntl();
    const [request, setRequest] = useState<FeedbackRequestView | null>(null);
    const [loadError, setLoadError] = useState('');
    const [strengths, setStrengths] = useState('');
    const [suggestions, setSuggestions] = useState('');
    const [errors, setErrors] = useState<TextErrors>({});
    const [formError, setFormError] = useState('');
    const [sending, setSending] = useState(false);
    const [stale, setStale] = useState(false);
    const ids = textIds(PREFIX);

    useEffect(() => {
        let gone = false;
        client.getFeedbackRequest(teamID, requestID).then((r) => {
            if (!gone) {
                setRequest(r);
            }
        }, (err) => {
            if (!gone) {
                const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;
                setLoadError(body?.message || intl.formatMessage({id: 'rr.feedback.answer.load_failed', defaultMessage: "Couldn't read the request."}));
            }
        });
        return () => {
            gone = true;
        };
    }, [client, teamID, requestID, intl]);

    const close = () => {
        if (!sending) {
            onClose(stale || Boolean(loadError));
        }
    };
    const refuse = (next: TextErrors) => {
        setErrors(next);
        document.getElementById(next.suggestions ? ids.suggestions : ids.strengths)?.focus();
    };
    const submit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sending || stale) {
            return;
        }
        const checked = checkTexts(intl, strengths, suggestions);
        if (checked.strengths || checked.suggestions) {
            refuse(checked);
            return;
        }
        setSending(true);
        setErrors({});
        setFormError('');
        try {
            onDone(await client.answerFeedback(teamID, requestID, {strengths: strengths.trim(), suggestions: suggestions.trim()}));
        } catch (err) {
            setSending(false);
            const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;
            if (body && (body.field === 'strengths' || body.field === 'suggestions')) {
                refuse({[body.field]: body.message});
                return;
            }

            // The request closed or was answered: nothing more can be sent.
            setStale(Boolean(body));
            setFormError(body?.message || intl.formatMessage({id: 'rr.feedback.answer.failed', defaultMessage: "Couldn't send the feedback. Try again."}));
        }
    };

    let body: React.ReactNode;
    let canSend = false;
    if (loadError) {
        body = (
            <p
                className='RecognitionAdmin__fieldError'
                role='alert'
            >{loadError}</p>
        );
    } else if (request) {
        const link = request.source_post_id ? sourceLink(siteURL, request.source_post_id) : '';
        let state = '';
        if (request.answered) {
            state = intl.formatMessage({id: 'rr.feedback.answer.already', defaultMessage: 'You already answered.'});
        } else if (!request.open) {
            state = intl.formatMessage({id: 'rr.feedback.answer.closed', defaultMessage: 'This request is past its due date.'});
        }
        canSend = !state;
        body = (
            <div className='RecognitionAdmin__form'>
                <p className='AwardDialog__note'>
                    {intl.formatMessage({id: 'rr.feedback.answer.about', defaultMessage: '{topic} · by {day}'}, {topic: request.topic, day: feedbackDay(intl, request.due_on)})}
                    {link && (
                        <>
                            {' · '}
                            <a
                                href={link}
                                onClick={(e) => {
                                    if (!navigate || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) {
                                        return;
                                    }
                                    e.preventDefault();
                                    onClose(false);
                                    navigate(sitePath(link, siteURL));
                                }}
                            >
                                {intl.formatMessage({id: 'rr.feedback.source_link', defaultMessage: 'Original message'})}
                            </a>
                        </>
                    )}
                </p>
                {state ? (
                    <p
                        className='AwardDialog__note'
                        role='status'
                    >{state}</p>
                ) : (
                    <>
                        <FeedbackTexts
                            prefix={PREFIX}
                            strengths={strengths}
                            suggestions={suggestions}
                            errors={errors}
                            onChange={(next) => {
                                if (next.strengths !== undefined) {
                                    setStrengths(next.strengths);
                                }
                                if (next.suggestions !== undefined) {
                                    setSuggestions(next.suggestions);
                                }
                                setErrors({});
                            }}
                        />
                        <p className='RecognitionAdmin__help'>
                            {intl.formatMessage({id: 'rr.feedback.answer.notice', defaultMessage: "You can't change it once it is sent."})}
                        </p>
                    </>
                )}
                {formError && (
                    <p
                        className='RecognitionAdmin__fieldError'
                        role='alert'
                    >{formError}</p>
                )}
            </div>
        );
    } else {
        body = (
            <p
                className='AwardDialog__note'
                role='status'
            >
                {intl.formatMessage({id: 'rr.feedback.answer.loading', defaultMessage: 'Loading the request…'})}
            </p>
        );
    }

    return (
        <Modal
            show={true}
            onHide={close}
            restoreFocus={false}
            aria-labelledby={titleID}
            dialogClassName='RecognitionAdmin__modal AwardDialog'
        >
            <form
                noValidate={true}
                onSubmit={submit}
            >
                <Modal.Header closeButton={true}>
                    <Modal.Title id={titleID}>
                        {request ?
                            intl.formatMessage({id: 'rr.feedback.answer.title', defaultMessage: "{name}'s feedback request"}, {name: personName(request.requester)}) :
                            intl.formatMessage({id: 'rr.feedback.answer.title_plain', defaultMessage: 'Feedback request'})}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>{body}</Modal.Body>
                <Modal.Footer>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        disabled={sending}
                        onClick={close}
                    >
                        {canSend ?
                            intl.formatMessage({id: 'rr.feedback.cancel', defaultMessage: 'Cancel'}) :
                            intl.formatMessage({id: 'rr.feedback.close', defaultMessage: 'Close'})}
                    </button>
                    {canSend && (
                        <button
                            type='submit'
                            className='btn btn-primary'
                            disabled={sending || stale}
                        >
                            {sending ?
                                intl.formatMessage({id: 'rr.feedback.sending', defaultMessage: 'Sending…'}) :
                                intl.formatMessage({id: 'rr.feedback.answer.submit', defaultMessage: 'Send'})}
                        </button>
                    )}
                </Modal.Footer>
            </form>
        </Modal>
    );
}
