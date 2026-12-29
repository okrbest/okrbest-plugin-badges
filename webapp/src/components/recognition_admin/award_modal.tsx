import React, {useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import {Modal} from 'components/utils/dialog';

import type {AwardCadence, AwardProgram, AwardProgramInput, AwardProgramList, AwardSelection} from 'types/recognition';

import {PeopleFields} from './celebration_fields';
import type {ManagerChoice, ManagersField} from './celebration_fields';
import Combobox from './combobox';
import type {ComboboxOption} from './combobox';
import Icon from './icons';
import {rewardManagerChoices} from './reward_manager_fields';
import {SubmitHint, submitHintFor} from './submit_hint';

import {awardScope} from '../awards/format';

// Limits match the server (specs/023-award-programs/data-model.md AwardProgram, AwardCommittee).
export const AWARD_NAME_MAX = 40;
export const AWARD_DESCRIPTION_MAX = 300;
export const AWARD_COMMITTEE_MAX = 10;

// Limits match the server (specs/024-award-voting/data-model.md AwardProgram).
export const AWARD_VOTE_DAYS_DEFAULT = 3;
export const AWARD_VOTE_DAYS_MAX = 14;
export const AWARD_BONUS_MAX = 10000;

const SELECTIONS: AwardSelection[] = ['committee', 'vote'];

const SELECTION_LABELS: Record<AwardSelection, {id: string; defaultMessage: string}> = {
    committee: {id: 'rr.awards.form.selection_committee', defaultMessage: 'The committee decides'},
    vote: {id: 'rr.awards.form.selection_vote', defaultMessage: 'Members vote, then the committee decides'},
};

const CADENCES: AwardCadence[] = ['monthly', 'quarterly', 'once'];

export const CADENCE_LABELS: Record<AwardCadence, {id: string; defaultMessage: string}> = {
    monthly: {id: 'rr.awards.cadence_monthly', defaultMessage: 'Monthly'},
    quarterly: {id: 'rr.awards.cadence_quarterly', defaultMessage: 'Quarterly'},
    once: {id: 'rr.awards.cadence_once', defaultMessage: 'Once'},
};

// AwardDraft is the modal's form. An empty date or scope means none.
export type AwardDraft = {
    name: string;
    description: string;
    cadence: AwardCadence;
    startOn: string;
    endOn: string;
    scopeUnitID: string;
    badgeID: string;
    committee: ManagerChoice[];

    // voteDays and bonusPoints are what is typed. saved holds the program's values, or the
    // defaults, so that only a changed value is sent.
    selection: AwardSelection;
    voteDays: string;
    bonusPoints: string;
    saved: {selection: AwardSelection; voteDays: string; bonusPoints: string};
};

// AWARD_FIELDS are the request fields a server error may name.
export const AWARD_FIELDS: Array<keyof AwardProgramInput> = [
    'name', 'description', 'cadence', 'start_on', 'end_on', 'scope_unit_id', 'badge_id', 'committee_ids', 'selection', 'vote_days', 'bonus_points',
];

// AwardFieldErrors are the server's field errors, by the request field.
export type AwardFieldErrors = Partial<Record<keyof AwardProgramInput, string>>;

export function draftFromProgram(p: AwardProgram | null): AwardDraft {
    const saved = {
        selection: p?.selection ?? 'committee',
        voteDays: String(p?.vote_days ?? AWARD_VOTE_DAYS_DEFAULT),
        bonusPoints: String(p?.bonus_points ?? 0),
    };
    return {
        ...saved,
        saved,
        name: p?.name ?? '',
        description: p?.description ?? '',
        cadence: p?.cadence ?? 'monthly',
        startOn: p?.next?.start_on ?? '',
        endOn: p?.next?.end_on ?? '',
        scopeUnitID: p?.scope_unit?.id ?? '',
        badgeID: p?.badge.id ?? '',
        committee: rewardManagerChoices(p?.committee ?? []),
    };
}

// inputFromDraft leaves out a vote or bonus value that is as saved: the server then keeps it, or
// takes the default for a new program.
export function inputFromDraft(d: AwardDraft, committeeOnly = false): AwardProgramInput {
    const input: AwardProgramInput = {
        name: d.name.trim(),
        description: d.description.trim(),
        cadence: d.cadence,
        start_on: d.startOn || null,
        end_on: d.endOn || null,
        scope_unit_id: d.scopeUnitID || null,
        badge_id: d.badgeID,
        committee_ids: d.committee.map((m) => m.id),
    };
    if (committeeOnly) {
        return input;
    }
    if (d.selection !== d.saved.selection) {
        input.selection = d.selection;
    }
    if (d.selection === 'vote' && (d.voteDays.trim() !== d.saved.voteDays || d.selection !== d.saved.selection)) {
        input.vote_days = Number(d.voteDays.trim());
    }
    if (d.bonusPoints.trim() !== d.saved.bonusPoints) {
        input.bonus_points = Number(d.bonusPoints.trim());
    }
    return input;
}

const inRange = (value: string, min: number, max: number) => (/^\d+$/).test(value.trim()) && Number(value.trim()) >= min && Number(value.trim()) <= max;
export const voteDaysInvalid = (d: AwardDraft) => d.selection === 'vote' && !inRange(d.voteDays, 1, AWARD_VOTE_DAYS_MAX);
export const bonusInvalid = (d: AwardDraft) => !inRange(d.bonusPoints, 0, AWARD_BONUS_MAX);

const length = (s: string) => Array.from(s).length;
const endsEarly = (d: AwardDraft) => d.startOn !== '' && d.endOn !== '' && d.endOn < d.startOn;

// awardDraftInvalid says the draft cannot be saved as it is. Only a program with no next cycle
// may go without dates.
export function awardDraftInvalid(d: AwardDraft, program: AwardProgram | null): boolean {
    const name = length(d.name.trim());
    const noDates = d.startOn === '' && d.endOn === '';
    return name < 1 || name > AWARD_NAME_MAX || length(d.description.trim()) > AWARD_DESCRIPTION_MAX ||
        d.badgeID === '' || d.committee.length < 1 || d.committee.length > AWARD_COMMITTEE_MAX ||
        endsEarly(d) || voteDaysInvalid(d) || bonusInvalid(d) || (noDates ? !program || program.next !== null : d.startOn === '' || d.endOn === '');
}

type Props = {
    show: boolean;
    program: AwardProgram | null;
    list: AwardProgramList;
    draft: AwardDraft;
    onChange: (patch: Partial<AwardDraft>) => void;
    committee: ManagersField;
    saving: boolean;
    fieldErrors: AwardFieldErrors;
    formError: string;
    onSubmit: () => void;
    onCancel: () => void;
    onExited: () => void;
};

export const fieldID = (field: string) => `rr-award-${field}`;
const errorID = (field: string) => `rr-award-${field}-error`;
const helpID = (field: string) => `rr-award-${field}-help`;
const TITLE_ID = 'rr-award-modal-title';
const committeeIDs = {
    search: fieldID('committee_ids'),
    help: helpID('committee_ids'),
    limit: 'rr-award-committee_ids-limit',
    error: errorID('committee_ids'),
};

const describedBy = (...parts: Array<string | false>) => parts.filter(Boolean).join(' ') || undefined;

const FieldError = ({field, children}: {field: string; children?: React.ReactNode}) => (children ? (
    <p
        id={errorID(field)}
        className='RecognitionAdmin__fieldError'
    >
        <Icon name='alert'/>
        <span>{children}</span>
    </p>
) : null);

const matching = (options: ComboboxOption[], query: string) => options.filter((o) => o.label.toLowerCase().includes(query.trim().toLowerCase()));

// AwardModal makes an award program or changes one (specs/023-award-programs/contracts/ui.md §2).
const AwardModal = (props: Props) => {
    const intl = useIntl();
    const [scopeQuery, setScopeQuery] = useState('');
    const [badgeQuery, setBadgeQuery] = useState('');
    const {program, list, draft, fieldErrors, onChange} = props;
    const invalid = awardDraftInvalid(draft, program);

    // A saved unit or badge may no longer be offered; it stays in the list so it can be kept.
    const units = [...list.units];
    const savedUnit = program?.scope_unit;
    if (savedUnit && !units.some((u) => u.id === savedUnit.id)) {
        units.push(savedUnit);
    }
    const unitOptions = [
        {value: '', label: awardScope(intl, null)},
        ...units.map((u) => ({value: u.id, label: awardScope(intl, u)})),
    ];
    const badges = [...list.badges];
    if (program && !badges.some((b) => b.id === program.badge.id)) {
        badges.push(program.badge);
    }
    const badgeOptions = badges.map((b) => ({value: b.id, label: b.name || intl.formatMessage({id: 'rr.awards.badge_gone', defaultMessage: 'Deleted badge'})}));
    const labelOf = (options: ComboboxOption[], value: string) => options.find((o) => o.value === value)?.label ?? '';

    const endError = fieldErrors.end_on ?? (endsEarly(draft) ? intl.formatMessage({id: 'rr.awards.form.end_early', defaultMessage: 'The last day must be the first day or later.'}) : undefined);
    const datesHelp = Boolean(program) && program?.next === null;
    const openCycle = program?.cycles.some((c) => c.status === 'nominating' || c.status === 'voting' || c.status === 'selecting');
    const voteDaysError = fieldErrors.vote_days ?? (voteDaysInvalid(draft) ? intl.formatMessage({id: 'rr.awards.form.vote_days_invalid', defaultMessage: 'Make the vote 1 to 14 days.'}) : undefined);
    const bonusError = fieldErrors.bonus_points ?? (bonusInvalid(draft) ? intl.formatMessage({id: 'rr.awards.form.bonus_invalid', defaultMessage: 'Make the bonus 0 to 10,000 points.'}) : undefined);
    const numberField = (field: 'vote_days' | 'bonus_points', label: React.ReactNode, unit: React.ReactNode, help: React.ReactNode, value: string, max: number, error: string | undefined, set: (v: string) => void) => (
        <div className='RecognitionAdmin__field'>
            <label
                htmlFor={fieldID(field)}
                className='RecognitionAdmin__label'
            >{label}</label>
            <div className='RecognitionAdmin__numberRow'>
                <input
                    id={fieldID(field)}
                    name={fieldID(field)}
                    type='number'
                    inputMode='numeric'
                    className='form-control RecognitionAdmin__number'
                    min={field === 'vote_days' ? 1 : 0}
                    max={max}
                    step={1}
                    value={value}
                    aria-invalid={Boolean(error) || undefined}
                    aria-describedby={describedBy(helpID(field), Boolean(error) && errorID(field))}
                    onChange={(e) => set(e.target.value)}
                />
                <span className='RecognitionAdmin__unit'>{unit}</span>
            </div>
            <p
                id={helpID(field)}
                className='RecognitionAdmin__help'
            >{help}</p>
            <FieldError field={field}>{error}</FieldError>
        </div>
    );

    // An ended program changes only its committee, for the cycle still open (review T018).
    const committeeOnly = Boolean(program && !program.active);

    const dateField = (field: 'start_on' | 'end_on', label: React.ReactNode, value: string, min: string, error: string | undefined, set: (v: string) => void) => (
        <div className='RecognitionAdmin__timeField'>
            <label
                htmlFor={fieldID(field)}
                className='RecognitionAdmin__timeLabel'
            >{label}</label>
            <input
                id={fieldID(field)}
                name={fieldID(field)}
                type='date'
                className='form-control'
                min={min}
                value={value}
                aria-invalid={Boolean(error) || undefined}
                aria-describedby={describedBy(helpID('period'), Boolean(error) && errorID(field))}
                onChange={(e) => set(e.target.value)}
            />
        </div>
    );

    const textField = (field: 'name' | 'description', max: number, label: React.ReactNode) => {
        const error = fieldErrors[field];
        const common = {
            id: fieldID(field),
            name: fieldID(field),
            className: 'form-control',
            maxLength: max,
            value: draft[field],
            'aria-invalid': Boolean(error) || undefined,
            'aria-required': field === 'name' || undefined,
            'aria-describedby': describedBy(`${fieldID(field)}-count`, Boolean(error) && errorID(field)),
        };
        return (
            <div className='RecognitionAdmin__field'>
                <div className='RecognitionAdmin__labelRow'>
                    <label
                        htmlFor={fieldID(field)}
                        className='RecognitionAdmin__label'
                    >{label}</label>
                    <span
                        id={`${fieldID(field)}-count`}
                        className='RecognitionAdmin__counter'
                    >{`${length(draft[field].trim())}/${max}`}</span>
                </div>
                {field === 'name' ? (
                    <input
                        {...common}
                        type='text'
                        autoComplete='off'
                        autoFocus={!program}
                        onChange={(e) => onChange({name: e.target.value})}
                    />
                ) : (
                    <textarea
                        {...common}
                        rows={3}
                        onChange={(e) => onChange({description: e.target.value})}
                    />
                )}
                <FieldError field={field}>{error}</FieldError>
            </div>
        );
    };

    return (
        <Modal
            show={props.show}
            onHide={props.onCancel}
            onExited={props.onExited}
            aria-labelledby={TITLE_ID}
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
                    <Modal.Title id={TITLE_ID}>
                        {committeeOnly && (
                            <FormattedMessage
                                id='rr.awards.modal.committee_title'
                                defaultMessage='Change committee'
                            />
                        )}
                        {!committeeOnly && program && (
                            <FormattedMessage
                                id='rr.awards.modal.edit_title'
                                defaultMessage='Edit award'
                            />
                        )}
                        {!program && (
                            <FormattedMessage
                                id='rr.awards.modal.add_title'
                                defaultMessage='New award'
                            />
                        )}
                    </Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <div className='RecognitionAdmin__form'>
                        {committeeOnly && (
                            <p className='RecognitionAdmin__help'>
                                <FormattedMessage
                                    id='rr.awards.form.committee_only'
                                    defaultMessage='This award has ended. You can change only the committee that decides its open cycle.'
                                />
                            </p>
                        )}
                        {!committeeOnly && openCycle && (
                            <p className='RecognitionAdmin__help'>
                                <FormattedMessage
                                    id='rr.awards.form.applies_next'
                                    defaultMessage='Everything but the committee applies from the next cycle.'
                                />
                            </p>
                        )}
                        {!committeeOnly && (
                            <>
                                {textField('name', AWARD_NAME_MAX, (
                                    <FormattedMessage
                                        id='rr.awards.form.name'
                                        defaultMessage='Name'
                                    />
                                ))}
                                {textField('description', AWARD_DESCRIPTION_MAX, (
                                    <FormattedMessage
                                        id='rr.awards.form.description'
                                        defaultMessage='Description (optional)'
                                    />
                                ))}

                                <fieldset className='RecognitionAdmin__field'>
                                    <legend className='RecognitionAdmin__label'>
                                        <FormattedMessage
                                            id='rr.awards.form.cadence'
                                            defaultMessage='How often'
                                        />
                                    </legend>
                                    <div className='RecognitionAdmin__timeRow'>
                                        {CADENCES.map((c) => (
                                            <label
                                                key={c}
                                                className='RecognitionAdmin__check'
                                            >
                                                <input
                                                    type='radio'
                                                    name={fieldID('cadence')}
                                                    value={c}
                                                    checked={draft.cadence === c}
                                                    onChange={() => onChange({cadence: c})}
                                                />
                                                <FormattedMessage {...CADENCE_LABELS[c]}/>
                                            </label>
                                        ))}
                                    </div>
                                </fieldset>

                                <fieldset className='RecognitionAdmin__field'>
                                    <legend className='RecognitionAdmin__label'>
                                        <FormattedMessage
                                            id='rr.awards.form.period'
                                            defaultMessage='Nomination period'
                                        />
                                    </legend>
                                    <div className='RecognitionAdmin__timeRow'>
                                        {dateField('start_on', (
                                            <FormattedMessage
                                                id='rr.awards.form.start_on'
                                                defaultMessage='First day'
                                            />
                                        ), draft.startOn, list.today, fieldErrors.start_on, (startOn) => onChange({startOn}))}
                                        {dateField('end_on', (
                                            <FormattedMessage
                                                id='rr.awards.form.end_on'
                                                defaultMessage='Last day'
                                            />
                                        ), draft.endOn, draft.startOn || list.today, endError, (endOn) => onChange({endOn}))}
                                    </div>
                                    <p
                                        id={helpID('period')}
                                        className='RecognitionAdmin__help'
                                    >
                                        {datesHelp ? (
                                            <FormattedMessage
                                                id='rr.awards.form.period_empty_help'
                                                defaultMessage='No cycle is planned. Leave the dates empty to open no new one.'
                                            />
                                        ) : (
                                            <FormattedMessage
                                                id='rr.awards.form.period_help'
                                                defaultMessage='Monthly and quarterly awards open again on the same days. The recognition channel is told on the first day and the day before the last.'
                                            />
                                        )}
                                    </p>
                                    <FieldError field='start_on'>{fieldErrors.start_on}</FieldError>
                                    <FieldError field='end_on'>{endError}</FieldError>
                                </fieldset>

                                {units.length > 0 && (
                                    <div className='RecognitionAdmin__field'>
                                        <label
                                            htmlFor={fieldID('scope_unit_id')}
                                            className='RecognitionAdmin__label'
                                        >
                                            <FormattedMessage
                                                id='rr.awards.form.scope'
                                                defaultMessage='Open to'
                                            />
                                        </label>
                                        <Combobox
                                            id={fieldID('scope_unit_id')}
                                            selectedLabel={labelOf(unitOptions, draft.scopeUnitID)}
                                            selectedValue={draft.scopeUnitID}
                                            options={matching(unitOptions, scopeQuery)}
                                            onQueryChange={setScopeQuery}
                                            onSelect={(scopeUnitID) => onChange({scopeUnitID})}
                                            emptyText={intl.formatMessage({id: 'rr.settings.no_results', defaultMessage: 'No matches.'})}
                                            describedBy={describedBy(helpID('scope_unit_id'), Boolean(fieldErrors.scope_unit_id) && errorID('scope_unit_id'))}
                                            invalid={Boolean(fieldErrors.scope_unit_id)}
                                        />
                                        <p
                                            id={helpID('scope_unit_id')}
                                            className='RecognitionAdmin__help'
                                        >
                                            <FormattedMessage
                                                id='rr.awards.form.scope_help'
                                                defaultMessage='Only people in the department and the ones under it nominate and are nominated.'
                                            />
                                        </p>
                                        <FieldError field='scope_unit_id'>{fieldErrors.scope_unit_id}</FieldError>
                                    </div>
                                )}

                                <div className='RecognitionAdmin__field'>
                                    <label
                                        htmlFor={fieldID('badge_id')}
                                        className='RecognitionAdmin__label'
                                    >
                                        <FormattedMessage
                                            id='rr.awards.form.badge'
                                            defaultMessage='Badge for winners'
                                        />
                                    </label>
                                    <Combobox
                                        id={fieldID('badge_id')}
                                        selectedLabel={labelOf(badgeOptions, draft.badgeID)}
                                        selectedValue={draft.badgeID}
                                        options={matching(badgeOptions, badgeQuery)}
                                        onQueryChange={setBadgeQuery}
                                        onSelect={(badgeID) => onChange({badgeID})}
                                        emptyText={intl.formatMessage({id: 'rr.settings.no_results', defaultMessage: 'No matches.'})}
                                        describedBy={describedBy(badges.length === 0 && helpID('badge_id'), Boolean(fieldErrors.badge_id) && errorID('badge_id'))}
                                        invalid={Boolean(fieldErrors.badge_id)}
                                        disabled={badges.length === 0}
                                    />
                                    {badges.length === 0 && (
                                        <p
                                            id={helpID('badge_id')}
                                            className='RecognitionAdmin__help'
                                        >
                                            <FormattedMessage
                                                id='rr.awards.form.no_badges'
                                                defaultMessage='There are no badges you can give. Make a badge first.'
                                            />
                                        </p>
                                    )}
                                    <FieldError field='badge_id'>{fieldErrors.badge_id}</FieldError>
                                </div>

                                <fieldset className='RecognitionAdmin__field'>
                                    <legend className='RecognitionAdmin__label'>
                                        <FormattedMessage
                                            id='rr.awards.form.selection'
                                            defaultMessage='How winners are chosen'
                                        />
                                    </legend>
                                    {SELECTIONS.map((s) => (
                                        <label
                                            key={s}
                                            className='RecognitionAdmin__check'
                                        >
                                            <input
                                                id={s === 'committee' ? fieldID('selection') : undefined}
                                                type='radio'
                                                name={fieldID('selection')}
                                                value={s}
                                                checked={draft.selection === s}
                                                aria-invalid={Boolean(fieldErrors.selection) || undefined}
                                                aria-describedby={describedBy(Boolean(fieldErrors.selection) && errorID('selection'))}
                                                onChange={() => onChange({selection: s})}
                                            />
                                            <FormattedMessage {...SELECTION_LABELS[s]}/>
                                        </label>
                                    ))}
                                    <FieldError field='selection'>{fieldErrors.selection}</FieldError>
                                </fieldset>

                                {draft.selection === 'vote' && numberField('vote_days', (
                                    <FormattedMessage
                                        id='rr.awards.form.vote_days'
                                        defaultMessage='Vote period'
                                    />
                                ), (
                                    <FormattedMessage
                                        id='rr.awards.form.vote_days_unit'
                                        defaultMessage='days'
                                    />
                                ), (
                                    <FormattedMessage
                                        id='rr.awards.form.vote_days_help'
                                        defaultMessage='The vote starts the day after nominations end. The committee decides with the votes in front of them.'
                                    />
                                ), draft.voteDays, AWARD_VOTE_DAYS_MAX, voteDaysError, (voteDays) => onChange({voteDays}))}

                                {list.points_enabled && numberField('bonus_points', (
                                    <FormattedMessage
                                        id='rr.awards.form.bonus'
                                        defaultMessage='Bonus points'
                                    />
                                ), (
                                    <FormattedMessage
                                        id='rr.awards.form.bonus_unit'
                                        defaultMessage='P'
                                    />
                                ), (
                                    <FormattedMessage
                                        id='rr.awards.form.bonus_help'
                                        defaultMessage='Each winner gets them from the company budget, apart from the monthly allowance. 0 gives none.'
                                    />
                                ), draft.bonusPoints, AWARD_BONUS_MAX, bonusError, (bonusPoints) => onChange({bonusPoints}))}
                            </>
                        )}

                        <PeopleFields
                            managers={props.committee}
                            error={fieldErrors.committee_ids}
                            ids={committeeIDs}
                            max={AWARD_COMMITTEE_MAX}
                            legend={
                                <FormattedMessage
                                    id='rr.awards.form.committee'
                                    defaultMessage='Committee'
                                />
                            }
                            addLabel={
                                <FormattedMessage
                                    id='rr.awards.form.committee_add'
                                    defaultMessage='Add a committee member'
                                />
                            }
                            limit={
                                <FormattedMessage
                                    id='rr.awards.form.committee_limit'
                                    defaultMessage='A committee can have up to {count} people.'
                                    values={{count: AWARD_COMMITTEE_MAX}}
                                />
                            }
                            help={
                                <FormattedMessage
                                    id='rr.awards.form.committee_help'
                                    defaultMessage='The committee reads the nominations and chooses the winners. Team admins who are not on it cannot read them.'
                                />
                            }
                        />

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
                        form='award'
                        show={invalid && !props.saving}
                    />
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={props.onCancel}
                    >
                        <FormattedMessage
                            id='rr.awards.cancel'
                            defaultMessage='Cancel'
                        />
                    </button>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        disabled={invalid || props.saving}
                        aria-describedby={submitHintFor('award', invalid && !props.saving)}
                    >
                        {props.saving && intl.formatMessage({id: 'rr.settings.saving', defaultMessage: 'Saving…'})}
                        {!props.saving && program && intl.formatMessage({id: 'rr.awards.form.save', defaultMessage: 'Save'})}
                        {!props.saving && !program && intl.formatMessage({id: 'rr.awards.form.create', defaultMessage: 'Create'})}
                    </button>
                </Modal.Footer>
            </form>
        </Modal>
    );
};

export default AwardModal;
