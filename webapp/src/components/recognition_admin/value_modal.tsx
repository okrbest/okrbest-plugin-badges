import React from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import {Modal} from 'components/utils/dialog';

import type {CompanyValue} from 'types/recognition';

import Icon from './icons';
import {SubmitHint, submitHintFor} from './submit_hint';

// Field limits match the server (data-model.md, rr_values).
export const VALUE_NAME_MAX = 30;
export const VALUE_DESCRIPTION_MAX = 200;
const EMOJI_PATTERN = /^[a-z0-9_+-]{1,64}$/;

export type ValueDraft = {
    name: string;
    description: string;
    emoji: string;
    active: boolean;
};

export type ValueFieldErrors = {
    name?: string;
    description?: string;
    emoji?: string;
};

type Props = {
    show: boolean;
    mode: 'add' | 'edit';
    draft: ValueDraft;
    onChange: (draft: ValueDraft) => void;
    saving: boolean;
    fieldErrors: ValueFieldErrors;
    formError: string;

    // existing is the value that already has the name, after the server refused it.
    existing: Pick<CompanyValue, 'id' | 'name' | 'active'> | null;
    emojiFound: boolean;
    renderEmoji: (name: string) => React.ReactNode;
    onSubmit: () => void;
    onReactivate: () => void;
    onCancel: () => void;
    onExited: () => void;
};

const ids = {
    title: 'rr-value-modal-title',
    name: 'rr-value-name',
    nameCount: 'rr-value-name-count',
    nameError: 'rr-value-name-error',
    emoji: 'rr-value-emoji',
    emojiHelp: 'rr-value-emoji-help',
    emojiError: 'rr-value-emoji-error',
    description: 'rr-value-description',
    descriptionCount: 'rr-value-description-count',
    descriptionError: 'rr-value-description-error',
};

const length = (s: string) => Array.from(s).length;

const FieldError = ({id, children}: {id: string; children: React.ReactNode}) => (
    <p
        id={id}
        className='RecognitionAdmin__fieldError'
    >
        <Icon name='alert'/>
        <span>{children}</span>
    </p>
);

const describedBy = (...parts: Array<string | false | undefined>) => parts.filter(Boolean).join(' ') || undefined;

// ValueModal adds a company value or edits one.
const ValueModal = (props: Props) => {
    const intl = useIntl();
    const {draft, fieldErrors} = props;
    const nameLength = length(draft.name.trim());
    const emojiFormatBad = draft.emoji !== '' && !EMOJI_PATTERN.test(draft.emoji);
    const invalid = nameLength < 1 || nameLength > VALUE_NAME_MAX || length(draft.description) > VALUE_DESCRIPTION_MAX || emojiFormatBad;
    const set = (patch: Partial<ValueDraft>) => props.onChange({...draft, ...patch});

    let emojiNote: React.ReactNode = null;
    if (fieldErrors.emoji) {
        emojiNote = <FieldError id={ids.emojiError}>{fieldErrors.emoji}</FieldError>;
    } else if (emojiFormatBad) {
        emojiNote = (
            <FieldError id={ids.emojiError}>
                <FormattedMessage
                    id='rr.values.form.emoji_format'
                    defaultMessage='Use only lowercase letters, numbers, _ + and -.'
                />
            </FieldError>
        );
    } else if (draft.emoji && !props.emojiFound) {
        emojiNote = (
            <FieldError id={ids.emojiError}>
                <FormattedMessage
                    id='rr.values.form.emoji_not_found'
                    defaultMessage="Can't find this emoji"
                />
            </FieldError>
        );
    }
    const showPreview = draft.emoji && !emojiFormatBad && props.emojiFound;

    return (
        <Modal
            show={props.show}
            onHide={props.onCancel}
            onExited={props.onExited}
            aria-labelledby={ids.title}
            dialogClassName='RecognitionAdmin__modal'
        >
            <form
                noValidate={true}
                onSubmit={(e) => {
                    e.preventDefault();
                    if (!invalid && !props.saving) {
                        props.onSubmit();
                    }
                }}
            >
                <Modal.Header closeButton={true}>
                    <Modal.Title id={ids.title}>
                        {props.mode === 'add' ? (
                            <FormattedMessage
                                id='rr.values.modal.add_title'
                                defaultMessage='Add value'
                            />
                        ) : (
                            <FormattedMessage
                                id='rr.values.modal.edit_title'
                                defaultMessage='Edit value'
                            />
                        )}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <div className='RecognitionAdmin__field'>
                            <div className='RecognitionAdmin__labelRow'>
                                <label
                                    htmlFor={ids.name}
                                    className='RecognitionAdmin__label'
                                >
                                    <FormattedMessage
                                        id='rr.values.form.name'
                                        defaultMessage='Name'
                                    />
                                </label>
                                <span
                                    id={ids.nameCount}
                                    className='RecognitionAdmin__counter'
                                >{`${nameLength}/${VALUE_NAME_MAX}`}</span>
                            </div>
                            <input
                                id={ids.name}
                                name={ids.name}
                                aria-required='true'
                                type='text'
                                className='form-control'
                                autoComplete='off'
                                autoFocus={true}
                                maxLength={VALUE_NAME_MAX}
                                value={draft.name}
                                aria-invalid={Boolean(fieldErrors.name) || undefined}
                                aria-describedby={describedBy(ids.nameCount, fieldErrors.name && ids.nameError)}
                                onChange={(e) => set({name: e.target.value})}
                            />
                            {fieldErrors.name && <FieldError id={ids.nameError}>{fieldErrors.name}</FieldError>}
                            {props.existing && !props.existing.active && (
                                <div>
                                    <button
                                        type='button'
                                        className='btn btn-tertiary btn-sm'
                                        disabled={props.saving}
                                        onClick={props.onReactivate}
                                    >
                                        <FormattedMessage
                                            id='rr.values.form.reactivate'
                                            defaultMessage='Use again'
                                        />
                                    </button>
                                </div>
                            )}
                        </div>

                        <div className='RecognitionAdmin__field'>
                            <label
                                htmlFor={ids.emoji}
                                className='RecognitionAdmin__label'
                            >
                                <FormattedMessage
                                    id='rr.values.form.emoji'
                                    defaultMessage='Emoji'
                                />
                            </label>
                            <div className='RecognitionAdmin__emojiRow'>
                                <input
                                    id={ids.emoji}
                                    name={ids.emoji}
                                    type='text'
                                    className='form-control'
                                    autoComplete='off'
                                    spellCheck={false}
                                    value={draft.emoji}
                                    aria-invalid={Boolean(fieldErrors.emoji || emojiFormatBad) || undefined}
                                    aria-describedby={describedBy(ids.emojiHelp, emojiNote !== null && ids.emojiError)}
                                    onChange={(e) => set({emoji: e.target.value.trim()})}
                                />
                                <span
                                    className='RecognitionAdmin__emojiPreview'
                                    aria-hidden='true'
                                >{showPreview && props.renderEmoji(draft.emoji)}</span>
                            </div>
                            <p
                                id={ids.emojiHelp}
                                className='RecognitionAdmin__help'
                            >
                                <FormattedMessage
                                    id='rr.values.form.emoji_help'
                                    defaultMessage='Type an emoji name, such as rocket.'
                                />
                            </p>
                            {emojiNote}
                        </div>

                        <div className='RecognitionAdmin__field'>
                            <div className='RecognitionAdmin__labelRow'>
                                <label
                                    htmlFor={ids.description}
                                    className='RecognitionAdmin__label'
                                >
                                    <FormattedMessage
                                        id='rr.values.form.description'
                                        defaultMessage='Description (optional)'
                                    />
                                </label>
                                <span
                                    id={ids.descriptionCount}
                                    className='RecognitionAdmin__counter'
                                >{`${length(draft.description)}/${VALUE_DESCRIPTION_MAX}`}</span>
                            </div>
                            <textarea
                                id={ids.description}
                                name={ids.description}
                                className='form-control'
                                rows={3}
                                maxLength={VALUE_DESCRIPTION_MAX}
                                value={draft.description}
                                aria-invalid={Boolean(fieldErrors.description) || undefined}
                                aria-describedby={describedBy(ids.descriptionCount, fieldErrors.description && ids.descriptionError)}
                                onChange={(e) => set({description: e.target.value})}
                            />
                            {fieldErrors.description && <FieldError id={ids.descriptionError}>{fieldErrors.description}</FieldError>}
                        </div>

                        {props.mode === 'edit' && (
                            <label className='RecognitionAdmin__check'>
                                <input
                                    type='checkbox'
                                    checked={draft.active}
                                    onChange={(e) => set({active: e.target.checked})}
                                />
                                <FormattedMessage
                                    id='rr.values.state.active'
                                    defaultMessage='Active'
                                />
                            </label>
                        )}

                        {props.formError && (
                            <p
                                className='RecognitionAdmin__saveError'
                                role='alert'
                            >
                                <Icon name='alert'/>
                                <span>{props.formError}</span>
                            </p>
                        )}
                    </div>
                </Modal.Body>
                <Modal.Footer>
                    <SubmitHint
                        form='value'
                        show={invalid && !props.saving}
                    />
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={props.onCancel}
                    >
                        <FormattedMessage
                            id='rr.values.form.cancel'
                            defaultMessage='Cancel'
                        />
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={invalid || props.saving}
                        aria-describedby={submitHintFor('value', invalid && !props.saving)}
                    >
                        {props.saving && intl.formatMessage({id: 'rr.settings.saving', defaultMessage: 'Saving…'})}
                        {!props.saving && props.mode === 'add' && (
                            <FormattedMessage
                                id='rr.values.form.submit_add'
                                defaultMessage='Add'
                            />
                        )}
                        {!props.saving && props.mode === 'edit' && (
                            <FormattedMessage
                                id='rr.values.form.submit_edit'
                                defaultMessage='Save'
                            />
                        )}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
};

export default ValueModal;
