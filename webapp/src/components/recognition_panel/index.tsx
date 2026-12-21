import Client from 'client/api';
import React, {useCallback, useEffect, useState} from 'react';
import {useDispatch, useSelector} from 'react-redux';
import type {AnyAction} from 'redux';

import type {GlobalState} from '@mattermost/types/store';

import {getConfig} from 'mattermost-redux/selectors/entities/general';
import {getTeammateNameDisplaySetting} from 'mattermost-redux/selectors/entities/preferences';
import {getCurrentTeamId} from 'mattermost-redux/selectors/entities/teams';
import {getCurrentUserId, getUsers} from 'mattermost-redux/selectors/entities/users';
import {displayUsername} from 'mattermost-redux/utils/user_utils';

import {clearPendingFeedback, selectPanelTab, setRHSView} from 'actions/actions';
import {getPanelTab, getPendingFeedback, getRecognitionRefresh} from 'selectors';

import type {PanelTab} from 'types/general';
import type {AwardList, RecognitionPanelItem} from 'types/recognition';

import {AwardsTab} from './awards_tab';
import {Panel} from './panel';
import {PanelItem} from './panel_item';
import {PointsTab} from './points_tab';
import {RecognitionList} from './recognition_list';
import {RewardsTab} from './rewards_tab';

import {PANEL_TAB_BADGES, RHS_STATE_ALL} from '../../constants';
import {navigateTo} from '../../utils/history';
import {FeedbackTab} from '../feedback/feedback_tab';
import IntlProviderWrapper from '../intl_provider_wrapper';
import {runCommand} from '../recognition_send/commands';
import BadgeScreen from '../rhs';
import {useFetchedUsers} from '../use_fetched_users';
import RenderEmoji from '../utils/emoji';

const client = new Client();

const renderRewardEmoji = (name: string) => (
    <RenderEmoji
        emojiName={name}
        size={20}
    />
);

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

// useHasUnit tells whether the viewer has a unit in the team, which shows the my team tab. It is
// undefined until the lookup answers, and false when the host turned org management off or the
// lookup fails (specs/012-org-adapter/research.md R10).
function useHasUnit(teamId: string, orgEnabled: boolean): boolean | undefined {
    const [answer, setAnswer] = useState<{teamId: string; hasUnit: boolean} | null>(null);
    useEffect(() => {
        if (!orgEnabled || !teamId) {
            return undefined;
        }
        let current = true;
        client.getOrgMe(teamId).then(
            (me) => current && setAnswer({teamId, hasUnit: me.available && Boolean(me.unit)}),
            () => current && setAnswer({teamId, hasUnit: false}),
        );
        return () => {
            current = false;
        };
    }, [teamId, orgEnabled]);
    if (!orgEnabled) {
        return false;
    }
    return answer?.teamId === teamId ? answer.hasUnit : undefined;
}

type PointsAnswer = {points: boolean; rewards: boolean};

// usePointsTabs tells whether the points tab shows: points on, or points or ledger lines of the
// viewer left with points off (020 research R12). And whether the rewards tab shows: points on, or a request of the viewer still open (018 research R12).
// Like useHasUnit it is undefined until the lookup answers, and all false when the lookup fails.
function usePointsTabs(teamId: string): PointsAnswer | undefined {
    const [answer, setAnswer] = useState<{teamId: string; points: PointsAnswer} | null>(null);
    useEffect(() => {
        if (!teamId) {
            return undefined;
        }
        let current = true;
        client.getMyPoints(teamId).then(
            (me) => current && setAnswer({teamId, points: {points: me.enabled || me.entries !== undefined, rewards: me.enabled || me.open_redemptions > 0}}),
            () => current && setAnswer({teamId, points: {points: false, rewards: false}}),
        );
        return () => {
            current = false;
        };
    }, [teamId]);
    return answer?.teamId === teamId ? answer.points : undefined;
}

// useAwards reads the team's awards when the panel opens, when the viewer comes to the awards tab
// and on reload. Like the other tabs' lookups it is undefined until the first answer; a failed read
// keeps the list there is, and without one there is no tab.
function useAwards(teamId: string, chosen: boolean): [AwardList | undefined, () => void] {
    const [answer, setAnswer] = useState<{teamId: string; awards: AwardList} | null>(null);
    const [reads, setReads] = useState(0);
    const reload = useCallback(() => setReads((n) => n + 1), []);
    const known = answer?.teamId === teamId;
    const wanted = chosen || !known;
    useEffect(() => {
        if (!teamId || !wanted) {
            return undefined;
        }
        let current = true;
        client.getAwards(teamId).then(
            (awards) => current && setAnswer({teamId, awards}),
            () => current && setAnswer((had) => (had?.teamId === teamId ? had : {teamId, awards: {cycles: [], results: []}})),
        );
        return () => {
            current = false;
        };
    }, [teamId, wanted, reads]);
    return [known ? answer.awards : undefined, reload];
}

// RecognitionPanel is the right-hand sidebar the plugin registers. The badges tab shows the
// original badge screen unchanged.
const RecognitionPanel: React.FC = () => {
    const tab = useSelector(getPanelTab);
    const teamId = useSelector(getCurrentTeamId);
    const currentUserId = useSelector(getCurrentUserId);
    const config = useSelector(getConfig) as Record<string, string | undefined> | undefined;
    const siteURL = config?.SiteURL || '';
    const hasUnit = useHasUnit(teamId, config?.FeatureFlagEnableOrgRoleManagement !== 'false');
    const pointsAnswer = usePointsTabs(teamId);
    const pointsShown = pointsAnswer?.points;
    const rewardsShown = pointsAnswer?.rewards;
    const users = useSelector(getUsers);
    const nameDisplay = useSelector(getTeammateNameDisplaySetting);
    const [fetched, loadNames] = useFetchedUsers(users);
    const dispatch = useDispatch();

    // The tab is hidden until the lookup answers, except when it is the chosen tab: reopening the
    // panel or moving to another team keeps it until the answer says no, and then the all tab
    // takes over. Its list waits for the answer.
    const departmentPending = tab === 'department' && hasUnit === undefined;
    const showDepartment = hasUnit === true || departmentPending;
    const leaveDepartment = tab === 'department' && hasUnit === false;
    useEffect(() => {
        if (leaveDepartment) {
            dispatch(selectPanelTab('all'));
        }
    }, [leaveDepartment, dispatch]);

    // The points tab follows the same rule as the my team tab.
    const pointsPending = tab === 'points' && pointsShown === undefined;
    const showPoints = pointsShown === true || pointsPending;
    const leavePoints = tab === 'points' && pointsShown === false;
    useEffect(() => {
        if (leavePoints) {
            dispatch(selectPanelTab('all'));
        }
    }, [leavePoints, dispatch]);

    // And so does the rewards tab.
    const rewardsPending = tab === 'rewards' && rewardsShown === undefined;
    const showRewards = rewardsShown === true || rewardsPending;
    const leaveRewards = tab === 'rewards' && rewardsShown === false;
    useEffect(() => {
        if (leaveRewards) {
            dispatch(selectPanelTab('all'));
        }
    }, [leaveRewards, dispatch]);

    // And the awards tab.
    const [awards, reloadAwards] = useAwards(teamId, tab === 'awards');
    const hasAwards = awards && awards.cycles.length + awards.results.length > 0;
    const showAwards = tab === 'awards' ? hasAwards !== false : hasAwards === true;
    const leaveAwards = tab === 'awards' && hasAwards === false;
    useEffect(() => {
        if (leaveAwards) {
            dispatch(selectPanelTab('all'));
        }
    }, [leaveAwards, dispatch]);
    const nameOf = (userId: string) => {
        const user = users[userId] ?? fetched[userId];
        return user ? displayUsername(user, nameDisplay, false) : '';
    };
    const pendingFeedback = useSelector(getPendingFeedback);
    const forgetPendingFeedback = useCallback(() => dispatch(clearPendingFeedback()), [dispatch]);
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
                showDepartment={showDepartment}
                showPoints={showPoints}
                showRewards={showRewards}
                showAwards={showAwards}
                onSelect={onSelect}
                onCompose={compose}
            >
                {tab === 'badges' && <BadgeScreen/>}
                {tab === 'awards' && awards && hasAwards && (
                    <AwardsTab
                        key={teamId}
                        client={client}
                        teamID={teamId}
                        currentUserID={currentUserId}
                        siteURL={siteURL}
                        navigate={navigateTo}
                        awards={awards}
                        reload={reloadAwards}
                    />
                )}
                {tab === 'points' && pointsShown === true && (
                    <PointsTab
                        client={client}
                        teamId={teamId}
                        siteURL={siteURL}
                        navigate={navigateTo}
                        nameOf={nameOf}
                        loadNames={loadNames}
                    />
                )}
                {tab === 'feedback' && (
                    <FeedbackTab
                        key={teamId}
                        client={client}
                        teamID={teamId}
                        currentUserID={currentUserId}
                        siteURL={siteURL}
                        navigate={navigateTo}
                        pending={pendingFeedback}
                        onPendingDone={forgetPendingFeedback}
                    />
                )}
                {tab === 'rewards' && rewardsShown === true && (
                    <RewardsTab
                        client={client}
                        teamId={teamId}
                        renderEmoji={renderRewardEmoji}
                    />
                )}
                {tab !== 'badges' && tab !== 'points' && tab !== 'rewards' && tab !== 'awards' && tab !== 'feedback' && !departmentPending && !leaveDepartment && (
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
