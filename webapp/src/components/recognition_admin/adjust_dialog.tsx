import {RecognitionApiError, newRequestKey} from 'client/api';
import React, {useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import {Modal} from 'components/utils/dialog';

import type {AdjustmentRequest, AdjustmentResult} from 'types/recognition';

import {SubmitHint, submitHintFor} from './submit_hint';

export type AdjustClient = {
    adjustPoints: (teamID: string, request: AdjustmentRequest) => Promise<AdjustmentResult>;
};

type Props = {
    client: AdjustClient;
    teamID: string;
    person: {id: string; name: string};

    // balance and redeemable are the person's points now, as the tab last read them.
    balance: number;
    redeemable: number;
    onClose: () => void;

    // onDone gets the server's answer and the sentence to announce.
    onDone: (result: AdjustmentResult, message: string) => void;
};

type Field = 'delta' | 'reason';

const MAX_AMOUNT = 100000;
const MAX_REASON = 500;
const AMOUNT_ID = 'rr-adjust-amount';
const REASON_ID = 'rr-adjust-reason';

// AdjustDialog raises or lowers one member's points (specs/019-audit-adjustment/contracts/ui.md
// §2). It shows the points after and who will see the reason before the admin presses Adjust.
// The request key is made when the dialog opens, so a retry asks for the same adjustment.
export function AdjustDialog({client, teamID, person, balance, redeemable, onClose, onDone}: Props) {
    const intl = useIntl();
    const [key] = useState(newRequestKey);
    const [down, setDown] = useState(false);
    const [amountText, setAmountText] = useState('');
    const [reason, setReason] = useState('');
    const [sending, setSending] = useState(false);
    const [fieldError, setFieldError] = useState<{field: Field; message: string} | null>(null);
    const [error, setError] = useState('');
    const title = useRef<HTMLSpanElement>(null);
    const amountRef = useRef<HTMLInputElement>(null);
    const reasonRef = useRef<HTMLTextAreaElement>(null);
    const titleID = `rr-adjust-title-${person.id}`;
    const points = (n: number) => intl.formatMessage({id: 'rr.points.amount', defaultMessage: '{points}P'}, {points: intl.formatNumber(n)});

    const amount = (/^\d+$/).test(amountText) ? Number(amountText) : 0;
    const amountOk = amount >= 1 && amount <= MAX_AMOUNT && (!down || amount <= redeemable);
    const trimmed = reason.trim();
    const reasonOk = trimmed.length > 0 && Array.from(trimmed).length <= MAX_REASON;
    const delta = down ? -amount : amount;

    const submit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sending || !amountOk || !reasonOk) {
            return;
        }
        setSending(true);
        setFieldError(null);
        setError('');
        try {
            const result = await client.adjustPoints(teamID, {user_id: person.id, delta, reason: trimmed, request_key: key});
            const values = {name: person.name, points: points(amount)};
            if (down) {
                onDone(result, intl.formatMessage({id: 'rr.adjust.done_down', defaultMessage: "Removed {points} from {name}'s points."}, values));
            } else {
                onDone(result, intl.formatMessage({id: 'rr.adjust.done_up', defaultMessage: "Added {points} to {name}'s points."}, values));
            }
        } catch (err) {
            setSending(false);
            if (err instanceof RecognitionApiError && err.body.id !== 'rr.internal') {
                const field = err.body.field;
                if (field === 'delta' || field === 'reason') {
                    setFieldError({field, message: err.body.message});
                    (field === 'delta' ? amountRef.current : reasonRef.current)?.focus();
                    return;
                }
                setError(err.body.message);
                return;
            }
            setError(intl.formatMessage({id: 'rr.adjust.failed', defaultMessage: "Couldn't adjust the points. Try again."}));
        }
    };

    const errorFor = (field: Field, id: string) => fieldError?.field === field && (
        <p
            id={id}
            className='RecognitionAdmin__fieldError'
        >{fieldError.message}</p>
    );

    return (
        <Modal
            show={true}
            onHide={onClose}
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
                            {intl.formatMessage({id: 'rr.adjust.title', defaultMessage: 'Adjust points · {name}'}, {name: person.name})}
                        </span>
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <fieldset className='AdjustDialog__direction'>
                        <legend className='RecognitionAdmin__label'>
                            {intl.formatMessage({id: 'rr.adjust.direction', defaultMessage: 'Change'})}
                        </legend>
                        <label>
                            <input
                                id='rr-adjust-up'
                                type='radio'
                                name='rr-adjust-direction'
                                checked={!down}
                                onChange={() => setDown(false)}
                            />
                            {intl.formatMessage({id: 'rr.adjust.up', defaultMessage: 'Add'})}
                        </label>
                        <label>
                            <input
                                id='rr-adjust-down'
                                type='radio'
                                name='rr-adjust-direction'
                                checked={down}
                                onChange={() => setDown(true)}
                            />
                            {intl.formatMessage({id: 'rr.adjust.down', defaultMessage: 'Remove'})}
                        </label>
                    </fieldset>
                    <div className='RecognitionAdmin__field'>
                        <label
                            className='RecognitionAdmin__label'
                            htmlFor={AMOUNT_ID}
                        >
                            {intl.formatMessage({id: 'rr.adjust.amount', defaultMessage: 'Points'})}
                        </label>
                        <div className='AdjustDialog__amount'>
                            <input
                                ref={amountRef}
                                id={AMOUNT_ID}
                                name='amount'
                                aria-required='true'
                                type='text'
                                inputMode='numeric'
                                autoComplete='off'
                                className='form-control'
                                value={amountText}
                                aria-invalid={fieldError?.field === 'delta' ? true : undefined}
                                aria-describedby={[down ? 'rr-adjust-down-help' : '', fieldError?.field === 'delta' ? `${AMOUNT_ID}-error` : ''].filter(Boolean).join(' ') || undefined}
                                onChange={(e) => setAmountText(e.target.value.trim())}
                            />
                            <span aria-hidden='true'>{'P'}</span>
                        </div>
                        {down && (
                            <p
                                id='rr-adjust-down-help'
                                className='RecognitionAdmin__help'
                            >
                                {intl.formatMessage({id: 'rr.adjust.down_help', defaultMessage: 'You can remove up to {points}, the points available now.'}, {points: points(redeemable)})}
                            </p>
                        )}
                        {errorFor('delta', `${AMOUNT_ID}-error`)}
                    </div>
                    <div className='RecognitionAdmin__field'>
                        <label
                            className='RecognitionAdmin__label'
                            htmlFor={REASON_ID}
                        >
                            {intl.formatMessage({id: 'rr.adjust.reason', defaultMessage: 'Reason'})}
                        </label>
                        <textarea
                            ref={reasonRef}
                            id={REASON_ID}
                            name='reason'
                            aria-required='true'
                            className='form-control'
                            rows={3}
                            maxLength={MAX_REASON}
                            value={reason}
                            aria-invalid={fieldError?.field === 'reason' ? true : undefined}
                            aria-describedby={['rr-adjust-visible', fieldError?.field === 'reason' ? `${REASON_ID}-error` : ''].filter(Boolean).join(' ')}
                            onChange={(e) => setReason(e.target.value)}
                        />
                        <p className='AdjustDialog__count'>
                            {intl.formatMessage({id: 'rr.adjust.count', defaultMessage: '{count}/{max}'}, {count: Array.from(reason).length, max: MAX_REASON})}
                        </p>
                        <p
                            id='rr-adjust-visible'
                            className='RecognitionAdmin__help'
                        >
                            {intl.formatMessage({id: 'rr.adjust.visible', defaultMessage: '{name} will see the reason and your name.'}, {name: person.name})}
                        </p>
                        {errorFor('reason', `${REASON_ID}-error`)}
                    </div>
                    <p className='AdjustDialog__after'>
                        {intl.formatMessage({id: 'rr.adjust.after', defaultMessage: 'Points after: {points}'}, {points: points(balance + delta)})}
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
                        form='adjust'
                        show={!sending && (!amountOk || !reasonOk)}
                    />
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={onClose}
                    >
                        {intl.formatMessage({id: 'rr.adjust.cancel', defaultMessage: 'Cancel'})}
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={sending || !amountOk || !reasonOk}
                        aria-describedby={submitHintFor('adjust', !sending && (!amountOk || !reasonOk))}
                    >
                        {sending ? intl.formatMessage({id: 'rr.adjust.sending', defaultMessage: 'Adjusting…'}) : intl.formatMessage({id: 'rr.adjust.submit', defaultMessage: 'Adjust'})}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
}
