import React from 'react';
import {useDispatch, useSelector} from 'react-redux';
import type {AnyAction} from 'redux';

import {selectPanelTab, setRHSView} from 'actions/actions';
import {getPanelTab} from 'selectors';

import type {PanelTab} from 'types/general';

import {Panel} from './panel';

import {PANEL_TAB_BADGES, RHS_STATE_ALL} from '../../constants';
import IntlProviderWrapper from '../intl_provider_wrapper';
import {runCommand} from '../recognition_send/commands';
import BadgeScreen from '../rhs';

// RecognitionPanel is the right-hand sidebar the plugin registers. The badges tab shows the
// original badge screen unchanged.
const RecognitionPanel: React.FC = () => {
    const tab = useSelector(getPanelTab);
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
                {tab === PANEL_TAB_BADGES ? <BadgeScreen/> : null}
            </Panel>
        </IntlProviderWrapper>
    );
};

export default RecognitionPanel;
