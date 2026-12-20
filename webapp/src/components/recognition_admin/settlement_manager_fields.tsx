import React from 'react';
import {FormattedMessage} from 'react-intl';

import {PeopleFields} from './celebration_fields';
import type {ManagersField} from './celebration_fields';

// maxSettlementManagers matches the server's limit (specs/020-krw-settlement/data-model.md SettlementManager).
export const maxSettlementManagers = 20;

export const settlementManagerIds = {
    search: 'rr-settings-settlement-managers',
    help: 'rr-settings-settlement-managers-help',
    limit: 'rr-settings-settlement-managers-limit',
    error: 'rr-settings-settlement-managers-error',
};

// SettlementManagersFields lets a team admin name who sees the settlement tab (specs/020-krw-settlement/contracts/ui.md §2).
export const SettlementManagersFields = ({managers, error}: {managers: ManagersField; error?: string}) => (
    <PeopleFields
        managers={managers}
        error={error}
        ids={settlementManagerIds}
        max={maxSettlementManagers}
        legend={
            <FormattedMessage
                id='rr.settings.settlement_managers.legend'
                defaultMessage='Settlement managers'
            />
        }
        addLabel={
            <FormattedMessage
                id='rr.settings.settlement_managers.add'
                defaultMessage='Add a settlement manager'
            />
        }
        limit={
            <FormattedMessage
                id='rr.settings.settlement_managers.limit'
                defaultMessage='You can name up to {count} settlement managers.'
                values={{count: maxSettlementManagers}}
            />
        }
        help={
            <FormattedMessage
                id='rr.settings.settlement_managers.help'
                defaultMessage="Settlement managers see deliveries in the Settlement tab and download the CSV, which has recipients' emails. Team admins can see them without being named."
            />
        }
    />
);
