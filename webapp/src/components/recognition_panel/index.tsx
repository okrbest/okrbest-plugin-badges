import Client from 'client/api';
import React from 'react';
import {useDispatch, useSelector} from 'react-redux';
import type {AnyAction} from 'redux';

import type {GlobalState} from '@mattermost/types/store';

import {getConfig} from 'mattermost-redux/selectors/entities/general';
import {getCurrentTeamId} from 'mattermost-redux/selectors/entities/teams';
import {getCurrentUserId} from 'mattermost-redux/selectors/entities/users';

import {selectPanelTab, setRHSView} from 'actions/actions';
import {getPanelTab, getRecognitionRefresh} from 'selectors';

import type {PanelTab} from 'types/general';
import type {RecognitionPanelItem} from 'types/recognition';

import {Panel} from './panel';
import {PanelItem} from './panel_item';
import {RecognitionList} from './recognition_list';

import {PANEL_TAB_BADGES, RHS_STATE_ALL} from '../../constants';
import {navigateTo} from '../../utils/history';
import IntlProviderWrapper from '../intl_provider_wrapper';
import {runCommand} from '../recognition_send/commands';
import BadgeScreen from '../rhs';

const client = new Client();

type LiveItemProps = {
    item: RecognitionPanelItem;
    currentUserId: string;
    siteURL: string;
    remove: () => void;
};

// LiveItem follows the recognition's change events (contracts/ui.md "항목").
function LiveItem({item, currentUserId, siteURL, remove}: LiveItemProps) {
    const refresh = useSelector((state: GlobalState) => getRecognitionRefresh(state, item.id));
    return (
        <PanelItem
            item={item}
            currentUserId={currentUserId}
            client={client}
            siteURL={siteURL}
            navigate={navigateTo}
            refresh={refresh}
            onRemove={remove}
        />
    );
}

// RecognitionPanel is the right-hand sidebar the plugin registers. The badges tab shows the
// original badge screen unchanged.
const RecognitionPanel: React.FC = () => {
    const tab = useSelector(getPanelTab);
    const teamId = useSelector(getCurrentTeamId);
    const currentUserId = useSelector(getCurrentUserId);
    const siteURL = useSelector(getConfig)?.SiteURL || '';
    const dispatch = useDispatch();
    const onSelect = (next: PanelTab) => {
        // The badge screen opens on its full list; the reducer turns the tab to badges.
        dispatch(next === PANEL_TAB_BADGES ? setRHSView(RHS_STATE_ALL) : selectPanelTab(next));
    };

    // Recognize opens the empty dialog in the current channel (FR-020).
    const compose = () => dispatch(runCommand('/kudos') as unknown as AnyAction);
    return (
        <IntlProviderWrapper>
            <Panel
                tab={tab}
                onSelect={onSelect}
                onCompose={compose}
            >
                {tab === 'badges' ? <BadgeScreen/> : (
                    <RecognitionList
                        client={client}
                        teamId={teamId}
                        tab={tab}
                        onCompose={compose}
                        renderItem={(item, remove) => (
                            <LiveItem
                                item={item}
                                currentUserId={currentUserId}
                                siteURL={siteURL}
                                remove={remove}
                            />
                        )}
                    />
                )}
            </Panel>
        </IntlProviderWrapper>
    );
};

export default RecognitionPanel;
