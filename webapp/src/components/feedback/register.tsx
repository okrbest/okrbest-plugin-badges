import Client from 'client/api';
import React from 'react';
import type {AnyAction, Store} from 'redux';

import type {Post} from '@mattermost/types/posts';
import type {GlobalState} from '@mattermost/types/store';

import {openFeedback} from 'actions/actions';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {FeedbackPublishCard} from './publish_card';
import {FeedbackRequestCard} from './request_card';

import IntlProviderWrapper from '../intl_provider_wrapper';

export const feedbackRequestPostType = 'custom_rr_feedback_request';
export const feedbackPublishPostType = 'custom_rr_feedback_publish';

const client = new Client();

// registerFeedbackCards draws the feedback request DMs as cards whose button opens the answer in
// the panel, and the consent DMs as cards that decide at once (specs/025-peer-feedback/contracts/ui.md
// §4, research R12).
export function registerFeedbackCards(registry: PluginRegistry, store: Store<GlobalState, AnyAction>) {
    const answer = (requestId: string, teamId: string) => store.dispatch(openFeedback({kind: 'answer', requestId, teamId}) as unknown as AnyAction);
    const Card = ({post}: {post: Post}) => (
        <IntlProviderWrapper>
            <FeedbackRequestCard
                post={post}
                client={client}
                onAnswer={answer}
            />
        </IntlProviderWrapper>
    );
    registry.registerPostTypeComponent(feedbackRequestPostType, Card);
    const PublishCard = ({post}: {post: Post}) => (
        <IntlProviderWrapper>
            <FeedbackPublishCard
                post={post}
                client={client}
            />
        </IntlProviderWrapper>
    );
    registry.registerPostTypeComponent(feedbackPublishPostType, PublishCard);
}
