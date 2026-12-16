import React, {useEffect, useState} from 'react';
import {useSelector} from 'react-redux';

import type {Post} from '@mattermost/types/posts';
import type {GlobalState} from '@mattermost/types/store';

import {Client4} from 'mattermost-redux/client';
import {getUser} from 'mattermost-redux/selectors/entities/users';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {CelebrationCard} from './celebration_card';

import IntlProviderWrapper from '../intl_provider_wrapper';

export const celebrationPostType = 'custom_rr_celebration';

// useUsername gives the celebrated person's username: from the loaded users when the host has
// them, otherwise from the server. Until then the card shows the posted message.
function useUsername(userId: string): string | undefined {
    const loaded = useSelector((state: GlobalState) => (userId ? getUser(state, userId)?.username : undefined));
    const [fetched, setFetched] = useState<string>();
    useEffect(() => {
        if (!userId || loaded) {
            return undefined;
        }
        let live = true;
        Client4.getUser(userId).
            then((user) => live && setFetched(user.username)).
            catch(() => undefined);
        return () => {
            live = false;
        };
    }, [userId, loaded]);
    return loaded || fetched;
}

function ConnectedCelebrationCard({post}: {post: Post}) {
    const username = useUsername(String(post.props?.rr_celebration_user_id ?? ''));
    return (
        <IntlProviderWrapper>
            <CelebrationCard
                post={post}
                username={username}
            />
        </IntlProviderWrapper>
    );
}

// registerCelebrationCards draws celebration posts as cards (specs/016-celebrations/research.md R3).
export function registerCelebrationCards(registry: PluginRegistry) {
    registry.registerPostTypeComponent(celebrationPostType, ConnectedCelebrationCard);
}
