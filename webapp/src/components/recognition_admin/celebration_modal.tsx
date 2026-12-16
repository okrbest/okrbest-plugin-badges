import React from 'react';
import {Modal} from 'react-bootstrap'; // eslint-disable-line no-restricted-imports -- the host's GenericModal is not exported to plugins
import {FormattedMessage, useIntl} from 'react-intl';

import type {CelebrationDates} from 'types/recognition';

import Icon from './icons';

// DatesDraft is the form's text: empty strings mean no value.
export type DatesDraft = {
    month: string;
    day: string;
    hireDate: string;
};

export type DatesErrors = {
    birthday?: string;
    hire_date?: string;
};

export const celebrationModalIds = {
    title: 'rr-celebration-modal-title',
    month: 'rr-celebration-month',
    day: 'rr-celebration-day',
    birthdayError: 'rr-celebration-birthday-error',
    hire: 'rr-celebration-hire',
    hireError: 'rr-celebration-hire-error',
};

// The first field of each error, for moving the focus there.
export const errorFieldID: Record<keyof DatesErrors, string> = {
    birthday: celebrationModalIds.month,
    hire_date: celebrationModalIds.hire,
};

const MONTH_DAYS = [31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
const HIRE_DATE = /^\d{4}-\d{2}-\d{2}$/;
const EARLIEST_HIRE = '1900-01-01';

// daysIn counts February as 29 days: a birthday has no year.
export const daysIn = (month: number) => MONTH_DAYS[month - 1] ?? 0;

export function draftOf(dates: CelebrationDates): DatesDraft {
    return {
        month: dates.birthday ? String(dates.birthday.month) : '',
        day: dates.birthday ? String(dates.birthday.day) : '',
        hireDate: dates.hire_date ?? '',
    };
}

export function datesOf(draft: DatesDraft): CelebrationDates {
    return {
        birthday: draft.month && draft.day ? {month: Number(draft.month), day: Number(draft.day)} : null,
        hire_date: draft.hireDate || null,
    };
}

function realDate(text: string): boolean {
    if (!HIRE_DATE.test(text)) {
        return false;
    }
    const [y, m, d] = text.split('-').map(Number);
    const date = new Date(Date.UTC(y, m - 1, d));
    return date.getUTCFullYear() === y && date.getUTCMonth() === m - 1 && date.getUTCDate() === d;
}

// checkDraft finds the values the server would refuse (contracts/api.md 3).
export function checkDraft(draft: DatesDraft): {birthday?: true; hire_date?: true} {
    const wrong: {birthday?: true; hire_date?: true} = {};
    if (draft.month || draft.day) {
        const month = Number(draft.month);
        const day = Number(draft.day);
        if (!draft.month || !draft.day || day < 1 || day > daysIn(month)) {
            wrong.birthday = true;
        }
    }
    if (draft.hireDate && (!realDate(draft.hireDate) || draft.hireDate < EARLIEST_HIRE)) {
        wrong.hire_date = true;
    }
    return wrong;
}

type Props = {
    show: boolean;

    // name is the person's display name.
    name: string;
    draft: DatesDraft;
    onChange: (draft: DatesDraft) => void;
    saving: boolean;
    fieldErrors: DatesErrors;
    formError: string;
    onSubmit: () => void;

    // onErrors gets the wrong values found before sending, as messages.
    onErrors: (errors: DatesErrors) => void;
    onCancel: () => void;
    onExited: () => void;
};

const FieldError = ({id, children}: {id: string; children: React.ReactNode}) => (
    <p
        id={id}
        className='RecognitionAdmin__fieldError'
    >
        <Icon name='alert'/>
        <span>{children}</span>
    </p>
);

const MONTHS = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12];

// CelebrationModal edits one person's birthday and hire date (contracts/ui.md 3).
const CelebrationModal = (props: Props) => {
    const intl = useIntl();
    const {draft, fieldErrors} = props;
    const ids = celebrationModalIds;
    const set = (patch: Partial<DatesDraft>) => props.onChange({...draft, ...patch});
    const days = draft.month ? daysIn(Number(draft.month)) : 0;
    const monthName = (m: number) => intl.formatDate(Date.UTC(2000, m - 1, 1), {month: 'long', timeZone: 'UTC'});

    const submit = () => {
        const wrong = checkDraft(draft);
        if (wrong.birthday || wrong.hire_date) {
            props.onErrors({
                ...(wrong.birthday ? {birthday: intl.formatMessage({id: 'rr.celebrations.modal.birthday_partial', defaultMessage: 'Choose both the month and the day, or leave both empty.'})} : {}),
                ...(wrong.hire_date ? {hire_date: intl.formatMessage({id: 'rr.celebrations.modal.hire_date_wrong', defaultMessage: 'Enter a hire date on or after 1900-01-01.'})} : {}),
            });
            return;
        }
        props.onSubmit();
    };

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
                    if (!props.saving) {
                        submit();
                    }
                }}
            >
                <Modal.Header closeButton={true}>
                    <Modal.Title id={ids.title}>
                        <FormattedMessage
                            id='rr.celebrations.modal.title'
                            defaultMessage='Celebration dates for {name}'
                            values={{name: props.name}}
                        />
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        <fieldset className='RecognitionAdmin__field'>
                            <legend className='RecognitionAdmin__label'>
                                <FormattedMessage
                                    id='rr.celebrations.modal.birthday'
                                    defaultMessage='Birthday'
                                />
                            </legend>
                            <div className='RecognitionAdmin__dateRow'>
                                <label
                                    htmlFor={ids.month}
                                    className='sr-only'
                                >
                                    <FormattedMessage
                                        id='rr.celebrations.modal.month'
                                        defaultMessage='Month'
                                    />
                                </label>
                                <select
                                    id={ids.month}
                                    className='form-control'
                                    value={draft.month}
                                    aria-invalid={Boolean(fieldErrors.birthday) || undefined}
                                    aria-describedby={fieldErrors.birthday ? ids.birthdayError : undefined}
                                    onChange={(e) => {
                                        const month = e.target.value;
                                        const keepDay = month && Number(draft.day) <= daysIn(Number(month));
                                        set({month, day: keepDay ? draft.day : ''});
                                    }}
                                >
                                    <option value=''>{intl.formatMessage({id: 'rr.celebrations.modal.month', defaultMessage: 'Month'})}</option>
                                    {MONTHS.map((m) => (
                                        <option
                                            key={m}
                                            value={String(m)}
                                        >{monthName(m)}</option>
                                    ))}
                                </select>
                                <label
                                    htmlFor={ids.day}
                                    className='sr-only'
                                >
                                    <FormattedMessage
                                        id='rr.celebrations.modal.day'
                                        defaultMessage='Day'
                                    />
                                </label>
                                <select
                                    id={ids.day}
                                    className='form-control'
                                    value={draft.day}
                                    aria-invalid={Boolean(fieldErrors.birthday) || undefined}
                                    aria-describedby={fieldErrors.birthday ? ids.birthdayError : undefined}
                                    onChange={(e) => set({day: e.target.value})}
                                >
                                    <option value=''>{intl.formatMessage({id: 'rr.celebrations.modal.day', defaultMessage: 'Day'})}</option>
                                    {Array.from({length: days}, (_, i) => i + 1).map((d) => (
                                        <option
                                            key={d}
                                            value={String(d)}
                                        >{d}</option>
                                    ))}
                                </select>
                                <button
                                    type='button'
                                    className='btn btn-tertiary btn-sm'
                                    aria-label={intl.formatMessage({id: 'rr.celebrations.modal.clear_birthday', defaultMessage: 'Clear birthday'})}
                                    onClick={() => set({month: '', day: ''})}
                                >
                                    <FormattedMessage
                                        id='rr.celebrations.modal.clear'
                                        defaultMessage='Clear'
                                    />
                                </button>
                            </div>
                            {fieldErrors.birthday && <FieldError id={ids.birthdayError}>{fieldErrors.birthday}</FieldError>}
                        </fieldset>

                        <div className='RecognitionAdmin__field'>
                            <label
                                htmlFor={ids.hire}
                                className='RecognitionAdmin__label'
                            >
                                <FormattedMessage
                                    id='rr.celebrations.modal.hire_date'
                                    defaultMessage='Hire date'
                                />
                            </label>
                            <div className='RecognitionAdmin__dateRow'>
                                <input
                                    id={ids.hire}
                                    type='date'
                                    className='form-control'
                                    min={EARLIEST_HIRE}
                                    value={draft.hireDate}
                                    aria-invalid={Boolean(fieldErrors.hire_date) || undefined}
                                    aria-describedby={fieldErrors.hire_date ? ids.hireError : undefined}
                                    onChange={(e) => set({hireDate: e.target.value})}
                                />
                                <button
                                    type='button'
                                    className='btn btn-tertiary btn-sm'
                                    aria-label={intl.formatMessage({id: 'rr.celebrations.modal.clear_hire_date', defaultMessage: 'Clear hire date'})}
                                    onClick={() => set({hireDate: ''})}
                                >
                                    <FormattedMessage
                                        id='rr.celebrations.modal.clear'
                                        defaultMessage='Clear'
                                    />
                                </button>
                            </div>
                            {fieldErrors.hire_date && <FieldError id={ids.hireError}>{fieldErrors.hire_date}</FieldError>}
                        </div>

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
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={props.onCancel}
                    >
                        <FormattedMessage
                            id='rr.celebrations.modal.cancel'
                            defaultMessage='Cancel'
                        />
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={props.saving}
                    >
                        {props.saving ? intl.formatMessage({id: 'rr.settings.saving', defaultMessage: 'Saving…'}) : (
                            <FormattedMessage
                                id='rr.celebrations.modal.save'
                                defaultMessage='Save'
                            />
                        )}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
};

export default CelebrationModal;
