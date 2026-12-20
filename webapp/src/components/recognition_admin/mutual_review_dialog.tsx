import {RecognitionApiError} from 'client/api';
import type Client from 'client/api';
import React, {useRef, useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

import type {MutualPair} from 'types/recognition';

type Props = {
    client: Pick<Client, 'reviewMutualPair'>;
    teamID: string;
    pair: MutualPair;
    nameA: string;
    nameB: string;

    // onClose says whether the pair turned out to have left the list.
    onClose: (stale: boolean) => void;
    onDone: () => void;
};

const MAX_NOTE = 500;
const NOTE_ID = 'rr-review-note';

// MutualReviewDialog marks a pair as reviewed, with a note if the admin wants one
// (specs/021-abuse-review/contracts/ui.md). The review covers what the row counted: a
// recognition sent since then stays for the next time.
export function MutualReviewDialog({client, teamID, pair, nameA, nameB, onClose, onDone}: Props) {
    const intl = useIntl();
    const [note, setNote] = useState('');
    const [sending, setSending] = useState(false);
    const [stale, setStale] = useState(false);
    const [error, setError] = useState('');
    const title = useRef<HTMLSpanElement>(null);
    const titleID = 'rr-review-title';

    // A review that is on its way cannot be taken back, so the dialog stays until it is answered.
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
        setError('');
        try {
            await client.reviewMutualPair(teamID, {user_a: pair.user_a, user_b: pair.user_b, through_at: pair.last_at, note: note.trim()});
            onDone();
        } catch (err) {
            setSending(false);
            if (err instanceof RecognitionApiError && err.body.id !== 'rr.internal') {
                setStale(err.body.status_code === 409);
                setError(err.body.message);
                return;
            }
            setError(intl.formatMessage({id: 'rr.reviews.failed', defaultMessage: "Couldn't mark it as reviewed. Try again."}));
        }
    };

    return (
        <Modal
            show={true}
            onHide={close}
            onEntered={() => title.current?.focus()}
            aria-labelledby={titleID}
            className='AdjustDialog'
        >
            <form onSubmit={submit}>
                <Modal.Header closeButton={true}>
                    <Modal.Title id={titleID}>
                        <span
                            ref={title}
                            tabIndex={-1}
                        >
                            {intl.formatMessage({id: 'rr.reviews.dialog_title', defaultMessage: 'Mark as reviewed · {a} and {b}'}, {a: nameA, b: nameB})}
                        </span>
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <p className='RecognitionAdmin__help'>
                        {intl.formatMessage({id: 'rr.reviews.dialog_help', defaultMessage: 'This leaves the list and is kept in the audit log. It comes back if new recognitions meet the criteria again.'})}
                    </p>
                    <div className='RecognitionAdmin__field'>
                        <label
                            className='RecognitionAdmin__label'
                            htmlFor={NOTE_ID}
                        >
                            {intl.formatMessage({id: 'rr.reviews.note', defaultMessage: 'Note (optional)'})}
                        </label>
                        <textarea
                            id={NOTE_ID}
                            name='note'
                            className='form-control'
                            rows={3}
                            maxLength={MAX_NOTE}
                            value={note}
                            aria-describedby='rr-review-note-help'
                            onChange={(e) => setNote(e.target.value)}
                        />
                        <p className='AdjustDialog__count'>
                            {intl.formatMessage({id: 'rr.adjust.count', defaultMessage: '{count}/{max}'}, {count: Array.from(note).length, max: MAX_NOTE})}
                        </p>
                        <p
                            id='rr-review-note-help'
                            className='RecognitionAdmin__help'
                        >
                            {intl.formatMessage({id: 'rr.reviews.note_help', defaultMessage: 'Admins who can see the audit log will see this.'})}
                        </p>
                    </div>
                    {error && (
                        <p
                            className='RecognitionAdmin__fieldError'
                            role='alert'
                        >{error}</p>
                    )}
                </Modal.Body>
                <Modal.Footer>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        disabled={sending}
                        onClick={close}
                    >
                        {intl.formatMessage({id: 'rr.adjust.cancel', defaultMessage: 'Cancel'})}
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={sending || stale}
                    >
                        {sending ? intl.formatMessage({id: 'rr.reviews.sending', defaultMessage: 'Marking…'}) : intl.formatMessage({id: 'rr.reviews.review', defaultMessage: 'Mark as reviewed'})}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
}
