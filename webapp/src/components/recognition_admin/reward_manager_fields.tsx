import React from 'react';
import {FormattedMessage} from 'react-intl';

import type {RewardManager} from 'types/recognition';

import {PeopleFields} from './celebration_fields';
import type {ManagerChoice, ManagersField} from './celebration_fields';

// maxRewardManagers matches the server's limit (specs/018-reward-redemption/data-model.md RewardManager).
export const maxRewardManagers = 20;

export const rewardManagerIds = {
    search: 'rr-settings-reward-managers',
    help: 'rr-settings-reward-managers-help',
    limit: 'rr-settings-reward-managers-limit',
    error: 'rr-settings-reward-managers-error',
};

// rewardManagerChoices shows the saved reward managers as the server names them.
export function rewardManagerChoices(saved: RewardManager[]): ManagerChoice[] {
    return saved.map((m) => {
        const name = m.display_name || m.username || m.id;
        return {id: m.id, name, label: m.username ? `${name} (@${m.username})` : name, active: m.active};
    });
}

// RewardManagersFields lets a team admin name the reward managers (specs/018-reward-redemption/contracts/ui.md §5).
export const RewardManagersFields = ({managers, error}: {managers: ManagersField; error?: string}) => (
    <PeopleFields
        managers={managers}
        error={error}
        ids={rewardManagerIds}
        max={maxRewardManagers}
        legend={
            <FormattedMessage
                id='rr.settings.reward_managers.legend'
                defaultMessage='Reward managers'
            />
        }
        addLabel={
            <FormattedMessage
                id='rr.settings.reward_managers.add'
                defaultMessage='Add a reward manager'
            />
        }
        limit={
            <FormattedMessage
                id='rr.settings.reward_managers.limit'
                defaultMessage='You can name up to {count} reward managers.'
                values={{count: maxRewardManagers}}
            />
        }
        help={
            <FormattedMessage
                id='rr.settings.reward_managers.help'
                defaultMessage='Reward managers manage rewards and handle redemption requests. Team admins can handle them without being named.'
            />
        }
    />
);
