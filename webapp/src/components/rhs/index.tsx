// Copyright (c) 2017-present Mattermost, Inc. All Rights Reserved.
// See License for license information.

import React from 'react';
import {useDispatch, useSelector} from 'react-redux';

import {getCustomEmojiByName, getCustomEmojisByName} from 'mattermost-redux/actions/emojis';
import {getCurrentUser} from 'mattermost-redux/selectors/entities/common';
import {getUser} from 'mattermost-redux/selectors/entities/users';
import type {GlobalState} from 'mattermost-redux/types/store';

import {setRHSBadge, setRHSUser, setRHSView} from 'actions/actions';
import {getRHSBadge, getRHSUser, getRHSView} from 'selectors';

import type {BadgeID} from 'types/badges';
import type {RHSState} from 'types/general';

import AllBadges from './all_badges';
import BadgeDetailsComponent from './badge_details';
import UserBadges from './user_badges';

import {RHS_STATE_ALL, RHS_STATE_DETAIL, RHS_STATE_OTHER, RHS_STATE_MY} from '../../constants';
import IntlProviderWrapper from '../intl_provider_wrapper';

const RHSContent: React.FC = () => {
    const dispatch = useDispatch();
    const currentView = useSelector(getRHSView);
    const currentBadge = useSelector(getRHSBadge);
    const currentUserID = useSelector(getRHSUser);
    const currentUser = useSelector((state: GlobalState) => getUser(state, (currentUserID as string)));
    const myUser = useSelector(getCurrentUser);

    switch (currentView) {
    case RHS_STATE_ALL:
        return (
            <AllBadges
                actions={{
                    setRHSView: (view: RHSState) => dispatch(setRHSView(view)),
                    setRHSBadge: (badge: BadgeID | null) => dispatch(setRHSBadge(badge)),
                    getCustomEmojisByName: (names: string[]) => dispatch(getCustomEmojisByName(names)),
                }}
            />
        );
    case RHS_STATE_DETAIL:
        return (
            <BadgeDetailsComponent
                badgeID={currentBadge}
                currentUserID={myUser.id}
                actions={{
                    setRHSView: (view: RHSState) => dispatch(setRHSView(view)),
                    setRHSUser: (user: string | null) => dispatch(setRHSUser(user)),
                    getCustomEmojiByName: (names: string) => dispatch(getCustomEmojiByName(names)),
                }}
            />
        );
    case RHS_STATE_OTHER:
        return (
            <UserBadges
                user={currentUser}
                isCurrentUser={false}
                actions={{
                    setRHSView: (view: RHSState) => dispatch(setRHSView(view)),
                    setRHSBadge: (badge: BadgeID | null) => dispatch(setRHSBadge(badge)),
                    getCustomEmojisByName: (names: string[]) => dispatch(getCustomEmojisByName(names)),
                }}
            />
        );
    case RHS_STATE_MY:
    default:
        return (
            <UserBadges
                user={myUser}
                isCurrentUser={true}
                actions={{
                    setRHSView: (view: RHSState) => dispatch(setRHSView(view)),
                    setRHSBadge: (badge: BadgeID | null) => dispatch(setRHSBadge(badge)),
                    getCustomEmojisByName: (names: string[]) => dispatch(getCustomEmojisByName(names)),
                }}
            />
        );
    }
};

const RHS: React.FC = () => (
    <IntlProviderWrapper>
        <RHSContent/>
    </IntlProviderWrapper>
);

export default RHS;
