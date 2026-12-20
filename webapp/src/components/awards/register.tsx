import Client from 'client/api';
import React from 'react';
import {useSelector} from 'react-redux';

import type {Post} from '@mattermost/types/posts';

import {getCurrentTeamId} from 'mattermost-redux/selectors/entities/teams';
import {getCurrentUserId} from 'mattermost-redux/selectors/entities/users';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {AwardCycleCard} from './award_cycle_card';

import IntlProviderWrapper from '../intl_provider_wrapper';

export const awardCyclePostType = 'custom_rr_award_cycle';

const client = new Client();

function ConnectedAwardCycleCard({post}: {post: Post}) {
    const teamID = useSelector(getCurrentTeamId);
    const currentUserID = useSelector(getCurrentUserId);
    return (
        <IntlProviderWrapper>
            <AwardCycleCard
                post={post}
                teamID={teamID}
                currentUserID={currentUserID}
                client={client}
            />
        </IntlProviderWrapper>
    );
}

// registerAwardCards draws the posts of award cycles as cards (specs/023-award-programs/contracts/ui.md §3).
export function registerAwardCards(registry: PluginRegistry) {
    registry.registerPostTypeComponent(awardCyclePostType, ConnectedAwardCycleCard);
}
