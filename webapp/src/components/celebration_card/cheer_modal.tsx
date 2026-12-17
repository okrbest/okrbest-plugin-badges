import {RecognitionApiError} from 'client/api';
import React, {useRef, useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {defineMessages, useIntl} from 'react-intl';

// The longest message, in characters; the server counts the same way (research R4).
export const CHEER_MAX = 200;

const ids = {
    title: 'rr-cheer-title',
    message: 'rr-cheer-message',
    count: 'rr-cheer-count',
    error: 'rr-cheer-error',
    refused: 'rr-cheer-refused',
};

// refusals turns the server's error ids into words for this dialog (contracts/api.md §6).
const refusals = defineMessages({
    'rr.celebrations.cannot_post': {id: 'rr.celebrate.cheer.error.cannot_post', defaultMessage: "You can't post in this channel, so the note wasn't sent."},
    'rr.celebrations.cannot_cheer': {id: 'rr.celebrate.cheer.error.cannot_cheer', defaultMessage: 'Only members of this team can celebrate.'},
    'rr.celebrations.own_card': {id: 'rr.celebrate.cheer.error.own_card', defaultMessage: 'This is your card. Say thanks in a reply.'},
    'rr.celebrations.message': {id: 'rr.celebrate.cheer.error.message', defaultMessage: 'Write a note of 1 to 200 characters.'},
    'rr.not_found': {id: 'rr.celebrate.cheer.error.not_found', defaultMessage: "Can't find this celebration card."},
});

const length = (s: string) => Array.from(s).length;

type Props = {
    show: boolean;

    // name is how the celebrated person is named, such as @minji.
    name: string;
    onSend: (message: string) => Promise<void>;
    onClose: () => void;
    onExited: () => void;
};

// CheerModal takes a one-line note for a celebration card (contracts/ui.md §4).
const CheerModal = ({show, name, onSend, onClose, onExited}: Props) => {
    const intl = useIntl();
    const [message, setMessage] = useState('');
    const [sending, setSending] = useState(false);
    const [empty, setEmpty] = useState(false);
    const [error, setError] = useState('');

    // lengthRefused marks the server's length refusal, which belongs to the field: the server
    // counts characters its own way, so a note within maxLength can still be too long.
    const [lengthRefused, setLengthRefused] = useState(false);
    const field = useRef<HTMLInputElement>(null);

    const send = async () => {
        if (sending) {
            return;
        }
        const text = message.trim();
        if (!text) {
            setEmpty(true);
            field.current?.focus();
            return;
        }
        setSending(true);
        setError('');
        setLengthRefused(false);
        try {
            await onSend(text);
            onClose();
        } catch (err) {
            const id = err instanceof RecognitionApiError ? err.body.id : '';
            const known = refusals[id as keyof typeof refusals];
            setError(intl.formatMessage(known ?? {id: 'rr.celebrate.cheer.error.failed', defaultMessage: "Couldn't send the note. Try again."}));
            if (id === 'rr.celebrations.message') {
                setLengthRefused(true);
                field.current?.focus();
            }
        } finally {
            setSending(false);
        }
    };

    return (
        <Modal
            show={show}
            onHide={onClose}
            onExited={onExited}
            aria-labelledby={ids.title}
            dialogClassName='CheerModal'
        >
            <form
                noValidate={true}
                onSubmit={(e) => {
                    e.preventDefault();
                    send();
                }}
            >
                <Modal.Header closeButton={true}>
                    <Modal.Title id={ids.title}>
                        {intl.formatMessage({id: 'rr.celebrate.cheer.title', defaultMessage: 'A note for {name}'}, {name})}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='CheerModal__field'>
                        <label
                            htmlFor={ids.message}
                            className='sr-only'
                        >
                            {intl.formatMessage({id: 'rr.celebrate.cheer.label', defaultMessage: 'Note'})}
                        </label>
                        <div className='CheerModal__row'>
                            <input
                                ref={field}
                                id={ids.message}
                                type='text'
                                className='form-control'
                                maxLength={CHEER_MAX}
                                autoComplete='off'
                                autoFocus={true}
                                placeholder={intl.formatMessage({id: 'rr.celebrate.cheer.placeholder', defaultMessage: 'Happy birthday! 🎉'})}
                                value={message}
                                aria-invalid={empty || lengthRefused || undefined}
                                aria-describedby={[ids.count, empty ? ids.error : '', lengthRefused ? ids.refused : ''].filter(Boolean).join(' ')}
                                onChange={(e) => {
                                    setMessage(e.target.value);
                                    setEmpty(false);
                                    setLengthRefused(false);
                                }}
                            />
                            <span
                                id={ids.count}
                                className='CheerModal__count'
                            >{`${length(message)}/${CHEER_MAX}`}</span>
                        </div>
                        {empty && (
                            <p
                                id={ids.error}
                                className='CheerModal__error'
                            >
                                {intl.formatMessage({id: 'rr.celebrate.cheer.empty', defaultMessage: 'Write a note first.'})}
                            </p>
                        )}
                        {error && (
                            <p
                                id={ids.refused}
                                className='CheerModal__error'
                                role='alert'
                            >{error}</p>
                        )}
                    </div>
                </Modal.Body>
                <Modal.Footer>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={onClose}
                    >
                        {intl.formatMessage({id: 'rr.celebrate.cheer.cancel', defaultMessage: 'Cancel'})}
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={sending}
                    >
                        {sending ? intl.formatMessage({id: 'rr.celebrate.cheer.sending', defaultMessage: 'Sending…'}) : intl.formatMessage({id: 'rr.celebrate.cheer.send', defaultMessage: 'Send'})}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
};

export default CheerModal;
