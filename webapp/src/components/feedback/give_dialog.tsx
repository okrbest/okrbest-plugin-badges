import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

import type {FeedbackItem} from 'types/recognition';

import {checkTexts, FeedbackTexts, textIds} from './feedback_texts';
import type {TextErrors} from './feedback_texts';
import {length, TOPIC_MAX} from './format';

import Combobox from '../recognition_admin/combobox';
import {managerOptions, usePeopleSearch} from '../recognition_admin/people_field';

const prefix = 'rr-feedback-give';
const ids = {
    title: `${prefix}-title`,
    person: `${prefix}-person`,
    personError: `${prefix}-person-error`,
    topic: `${prefix}-topic`,
    topicCount: `${prefix}-topic-count`,
    topicError: `${prefix}-topic-error`,
    ...textIds(prefix),
};

type Errors = TextErrors & {receiver_id?: string; topic?: string};
type Field = keyof Errors;

type Props = {
    client: Pick<Client, 'giveFeedback'>;
    teamID: string;
    currentUserID: string;
    onClose: () => void;
    onDone: (feedback: FeedbackItem) => void;
};

// FeedbackGiveDialog gives one colleague feedback without a request: the receiver, an optional
// topic and the two fields of an answer (specs/025-peer-feedback/contracts/ui.md §3).
export function FeedbackGiveDialog({client, teamID, currentUserID, onClose, onDone}: Props) {
    const intl = useIntl();
    const [person, setPerson] = useState<{id: string; label: string} | null>(null);
    const [topic, setTopic] = useState('');
    const [strengths, setStrengths] = useState('');
    const [suggestions, setSuggestions] = useState('');
    const [errors, setErrors] = useState<Errors>({});
    const [formError, setFormError] = useState('');
    const [sending, setSending] = useState(false);
    const search = usePeopleSearch(teamID);
    const options = managerOptions(search.found, [currentUserID]);

    const close = () => {
        if (!sending) {
            onClose();
        }
    };
    const refuse = (name: Field, message: string) => {
        setErrors({[name]: message});
        const focus = {receiver_id: ids.person, topic: ids.topic, strengths: ids.strengths, suggestions: ids.suggestions}[name];
        document.getElementById(focus)?.focus();
    };
    const submit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sending) {
            return;
        }
        if (!person) {
            refuse('receiver_id', intl.formatMessage({id: 'rr.feedback.give.person_required', defaultMessage: 'Choose a colleague to give feedback to.'}));
            return;
        }
        const checked = checkTexts(intl, strengths, suggestions);
        if (checked.strengths || checked.suggestions) {
            refuse(checked.strengths ? 'strengths' : 'suggestions', (checked.strengths || checked.suggestions) as string);
            return;
        }
        setSending(true);
        setErrors({});
        setFormError('');
        try {
            onDone(await client.giveFeedback(teamID, {
                receiver_id: person.id,
                topic: topic.trim(),
                strengths: strengths.trim(),
                suggestions: suggestions.trim(),
            }));
        } catch (err) {
            setSending(false);
            const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;
            const field = body?.field;
            if (body && (field === 'receiver_id' || field === 'topic' || field === 'strengths' || field === 'suggestions')) {
                refuse(field, body.message);
                return;
            }
            setFormError(body?.message || intl.formatMessage({id: 'rr.feedback.answer.failed', defaultMessage: "Couldn't send the feedback. Try again."}));
        }
    };

    const error = (id: string, message?: string) => message && (
        <p
            id={id}
            className='RecognitionAdmin__fieldError'
            role='alert'
        >{message}</p>
    );

    return (
        <Modal
            show={true}
            onHide={close}
            restoreFocus={false}
            aria-labelledby={ids.title}
            dialogClassName='RecognitionAdmin__modal AwardDialog'
        >
            <form
                noValidate={true}
                onSubmit={submit}
            >
                <Modal.Header closeButton={true}>
                    <Modal.Title id={ids.title}>
                        {intl.formatMessage({id: 'rr.feedback.give.title', defaultMessage: 'Give feedback'})}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <div className='RecognitionAdmin__field'>
                            <label
                                htmlFor={ids.person}
                                className='RecognitionAdmin__label'
                            >
                                {intl.formatMessage({id: 'rr.feedback.give.person', defaultMessage: 'Colleague'})}
                            </label>
                            <Combobox
                                id={ids.person}
                                selectedLabel={person?.label ?? ''}
                                selectedValue={person?.id ?? ''}
                                options={options}
                                onQueryChange={search.onQuery}
                                onSelect={(id) => {
                                    const option = options.find((o) => o.value === id);
                                    if (option) {
                                        setPerson({id, label: `${option.label} (${option.detail})`});
                                        setErrors({});
                                    }
                                }}
                                emptyText={intl.formatMessage({id: 'rr.settings.no_results', defaultMessage: 'No matches.'})}
                                describedBy={errors.receiver_id ? ids.personError : undefined}
                                invalid={Boolean(errors.receiver_id)}
                            />
                            {error(ids.personError, errors.receiver_id)}
                        </div>
                        <div className='RecognitionAdmin__field'>
                            <div className='RecognitionAdmin__labelRow'>
                                <label
                                    htmlFor={ids.topic}
                                    className='RecognitionAdmin__label'
                                >
                                    {intl.formatMessage({id: 'rr.feedback.give.topic', defaultMessage: 'Topic (optional)'})}
                                </label>
                                <span
                                    id={ids.topicCount}
                                    className='RecognitionAdmin__counter'
                                >{`${length(topic.trim())}/${TOPIC_MAX}`}</span>
                            </div>
                            <input
                                id={ids.topic}
                                className='form-control'
                                type='text'
                                maxLength={TOPIC_MAX}
                                value={topic}
                                aria-invalid={Boolean(errors.topic) || undefined}
                                aria-describedby={[ids.topicCount, errors.topic ? ids.topicError : ''].filter(Boolean).join(' ')}
                                onChange={(e) => {
                                    setTopic(e.target.value);
                                    setErrors({});
                                }}
                            />
                            {error(ids.topicError, errors.topic)}
                        </div>
                        <FeedbackTexts
                            prefix={prefix}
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
                        {intl.formatMessage({id: 'rr.feedback.cancel', defaultMessage: 'Cancel'})}
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={sending}
                    >
                        {sending ?
                            intl.formatMessage({id: 'rr.feedback.sending', defaultMessage: 'Sending…'}) :
                            intl.formatMessage({id: 'rr.feedback.answer.submit', defaultMessage: 'Send'})}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
}
