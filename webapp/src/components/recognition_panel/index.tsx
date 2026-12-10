import Client from 'client/api';
import React from 'react';
import {useDispatch, useSelector} from 'react-redux';
import type {AnyAction} from 'redux';

import {getCurrentTeamId} from 'mattermost-redux/selectors/entities/teams';
import {getCurrentUserId} from 'mattermost-redux/selectors/entities/users';

import {selectPanelTab, setRHSView} from 'actions/actions';
import {getPanelTab} from 'selectors';

import type {PanelTab} from 'types/general';

import {Panel} from './panel';
import {RecognitionList} from './recognition_list';

import {PANEL_TAB_BADGES, RHS_STATE_ALL} from '../../constants';
import IntlProviderWrapper from '../intl_provider_wrapper';
import {CardView} from '../recognition_card/card_view';
import {runCommand} from '../recognition_send/commands';
import BadgeScreen from '../rhs';

const client = new Client();

// RecognitionPanel is the right-hand sidebar the plugin registers. The badges tab shows the
// original badge screen unchanged.
const RecognitionPanel: React.FC = () => {
    const tab = useSelector(getPanelTab);
    const teamId = useSelector(getCurrentTeamId);
    const currentUserId = useSelector(getCurrentUserId);
    const dispatch = useDispatch();
    const onSelect = (next: PanelTab) => {
        // The badge screen opens on its full list; the reducer turns the tab to badges.
        dispatch(next === PANEL_TAB_BADGES ? setRHSView(RHS_STATE_ALL) : selectPanelTab(next));
    };
    return (
        <IntlProviderWrapper>
            <Panel
                tab={tab}
                onSelect={onSelect}
                onCompose={() => dispatch(runCommand('/kudos') as unknown as AnyAction)}
            >
                {tab === 'badges' ? <BadgeScreen/> : (
                    <RecognitionList
                        client={client}
                        teamId={teamId}
                        tab={tab}
                        renderItem={(item) => (
                            <CardView
                                state={item}
                                currentUserId={currentUserId}
                                variant='item'
                            />
                        )}
                    />
                )}
            </Panel>
        </IntlProviderWrapper>
    );
};

export default RecognitionPanel;
