import {RecognitionApiError} from 'client/api';
import type Client from 'client/api';
import React, {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {useIntl} from 'react-intl';

import type {TeamRecognitionSettings} from 'types/recognition';

import type {ComboboxOption} from './combobox';
import {VALUE_EXAMPLES, sameValueName} from './examples';
import {filterChannels} from './settings_tab';
import {initialProgress, runSetup} from './setup_plan';
import type {SetupChoices, SetupProblems, SetupProgress} from './setup_plan';
import SetupWizard from './setup_wizard';
import type {StarterState} from './setup_wizard';
import type {AdminTab} from './tabs';

type Channel = Parameters<typeof filterChannels>[0][number];

type Props = {
    client: Pick<Client, 'getCompanyValues' | 'getStarterBadges' | 'saveTeamRecognitionSettings' | 'addCompanyValue' | 'addStarterBadges'>;
    settings: TeamRecognitionSettings;

    // searchChannels asks the host for the team's channels matching the text.
    searchChannels: (teamID: string, text: string) => Promise<Channel[]>;
    renderEmoji: (name: string) => React.ReactNode;

    // onSaved gets the settings as they were saved.
    onSaved: (settings: TeamRecognitionSettings) => void;
    onLater: () => void;
    onOpenTab: (tab: AdminTab) => void;
};

// SetupScreen loads what the setup steps offer and saves what the admin chose
// (specs/031-onboarding).
const SetupScreen = ({client, settings, searchChannels, renderEmoji, onSaved, onLater, onOpenTab}: Props) => {
    const intl = useIntl();
    const teamID = settings.team_id;
    const [channelOptions, setChannelOptions] = useState<ComboboxOption[]>([]);
    const [valueNames, setValueNames] = useState<string[]>([]);
    const [starter, setStarter] = useState<StarterState>({state: 'loading', badges: []});
    const [progress, setProgress] = useState<SetupProgress | null>(null);
    const [problems, setProblems] = useState<SetupProblems>({});
    const allChannels = useRef<Channel[]>([]);
    const query = useRef(0);

    // The settings the steps started from, and the values already made, across tries.
    const base = useRef(settings);
    const added = useRef(new Set<string>());

    const onChannelQuery = useCallback(async (text: string) => {
        const n = ++query.current;
        try {
            const found = await searchChannels(teamID, text);
            if (text === '') {
                allChannels.current = found;
            }
            if (n === query.current) {
                setChannelOptions(filterChannels(found, ''));
            }
        } catch {
            // The host's channel search can fail; narrow the list fetched without a term instead.
            if (n === query.current) {
                setChannelOptions(filterChannels(allChannels.current, text));
            }
        }
    }, [searchChannels, teamID]);

    useEffect(() => {
        let live = true;
        onChannelQuery('');
        client.getCompanyValues(teamID, true).
            then((list) => live && setValueNames(list.values.map((v) => v.name))).
            catch(() => undefined);
        client.getStarterBadges(teamID).
            then((set) => live && setStarter({state: 'ready', badges: set.badges})).
            catch(() => live && setStarter({state: 'failed', badges: []}));
        return () => {
            live = false;
        };
    }, [client, teamID, onChannelQuery]);

    // The examples are saved in the language the admin reads them in.
    const examples = useMemo(() => VALUE_EXAMPLES.map((e) => {
        const name = intl.formatMessage(e.name);
        return {
            key: e.key,
            emoji: e.emoji,
            name,
            description: intl.formatMessage(e.description),
            exists: valueNames.some((n) => sameValueName(n, name)),
        };
    }), [intl, valueNames]);

    const onFinish = async (choices: SetupChoices) => {
        const io = {
            saveSettings: async (body: Parameters<Client['saveTeamRecognitionSettings']>[1]) => {
                const saved = await client.saveTeamRecognitionSettings(teamID, body);

                // A later try starts from what is saved now.
                base.current = saved;
                onSaved(saved);
            },
            addValue: (value: SetupChoices['values'][number]) => client.addCompanyValue({team_id: teamID, name: value.name, description: value.description, emoji: value.emoji}),
            addStarterBadges: () => client.addStarterBadges(teamID),
            alreadyThere: (err: unknown) => err instanceof RecognitionApiError && err.body.id === 'rr.values.name_taken',

            // The server's own words, when it gave a reason the admin can act on.
            reason: (err: unknown) => (err instanceof RecognitionApiError && err.body.id !== 'rr.internal' ? err.body.message : ''),
        };
        await runSetup(io, base.current, choices, progress ?? initialProgress(choices), added.current, (next, why) => {
            setProgress(next);
            setProblems(why);
        });
    };

    // Going back after a failure: the choices can be changed and saved again. The values that
    // were made are there now, so they are not offered a second time.
    const onEdit = () => {
        setProgress(null);
        setProblems({});
        setValueNames((names) => [...names, ...added.current]);
    };

    return (
        <SetupWizard
            settings={base.current}
            channelOptions={channelOptions}
            onChannelQuery={onChannelQuery}
            examples={examples}
            starter={starter}
            renderEmoji={renderEmoji}
            progress={progress}
            problems={problems}
            onEdit={onEdit}
            onFinish={onFinish}
            onLater={onLater}
            onOpenTab={onOpenTab}
        />
    );
};

export default SetupScreen;
