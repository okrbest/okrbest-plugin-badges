// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import manifest from 'manifest';
import {filenameFrom} from 'utils/download';

import {ClientError} from '@mattermost/client';

import {Client4} from 'mattermost-redux/client';

import type {AllBadgesBadge, BadgeDetails, BadgeID, UserBadge} from 'types/badges';
import type {
    AdjustmentRequest,
    AdjustmentResult,
    AnalyticsRange,
    AnalyticsSummary,
    AuditFilter,
    AuditPage,
    AwardCandidates,
    AwardCycle,
    AwardDecision,
    AwardList,
    AwardNominations,
    AwardProgram,
    AwardProgramInput,
    AwardProgramList,
    CelebrationDates,
    CelebrationImportResult,
    CelebrationMember,
    CelebrationsTab,
    CompanyValue,
    CompanyValueList,
    CompanyValuePatch,
    FeedbackAnswerInput,
    FeedbackGiveInput,
    FeedbackItem,
    FeedbackMyRequest,
    FeedbackRequestInput,
    FeedbackRequestView,
    FeedbackTab,
    HandlerRedemptionList,
    DepartedPage,
    DepartedSettlementRequest,
    MutualPair,
    MutualPairsPage,
    MutualRecognitionsPage,
    MutualReviewRequest,
    MyPoints,
    NewCompanyValue,
    StarterBadges,
    OrgMe,
    PayoutPage,
    PersonPoints,
    RecognitionCardState,
    RecognitionErrorBody,
    RecognitionPage,
    RecognitionPanelTab,
    Redemption,
    RedemptionAction,
    RedemptionList,
    RedemptionRequest,
    RedemptionResult,
    RedemptionView,
    Reward,
    RewardInput,
    RewardList,
    RewardPatch,
    SaveTeamRecognitionSettings,
    Settlement,
    TeamRecognitionSettings,
} from 'types/recognition';

// RecognitionApiError carries the error body of the recognition API. A body that is not
// JSON (for example a proxy error page) becomes rr.internal with the HTTP status.
export class RecognitionApiError extends Error {
    body: RecognitionErrorBody;

    constructor(body: RecognitionErrorBody) {
        super(body.message || body.id);
        this.name = 'RecognitionApiError';
        this.body = body;
    }
}

// newRequestKey makes the key of one redemption request: a retry with the same key gets the same
// request back (specs/018-reward-redemption research R5).
export function newRequestKey(): string {
    const uuid = globalThis.crypto?.randomUUID?.();
    if (uuid) {
        return uuid;
    }
    const bytes = new Uint8Array(16);
    if (globalThis.crypto?.getRandomValues) {
        globalThis.crypto.getRandomValues(bytes);
    } else {
        for (let i = 0; i < bytes.length; i++) {
            bytes[i] = Math.floor(Math.random() * 256);
        }
    }
    return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
}

export default class Client {
    private url: string;

    constructor() {
        this.url = '/plugins/' + manifest.id + '/api/v1';
    }

    async getUserBadges(userID: string): Promise<UserBadge[]> {
        try {
            const res = await this.doGet(`${this.url}/getUserBadges/${userID}`);
            return res as UserBadge[];
        } catch {
            return [];
        }
    }

    async getBadgeDetails(badgeID: BadgeID): Promise<BadgeDetails|null> {
        try {
            const res = await this.doGet(`${this.url}/getBadgeDetails/${badgeID}`);
            return res as BadgeDetails;
        } catch {
            return null;
        }
    }

    async getAllBadges(): Promise<AllBadgesBadge[]> {
        try {
            const res = await this.doGet(`${this.url}/getAllBadges`);
            return res as AllBadgesBadge[];
        } catch {
            return [];
        }
    }

    async ungrantBadge(badgeID: BadgeID, userID: string, grantTime: string): Promise<boolean> {
        try {
            await this.doPost(`${this.url}/ungrantBadge`, {badge_id: badgeID, user_id: userID, grant_time: grantTime});
            return true;
        } catch {
            return false;
        }
    }

    getTeamRecognitionSettings(teamID: string): Promise<TeamRecognitionSettings> {
        return this.doJSON('get', `${this.url}/settings?team_id=${encodeURIComponent(teamID)}`);
    }

    saveTeamRecognitionSettings(teamID: string, settings: SaveTeamRecognitionSettings): Promise<TeamRecognitionSettings> {
        return this.doJSON('put', `${this.url}/settings?team_id=${encodeURIComponent(teamID)}`, settings);
    }

    getCelebrations(teamID: string): Promise<CelebrationsTab> {
        return this.doJSON('get', `${this.url}/celebrations?team_id=${encodeURIComponent(teamID)}`);
    }

    // saveCelebrationDates answers the saved row, or undefined when both dates were cleared.
    saveCelebrationDates(teamID: string, userID: string, dates: CelebrationDates): Promise<CelebrationMember | undefined> {
        return this.doJSON('put', `${this.url}/celebrations/${encodeURIComponent(userID)}?team_id=${encodeURIComponent(teamID)}`, dates);
    }

    importCelebrations(teamID: string, csv: string, apply: boolean): Promise<CelebrationImportResult> {
        return this.doJSON('post', `${this.url}/celebrations/import?team_id=${encodeURIComponent(teamID)}`, {csv, apply});
    }

    // getMyPoints answers the current user's own points in the team, a page of entries at a time
    // (specs/017-points-foundation/contracts/api.md §2).
    getMyPoints(teamID: string, cursor = ''): Promise<MyPoints> {
        const after = cursor ? `&cursor=${encodeURIComponent(cursor)}` : '';
        return this.doJSON('get', `${this.url}/points/me?team_id=${encodeURIComponent(teamID)}${after}`);
    }

    // getPersonPoints answers one person's points for a team admin, a page of entries at a time
    // (specs/019-audit-adjustment/contracts/api.md).
    getPersonPoints(teamID: string, userID: string, cursor = ''): Promise<PersonPoints> {
        const after = cursor ? `&cursor=${encodeURIComponent(cursor)}` : '';
        return this.doJSON('get', `${this.url}/points/people/${encodeURIComponent(userID)}?team_id=${encodeURIComponent(teamID)}${after}`);
    }

    // adjustPoints adds or removes points with a reason; the same request key is applied once.
    adjustPoints(teamID: string, request: AdjustmentRequest): Promise<AdjustmentResult> {
        return this.doJSON('post', `${this.url}/points/adjustments?team_id=${encodeURIComponent(teamID)}`, request);
    }

    // getAuditLines reads the team's audit log, newest first, narrowed by the filters that are set.
    getAuditLines(teamID: string, filter: AuditFilter = {}, cursor = ''): Promise<AuditPage> {
        let query = `team_id=${encodeURIComponent(teamID)}`;
        if (filter.category) {
            query += `&category=${encodeURIComponent(filter.category)}`;
        }
        if (filter.userID) {
            query += `&user_id=${encodeURIComponent(filter.userID)}`;
        }
        if (cursor) {
            query += `&cursor=${encodeURIComponent(cursor)}`;
        }
        return this.doJSON('get', `${this.url}/audit?${query}`);
    }

    // getAnalyticsSummary reads the team's analytics for a range, for the whole team or one unit
    // and the units below it (specs/026-admin-analytics/contracts/api.md).
    getAnalyticsSummary(teamID: string, range: AnalyticsRange, unitID = ''): Promise<AnalyticsSummary> {
        const dates = 'days' in range ? `&days=${range.days}` : `&from=${encodeURIComponent(range.from)}&to=${encodeURIComponent(range.to)}`;
        const unit = unitID ? `&org_unit_id=${encodeURIComponent(unitID)}` : '';
        return this.doJSON('get', `${this.url}/analytics/summary?team_id=${encodeURIComponent(teamID)}${dates}${unit}`);
    }

    // getAnalyticsFile reads the same numbers as a CSV file. The body stays bytes: reading it as
    // text would drop the byte order mark Excel needs (specs/027-leader-analytics/contracts/api.md).
    async getAnalyticsFile(teamID: string, range: AnalyticsRange, unitID = ''): Promise<{blob: Blob; filename: string}> {
        const dates = 'days' in range ? `&days=${range.days}` : `&from=${encodeURIComponent(range.from)}&to=${encodeURIComponent(range.to)}`;
        const unit = unitID ? `&org_unit_id=${encodeURIComponent(unitID)}` : '';
        const response = await this.request('get', `${this.url}/analytics/export.csv?team_id=${encodeURIComponent(teamID)}${dates}${unit}`, {});
        return {
            blob: await response.blob(),
            filename: filenameFrom(response.headers.get('Content-Disposition'), 'recognition-analytics.csv'),
        };
    }

    // getMutualPairs lists the people who often sent each other points, a page at a time
    // (specs/021-abuse-review/contracts/api.md).
    getMutualPairs(teamID: string, cursor = ''): Promise<MutualPairsPage> {
        const after = cursor ? `&cursor=${encodeURIComponent(cursor)}` : '';
        return this.doJSON('get', `${this.url}/points/reviews?team_id=${encodeURIComponent(teamID)}${after}`);
    }

    // getMutualRecognitions reads the recognitions counted for a pair, up to its last_at.
    getMutualRecognitions(teamID: string, pair: Pick<MutualPair, 'user_a' | 'user_b' | 'last_at'>, cursor = ''): Promise<MutualRecognitionsPage> {
        const after = cursor ? `&cursor=${encodeURIComponent(cursor)}` : '';
        return this.doJSON('get', `${this.url}/points/reviews/recognitions?team_id=${encodeURIComponent(teamID)}&user_a=${encodeURIComponent(pair.user_a)}&user_b=${encodeURIComponent(pair.user_b)}&through_at=${pair.last_at}${after}`);
    }

    // reviewMutualPair marks a pair as reviewed up to what the admin saw.
    reviewMutualPair(teamID: string, request: MutualReviewRequest): Promise<void> {
        return this.doJSON('post', `${this.url}/points/reviews?team_id=${encodeURIComponent(teamID)}`, request);
    }

    // getDeparted lists the people who left with points, a page at a time
    // (specs/022-departed-points/contracts/api.md).
    getDeparted(teamID: string, cursor = ''): Promise<DepartedPage> {
        const after = cursor ? `&cursor=${encodeURIComponent(cursor)}` : '';
        return this.doJSON('get', `${this.url}/points/departed?team_id=${encodeURIComponent(teamID)}${after}`);
    }

    // getDepartedPoints is getPersonPoints for someone who left.
    getDepartedPoints(teamID: string, userID: string, cursor = ''): Promise<PersonPoints> {
        const after = cursor ? `&cursor=${encodeURIComponent(cursor)}` : '';
        return this.doJSON('get', `${this.url}/points/departed/${encodeURIComponent(userID)}?team_id=${encodeURIComponent(teamID)}${after}`);
    }

    // settleDeparted closes all the points of someone who left.
    settleDeparted(teamID: string, userID: string, request: DepartedSettlementRequest): Promise<void> {
        return this.doJSON('post', `${this.url}/points/departed/${encodeURIComponent(userID)}?team_id=${encodeURIComponent(teamID)}`, request);
    }

    // getSettlement reads what the team owes now and what it paid in a month (YYYY-MM, this month
    // when empty) (specs/020-krw-settlement/contracts/api.md).
    getSettlement(teamID: string, month = ''): Promise<Settlement> {
        const of = month ? `&month=${encodeURIComponent(month)}` : '';
        return this.doJSON('get', `${this.url}/settlement?team_id=${encodeURIComponent(teamID)}${of}`);
    }

    // getSettlementFile reads every payout of a month as a CSV file. The body stays bytes: reading
    // it as text would drop the byte order mark Excel needs.
    async getSettlementFile(teamID: string, month: string): Promise<{blob: Blob; filename: string}> {
        const response = await this.request('get', `${this.url}/settlement/payouts.csv?team_id=${encodeURIComponent(teamID)}&month=${encodeURIComponent(month)}`, {});
        return {
            blob: await response.blob(),
            filename: filenameFrom(response.headers.get('Content-Disposition'), `rewards-payouts-${month}.csv`),
        };
    }

    // getSettlementPayouts reads the next page of a month's payouts.
    getSettlementPayouts(teamID: string, month: string, cursor: string): Promise<PayoutPage> {
        return this.doJSON('get', `${this.url}/settlement/payouts?team_id=${encodeURIComponent(teamID)}&month=${encodeURIComponent(month)}&cursor=${encodeURIComponent(cursor)}`);
    }

    // getMyCelebrations answers the current user's own dates in the team.
    getMyCelebrations(teamID: string): Promise<CelebrationDates> {
        return this.doJSON('get', `${this.url}/celebrations/me?team_id=${encodeURIComponent(teamID)}`);
    }

    // cheerCelebration replies to a celebration card as the current user.
    cheerCelebration(postID: string, message: string): Promise<{post_id: string}> {
        return this.doJSON('post', `${this.url}/celebrations/cheer`, {post_id: postID, message});
    }

    getCompanyValues(teamID: string, includeInactive: boolean): Promise<CompanyValueList> {
        return this.doJSON('get', `${this.url}/values?team_id=${encodeURIComponent(teamID)}&include_inactive=${includeInactive}`);
    }

    // The starter badge set (specs/031-onboarding/contracts/api.md).
    getStarterBadges(teamID: string): Promise<StarterBadges> {
        return this.doJSON('get', `${this.url}/badges/starter?team_id=${encodeURIComponent(teamID)}`);
    }

    addStarterBadges(teamID: string): Promise<StarterBadges> {
        return this.doJSON('post', `${this.url}/badges/starter?team_id=${encodeURIComponent(teamID)}`);
    }

    addCompanyValue(value: NewCompanyValue): Promise<CompanyValue> {
        return this.doJSON('post', `${this.url}/values`, value);
    }

    updateCompanyValue(valueID: string, patch: CompanyValuePatch): Promise<CompanyValue> {
        return this.doJSON('PATCH', `${this.url}/values/${encodeURIComponent(valueID)}`, patch);
    }

    reorderCompanyValues(teamID: string, ids: string[]): Promise<CompanyValueList> {
        return this.doJSON('put', `${this.url}/values/order?team_id=${encodeURIComponent(teamID)}`, {ids});
    }

    getRecognition(id: string): Promise<RecognitionCardState> {
        return this.doJSON('get', this.recognitionURL(id));
    }

    cosignRecognition(id: string): Promise<RecognitionCardState> {
        return this.doJSON('post', `${this.recognitionURL(id)}/cosign`);
    }

    uncosignRecognition(id: string): Promise<RecognitionCardState> {
        return this.doJSON('delete', `${this.recognitionURL(id)}/cosign`);
    }

    async cancelRecognition(id: string): Promise<void> {
        await this.doJSON<void>('delete', this.recognitionURL(id));
    }

    listRecognitions(teamID: string, tab: RecognitionPanelTab, cursor?: string): Promise<RecognitionPage> {
        let url = `${this.url}/recognitions?team_id=${encodeURIComponent(teamID)}&tab=${encodeURIComponent(tab)}`;
        if (cursor) {
            url += `&cursor=${encodeURIComponent(cursor)}`;
        }
        return this.doJSON('get', url);
    }

    getOrgMe(teamID: string): Promise<OrgMe> {
        return this.doJSON('get', `${this.url}/org/me?team_id=${encodeURIComponent(teamID)}`);
    }

    getRewards(teamID: string, includeInactive: boolean): Promise<RewardList> {
        const hidden = includeInactive ? '&include_inactive=1' : '';
        return this.doJSON('get', `${this.url}/rewards?team_id=${encodeURIComponent(teamID)}${hidden}`);
    }

    createReward(teamID: string, reward: RewardInput): Promise<Reward> {
        return this.doJSON('post', `${this.url}/rewards?team_id=${encodeURIComponent(teamID)}`, reward);
    }

    // updateReward changes the fields in patch; null clears stock, the limit or the emoji.
    updateReward(teamID: string, rewardID: string, patch: RewardPatch): Promise<Reward> {
        return this.doJSON('PATCH', this.rewardURL(teamID, rewardID), patch);
    }

    // uploadRewardImage sends the file as the multipart field "image". The browser sets the
    // multipart content type; the host adds its CSRF header through Client4.
    uploadRewardImage(teamID: string, rewardID: string, file: Blob): Promise<{image_url: string}> {
        const form = new FormData();
        form.append('image', file);
        return this.send('put', this.rewardURL(teamID, rewardID, '/image'), {}, form);
    }

    deleteRewardImage(teamID: string, rewardID: string): Promise<{image_url: null}> {
        return this.doJSON('delete', this.rewardURL(teamID, rewardID, '/image'));
    }

    // requestRedemption asks for an item at the price the viewer saw (contracts/api.md, 교환 신청).
    requestRedemption(teamID: string, request: RedemptionRequest): Promise<RedemptionResult> {
        return this.doJSON('post', `${this.url}/redemptions?team_id=${encodeURIComponent(teamID)}`, request);
    }

    // getMyRedemptions reads the viewer's own requests, newest first, a page at a time.
    getMyRedemptions(teamID: string, cursor = ''): Promise<RedemptionList> {
        const after = cursor ? `&cursor=${encodeURIComponent(cursor)}` : '';
        return this.doJSON('get', `${this.url}/redemptions?team_id=${encodeURIComponent(teamID)}&mine=1${after}`);
    }

    // getTeamRedemptions reads a group of the team's requests for a handler, a page at a time.
    getTeamRedemptions(teamID: string, view: RedemptionView, cursor = ''): Promise<HandlerRedemptionList> {
        const after = cursor ? `&cursor=${encodeURIComponent(cursor)}` : '';
        return this.doJSON('get', `${this.url}/redemptions?team_id=${encodeURIComponent(teamID)}&status=${view}${after}`);
    }

    // handleRedemption approves, rejects or fulfills a request; a rejection needs a reason.
    async handleRedemption(teamID: string, id: string, action: RedemptionAction, body: {note?: string; reason?: string}): Promise<Redemption> {
        const url = `${this.url}/redemptions/${encodeURIComponent(id)}/${action}?team_id=${encodeURIComponent(teamID)}`;
        const result: {redemption: Redemption} = await this.doJSON('post', url, body);
        return result.redemption;
    }

    // cancelRedemption takes back the viewer's own waiting request.
    async cancelRedemption(teamID: string, id: string): Promise<Redemption> {
        const url = `${this.url}/redemptions/${encodeURIComponent(id)}/cancel?team_id=${encodeURIComponent(teamID)}`;
        const result: {redemption: Redemption} = await this.doJSON('post', url, {});
        return result.redemption;
    }

    // Award programs for team admins (specs/023-award-programs/contracts/api.md).
    getAwardPrograms(teamID: string): Promise<AwardProgramList> {
        return this.doJSON('get', `${this.url}/award_programs?team_id=${encodeURIComponent(teamID)}`);
    }

    createAwardProgram(teamID: string, program: AwardProgramInput): Promise<AwardProgram> {
        return this.doJSON('post', `${this.url}/award_programs?team_id=${encodeURIComponent(teamID)}`, program);
    }

    updateAwardProgram(teamID: string, id: string, program: AwardProgramInput): Promise<AwardProgram> {
        return this.doJSON('put', `${this.url}/award_programs/${encodeURIComponent(id)}?team_id=${encodeURIComponent(teamID)}`, program);
    }

    endAwardProgram(teamID: string, id: string): Promise<void> {
        return this.doJSON('post', `${this.url}/award_programs/${encodeURIComponent(id)}/end?team_id=${encodeURIComponent(teamID)}`);
    }

    getAwards(teamID: string): Promise<AwardList> {
        return this.doJSON('get', `${this.url}/awards?team_id=${encodeURIComponent(teamID)}`);
    }

    getAwardCycle(id: string): Promise<AwardCycle> {
        return this.doJSON('get', this.awardCycleURL(id));
    }

    // nominate sets the viewer's one nomination in the cycle, replacing an earlier one.
    nominate(cycleID: string, nomineeID: string, reason: string): Promise<AwardCycle> {
        return this.doJSON('put', this.awardCycleURL(cycleID, '/nomination'), {nominee_id: nomineeID, reason});
    }

    withdrawNomination(cycleID: string): Promise<AwardCycle> {
        return this.doJSON('delete', this.awardCycleURL(cycleID, '/nomination'));
    }

    getAwardNominations(cycleID: string): Promise<AwardNominations> {
        return this.doJSON('get', this.awardCycleURL(cycleID, '/nominations'));
    }

    // decideAward ends the cycle; no winners means it ends without one.
    decideAward(cycleID: string, winnerIDs: string[]): Promise<AwardDecision> {
        return this.doJSON('post', this.awardCycleURL(cycleID, '/decision'), {winner_ids: winnerIDs});
    }

    // getAwardCandidates lists whom the viewer may vote for, while the vote is open.
    getAwardCandidates(cycleID: string): Promise<AwardCandidates> {
        return this.doJSON('get', this.awardCycleURL(cycleID, '/candidates'));
    }

    // vote sets the viewer's one vote in the cycle, replacing an earlier one.
    vote(cycleID: string, nomineeID: string): Promise<AwardCycle> {
        return this.doJSON('put', this.awardCycleURL(cycleID, '/vote'), {nominee_id: nomineeID});
    }

    withdrawVote(cycleID: string): Promise<AwardCycle> {
        return this.doJSON('delete', this.awardCycleURL(cycleID, '/vote'));
    }

    // Peer feedback (specs/025-peer-feedback/contracts/api.md).
    getFeedback(teamID: string): Promise<FeedbackTab> {
        return this.doJSON('get', `${this.url}/feedback?team_id=${encodeURIComponent(teamID)}`);
    }

    requestFeedback(teamID: string, request: FeedbackRequestInput): Promise<FeedbackMyRequest> {
        return this.doJSON('post', `${this.url}/feedback/requests?team_id=${encodeURIComponent(teamID)}`, request);
    }

    getFeedbackRequest(teamID: string, id: string): Promise<FeedbackRequestView> {
        return this.doJSON('get', this.feedbackURL(teamID, `/requests/${encodeURIComponent(id)}`));
    }

    answerFeedback(teamID: string, id: string, answer: FeedbackAnswerInput): Promise<FeedbackItem> {
        return this.doJSON('post', this.feedbackURL(teamID, `/requests/${encodeURIComponent(id)}/answer`), answer);
    }

    giveFeedback(teamID: string, feedback: FeedbackGiveInput): Promise<FeedbackItem> {
        return this.doJSON('post', this.feedbackURL(teamID, ''), feedback);
    }

    getOneFeedback(teamID: string, id: string): Promise<FeedbackItem> {
        return this.doJSON('get', this.feedbackURL(teamID, `/${encodeURIComponent(id)}`));
    }

    // askToPublishFeedback asks the giver to make the strengths a public recognition.
    askToPublishFeedback(teamID: string, id: string): Promise<FeedbackItem> {
        return this.doJSON('post', this.feedbackURL(teamID, `/${encodeURIComponent(id)}/publish_request`), {});
    }

    decideFeedbackPublish(teamID: string, id: string, agree: boolean): Promise<FeedbackItem> {
        return this.doJSON('post', this.feedbackURL(teamID, `/${encodeURIComponent(id)}/publish`), {agree});
    }

    private feedbackURL(teamID: string, path: string) {
        return `${this.url}/feedback${path}?team_id=${encodeURIComponent(teamID)}`;
    }

    private awardCycleURL(id: string, suffix = '') {
        return `${this.url}/awards/cycles/${encodeURIComponent(id)}${suffix}`;
    }

    private rewardURL(teamID: string, rewardID: string, suffix = '') {
        return `${this.url}/rewards/${encodeURIComponent(rewardID)}${suffix}?team_id=${encodeURIComponent(teamID)}`;
    }

    private recognitionURL(id: string) {
        return `${this.url}/recognitions/${encodeURIComponent(id)}`;
    }

    private doJSON = async <T>(method: string, url: string, body?: unknown): Promise<T> => {
        if (body === undefined) {
            return this.send(method, url, {});
        }
        return this.send(method, url, {'Content-Type': 'application/json'}, JSON.stringify(body));
    };

    private send = async <T>(method: string, url: string, headers: {[x: string]: string}, body?: string | FormData): Promise<T> => {
        const response = await this.request(method, url, headers, body);
        return response.status === 204 ? undefined as T : response.json() as Promise<T>;
    };

    // request returns a good answer and throws RecognitionApiError for any other.
    private request = async (method: string, url: string, headers: {[x: string]: string}, body?: string | FormData): Promise<Response> => {
        headers['X-Timezone-Offset'] = String(new Date().getTimezoneOffset());
        const options: {method: string; headers: {[x: string]: string}; body?: string | FormData} = {method, headers};
        if (body !== undefined) {
            options.body = body;
        }

        const response = await fetch(url, Client4.getOptions(options));
        if (response.ok) {
            return response;
        }

        let errorBody: RecognitionErrorBody;
        try {
            errorBody = await response.json();
        } catch {
            errorBody = {id: 'rr.internal', message: '', status_code: response.status};
        }
        if (!errorBody || typeof errorBody.id !== 'string') {
            errorBody = {id: 'rr.internal', message: '', status_code: response.status};
        }
        throw new RecognitionApiError(errorBody);
    };

    private doPost = async (url: string, body: unknown, headers: {[x: string]: string} = {}) => {
        headers['X-Timezone-Offset'] = String(new Date().getTimezoneOffset());

        const options = {
            method: 'post',
            headers: {
                'Content-Type': 'application/json',
                ...headers,
            },
            body: JSON.stringify(body),
        };

        const response = await fetch(url, Client4.getOptions(options));

        if (response.ok) {
            return response.json();
        }

        const text = await response.text();

        throw new ClientError(Client4.url, {
            message: text || '',
            status_code: response.status,
            url,
        });
    };

    private doGet = async (url: string, headers: {[x: string]: string} = {}) => {
        headers['X-Timezone-Offset'] = String(new Date().getTimezoneOffset());

        const options = {
            method: 'get',
            headers,
        };

        const response = await fetch(url, Client4.getOptions(options));

        if (response.ok) {
            return response.json();
        }

        const text = await response.text();

        throw new ClientError(Client4.url, {
            message: text || '',
            status_code: response.status,
            url,
        });
    };
}
