// Copyright (c) 2017-present Mattermost, Inc. All Rights Reserved.
// See License for license information.

import React from 'react';
import {connect} from 'react-redux';
import type {ActionCreatorsMapObject, Dispatch} from 'redux';
import {bindActionCreators} from 'redux';

import {getCustomEmojisByName} from 'mattermost-redux/actions/emojis';
import {getCurrentUserId} from 'mattermost-redux/selectors/entities/common';
import type {GlobalState} from 'mattermost-redux/types/store';

import {getShowRHS} from 'selectors';

import type {BadgeID} from 'types/badges';
import type {RHSState} from 'types/general';

import BadgeList from './badge_list';

import {setRHSView, setRHSBadge, setRHSUser, openGrant} from '../../actions/actions';
import IntlProviderWrapper from '../intl_provider_wrapper';

function mapStateToProps(state: GlobalState) {
    return {
        openRHS: getShowRHS(state),
        currentUserID: getCurrentUserId(state),
        debug: state,
    };
}

type Actions = {
    setRHSView: (view: RHSState) => Promise<void>;
    setRHSBadge: (id: BadgeID | null) => Promise<void>;
    setRHSUser: (id: string | null) => Promise<void>;
    openGrant: (user?: string, badge?: string) => Promise<void>;
    getCustomEmojisByName: (names: string[]) => Promise<unknown>;
}

function mapDispatchToProps(dispatch: Dispatch) {
    return {
        actions: bindActionCreators<ActionCreatorsMapObject, Actions>({
            setRHSView,
            setRHSBadge,
            setRHSUser,
            openGrant,
            getCustomEmojisByName,
        }, dispatch),
    };
}

const ConnectedBadgeList = connect(mapStateToProps, mapDispatchToProps)(BadgeList);

const WrappedBadgeList: React.FC<any> = (props) => (
    <IntlProviderWrapper>
        <ConnectedBadgeList {...props}/>
    </IntlProviderWrapper>
);

export default WrappedBadgeList;
