import Client, {RecognitionApiError} from 'client/api';
import React, {useCallback, useEffect, useState} from 'react';
import {useSelector} from 'react-redux';
import {replaceSearch} from 'utils/history';

import {getCurrentTeam} from 'mattermost-redux/selectors/entities/teams';

import type {TeamRecognitionSettings} from 'types/recognition';

import AdminView from './admin_view';
import type {AdminStatus} from './admin_view';
import SettingsTab from './settings_tab';
import {readTab, writeTab} from './tabs';
import type {AdminTab} from './tabs';
import ValuesTab from './values_tab';

import IntlProviderWrapper from '../intl_provider_wrapper';

import './recognition_admin.scss';

const client = new Client();

const RecognitionAdminScreen = () => {
    const team = useSelector(getCurrentTeam);
    const teamID = team?.id ?? '';
    const [tab, setTab] = useState<AdminTab>(() => readTab(window.location.search));
    const [status, setStatus] = useState<AdminStatus>('loading');
    const [settings, setSettings] = useState<TeamRecognitionSettings | null>(null);

    const load = useCallback(async () => {
        if (!teamID) {
            return;
        }
        setStatus('loading');
        try {
            setSettings(await client.getTeamRecognitionSettings(teamID));
            setStatus('ready');
        } catch (err) {
            setStatus(err instanceof RecognitionApiError && err.body.status_code === 403 ? 'forbidden' : 'error');
        }
    }, [teamID]);

    useEffect(() => {
        load();
    }, [load]);

    const onTabChange = (next: AdminTab) => {
        setTab(next);
        replaceSearch(writeTab(window.location.search, next));
    };

    return (
        <AdminView
            teamDisplayName={team?.display_name ?? ''}
            status={settings || status !== 'ready' ? status : 'loading'}
            tab={tab}
            onTabChange={onTabChange}
            onRetry={load}
            settingsPanel={settings && (
                <SettingsTab
                    key={settings.team_id}
                    client={client}
                    settings={settings}
                    onSaved={setSettings}
                />
            )}
            valuesPanel={settings && (
                <ValuesTab
                    key={settings.team_id}
                    client={client}
                    teamID={settings.team_id}
                    canManage={settings.can_manage}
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
