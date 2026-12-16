import React from 'react';
import {FormattedMessage, useIntl} from 'react-intl';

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

// ManagersFields lets a team admin name the HR managers (contracts/ui.md §1).
export const ManagersFields = ({managers, error}: {managers: ManagersField; error?: string}) => {
    const intl = useIntl();
    const full = managers.chosen.length >= maxCelebrationManagers;
    const describedBy = [managerIds.help, full ? managerIds.limit : '', error ? managerIds.error : ''].filter(Boolean).join(' ');
    return (
        <fieldset className='RecognitionAdmin__field'>
            <legend className='RecognitionAdmin__label'>{legend}</legend>
            <label
                htmlFor={managerIds.search}
                className='RecognitionAdmin__timeLabel'
            >
                <FormattedMessage
                    id='rr.settings.managers.add'
                    defaultMessage='Add an HR manager'
                />
            </label>
            <Combobox
                id={managerIds.search}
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
                    id={managerIds.limit}
                    className='RecognitionAdmin__help'
                >
                    <FormattedMessage
                        id='rr.settings.managers.limit'
                        defaultMessage='You can name up to {count} HR managers.'
                        values={{count: maxCelebrationManagers}}
                    />
                </p>
            )}
            {managers.chosen.length > 0 && (
                <ul className='RecognitionAdmin__people'>
                    {managers.chosen.map((m) => (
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
                                aria-label={intl.formatMessage({id: 'rr.settings.managers.remove_label', defaultMessage: 'Remove {name}'}, {name: m.name})}
                                onClick={() => managers.onRemove(m.id)}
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
                id={managerIds.help}
                className='RecognitionAdmin__help'
            >
                <FormattedMessage
                    id='rr.settings.managers.help'
                    defaultMessage='HR managers enter birthdays and hire dates, or import them from a CSV, on the Celebrations tab.'
                />
            </p>
            {error && (
                <p
                    id={managerIds.error}
                    className='RecognitionAdmin__fieldError'
                >
                    <Icon name='alert'/>
                    <span>{error}</span>
                </p>
            )}
        </fieldset>
    );
};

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
