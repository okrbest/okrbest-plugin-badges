import Client, {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useSelector} from 'react-redux';
import {replaceSearch} from 'utils/history';

import {Client4} from 'mattermost-redux/client';
import {getConfig} from 'mattermost-redux/selectors/entities/general';
import {getTeammateNameDisplaySetting} from 'mattermost-redux/selectors/entities/preferences';
import {getCurrentTeam} from 'mattermost-redux/selectors/entities/teams';
import {getUsers} from 'mattermost-redux/selectors/entities/users';
import {displayUsername} from 'mattermost-redux/utils/user_utils';

import {getEmojiMap} from 'selectors';

import RenderEmoji from 'components/utils/emoji';

import type {TeamRecognitionSettings} from 'types/recognition';

import AdminView from './admin_view';
import type {AdminStatus} from './admin_view';
import AnalyticsTab from './analytics_tab';
import AwardsTab from './awards_tab';
import CelebrationsTab from './celebrations_tab';
import PointsAdminTab from './points_admin_tab';
import RedemptionsTab from './redemptions_tab';
import RewardsTab from './rewards_tab';
import SettingsTab from './settings_tab';
import SettlementTab from './settlement_tab';
import {needsSetup} from './setup_plan';
import SetupScreen from './setup_screen';
import {SetupReopen} from './setup_wizard';
import {adminTabs, canViewAnalytics, readTab, shownTab, writeTab} from './tabs';
import type {AdminTab} from './tabs';
import ValuesTab from './values_tab';

import IntlProviderWrapper from '../intl_provider_wrapper';
import {useFetchedUsers} from '../use_fetched_users';

import './recognition_admin.scss';

const client = new Client();

// searchChannels asks the host; kept outside the component so its identity does not change.
const searchChannels = (teamID: string, text: string) => Client4.autocompleteChannels(teamID, text);

const renderRewardEmoji = (name: string) => (
    <RenderEmoji
        emojiName={name}
        size={20}
    />
);

const RecognitionAdminScreen = () => {
    const team = useSelector(getCurrentTeam);
    const teamID = team?.id ?? '';

    // The host's org management flag; "false" hides the leader roles (research R2).
    const config = useSelector(getConfig) as Record<string, string | undefined> | undefined;
    const orgEnabled = config?.FeatureFlagEnableOrgRoleManagement !== 'false';
    const [tab, setTab] = useState<AdminTab>(() => readTab(window.location.search));
    const [status, setStatus] = useState<AdminStatus>('loading');
    const [settings, setSettings] = useState<TeamRecognitionSettings | null>(null);

    // setup says whether the first-time steps are in place of the tabs. It is decided when the
    // settings first arrive, so finishing the steps (which saves the settings) does not close
    // them before they say what to do next.
    const [setup, setSetup] = useState<'unknown' | 'open' | 'closed'>('unknown');
    const emojiMap = useSelector(getEmojiMap);
    const users = useSelector(getUsers);
    const nameDisplay = useSelector(getTeammateNameDisplaySetting);
    const [fetched, loadNames] = useFetchedUsers(users);
    const nameOf = (userID: string) => {
        const user = users[userID] ?? fetched[userID];
        return user ? displayUsername(user, nameDisplay, false) : '';
    };

    const latest = useRef(0);

    const load = useCallback(async () => {
        if (!teamID) {
            return;
        }

        // Only the newest request may update the screen, so a slow answer for another team
        // cannot replace the current one.
        const n = ++latest.current;
        setStatus('loading');
        try {
            const next = await client.getTeamRecognitionSettings(teamID);
            if (n === latest.current) {
                setSettings(next);
                setSetup((now) => {
                    if (now !== 'unknown') {
                        return now;
                    }
                    return needsSetup(next) ? 'open' : 'closed';
                });
                setStatus('ready');
            }
        } catch (err) {
            if (n === latest.current) {
                setStatus(err instanceof RecognitionApiError && err.body.status_code === 403 ? 'forbidden' : 'error');
            }
        }
    }, [teamID]);

    useEffect(() => {
        // Another team starts over: whether it needs the first-time steps is not known yet.
        setSetup('unknown');
        load();
    }, [load]);

    const tabs = adminTabs(Boolean(settings?.can_manage_celebrations), Boolean(settings?.can_manage_rewards), Boolean(settings?.can_manage), Boolean(settings?.can_view_settlement), Boolean(settings?.can_manage), canViewAnalytics(settings));

    const onTabChange = (next: AdminTab) => {
        setTab(next);
        replaceSearch(writeTab(window.location.search, next));
    };

    return (
        <AdminView
            teamDisplayName={team?.display_name ?? ''}
            channelsPath={team ? `/${team.name}` : '/'}
            status={settings || status !== 'ready' ? status : 'loading'}
            tab={settings ? shownTab(tab, tabs) : tab}
            tabs={tabs}
            onTabChange={onTabChange}
            onRetry={load}
            setupPanel={settings && setup === 'open' && (
                <SetupScreen
                    key={settings.team_id}
                    client={client}
                    settings={settings}
                    searchChannels={searchChannels}
                    renderEmoji={renderRewardEmoji}
                    onSaved={setSettings}
                    onLater={() => setSetup('closed')}
                    onOpenTab={(next) => {
                        setSetup('closed');
                        onTabChange(next);
                    }}
                />
            )}
            settingsPanel={settings && (
                <>
                    {needsSetup(settings) && <SetupReopen onOpen={() => setSetup('open')}/>}
                    <SettingsTab
                        key={settings.team_id}
                        client={client}
                        settings={settings}
                        orgEnabled={orgEnabled}
                        onSaved={setSettings}
                    />
                </>
            )}
            valuesPanel={settings && (
                <ValuesTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                    canManage={settings.can_manage}
                />
            )}
            awardsPanel={settings?.can_manage && (
                <AwardsTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                />
            )}
            rewardsPanel={settings?.can_manage_rewards && (
                <RewardsTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                    pointsEnabled={Boolean(settings.points?.enabled)}
                    renderEmoji={renderRewardEmoji}
                    emojiExists={(name) => emojiMap.has(name)}
                />
            )}
            redemptionsPanel={settings?.can_manage_rewards && (
                <RedemptionsTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                    nameOf={nameOf}
                    loadNames={loadNames}
                />
            )}
            settlementPanel={settings?.can_view_settlement && (
                <SettlementTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                />
            )}
            pointsPanel={settings?.can_manage && (
                <PointsAdminTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                    nameOf={nameOf}
                    loadNames={loadNames}
                />
            )}
            analyticsPanel={settings && canViewAnalytics(settings) && (
                <AnalyticsTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                />
            )}
            celebrationsPanel={settings?.can_manage_celebrations && (
                <CelebrationsTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                />
            )}
        />
    );
};

const RecognitionAdmin = () => (
    <IntlProviderWrapper>
        <RecognitionAdminScreen/>
    </IntlProviderWrapper>
);

export default RecognitionAdmin;
