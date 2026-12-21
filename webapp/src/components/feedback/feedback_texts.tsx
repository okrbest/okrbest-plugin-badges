import React from 'react';
import {useIntl} from 'react-intl';

import {length, STRENGTHS_MIN, TEXT_MAX} from './format';

export type TextErrors = {strengths?: string; suggestions?: string};

type Props = {

    // prefix makes the element ids of one dialog.
    prefix: string;
    strengths: string;
    suggestions: string;
    errors: TextErrors;
    onChange: (next: {strengths?: string; suggestions?: string}) => void;
};

export const textIds = (prefix: string) => ({
    strengths: `${prefix}-strengths`,
    strengthsCount: `${prefix}-strengths-count`,
    strengthsError: `${prefix}-strengths-error`,
    suggestions: `${prefix}-suggestions`,
    suggestionsCount: `${prefix}-suggestions-count`,
    suggestionsError: `${prefix}-suggestions-error`,
});

// checkTexts is the dialog's own check before it sends: the server checks again.
export function checkTexts(intl: ReturnType<typeof useIntl>, strengths: string, suggestions: string): TextErrors {
    if (length(strengths.trim()) < STRENGTHS_MIN) {
        return {strengths: intl.formatMessage({id: 'rr.feedback.form.strengths_short', defaultMessage: 'Write what went well in at least {min} characters.'}, {min: STRENGTHS_MIN})};
    }
    if (length(suggestions.trim()) > TEXT_MAX) {
        return {suggestions: intl.formatMessage({id: 'rr.feedback.form.suggestions_long', defaultMessage: 'Write up to {max} characters.'}, {max: TEXT_MAX})};
    }
    return {};
}

// FeedbackTexts are the two fields of an answer and of feedback given first: what went well,
// required, and what could be better, optional (contracts/ui.md §3).
export function FeedbackTexts({prefix, strengths, suggestions, errors, onChange}: Props) {
    const intl = useIntl();
    const ids = textIds(prefix);
    const field = (
        key: 'strengths' | 'suggestions',
        label: string,
        value: string,
        id: string,
        countID: string,
        errorID: string,
        error?: string,
    ) => (
        <div className='RecognitionAdmin__field'>
            <div className='RecognitionAdmin__labelRow'>
                <label
                    htmlFor={id}
                    className='RecognitionAdmin__label'
                >{label}</label>
                <span
                    id={countID}
                    className='RecognitionAdmin__counter'
                >{`${length(value.trim())}/${TEXT_MAX}`}</span>
            </div>
            <textarea
                id={id}
                name={id}
                className='form-control'
                rows={key === 'strengths' ? 5 : 3}
                maxLength={TEXT_MAX}
                value={value}
                aria-required={key === 'strengths' || undefined}
                aria-invalid={Boolean(error) || undefined}
                aria-describedby={[countID, error ? errorID : ''].filter(Boolean).join(' ')}
                onChange={(e) => onChange({[key]: e.target.value})}
            />
            {error && (
                <p
                    id={errorID}
                    className='RecognitionAdmin__fieldError'
                    role='alert'
                >{error}</p>
            )}
        </div>
    );
    return (
        <>
            {field('strengths', intl.formatMessage({id: 'rr.feedback.form.strengths', defaultMessage: 'What went well'}), strengths, ids.strengths, ids.strengthsCount, ids.strengthsError, errors.strengths)}
            {field('suggestions', intl.formatMessage({id: 'rr.feedback.form.suggestions', defaultMessage: 'What could be even better (optional)'}), suggestions, ids.suggestions, ids.suggestionsCount, ids.suggestionsError, errors.suggestions)}
        </>
    );
}
