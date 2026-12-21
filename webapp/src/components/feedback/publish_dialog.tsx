import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

import type {FeedbackItem} from 'types/recognition';

import {personName} from './format';

const titleID = 'rr-feedback-publish-title';

type Props = {
    client: Pick<Client, 'askToPublishFeedback'>;
    teamID: string;
    feedback: FeedbackItem;

    // onClose says whether the lists turned out to be out of date.
    onClose: (stale: boolean) => void;
    onDone: (feedback: FeedbackItem) => void;
};

// FeedbackPublishDialog confirms asking the giver to make what went well a public recognition
// (specs/025-peer-feedback/contracts/ui.md §3).
export function FeedbackPublishDialog({client, teamID, feedback, onClose, onDone}: Props) {
    const intl = useIntl();
    const [sending, setSending] = useState(false);
    const [stale, setStale] = useState(false);
    const [formError, setFormError] = useState('');
    const name = personName(feedback.giver);

    const close = () => {
        if (!sending) {
            onClose(stale);
        }
    };
    const submit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sending || stale) {
            return;
        }
        setSending(true);
        setFormError('');
        try {
            onDone(await client.askToPublishFeedback(teamID, feedback.id));
        } catch (err) {
            setSending(false);
            const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;

            // A refusal means the feedback or the team changed: asking again would not help.
            setStale(Boolean(body));
            setFormError(body?.message || intl.formatMessage({id: 'rr.feedback.publish.failed', defaultMessage: "Couldn't ask. Try again."}));
        }
    };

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
                        {intl.formatMessage({id: 'rr.feedback.publish.title', defaultMessage: 'Make it a public recognition'})}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <p className='AwardDialog__note'>
                            {intl.formatMessage({
                                id: 'rr.feedback.publish.confirm',
                                defaultMessage: "{name} is asked first. If they agree, what went well is posted in the recognition channel as {name}'s recognition.",
                            }, {name})}
                        </p>
                        {formError && (
                            <p
                                className='RecognitionAdmin__fieldError'
                                role='alert'
                            >{formError}</p>
                        )}
                    </div>
                </Modal.Body>
                <Modal.Footer>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        disabled={sending}
                        onClick={close}
                    >
                        {stale ?
                            intl.formatMessage({id: 'rr.feedback.close', defaultMessage: 'Close'}) :
                            intl.formatMessage({id: 'rr.feedback.cancel', defaultMessage: 'Cancel'})}
                    </button>
                    {!stale && (
                        <button
                            type='submit'
                            className='btn btn-primary'
                            disabled={sending}
                        >
                            {sending ?
                                intl.formatMessage({id: 'rr.feedback.publish.asking', defaultMessage: 'Asking…'}) :
                                intl.formatMessage({id: 'rr.feedback.publish.submit', defaultMessage: 'Ask'})}
                        </button>
                    )}
                </Modal.Footer>
            </form>
        </Modal>
    );
}
