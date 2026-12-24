import React, {useEffect, useRef} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

import type {AnniversaryYears, CelebrationsSetting} from 'types/recognition';

import Combobox from './combobox';
import type {ComboboxOption} from './combobox';
import Icon from './icons';

// maxCelebrationManagers matches the server's limit (specs/016-celebrations/data-model.md).
export const maxCelebrationManagers = 20;

export const managerIds = {
    search: 'rr-settings-managers',
    help: 'rr-settings-managers-help',
    limit: 'rr-settings-managers-limit',
    error: 'rr-settings-managers-error',
};

export const celebrationIds = {
    enabled: 'rr-settings-celebrations-enabled',
    help: 'rr-settings-celebrations-help',
    years: 'rr-settings-celebrations-years',
};

export type CelebrationsField = {
    value: CelebrationsSetting;
    onChange: (next: CelebrationsSetting) => void;
};

const celebrationsLegend = (
    <FormattedMessage
        id='rr.settings.celebrations.legend'
        defaultMessage='Birthday and work anniversary celebrations'
    />
);

const yearsText: Record<AnniversaryYears, React.ReactNode> = {
    default: (
        <FormattedMessage
            id='rr.settings.celebrations.years_default'
            defaultMessage='1, 3, 5 and 10 years, then every 5 years'
        />
    ),
    every: (
        <FormattedMessage
            id='rr.settings.celebrations.years_every'
            defaultMessage='Every year'
        />
    ),
};

// CelebrationsFields lets a team admin turn celebration cards on or off and pick the work
// anniversaries to mark (contracts/ui.md §1).
export const CelebrationsFields = ({celebrations}: {celebrations: CelebrationsField}) => {
    const {value, onChange} = celebrations;
    return (
        <fieldset className='RecognitionAdmin__field'>
            <legend className='RecognitionAdmin__label'>{celebrationsLegend}</legend>
            <label className='RecognitionAdmin__check'>
                <input
                    id={celebrationIds.enabled}
                    type='checkbox'
                    checked={value.enabled}
                    aria-describedby={celebrationIds.help}
                    onChange={(e) => onChange({...value, enabled: e.target.checked})}
                />
                <FormattedMessage
                    id='rr.settings.celebrations.enable'
                    defaultMessage='Post a celebration card in the recognition channel at 9:00 on the day'
                />
            </label>
            <p
                id={celebrationIds.help}
                className='RecognitionAdmin__help'
            >
                <FormattedMessage
                    id='rr.settings.celebrations.help'
                    defaultMessage='On a weekend it goes up early on Friday. Birthdays are celebrated only for people who turn them on in Settings.'
                />
            </p>
            <fieldset className='RecognitionAdmin__field'>
                <legend className='RecognitionAdmin__timeLabel'>
                    <FormattedMessage
                        id='rr.settings.celebrations.years'
                        defaultMessage='Work anniversaries to celebrate'
                    />
                </legend>
                {(['default', 'every'] as const).map((years) => (
                    <label
                        key={years}
                        className='RecognitionAdmin__check'
                    >
                        <input
                            id={`${celebrationIds.years}-${years}`}
                            type='radio'
                            name={celebrationIds.years}
                            value={years}
                            checked={value.anniversary_years === years}
                            onChange={() => onChange({...value, anniversary_years: years})}
                        />
                        {yearsText[years]}
                    </label>
                ))}
            </fieldset>
        </fieldset>
    );
};

// CelebrationsValue shows a member whether celebration cards are on and which years (contracts/ui.md §2).
export const CelebrationsValue = ({value}: {value: CelebrationsSetting}) => (
    <div className='RecognitionAdmin__field'>
        <p className='RecognitionAdmin__label'>{celebrationsLegend}</p>
        <p className='RecognitionAdmin__value'>
            {value.enabled ? (
                <FormattedMessage
                    id='rr.settings.celebrations.on'
                    defaultMessage='On ({years})'
                    values={{years: value.anniversary_years === 'every' ? (
                        <FormattedMessage
                            key='years'
                            id='rr.settings.celebrations.years_every_lower'
                            defaultMessage='every year'
                        />
                    ) : yearsText.default}}
                />
            ) : (
                <FormattedMessage
                    id='rr.settings.celebrations.off'
                    defaultMessage='Off'
                />
            )}
        </p>
    </div>
);

export type ManagerChoice = {
    id: string;

    // label is the name and @username shown in the list; name is the name alone.
    label: string;
    name: string;

    // active is false for someone who left the team; they stay listed so an admin can remove them.
    active: boolean;
};

export type ManagersField = {
    chosen: ManagerChoice[];

    // options are the people found by the last search, without the chosen, guests and bots.
    options: ComboboxOption[];
    onQuery: (query: string) => void;
    onAdd: (option: ComboboxOption) => void;
    onRemove: (id: string) => void;
};

const legend = (
    <FormattedMessage
        id='rr.settings.managers.legend'
        defaultMessage='HR managers'
    />
);

// PeopleFieldIds are the element ids of one people field.
export type PeopleFieldIds = typeof managerIds;

type PeopleFieldsProps = {
    managers: ManagersField;
    error?: string;
    ids: PeopleFieldIds;
    max: number;
    legend: React.ReactNode;
    addLabel: React.ReactNode;
    limit: React.ReactNode;
    help: React.ReactNode;
};

// PeopleFields lets a team admin name people from the team: the HR managers (016) and the
// reward managers (018) use it with their own ids and words.
export const PeopleFields = ({managers, error, ids, max, legend: title, addLabel, limit, help}: PeopleFieldsProps) => {
    const intl = useIntl();

    // focusAfter names where the focus goes once a removed person's button is gone: the next
    // person's remove button, or the search when no one is left.
    const list = useRef<HTMLUListElement>(null);
    const focusAfter = useRef<string | null>(null);
    useEffect(() => {
        const target = focusAfter.current;
        if (target === null) {
            return;
        }
        focusAfter.current = null;
        const buttons = Array.from(list.current?.querySelectorAll<HTMLButtonElement>('button[data-person]') ?? []);
        const next = buttons.find((b) => b.dataset.person === target) ?? document.getElementById(ids.search);
        next?.focus();
    }, [managers.chosen, ids.search]);
    const remove = (index: number) => {
        const others = managers.chosen.filter((_, i) => i !== index);
        focusAfter.current = others[Math.min(index, others.length - 1)]?.id ?? '';
        managers.onRemove(managers.chosen[index].id);
    };
    const full = managers.chosen.length >= max;
    const describedBy = [ids.help, full ? ids.limit : '', error ? ids.error : ''].filter(Boolean).join(' ');
    return (
        <fieldset className='RecognitionAdmin__field'>
            <legend className='RecognitionAdmin__label'>{title}</legend>
            <label
                htmlFor={ids.search}
                className='RecognitionAdmin__timeLabel'
            >
                {addLabel}
            </label>
            <Combobox
                id={ids.search}
                selectedLabel=''
                selectedValue=''
                options={managers.options}
                onQueryChange={managers.onQuery}
                onSelect={(value) => {
                    const option = managers.options.find((o) => o.value === value);
                    if (option) {
                        managers.onAdd(option);
                    }
                }}
                emptyText={intl.formatMessage({id: 'rr.settings.no_results', defaultMessage: 'No matches.'})}
                describedBy={describedBy}
                invalid={Boolean(error)}
                disabled={full}
            />
            {full && (
                <p
                    id={ids.limit}
                    className='RecognitionAdmin__help'
                >
                    {limit}
                </p>
            )}
            {managers.chosen.length > 0 && (
                <ul
                    ref={list}
                    className='RecognitionAdmin__people'
                >
                    {managers.chosen.map((m, i) => (
                        <li
                            key={m.id}
                            className='RecognitionAdmin__person'
                        >
                            <span className='RecognitionAdmin__personName'>
                                {m.label}
                                {!m.active && (
                                    <span className='RecognitionAdmin__personNote'>
                                        <FormattedMessage
                                            id='rr.settings.managers.left'
                                            defaultMessage='Left the team'
                                        />
                                    </span>
                                )}
                            </span>
                            <button
                                type='button'
                                className='RecognitionAdmin__textButton'
                                data-person={m.id}
                                aria-label={intl.formatMessage({id: 'rr.settings.managers.remove_label', defaultMessage: 'Remove {name}'}, {name: m.name})}
                                onClick={() => remove(i)}
                            >
                                <FormattedMessage
                                    id='rr.settings.managers.remove'
                                    defaultMessage='Remove'
                                />
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            <p
                id={ids.help}
                className='RecognitionAdmin__help'
            >
                {help}
            </p>
            {error && (
                <p
                    id={ids.error}
                    className='RecognitionAdmin__fieldError'
                >
                    <Icon name='alert'/>
                    <span>{error}</span>
                </p>
            )}
        </fieldset>
    );
};

// ManagersFields lets a team admin name the HR managers (specs/016-celebrations/contracts/ui.md §1).
export const ManagersFields = ({managers, error}: {managers: ManagersField; error?: string}) => (
    <PeopleFields
        managers={managers}
        error={error}
        ids={managerIds}
        max={maxCelebrationManagers}
        legend={legend}
        addLabel={
            <FormattedMessage
                id='rr.settings.managers.add'
                defaultMessage='Add an HR manager'
            />
        }
        limit={
            <FormattedMessage
                id='rr.settings.managers.limit'
                defaultMessage='You can name up to {count} HR managers.'
                values={{count: maxCelebrationManagers}}
            />
        }
        help={
            <FormattedMessage
                id='rr.settings.managers.help'
                defaultMessage='HR managers enter birthdays and hire dates, or import them from a CSV, on the Celebrations tab.'
            />
        }
    />
);

// ManagersValue lists the HR managers for a member, who cannot change them (contracts/ui.md §2).
export const ManagersValue = ({chosen}: {chosen: ManagerChoice[]}) => (
    <div className='RecognitionAdmin__field'>
        <p className='RecognitionAdmin__label'>{legend}</p>
        <p className='RecognitionAdmin__value'>
            {chosen.length > 0 ? chosen.map((m) => m.name).join(', ') : (
                <FormattedMessage
                    id='rr.settings.managers.none'
                    defaultMessage='No one named'
                />
            )}
        </p>
    </div>
);
