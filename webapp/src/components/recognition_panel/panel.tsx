import React, {useRef} from 'react';
import {useIntl} from 'react-intl';

import {AnnouncerScreen} from 'components/utils/announcer';
import {useKeepFocus} from 'components/utils/keep_focus';

import type {PanelTab} from 'types/general';

import {PanelTabs, tabId, tabPanelId} from './panel_tabs';

import './recognition_panel.scss';

type Props = {
    tab: PanelTab;
    showDepartment?: boolean;
    showPoints?: boolean;
    showRewards?: boolean;
    showAwards?: boolean;
    onSelect: (tab: PanelTab) => void;
    onCompose: () => void;

    // children is the selected tab's content.
    children?: React.ReactNode;
};

// Panel is the recognition panel: the tabs, the selected tab, and the compose button in a footer
// below it, which leaves the header line to five tabs (specs/012-org-adapter/contracts/ui.md).
function PanelScreen({tab, showDepartment = false, showPoints = false, showRewards = false, showAwards = false, onSelect, onCompose, children, region}: Props & {region: React.ReactNode}) {
    const intl = useIntl();
    const root = useRef<HTMLDivElement>(null);
    useKeepFocus(root);
    return (
        <div
            ref={root}
            className='RecognitionPanel'
        >
            <div className='RecognitionPanel__header'>
                <PanelTabs
                    tab={tab}
                    showDepartment={showDepartment}
                    showPoints={showPoints}
                    showRewards={showRewards}
                    showAwards={showAwards}
                    onSelect={onSelect}
                />
            </div>
            <div
                className='RecognitionPanel__body'
                role='tabpanel'
                id={tabPanelId}
                aria-labelledby={tabId(tab)}
            >
                {children}
            </div>
            {region}
            <div className='RecognitionPanel__footer'>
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
        </div>
    );
}

// Panel is the screen with the one status region its parts speak through
// (components/utils/announcer.tsx).
export function Panel(props: Props) {
    return (
        <AnnouncerScreen>
            {(region) => (
                <PanelScreen
                    {...props}
                    region={region}
                />
            )}
        </AnnouncerScreen>
    );
}
