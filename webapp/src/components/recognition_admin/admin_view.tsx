import React, {useEffect, useRef} from 'react';
import {FormattedMessage} from 'react-intl';
import {navigateTo} from 'utils/history';

import {AnnouncerProvider} from 'components/utils/announcer';
import {useKeepFocus} from 'components/utils/keep_focus';

import Icon from './icons';
import Skeleton from './skeleton';
import {ADMIN_TABS} from './tabs';
import type {AdminTab} from './tabs';

export type AdminStatus = 'loading' | 'error' | 'forbidden' | 'ready';

type Props = {
    teamDisplayName: string;

    // channelsPath opens the team's channels; the host shows its last viewed channel.
    channelsPath: string;
    status: AdminStatus;
    tab: AdminTab;
    onTabChange: (tab: AdminTab) => void;
    onRetry: () => void;
    settingsPanel: React.ReactNode;
    valuesPanel: React.ReactNode;

    // tabs are the tabs to show, in order; the celebrations tab is shown only to some.
    tabs?: AdminTab[];
    celebrationsPanel?: React.ReactNode;
    awardsPanel?: React.ReactNode;
    rewardsPanel?: React.ReactNode;
    redemptionsPanel?: React.ReactNode;
    settlementPanel?: React.ReactNode;
    pointsPanel?: React.ReactNode;
    analyticsPanel?: React.ReactNode;

    // setupPanel, when given, takes the place of the tabs: the first-time setup steps (031).
    setupPanel?: React.ReactNode;
};

const TAB_LABELS: Record<AdminTab, {id: string; defaultMessage: string}> = {
    settings: {id: 'rr.admin.tab.settings', defaultMessage: 'Settings'},
    values: {id: 'rr.admin.tab.values', defaultMessage: 'Company values'},
    celebrations: {id: 'rr.admin.tab.celebrations', defaultMessage: 'Celebrations'},
    awards: {id: 'rr.admin.tab.awards', defaultMessage: 'Awards'},
    rewards: {id: 'rr.admin.tab.rewards', defaultMessage: 'Rewards'},
    redemptions: {id: 'rr.admin.tab.redemptions', defaultMessage: 'Requests'},
    settlement: {id: 'rr.admin.tab.settlement', defaultMessage: 'Settlement'},
    points: {id: 'rr.admin.tab.points', defaultMessage: 'Points'},
    analytics: {id: 'rr.admin.tab.analytics', defaultMessage: 'Analytics'},
};

const tabID = (tab: AdminTab) => `rr-admin-tab-${tab}`;
const PANEL_ID = 'rr-admin-panel';

// The title of the first-time steps (setup_wizard.tsx).
const SETUP_TITLE_ID = 'rr-setup-title';

// AdminView is the frame of the recognition admin screen: title, tabs and the panel
// for the selected tab. It follows the WAI-ARIA tabs pattern with a roving tab stop.
const AdminScreen = ({teamDisplayName, channelsPath, status, tab, onTabChange, onRetry, settingsPanel, valuesPanel, tabs = ADMIN_TABS, celebrationsPanel, awardsPanel, rewardsPanel, redemptionsPanel, settlementPanel, pointsPanel, analyticsPanel, setupPanel}: Props) => {
    const root = useKeepFocus();

    // Going between the first-time steps and the tabs replaces the whole screen under the
    // focus: it goes to the tab panel, and to the title of the steps on the way back.
    const hasSteps = Boolean(setupPanel) && status === 'ready';
    const hadSteps = useRef(hasSteps);
    useEffect(() => {
        if (hadSteps.current === hasSteps) {
            return;
        }
        hadSteps.current = hasSteps;
        const target = hasSteps ? document.getElementById(SETUP_TITLE_ID) : document.getElementById(PANEL_ID);
        if (target) {
            if (!target.hasAttribute('tabindex')) {
                target.setAttribute('tabindex', '-1');
            }
            target.focus({preventScroll: true});
        }
    }, [hasSteps]);
    const tabRefs = useRef<Record<AdminTab, HTMLButtonElement | null>>({settings: null, values: null, celebrations: null, awards: null, rewards: null, redemptions: null, settlement: null, points: null, analytics: null});

    const onTabKeyDown = (e: React.KeyboardEvent<HTMLButtonElement>) => {
        if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight' && e.key !== 'Home' && e.key !== 'End') {
            return;
        }
        e.preventDefault();
        const i = tabs.indexOf(tab);
        let next = i;
        if (e.key === 'ArrowLeft') {
            next = ((i + tabs.length) - 1) % tabs.length;
        } else if (e.key === 'ArrowRight') {
            next = (i + 1) % tabs.length;
        } else if (e.key === 'Home') {
            next = 0;
        } else {
            next = tabs.length - 1;
        }
        onTabChange(tabs[next]);
        tabRefs.current[tabs[next]]?.focus();
    };

    let body: React.ReactNode;
    if (status === 'forbidden') {
        body = (
            <p className='RecognitionAdmin__notice'>
                <FormattedMessage
                    id='rr.admin.not_member'
                    defaultMessage="You don't have permission to see this team's recognition settings."
                />
            </p>
        );
    } else if (setupPanel && status === 'ready') {
        body = setupPanel;
    } else {
        let panel: React.ReactNode;
        if (status === 'loading') {
            panel = (
                <Skeleton/>
            );
        } else if (status === 'error') {
            panel = (
                <div className='RecognitionAdmin__notice'>
                    <p role='alert'>
                        <FormattedMessage
                            id='rr.admin.load_error'
                            defaultMessage="Couldn't load the recognition settings."
                        />
                    </p>
                    <button
                        type='button'
                        className='btn btn-tertiary'
                        onClick={onRetry}
                    >
                        <FormattedMessage
                            id='rr.admin.retry'
                            defaultMessage='Try again'
                        />
                    </button>
                </div>
            );
        } else {
            panel = {settings: settingsPanel, values: valuesPanel, celebrations: celebrationsPanel, awards: awardsPanel, rewards: rewardsPanel, redemptions: redemptionsPanel, settlement: settlementPanel, points: pointsPanel, analytics: analyticsPanel}[tab];
        }

        body = (
            <>
                <div
                    className='RecognitionAdmin__tabs'
                    role='tablist'
                >
                    {tabs.map((t) => (
                        <button
                            key={t}
                            ref={(el) => {
                                tabRefs.current[t] = el;
                            }}
                            id={tabID(t)}
                            type='button'
                            role='tab'
                            className='RecognitionAdmin__tab'
                            aria-selected={t === tab}
                            aria-controls={PANEL_ID}
                            tabIndex={t === tab ? 0 : -1}
                            onClick={() => onTabChange(t)}
                            onKeyDown={onTabKeyDown}
                        >
                            <FormattedMessage {...TAB_LABELS[t]}/>
                        </button>
                    ))}
                </div>
                <div
                    id={PANEL_ID}
                    className='RecognitionAdmin__panel'
                    role='tabpanel'
                    aria-labelledby={tabID(tab)}
                    aria-busy={status === 'loading'}
                    tabIndex={0}
                >
                    {panel}
                </div>
            </>
        );
    }

    return (
        <main
            ref={root}
            className='RecognitionAdmin'
        >
            <div className='RecognitionAdmin__inner'>
                <a
                    className='RecognitionAdmin__back'
                    href={channelsPath}
                    onClick={(e) => {
                        // Let modified clicks open a new tab; a plain click stays in the app.
                        if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) {
                            return;
                        }
                        e.preventDefault();
                        navigateTo(channelsPath);
                    }}
                >
                    <Icon name='chevronLeft'/>
                    <FormattedMessage
                        id='rr.admin.back'
                        defaultMessage='Back to channels'
                    />
                </a>
                <header className='RecognitionAdmin__header'>
                    <h1 className='RecognitionAdmin__title'>
                        <FormattedMessage
                            id='rr.admin.title'
                            defaultMessage='Recognition settings'
                        />
                    </h1>
                    <span className='RecognitionAdmin__team'>{teamDisplayName}</span>
                </header>
                {body}
            </div>
        </main>
    );
};

// AdminView is the screen with the one status region its parts speak through
// (components/utils/announcer.tsx).
const AdminView = (props: Props) => (
    <AnnouncerProvider>
        <AdminScreen {...props}/>
    </AnnouncerProvider>
);

export default AdminView;
