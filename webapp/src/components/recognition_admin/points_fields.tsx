import React from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import type {PointSettings} from 'types/recognition';

import Icon from './icons';

// Limits of the point setting (specs/017-points-foundation/data-model.md, rr_team_settings points_*).
const maxAllowance = 10000;
const maxKRWValue = 1000000;

export const pointsIds = {
    enabled: 'rr-settings-points-enabled',
    help: 'rr-settings-points-help',
    allowance: 'rr-settings-points-allowance',
    allowanceHelp: 'rr-settings-points-allowance-help',
    allowanceError: 'rr-settings-points-allowance-error',
    perRecipient: 'rr-settings-points-per-recipient',
    perRecipientError: 'rr-settings-points-per-recipient-error',
    krw: 'rr-settings-points-krw',
    krwHelp: 'rr-settings-points-krw-help',
    krwError: 'rr-settings-points-krw-error',
    showOnCard: 'rr-settings-points-show-on-card',
};

// PointsDraft is the point setting as typed: the number fields keep their text until the save.
export type PointsDraft = {
    enabled: boolean;
    monthly_allowance: string;
    per_recipient_max: string;
    krw_value: string;
    show_on_card: boolean;
};

export type PointsErrors = {
    allowance?: string;
    perRecipient?: string;
    krw?: string;
};

export type PointsField = {
    value: PointsDraft;
    onChange: (next: PointsDraft) => void;
    errors: PointsErrors;
};

export function pointsDraft(saved: PointSettings): PointsDraft {
    return {
        enabled: saved.enabled,
        monthly_allowance: String(saved.monthly_allowance),
        per_recipient_max: String(saved.per_recipient_max),
        krw_value: saved.krw_value === null ? '' : String(saved.krw_value),
        show_on_card: saved.show_on_card,
    };
}

const wholeNumber = (text: string) => ((/^\d+$/).test(text.trim()) ? Number(text.trim()) : NaN);

// readPoints turns a draft into the setting to save, or names the fields out of range.
export function readPoints(draft: PointsDraft, message: (id: string, defaultMessage: string) => string): {points?: PointSettings; errors: PointsErrors} {
    const errors: PointsErrors = {};
    const range = message('rr.settings.points.range_error', 'Enter a number from 1 to 10,000.');
    const allowance = wholeNumber(draft.monthly_allowance);
    const perRecipient = wholeNumber(draft.per_recipient_max);
    const krwText = draft.krw_value.trim();
    const krw = krwText === '' ? null : wholeNumber(krwText);
    const allowanceOK = allowance >= 1 && allowance <= maxAllowance;
    if (!allowanceOK) {
        errors.allowance = range;
    }
    if (!(perRecipient >= 1 && perRecipient <= maxAllowance)) {
        errors.perRecipient = range;
    } else if (allowanceOK && perRecipient > allowance) {
        errors.perRecipient = message('rr.settings.points.over_allowance_error', 'Enter a number no more than the monthly allowance.');
    }
    if (krw !== null && !(krw >= 1 && krw <= maxKRWValue)) {
        errors.krw = message('rr.settings.points.krw_error', 'Leave it empty or enter a number from 1 to 1,000,000.');
    }
    if (errors.allowance || errors.perRecipient || errors.krw) {
        return {errors};
    }
    return {
        points: {enabled: draft.enabled, monthly_allowance: allowance, per_recipient_max: perRecipient, krw_value: krw, show_on_card: draft.show_on_card},
        errors,
    };
}

export const samePoints = (a: PointsDraft, b: PointsDraft) =>
    a.enabled === b.enabled && a.monthly_allowance.trim() === b.monthly_allowance.trim() &&
    a.per_recipient_max.trim() === b.per_recipient_max.trim() && a.krw_value.trim() === b.krw_value.trim() &&
    a.show_on_card === b.show_on_card;

const pointsLegend = (
    <FormattedMessage
        id='rr.settings.points.legend'
        defaultMessage='Points'
    />
);

type NumberProps = {
    id: string;
    name: string;
    label: React.ReactNode;
    unit: React.ReactNode;
    value: string;
    onChange: (text: string) => void;
    helpId?: string;
    help?: React.ReactNode;
    errorId: string;
    error?: string;
};

const NumberField = ({id, name, label, unit, value, onChange, helpId, help, errorId, error}: NumberProps) => {
    const unitId = `${id}-unit`;
    const described = [unitId, helpId, error ? errorId : undefined].filter(Boolean).join(' ');
    return (
        <div className='RecognitionAdmin__numberField'>
            <label
                htmlFor={id}
                className='RecognitionAdmin__timeLabel'
            >
                {label}
            </label>
            <div className='RecognitionAdmin__numberRow'>
                <input
                    id={id}
                    name={name}
                    className='form-control RecognitionAdmin__number'
                    type='text'
                    inputMode='numeric'
                    autoComplete='off'
                    value={value}
                    aria-invalid={error ? true : undefined}
                    aria-describedby={described}
                    onChange={(e) => onChange(e.target.value)}
                />
                <span
                    id={unitId}
                    className='RecognitionAdmin__unit'
                >
                    {unit}
                </span>
            </div>
            {help && (
                <p
                    id={helpId}
                    className='RecognitionAdmin__help'
                >
                    {help}
                </p>
            )}
            {error && (
                <p
                    id={errorId}
                    className='RecognitionAdmin__fieldError'
                >
                    <Icon name='alert'/>
                    <span>{error}</span>
                </p>
            )}
        </div>
    );
};

const pointUnit = (
    <FormattedMessage
        id='rr.settings.points.unit_points'
        defaultMessage='P'
    />
);

// PointsFields lets a team admin turn points on and set the allowance, the most per person, the
// won value of a point and whether cards show points (contracts/ui.md §5). The number fields stay
// open while points are off, so a team can set them up before turning points on.
export const PointsFields = ({points}: {points: PointsField}) => {
    const {value, onChange, errors} = points;
    return (
        <fieldset className='RecognitionAdmin__field'>
            <legend className='RecognitionAdmin__label'>{pointsLegend}</legend>
            <label className='RecognitionAdmin__check'>
                <input
                    id={pointsIds.enabled}
                    type='checkbox'
                    checked={value.enabled}
                    aria-describedby={pointsIds.help}
                    onChange={(e) => onChange({...value, enabled: e.target.checked})}
                />
                <FormattedMessage
                    id='rr.settings.points.enable'
                    defaultMessage='Use thank-you points'
                />
            </label>
            <p
                id={pointsIds.help}
                className='RecognitionAdmin__help'
            >
                <FormattedMessage
                    id='rr.settings.points.help'
                    defaultMessage='People send points with a recognition and collect the points they receive. Turning it off stops new points; points already collected stay.'
                />
            </p>
            <div className='RecognitionAdmin__numberFields'>
                <NumberField
                    id={pointsIds.allowance}
                    name='points_monthly_allowance'
                    label={(
                        <FormattedMessage
                            id='rr.settings.points.allowance'
                            defaultMessage='Monthly allowance'
                        />
                    )}
                    unit={pointUnit}
                    value={value.monthly_allowance}
                    onChange={(text) => onChange({...value, monthly_allowance: text})}
                    helpId={pointsIds.allowanceHelp}
                    help={(
                        <FormattedMessage
                            id='rr.settings.points.allowance_help'
                            defaultMessage='Refills at 0:00 on the 1st of each month in the team time zone.'
                        />
                    )}
                    errorId={pointsIds.allowanceError}
                    error={errors.allowance}
                />
                <NumberField
                    id={pointsIds.perRecipient}
                    name='points_per_recipient_max'
                    label={(
                        <FormattedMessage
                            id='rr.settings.points.per_recipient'
                            defaultMessage='Most per person'
                        />
                    )}
                    unit={pointUnit}
                    value={value.per_recipient_max}
                    onChange={(text) => onChange({...value, per_recipient_max: text})}
                    errorId={pointsIds.perRecipientError}
                    error={errors.perRecipient}
                />
                <NumberField
                    id={pointsIds.krw}
                    name='points_krw_value'
                    label={(
                        <FormattedMessage
                            id='rr.settings.points.krw'
                            defaultMessage='Won value of 1P'
                        />
                    )}
                    unit={(
                        <FormattedMessage
                            id='rr.settings.points.unit_won'
                            defaultMessage='won'
                        />
                    )}
                    value={value.krw_value}
                    onChange={(text) => onChange({...value, krw_value: text})}
                    helpId={pointsIds.krwHelp}
                    help={(
                        <FormattedMessage
                            id='rr.settings.points.krw_help'
                            defaultMessage='Used to show reward prices and unspent points in won.'
                        />
                    )}
                    errorId={pointsIds.krwError}
                    error={errors.krw}
                />
            </div>
            <label className='RecognitionAdmin__check'>
                <input
                    id={pointsIds.showOnCard}
                    type='checkbox'
                    checked={value.show_on_card}
                    onChange={(e) => onChange({...value, show_on_card: e.target.checked})}
                />
                <FormattedMessage
                    id='rr.settings.points.show_on_card'
                    defaultMessage='Show points on recognition cards'
                />
            </label>
        </fieldset>
    );
};

// PointsValue shows a member whether points are on, with the allowance and the most per person.
export const PointsValue = ({value}: {value: PointSettings}) => {
    const intl = useIntl();
    return (
        <div className='RecognitionAdmin__field'>
            <p className='RecognitionAdmin__label'>
                <FormattedMessage
                    id='rr.settings.points.member_label'
                    defaultMessage='Thank-you points'
                />
            </p>
            <p className='RecognitionAdmin__value'>
                {value.enabled ? (
                    <FormattedMessage
                        id='rr.settings.points.on'
                        defaultMessage='On · {allowance}P a month · {max}P per person'
                        values={{allowance: intl.formatNumber(value.monthly_allowance), max: intl.formatNumber(value.per_recipient_max)}}
                    />
                ) : (
                    <FormattedMessage
                        id='rr.settings.points.off'
                        defaultMessage='Off'
                    />
                )}
            </p>
        </div>
    );
};
