import React, {useRef} from 'react';
import {useIntl} from 'react-intl';

import type {PanelTab} from 'types/general';

const allTabs: Array<{tab: PanelTab; id: string; defaultMessage: string}> = [
    {tab: 'all', id: 'rr.panel.tab_all', defaultMessage: 'All'},
    {tab: 'department', id: 'rr.panel.tab_department', defaultMessage: 'My team'},
    {tab: 'received', id: 'rr.panel.tab_received', defaultMessage: 'Received'},
    {tab: 'sent', id: 'rr.panel.tab_sent', defaultMessage: 'Sent'},
    {tab: 'feedback', id: 'rr.panel.tab_feedback', defaultMessage: 'Feedback'},
    {tab: 'awards', id: 'rr.panel.tab_awards', defaultMessage: 'Awards'},
    {tab: 'points', id: 'rr.panel.tab_points', defaultMessage: 'Points'},
    {tab: 'rewards', id: 'rr.panel.tab_rewards', defaultMessage: 'Rewards'},
    {tab: 'badges', id: 'rr.panel.tab_badges', defaultMessage: 'Badges'},
];

export const tabPanelId = 'rr-panel-tabpanel';
export const tabId = (tab: PanelTab) => `rr-panel-tab-${tab}`;

type Props = {
    tab: PanelTab;

    // showDepartment shows the my team tab, for a viewer with a unit (specs/012-org-adapter).
    showDepartment?: boolean;

    // showPoints shows the points tab, for a team with points on (specs/017-points-foundation).
    showPoints?: boolean;

    // showRewards shows the rewards tab, for a team with points on or a viewer with an open
    // request (specs/018-reward-redemption/contracts/ui.md §1).
    showRewards?: boolean;

    // showAwards shows the awards tab, for a team with an open or past award
    // (specs/023-award-programs/contracts/ui.md §5).
    showAwards?: boolean;
    onSelect: (tab: PanelTab) => void;
};

// PanelTabs is the WAI-ARIA tab list of the recognition panel. Arrows, Home and End move focus;
// a click (or Enter, Space) selects, so moving through the tabs does not load each list.
export function PanelTabs({tab, showDepartment = false, showPoints = false, showRewards = false, showAwards = false, onSelect}: Props) {
    const intl = useIntl();
    const tabs = allTabs.filter((t) => (showDepartment || t.tab !== 'department') && (showPoints || t.tab !== 'points') && (showRewards || t.tab !== 'rewards') && (showAwards || t.tab !== 'awards'));
    const buttons = useRef<Array<HTMLButtonElement | null>>([]);

    const onKeyDown = (e: React.KeyboardEvent) => {
        const at = buttons.current.findIndex((b) => b === document.activeElement);
        const last = tabs.length - 1;
        let next: number;
        switch (e.key) {
        case 'ArrowRight':
            next = at >= last ? 0 : at + 1;
            break;
        case 'ArrowLeft':
            next = at <= 0 ? last : at - 1;
            break;
        case 'Home':
            next = 0;
            break;
        case 'End':
            next = last;
            break;
        default:
            return;
        }
        e.preventDefault();
        buttons.current[next]?.focus();
    };

    return (
        <div
            className='RecognitionPanel__tabs'
            role='tablist'
            aria-label={intl.formatMessage({id: 'rr.panel.tabs_label', defaultMessage: 'Recognition views'})}
            onKeyDown={onKeyDown}
        >
            {tabs.map((t, i) => (
                <button
                    key={t.tab}
                    ref={(el) => {
                        buttons.current[i] = el;
                    }}
                    type='button'
                    role='tab'
                    id={tabId(t.tab)}
                    className='RecognitionPanel__tab'
                    aria-selected={t.tab === tab}
                    aria-controls={tabPanelId}
                    tabIndex={t.tab === tab ? 0 : -1}
                    onClick={() => {
                        if (t.tab !== tab) {
                            onSelect(t.tab);
                        }
                    }}
                >
                    {intl.formatMessage({id: t.id, defaultMessage: t.defaultMessage})}
                </button>
            ))}
        </div>
    );
}
