import {RecognitionApiError} from 'client/api';
import type Client from 'client/api';
import React, {useRef, useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

import type {DepartedOutcome, DepartedPerson} from 'types/recognition';

type Props = {
    client: Pick<Client, 'settleDeparted'>;
    teamID: string;
    person: DepartedPerson;
    name: string;

    // amount is the balance as the list shows it.
    amount: string;

    // onClose says whether the list turned out to be out of date.
    onClose: (stale: boolean) => void;
    onDone: () => void;
};

const MAX_NOTE = 500;
const NOTE_ID = 'rr-departed-note';
const REQUIRED_ID = 'rr-departed-outcome-error';
const OUTCOMES: DepartedOutcome[] = ['paid', 'none'];

// DepartedDialog settles all the points of someone who left
// (specs/022-departed-points/contracts/ui.md). It cannot be undone, so no outcome is picked
// beforehand.
export function DepartedDialog({client, teamID, person, name, amount, onClose, onDone}: Props) {
    const intl = useIntl();
    const [outcome, setOutcome] = useState<DepartedOutcome | null>(null);
    const [missing, setMissing] = useState(false);
    const [note, setNote] = useState('');
    const [sending, setSending] = useState(false);
    const [stale, setStale] = useState(false);
    const [error, setError] = useState('');
    const title = useRef<HTMLSpanElement>(null);
    const firstOutcome = useRef<HTMLInputElement>(null);
    const titleID = 'rr-departed-title';

    // A settlement that is on its way cannot be taken back, so the dialog stays until it is answered.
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
        if (!outcome) {
            setMissing(true);
            firstOutcome.current?.focus();
            return;
        }
        setSending(true);
        setError('');
        try {
            await client.settleDeparted(teamID, person.user_id, {outcome, points: person.balance, note: note.trim()});
            onDone();
        } catch (err) {
            setSending(false);
            if (err instanceof RecognitionApiError && err.body.id !== 'rr.internal') {
                // Points that are too new only need a wait; any other conflict needs a new list.
                setStale(err.body.status_code === 409 && err.body.id !== 'rr.departed.recent');
                setError(err.body.message);
                return;
            }
            setError(intl.formatMessage({id: 'rr.departed.failed', defaultMessage: "Couldn't settle the points. Try again."}));
        }
    };

    const labels = {
        paid: intl.formatMessage({id: 'rr.departed.paid', defaultMessage: 'Paid'}),
        none: intl.formatMessage({id: 'rr.departed.none', defaultMessage: 'Not paid'}),
    };
    const helps = {
        paid: intl.formatMessage({id: 'rr.departed.paid_help', defaultMessage: "The company paid or will pay it. It's included in this month's settlement."}),
        none: intl.formatMessage({id: 'rr.departed.none_help', defaultMessage: "Closed without paying. It isn't included in the settlement."}),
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
                            {intl.formatMessage({id: 'rr.departed.dialog_title', defaultMessage: 'Settle points of {name}'}, {name})}
                        </span>
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <p>
                        {intl.formatMessage({id: 'rr.departed.dialog_help', defaultMessage: "This settles all {amount} and sets the balance to 0. It can't be undone."}, {amount})}
                    </p>
                    <fieldset
                        className='AdjustDialog__direction AdjustDialog__outcomes'
                        aria-describedby={missing ? REQUIRED_ID : undefined}
                    >
                        <legend className='RecognitionAdmin__label'>
                            {intl.formatMessage({id: 'rr.departed.outcome', defaultMessage: 'Outcome'})}
                        </legend>
                        {OUTCOMES.map((o, i) => (
                            <div key={o}>
                                <label>
                                    <input
                                        ref={i === 0 ? firstOutcome : undefined}
                                        type='radio'
                                        name='rr-departed-outcome'
                                        value={o}
                                        checked={outcome === o}
                                        aria-describedby={`rr-departed-${o}-help`}
                                        onChange={() => {
                                            setOutcome(o);
                                            setMissing(false);
                                        }}
                                    />
                                    {labels[o]}
                                </label>
                                <p
                                    id={`rr-departed-${o}-help`}
                                    className='RecognitionAdmin__help'
                                >{helps[o]}</p>
                            </div>
                        ))}
                        {missing && (
                            <p
                                id={REQUIRED_ID}
                                className='RecognitionAdmin__fieldError'
                                role='alert'
                            >
                                {intl.formatMessage({id: 'rr.departed.outcome_required', defaultMessage: 'Choose an outcome.'})}
                            </p>
                        )}
                    </fieldset>
                    <div className='RecognitionAdmin__field'>
                        <label
                            className='RecognitionAdmin__label'
                            htmlFor={NOTE_ID}
                        >
                            {intl.formatMessage({id: 'rr.departed.note', defaultMessage: 'Note (optional)'})}
                        </label>
                        <textarea
                            id={NOTE_ID}
                            name='note'
                            className='form-control'
                            rows={3}
                            maxLength={MAX_NOTE}
                            value={note}
                            aria-describedby='rr-departed-note-help'
                            onChange={(e) => setNote(e.target.value)}
                        />
                        <p className='AdjustDialog__count'>
                            {intl.formatMessage({id: 'rr.adjust.count', defaultMessage: '{count}/{max}'}, {count: Array.from(note).length, max: MAX_NOTE})}
                        </p>
                        <p
                            id='rr-departed-note-help'
                            className='RecognitionAdmin__help'
                        >
                            {intl.formatMessage({id: 'rr.departed.note_help', defaultMessage: 'Only admins who can see the audit log will see this.'})}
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
                        {sending ? intl.formatMessage({id: 'rr.departed.sending', defaultMessage: 'Settling…'}) : intl.formatMessage({id: 'rr.departed.settle', defaultMessage: 'Settle'})}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
}
