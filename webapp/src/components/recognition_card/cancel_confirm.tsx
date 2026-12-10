import {RecognitionApiError} from 'client/api';
import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

type Props = {

    // onCancel asks the server to cancel. On success the host deletes the post, which removes
    // the card, so nothing else happens here.
    onCancel: () => Promise<void>;
    onKeep: () => void;
};

// CancelConfirm is the row that replaces the card footer before cancelling (contracts/ui.md
// "수정·취소"). The focus starts on keeping the recognition; Esc keeps it too.
export function CancelConfirm({onCancel, onKeep}: Props) {
    const intl = useIntl();
    const keep = useRef<HTMLButtonElement>(null);
    const asking = useRef(false);
    const [error, setError] = useState('');

    useEffect(() => {
        keep.current?.focus();
    }, []);

    const cancel = async () => {
        if (asking.current) {
            return;
        }
        asking.current = true;
        setError('');
        try {
            await onCancel();
        } catch (err) {
            const closed = err instanceof RecognitionApiError && err.body.id === 'rr.recognitions.edit_window_closed';
            setError(closed ? intl.formatMessage({id: 'rr.card.cancel_closed', defaultMessage: 'It has been more than 15 minutes, so it can no longer be cancelled.'}) : intl.formatMessage({id: 'rr.card.cancel_error', defaultMessage: 'The recognition was not cancelled. Try again in a moment.'}));
            asking.current = false;
        }
    };

    return (
        <div
            className='RecognitionCard__confirm'
            role='group'
            onKeyDown={(e) => {
                if (e.key === 'Escape') {
                    e.stopPropagation();
                    onKeep();
                }
            }}
        >
            <p className='RecognitionCard__confirmText'>
                {intl.formatMessage({id: 'rr.card.cancel_confirm', defaultMessage: 'Cancel this recognition? The card, its notices and badges will all go.'})}
            </p>
            {error && (
                <p
                    className='RecognitionCard__error'
                    role='alert'
                >
                    {error}
                </p>
            )}
            <div className='RecognitionCard__actions'>
                <button
                    ref={keep}
                    type='button'
                    className='RecognitionCard__textButton'
                    onClick={onKeep}
                >
                    {intl.formatMessage({id: 'rr.card.cancel_keep', defaultMessage: 'Keep it'})}
                </button>
                <button
                    type='button'
                    className='RecognitionCard__textButton RecognitionCard__danger'
                    onClick={cancel}
                >
                    {intl.formatMessage({id: 'rr.card.cancel_do', defaultMessage: 'Cancel recognition'})}
                </button>
            </div>
        </div>
    );
}
