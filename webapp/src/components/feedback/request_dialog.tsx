import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {useState} from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {useIntl} from 'react-intl';

import type {FeedbackMyRequest, FeedbackTab} from 'types/recognition';

import {ASKS_MAX, length, TOPIC_MAX} from './format';

import {PeopleFields} from '../recognition_admin/celebration_fields';
import type {ManagerChoice, ManagersField} from '../recognition_admin/celebration_fields';
import {managerChoice, managerOptions, usePeopleSearch} from '../recognition_admin/people_field';

const ids = {
    title: 'rr-feedback-request-title',
    topic: 'rr-feedback-request-topic',
    topicCount: 'rr-feedback-request-topic-count',
    topicError: 'rr-feedback-request-topic-error',
    people: {
        search: 'rr-feedback-request-people',
        help: 'rr-feedback-request-people-help',
        limit: 'rr-feedback-request-people-limit',
        error: 'rr-feedback-request-people-error',
    },
    due: 'rr-feedback-request-due',
    dueError: 'rr-feedback-request-due-error',
    source: 'rr-feedback-request-source',
};

type Field = 'topic' | 'user_ids' | 'due_on';

type Props = {
    client: Pick<Client, 'requestFeedback'>;
    teamID: string;
    currentUserID: string;
    due: FeedbackTab['due'];

    // source is the message the dialog was opened from, if any.
    source?: {id: string; preview: string};
    onClose: () => void;
    onDone: (request: FeedbackMyRequest) => void;
};

// FeedbackRequestDialog asks one to five colleagues for feedback on a topic
// (specs/025-peer-feedback/contracts/ui.md §3).
export function FeedbackRequestDialog({client, teamID, currentUserID, due, source, onClose, onDone}: Props) {
    const intl = useIntl();
    const [topic, setTopic] = useState('');
    const [people, setPeople] = useState<ManagerChoice[]>([]);
    const [dueOn, setDueOn] = useState(due.default);
    const [linked, setLinked] = useState(source);
    const [errors, setErrors] = useState<Partial<Record<Field, string>>>({});
    const [formError, setFormError] = useState('');
    const [sending, setSending] = useState(false);
    const search = usePeopleSearch(teamID);

    const field: ManagersField = {
        chosen: people,
        options: managerOptions(search.found, [currentUserID, ...people.map((p) => p.id)]),
        onQuery: search.onQuery,
        onAdd: (option) => {
            const user = search.found.find((u) => u.id === option.value);
            if (user) {
                setPeople((now) => (now.some((p) => p.id === user.id) || now.length >= ASKS_MAX ? now : [...now, managerChoice(user, true)]));
                setErrors({});
            }
        },
        onRemove: (id) => {
            setPeople((now) => now.filter((p) => p.id !== id));
            setErrors({});
        },
    };

    const close = () => {
        if (!sending) {
            onClose();
        }
    };
    const refuse = (name: Field, message: string) => {
        setErrors({[name]: message});
        const focus = {topic: ids.topic, user_ids: ids.people.search, due_on: ids.due}[name];
        document.getElementById(focus)?.focus();
    };
    const submit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (sending) {
            return;
        }
        if (!topic.trim()) {
            refuse('topic', intl.formatMessage({id: 'rr.feedback.request.topic_required', defaultMessage: 'Write a topic.'}));
            return;
        }
        if (people.length === 0) {
            refuse('user_ids', intl.formatMessage({id: 'rr.feedback.request.people_required', defaultMessage: 'Choose colleagues to ask.'}));
            return;
        }
        setSending(true);
        setErrors({});
        setFormError('');
        try {
            onDone(await client.requestFeedback(teamID, {
                topic: topic.trim(),
                user_ids: people.map((p) => p.id),
                due_on: dueOn,
                source_post_id: linked?.id ?? null,
            }));
        } catch (err) {
            setSending(false);
            const body = err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body : null;
            if (body && (body.field === 'topic' || body.field === 'user_ids' || body.field === 'due_on')) {
                refuse(body.field, body.message);
                return;
            }
            setFormError(body?.message || intl.formatMessage({id: 'rr.feedback.request.failed', defaultMessage: "Couldn't send the request. Try again."}));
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
                        {intl.formatMessage({id: 'rr.feedback.request.title', defaultMessage: 'Ask for feedback'})}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <div className='RecognitionAdmin__field'>
                            <div className='RecognitionAdmin__labelRow'>
                                <label
                                    htmlFor={ids.topic}
                                    className='RecognitionAdmin__label'
                                >
                                    {intl.formatMessage({id: 'rr.feedback.request.topic', defaultMessage: 'Topic'})}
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
                                aria-required={true}
                                aria-invalid={Boolean(errors.topic) || undefined}
                                aria-describedby={[ids.topicCount, errors.topic ? ids.topicError : ''].filter(Boolean).join(' ')}
                                onChange={(e) => {
                                    setTopic(e.target.value);
                                    setErrors({});
                                }}
                            />
                            {error(ids.topicError, errors.topic)}
                        </div>
                        <PeopleFields
                            managers={field}
                            error={errors.user_ids}
                            ids={ids.people}
                            max={ASKS_MAX}
                            legend={intl.formatMessage({id: 'rr.feedback.request.people', defaultMessage: 'Colleagues'})}
                            addLabel={intl.formatMessage({id: 'rr.feedback.request.people_add', defaultMessage: 'Find a colleague'})}
                            limit={intl.formatMessage({id: 'rr.feedback.request.people_limit', defaultMessage: 'You can ask up to {count} people.'}, {count: ASKS_MAX})}
                            help={intl.formatMessage({id: 'rr.feedback.request.people_help', defaultMessage: 'Only you see the answers, with their names.'})}
                        />
                        <div className='RecognitionAdmin__field'>
                            <label
                                htmlFor={ids.due}
                                className='RecognitionAdmin__label'
                            >
                                {intl.formatMessage({id: 'rr.feedback.request.due', defaultMessage: 'Due date'})}
                            </label>
                            <input
                                id={ids.due}
                                className='form-control'
                                type='date'
                                min={due.min}
                                max={due.max}
                                value={dueOn}
                                aria-invalid={Boolean(errors.due_on) || undefined}
                                aria-describedby={errors.due_on ? ids.dueError : undefined}
                                onChange={(e) => {
                                    setDueOn(e.target.value);
                                    setErrors({});
                                }}
                            />
                            {error(ids.dueError, errors.due_on)}
                        </div>
                        {linked && (
                            <div className='RecognitionAdmin__field'>
                                <span
                                    id={ids.source}
                                    className='RecognitionAdmin__label'
                                >
                                    {intl.formatMessage({id: 'rr.feedback.request.source', defaultMessage: 'Linked message'})}
                                </span>
                                <p className='AwardDialog__picked'>
                                    <span className='FeedbackDialog__preview'>{linked.preview}</span>
                                    <button
                                        type='button'
                                        className='RecognitionAdmin__textButton'
                                        aria-describedby={ids.source}
                                        onClick={() => setLinked(undefined)}
                                    >
                                        {intl.formatMessage({id: 'rr.feedback.request.source_remove', defaultMessage: 'Remove'})}
                                    </button>
                                </p>
                            </div>
                        )}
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
                            intl.formatMessage({id: 'rr.feedback.request.submit', defaultMessage: 'Ask'})}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
}
