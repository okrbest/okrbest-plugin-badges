import Client from 'client/api';
import React from 'react';
import {useDispatch, useSelector} from 'react-redux';
import type {AnyAction, Store} from 'redux';

import type {Post} from '@mattermost/types/posts';
import type {GlobalState} from '@mattermost/types/store';

import {getCurrentUserId} from 'mattermost-redux/selectors/entities/users';

import {recognitionChanged} from 'actions/actions';
import {getRecognitionRefresh} from 'selectors';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {RecognitionCard} from './recognition_card';

import {id as pluginId} from '../../manifest';
import {registerAwardCards} from '../awards/register';
import {registerCelebrationCards} from '../celebration_card/register';
import {registerFeedbackCards} from '../feedback/register';
import IntlProviderWrapper from '../intl_provider_wrapper';
import {runCommand} from '../recognition_send/commands';

export const recognitionPostType = 'custom_rr_recognition';
export const recognitionChangedEvent = `custom_${pluginId}_rr_recognition_changed`;

const client = new Client();

function ConnectedRecognitionCard({post}: {post: Post}) {
    const currentUserId = useSelector(getCurrentUserId);
    const refresh = useSelector((state: GlobalState) => getRecognitionRefresh(state, String(post.props?.rr_recognition_id ?? '')));
    const dispatch = useDispatch();
    return (
        <IntlProviderWrapper>
            <RecognitionCard
                post={post}
                currentUserId={currentUserId}
                refresh={refresh}
                client={client}
                run={(command) => dispatch(runCommand(command, post.channel_id) as unknown as AnyAction)}
            />
        </IntlProviderWrapper>
    );
}

// registerRecognitionCards draws recognition posts as cards and keeps open cards current
// (specs/009-recognition-cards/contracts/ui.md "등록").
export function registerRecognitionCards(registry: PluginRegistry, store: Store<GlobalState, AnyAction>) {
    registry.registerPostTypeComponent(recognitionPostType, ConnectedRecognitionCard);
    registerCelebrationCards(registry);
    registerAwardCards(registry);
    registerFeedbackCards(registry, store);
    registry.registerWebSocketEventHandler(recognitionChangedEvent, (msg) => {
        store.dispatch(recognitionChanged(msg));
    });
}
