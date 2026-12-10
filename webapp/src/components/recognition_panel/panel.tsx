import React from 'react';
import {useIntl} from 'react-intl';

import type {PanelTab} from 'types/general';

import {PanelTabs, tabId, tabPanelId} from './panel_tabs';

import './recognition_panel.scss';

type Props = {
    tab: PanelTab;
    onSelect: (tab: PanelTab) => void;
    onCompose: () => void;

    // children is the selected tab's content.
    children?: React.ReactNode;
};

// Panel is the recognition panel: tabs and the compose button on one header line, then the
// selected tab (specs/010-recognition-panel/contracts/ui.md).
export function Panel({tab, onSelect, onCompose, children}: Props) {
    const intl = useIntl();
    return (
        <div className='RecognitionPanel'>
            <div className='RecognitionPanel__header'>
                <PanelTabs
                    tab={tab}
                    onSelect={onSelect}
                />
                <button
                    type='button'
                    className='RecognitionPanel__compose'
                    onClick={onCompose}
                >
                    <i
                        className='icon icon-star-outline'
                        aria-hidden='true'
                    />
                    {intl.formatMessage({id: 'rr.panel.compose', defaultMessage: 'Recognize'})}
                </button>
            </div>
            <div
                className='RecognitionPanel__body'
                role='tabpanel'
                id={tabPanelId}
                aria-labelledby={tabId(tab)}
            >
                {children}
            </div>
        </div>
    );
}
