// Shapes of the recognition settings and values API.
// See specs/007-recognition-foundation/contracts/api.md.

export type ChannelInvalidReason = '' | 'not_found' | 'other_team' | 'not_public' | 'archived';

export type RecognitionChannel = {
    id: string;
    display_name: string;
    name: string;
    valid: boolean;
    invalid_reason: ChannelInvalidReason;
};

export type TeamRecognitionSettings = {
    team_id: string;
    recognition_channel: RecognitionChannel | null;
    timezone: string;
    updated_by: string;
    updated_at: number;
    can_manage: boolean;

    // leader_duty_ids and org are the leader roles (specs/012-org-adapter/contracts/api.md).
    leader_duty_ids: string[];
    org: OrgDuties;

    // thanks_time and weekly_summary are the weekly settings (specs/014-weekly-thanks/contracts/api.md).
    // An older server leaves them out.
    thanks_time?: ThanksTimeSetting;
    weekly_summary?: WeeklySummarySetting;

    // leader_nudge is the leader nudge setting (specs/015-leader-nudge/contracts/api.md).
    // An older server leaves it out.
    leader_nudge?: LeaderNudgeSetting;

    // celebrations is whether the team posts celebration cards and which work anniversaries it
    // marks (specs/016-celebrations/contracts/api.md §1). An older server leaves it out.
    celebrations?: CelebrationsSetting;

    // celebration_managers and can_manage_celebrations are the HR managers; an older server sends
    // neither (specs/016-celebrations/contracts/api.md §1).
    celebration_managers?: CelebrationManager[];
    can_manage_celebrations?: boolean;

    // can_manage_rewards says the viewer may manage the team's rewards (specs/018-reward-redemption/contracts/api.md).
    can_manage_rewards?: boolean;

    // reward_managers are the named reward managers; only a team admin gets them, and an older
    // server leaves them out (specs/018-reward-redemption/contracts/api.md).
    reward_managers?: RewardManager[];

    // can_view_settlement says the viewer may read the settlement; an older server leaves it out
    // (specs/020-krw-settlement/contracts/api.md).
    can_view_settlement?: boolean;

    // can_view_analytics says the viewer sees the analytics tab: team admins and leaders. An
    // older server leaves it out (specs/027-leader-analytics/contracts/api.md).
    can_view_analytics?: boolean;

    // settlement_managers are the named settlement managers; only a team admin gets them, and an
    // older server leaves them out.
    settlement_managers?: RewardManager[];

    // points is the team's point setting (specs/017-points-foundation/contracts/api.md §1). An
    // older server leaves it out.
    points?: PointSettings;
};

// PointSettings is a team's point setting: krw_value is null when the team set no won value.
export type PointSettings = {
    enabled: boolean;
    monthly_allowance: number;
    per_recipient_max: number;
    krw_value: number | null;
    show_on_card: boolean;
};

// ThanksTimeSetting is the weekly thanks time: weekday 0 (Sunday) to 6, minutes of the day 0-1439.
export type ThanksTimeSetting = {
    enabled: boolean;
    weekday: number;
    start_minute: number;
    end_minute: number;
};

export type WeeklySummarySetting = {
    enabled: boolean;
};

export type LeaderNudgeSetting = {
    enabled: boolean;
};

// AnniversaryYears is which work anniversaries are celebrated: 'default' is 1, 3, 5 and 10 years,
// then every 5; 'every' is every year.
export type AnniversaryYears = 'default' | 'every';

export type CelebrationsSetting = {
    enabled: boolean;
    anniversary_years: AnniversaryYears;
};

export type WeeklySettings = {
    thanks_time: ThanksTimeSetting;
    weekly_summary: WeeklySummarySetting;
};

export type OrgDuty = {id: string; name: string};

export type OrgDuties = {
    available: boolean;
    duties: OrgDuty[];
};

export type SaveTeamRecognitionSettings = {
    recognition_channel_id: string | null;
    timezone: string;

    // leader_duty_ids replaces the leader roles; left out, the saved ones stay.
    leader_duty_ids?: string[];

    // thanks_time and weekly_summary replace the weekly settings; left out, the saved ones stay.
    thanks_time?: ThanksTimeSetting;
    weekly_summary?: WeeklySummarySetting;

    // leader_nudge replaces the leader nudge setting; left out, the saved one stays.
    leader_nudge?: LeaderNudgeSetting;

    // celebrations replaces the celebration card setting; left out, the saved one stays.
    celebrations?: CelebrationsSetting;

    // celebration_manager_ids replaces the HR managers; left out, the saved ones stay.
    celebration_manager_ids?: string[];

    // points replaces the point setting; left out, the saved one stays.
    points?: PointSettings;

    // reward_managers replaces the reward managers; left out, the saved ones stay.
    reward_managers?: string[];

    // settlement_managers replaces the settlement managers; left out, the saved ones stay.
    settlement_managers?: string[];
};

export type CompanyValue = {
    id: string;
    team_id: string;
    name: string;
    description: string;
    emoji: string;
    sort_order: number;
    active: boolean;
    created_by: string;
    created_at: number;
    updated_by: string;
    updated_at: number;
};

export type CompanyValueList = {
    values: CompanyValue[];
    active_count: number;
    total_count: number;
    active_limit: number;
    total_limit: number;
};

export type NewCompanyValue = {
    team_id: string;
    name: string;
    description: string;
    emoji: string;
};

export type CompanyValuePatch = Partial<Pick<CompanyValue, 'name' | 'description' | 'emoji' | 'active'>>;

// RewardLimitPeriod is the period a per person limit counts over (specs/018-reward-redemption/data-model.md).
export type RewardLimitPeriod = 'month' | 'quarter' | 'year';

// Reward is a reward item (specs/018-reward-redemption/contracts/api.md, catalog). Null stock is
// unlimited, null limit is none and null image_url is no image.
export type Reward = {
    id: string;
    name: string;
    description: string;
    emoji: string | null;
    image_url: string | null;
    price: number;
    stock: number | null;
    limit_count: number | null;
    limit_period: RewardLimitPeriod | null;
    fulfill_note: string;
    active: boolean;

    // my_period_count is how many times the viewer asked this period, when there is a limit.
    my_period_count?: number;
};

export type RewardList = {
    krw_value: number | null;
    items: Reward[];
};

export type RewardInput = Omit<Reward, 'id' | 'image_url' | 'my_period_count'>;

export type RewardPatch = Partial<RewardInput>;

export type RedemptionStatus = 'requested' | 'approved' | 'fulfilled' | 'rejected' | 'cancelled';

// Redemption is a request for an item as its requester sees it (contracts/api.md, 교환 신청).
// reward_name and price are what they were when it was asked for.
export type Redemption = {
    id: string;
    reward_id: string;
    reward_name: string;
    price: number;
    status: RedemptionStatus;
    requested_at: number;
    decided_by: string | null;
    decided_at: number | null;
    decision_note: string | null;
    fulfilled_by: string | null;
    fulfilled_at: number | null;
    fulfill_memo: string | null;
    cancelled_at: number | null;
    mine: boolean;
};

// RedemptionRequest asks for an item; request_key is the same on a retry.
export type RedemptionRequest = {
    reward_id: string;
    expected_price: number;
    request_key: string;
};

// RedemptionResult is the request made, or found by its key, and what the viewer can spend now.
export type RedemptionResult = {
    redemption: Redemption;
    redeemable: number;
};

export type RedemptionList = {
    items: Redemption[];
    next_cursor: string;
};

// RedemptionView is a group of the requests tab: waiting, approved, or closed.
export type RedemptionView = 'open' | 'approved' | 'closed';

// RedemptionAction is what a handler does to a request.
export type RedemptionAction = 'approve' | 'reject' | 'fulfill';

// HandlerRedemption is a request as a handler sees it: who asked, from which department, and how
// often they got the same item (contracts/api.md, 처리).
export type HandlerRedemption = Redemption & {
    user: {id: string; username: string; display_name: string; org_unit_name: string | null};
    fulfilled_count: number;
};

export type HandlerRedemptionList = {
    items: HandlerRedemption[];
    next_cursor: string;
};

export type RecognitionErrorID =
    | 'rr.request.invalid'
    | 'rr.settings.channel_invalid'
    | 'rr.settings.timezone_invalid'
    | 'rr.values.name_length'
    | 'rr.values.description_length'
    | 'rr.values.emoji_format'
    | 'rr.forbidden'
    | 'rr.values.not_found'
    | 'rr.values.name_taken'
    | 'rr.values.active_limit'
    | 'rr.values.total_limit'
    | 'rr.values.order_mismatch'
    | 'rr.recognitions.not_found'
    | 'rr.recognitions.cosign_not_allowed'
    | 'rr.recognitions.not_sender'
    | 'rr.recognitions.edit_window_closed'
    | 'rr.redemptions.points_disabled'
    | 'rr.redemptions.sold_out'
    | 'rr.redemptions.limit_reached'
    | 'rr.redemptions.not_enough_points'
    | 'rr.redemptions.price_changed'
    | 'rr.redemptions.no_handler'
    | 'rr.redemptions.not_found'
    | 'rr.redemptions.already_decided'
    | 'rr.redemptions.own_request'
    | 'rr.redemptions.reason_required'
    | 'rr.redemptions.note_length'
    | 'rr.internal';

export type RecognitionErrorBody = {
    id: RecognitionErrorID | string;
    message: string;
    status_code: number;
    field?: string;

    // existing_value is the value with the name taken, or for a redemption the points the viewer
    // can spend or the item's price now.
    existing_value?: Pick<CompanyValue, 'id' | 'name' | 'active'> | number;
};

// RecognitionCardUser is a person on a recognition card (specs/009-recognition-cards/contracts/api.md).
export type RecognitionCardUser = {
    id: string;
    username: string;
    display_name: string;
};

export type RecognitionCardValue = {
    id: string;
    name: string;
    emoji: string;
};

export type RecognitionCardBadge = {
    id: string;
    name: string;
    image: string;
    image_type: string;
};

// RecognitionCardRecipient is a recipient with the points the card shows: a number only when the
// team shows points on cards and the recognition gave points (specs/017-points-foundation).
export type RecognitionCardRecipient = RecognitionCardUser & {
    points?: number | null;
};

// RecognitionCardState is a recognition as the viewer's card shows it.
export type RecognitionCardState = {
    id: string;
    visibility: 'public' | 'private';
    team_id: string;
    channel_id: string;
    post_id: string;
    sender: RecognitionCardUser;
    recipients: RecognitionCardRecipient[];
    message: string;
    values: RecognitionCardValue[];
    badge: RecognitionCardBadge | null;
    source_post_link: string;
    created_at: number;
    cosign_count: number;
    viewer: {
        cosigned: boolean;
        can_cosign: boolean;
        editable_until: number;
    };

    // award is there when the recognition is the card of an award (specs/023-award-programs).
    // bonus_points is what was paid with it, 0 for none or when points or their display are off
    // (specs/024-award-voting); an older server leaves it out.
    award?: {name: string; bonus_points?: number};
};

// RecognitionPanelTab is a list tab of the recognition panel; the badges tab has no list.
export type RecognitionPanelTab = 'all' | 'department' | 'received' | 'sent';

// OrgMe is the viewer's org lookup (specs/012-org-adapter/contracts/api.md "GET /org/me").
export type OrgMe = {
    available: boolean;
    unit: {id: string; name: string; type: string} | null;
};

// RecognitionPanelItem is one recognition in the panel: its card state, its channel (null for a
// thank-you message) and the post it lives in for the viewer ('' when there is none).
export type RecognitionPanelItem = RecognitionCardState & {
    channel: {id: string; name: string; display_name: string} | null;
    post_link: string;
};

// RecognitionPage is one page of a panel tab; next_cursor is '' at the end.
export type RecognitionPage = {
    items: RecognitionPanelItem[];
    next_cursor: string;
};

// Points (specs/017-points-foundation/contracts/api.md §2).

// PointEntry is one change of the reader's balance; permalink is null when the recognition is
// gone or the reader cannot see it.
export type PointEntry = {
    id: string;
    kind: 'recognition' | 'recognition_cancel' | 'redemption' | 'redemption_refund' | 'adjustment' | 'departed_settlement' | 'award_bonus';
    delta: number;

    // actor_id is the sender of a recognition line or the admin who made an adjustment. On a
    // departed_settlement line it is null for the person and the admin who settled for an admin.
    actor_id: string | null;
    recognition_id: string | null;
    permalink: string | null;

    // reward_name names the item of an exchange or refund line (018 research R12).
    reward_name?: string;

    // reason is why an adjustment was made (019 research R7).
    reason?: string;

    // award_name names the cycle of an award_bonus line (024 research R10).
    award_name?: string;
    created_at: number;
};

// MyPoints is the reader's points in a team. With points off there is only how many of the
// reader's requests are still open (018 research R12), and, for someone who still has points or
// ledger lines, the balance and the lines (020 research R12).
export type MyPoints = {
    enabled: false;
    open_redemptions: number;
    balance?: number;
    entries?: PointEntry[];
    next_cursor?: string;
} | {
    enabled: true;
    balance: number;
    allowance: number;
    used: number;
    remaining: number;
    per_recipient_max: number;
    redeemable: number;
    pending_recent: number;
    open_redemptions: number;
    entries: PointEntry[];
    next_cursor: string;
};

// Points admin and audit log (specs/019-audit-adjustment/contracts/api.md).

// AdminPointEntry is a ledger line as a team admin sees it. A private line (a thank-you message)
// has no actor, recognition or link (FR-004).
export type AdminPointEntry = PointEntry & {private: boolean};

export type PersonPoints = {
    user_id: string;
    balance: number;
    redeemable: number;
    pending_recent: number;
    entries: AdminPointEntry[];
    next_cursor: string;
};

export type AdjustmentRequest = {
    user_id: string;

    // delta is positive to add points and negative to remove them.
    delta: number;
    reason: string;

    // request_key is made when the dialog opens, so a retry is applied once.
    request_key: string;
};

export type AdjustmentResult = {
    user_id: string;
    balance: number;
    redeemable: number;
    entry: AdminPointEntry;
};

export type AuditCategory = 'adjustment' | 'settings' | 'reward' | 'redemption' | 'recognition' | 'review' | 'departure' | 'award';

export type AuditAction =
    | 'points_adjusted'
    | 'points_settings_changed' | 'reward_manager_added' | 'reward_manager_removed'
    | 'settlement_manager_added' | 'settlement_manager_removed'
    | 'reward_created' | 'reward_updated' | 'reward_hidden' | 'reward_shown' | 'reward_image_set' | 'reward_image_removed'
    | 'redemption_requested' | 'redemption_approved' | 'redemption_rejected' | 'redemption_fulfilled' | 'redemption_cancelled'
    | 'recognition_hidden'
    | 'mutual_reviewed'
    | 'departed_settled'
    | 'award_bonus_paid';

// AuditChange is an old and a new value of one field.
export type AuditChange<T = unknown> = {from: T; to: T};

// AuditLine is one line of the audit log. actor_id is null when the system did it or the person
// is unknown; subject_id is null when the line is about no one in particular. detail follows the
// table in data-model.md.
export type AuditLine = {
    id: string;
    actor_id: string | null;
    subject_id: string | null;
    category: AuditCategory;
    action: AuditAction;
    entity_type: string;
    entity_id: string;
    detail: Record<string, unknown>;
    created_at: number;
};

export type AuditFilter = {category?: AuditCategory; userID?: string};

export type AuditPage = {items: AuditLine[]; next_cursor: string};

// Review list (specs/021-abuse-review/contracts/api.md).

// MutualPair is two people who often sent each other points. ab is what user_a sent to user_b.
export type MutualPair = {
    user_a: string;
    user_b: string;
    count_ab: number;
    points_ab: number;
    count_ba: number;
    points_ba: number;

    // last_at is the last recognition counted; a review covers what was sent up to it.
    last_at: number;

    // can_review is false when the reader is one of the two.
    can_review: boolean;
};

export type MutualPairsPage = {items: MutualPair[]; next_cursor: string};

export type MutualRecognition = {
    id: string;
    sender_id: string;
    recipient_id: string;
    points: number;
    created_at: number;
    permalink: string | null;
};

export type MutualRecognitionsPage = {items: MutualRecognition[]; next_cursor: string};

export type MutualReviewRequest = {user_a: string; user_b: string; through_at: number; note: string};

// People who left with points (specs/022-departed-points/contracts/api.md).

// DepartedPerson is what someone who left still has. krw_amount is null when the team has no won
// value, left_at when no one knows when they left.
export type DepartedPerson = {
    user_id: string;
    balance: number;
    krw_amount: number | null;
    left_at: number | null;

    // open_requests are reward requests not yet over; their points are already out of the balance.
    open_requests: number;

    // can_settle is false on the reader's own line.
    can_settle: boolean;
};

export type DepartedOutcome = 'paid' | 'none';

// DepartedSettlementRequest settles a whole balance; points is the balance the admin saw.
export type DepartedSettlementRequest = {outcome: DepartedOutcome; points: number; note: string};

export type DepartedPage = {krw_value: number | null; items: DepartedPerson[]; next_cursor: string};

// Settlement (specs/020-krw-settlement/contracts/api.md).

// SettlementSum is points with their worth in won, null when there is no won value to use.
export type SettlementSum = {points: number; krw_amount: number | null};

export type SettlementCount = SettlementSum & {count: number};

// Payout is one delivery. fulfilled_date is a day (YYYY-MM-DD) in the team's time zone. Only a
// recorded payout has won figures: none means the team had no value then, unknown that the
// delivery is older than the record. A person whose account is gone has empty names.
export type Payout = {
    id: string;
    fulfilled_date: string;
    user: {id: string; username: string; display_name: string; org_unit_name: string | null};
    reward_name: string;
    price: number;
    krw_status: 'recorded' | 'none' | 'unknown';
    krw_value: number | null;
    krw_amount: number | null;

    // departed is set on points paid to someone who left; such a payout has no reward_name (022).
    departed?: boolean;
};

export type PayoutPage = {items: Payout[]; next_cursor: string};

// Settlement is what the team owes now and what it paid in month (YYYY-MM). krw_value is the
// won value of a point now; paid.krw_amount adds up only the recorded payouts.
export type Settlement = PayoutPage & {
    month: string;
    first_month: string | null;
    current_month: string;
    krw_value: number | null;
    outstanding: SettlementSum;

    // departed is the part of outstanding of people who left, only when there is some (022).
    departed?: SettlementSum;
    pending: {requested: SettlementCount; approved: SettlementCount};
    paid: SettlementCount & {unknown_count: number; none_count: number};
};

// Celebrations (specs/016-celebrations/contracts/api.md).

// RewardManager is a named reward or settlement manager as a team admin sees them.
export type RewardManager = {
    id: string;
    username: string;
    display_name: string;

    // active is false for someone who left the team or became a guest; they have no access.
    active: boolean;
};

export type CelebrationManager = {
    user_id: string;

    // active is false for someone who left the team or became a guest; they have no access.
    active: boolean;
};

export type Birthday = {
    month: number;
    day: number;
};

export type CelebrationDates = {
    birthday: Birthday | null;

    // hire_date is YYYY-MM-DD.
    hire_date: string | null;
};

export type CelebrationMember = CelebrationDates & {
    user_id: string;
    updated_by?: string;
    updated_at?: number;
};

export type CelebrationKind = 'birthday' | 'anniversary';

export type CelebrationUpcoming = {
    user_id: string;
    kind: CelebrationKind;
    years: number;

    // date is the day celebrated; post_date the day the card goes up (Friday for a weekend).
    date: string;
    post_date: string;
    skipped?: 'birthday_off' | 'anniversary_off';
};

export type CelebrationsTab = {
    members: CelebrationMember[];
    left: CelebrationMember[];
    upcoming: CelebrationUpcoming[];
    paused?: 'disabled' | 'no_channel';
};

export type CelebrationImportReason = 'user_not_found' | 'not_member' | 'bad_birthday' | 'bad_hire_date' | 'duplicate' | 'empty';

export type CelebrationImportResult = {
    added: number;
    changed: number;
    unchanged: number;
    errors: Array<{line: number; value: string; reason: CelebrationImportReason}>;
    applied: boolean;
};

// Award programs (specs/023-award-programs/contracts/api.md).
export type AwardCadence = 'monthly' | 'quarterly' | 'once';

// voting is between the end of nominations and the end of the vote (specs/024-award-voting).
export type AwardCycleStatus = 'nominating' | 'voting' | 'selecting' | 'decided' | 'no_award';

// AwardSelection is how winners are found: the committee alone, or the committee after a vote.
export type AwardSelection = 'committee' | 'vote';

export type AwardUnit = {
    id: string;

    // name is empty when the unit is gone.
    name: string;
};

export type AwardPerson = {
    id: string;
    username: string;
    display_name: string;
};

// AwardCycleSummary is a cycle as admins see it in their list of programs.
export type AwardCycleSummary = {
    id: string;

    // starts_on and ends_on are YYYY-MM-DD, as every award date.
    starts_on: string;
    ends_on: string;
    status: AwardCycleStatus;
    nominations: number;

    // vote_ends_on is the last day of the vote, null for committee selection.
    vote_ends_on?: string | null;

    // voters is how many voted, once the vote of a voting cycle ended; null otherwise.
    voters?: number | null;
};

export type AwardProgram = {
    id: string;
    name: string;
    description: string;
    cadence: AwardCadence;
    active: boolean;

    // next is the next cycle to open, null when there is none.
    next: {start_on: string; end_on: string} | null;

    // scope_unit is the unit the award is open to, null for the whole team.
    scope_unit: AwardUnit | null;

    // badge has an empty name when it was deleted.
    badge: RecognitionCardBadge;
    committee: RewardManager[];
    cycles: AwardCycleSummary[];

    // selection, vote_days and bonus_points came with specs/024-award-voting; an older server
    // leaves them out. vote_days is null for committee selection.
    selection?: AwardSelection;
    vote_days?: number | null;
    bonus_points?: number;
};

export type AwardProgramList = {
    today: string;
    channel_ready: boolean;
    programs: AwardProgram[];
    units: AwardUnit[];

    // badges are the ones the viewer may give.
    badges: RecognitionCardBadge[];

    // points_enabled says whether the team has points, so a bonus can be set.
    points_enabled?: boolean;
};

export type AwardProgramInput = {
    name: string;
    description: string;
    cadence: AwardCadence;

    // Both dates null leave the schedule as it is.
    start_on: string | null;
    end_on: string | null;
    scope_unit_id: string | null;
    badge_id: string;
    committee_ids: string[];

    // Left out, a new program takes the defaults and an edit keeps the saved values.
    selection?: AwardSelection;
    vote_days?: number;
    bonus_points?: number;
};

// AwardCycle is a cycle as a member sees it. Others' nominations are never in it.
export type AwardCycle = {
    id: string;
    name: string;
    description: string;
    starts_on: string;
    ends_on: string;
    status: AwardCycleStatus;
    scope_unit: AwardUnit | null;
    badge: RecognitionCardBadge;
    can_nominate: boolean;
    is_committee: boolean;
    my_nomination: {nominee: AwardPerson; reason: string} | null;

    // The values below came with specs/024-award-voting; an older server leaves them out.
    selection?: AwardSelection;

    // vote_ends_on is the last day of the vote, null for committee selection.
    vote_ends_on?: string | null;
    bonus_points?: number;
    can_vote?: boolean;
    my_vote?: AwardPerson | null;

    // voters is how many voted, for admins and the committee once the vote ended; else null.
    voters?: number | null;
};

// AwardCandidates are the people one may vote for: never the reasons, never the votes.
export type AwardCandidates = {
    candidates: AwardPerson[];
};

export type AwardResult = {
    id: string;
    name: string;
    decided_at: number;

    // winners is empty for a cycle that ended without one; permalink is empty without a card.
    winners: Array<{user: AwardPerson; permalink: string}>;
};

export type AwardList = {
    cycles: AwardCycle[];
    results: AwardResult[];

    // points_enabled is there when an open cycle has a bonus (specs/024-award-voting).
    points_enabled?: boolean;
};

export type AwardNominee = {
    user: AwardPerson;

    // can_win is false for the viewer and for someone who is no longer an active member.
    can_win: boolean;
    nominations: Array<{nominator: AwardPerson; reason: string}>;

    // votes is the nominee's count once the vote of a voting cycle ended; null otherwise.
    votes?: number | null;
};

export type AwardNominations = {
    cycle: AwardCycle;
    nominees: AwardNominee[];

    // points_enabled says, on a cycle with a bonus, whether deciding now pays it (024 FR-017).
    points_enabled?: boolean;
};

export type AwardDecision = {
    cycle: AwardCycle;

    // unposted counts the cards that are not up yet; the server tries them again.
    unposted: number;
};

// Peer feedback (specs/025-peer-feedback/contracts/api.md).
export type FeedbackPerson = {
    id: string;
    username: string;
    display_name: string;
    active: boolean;
};

export type FeedbackPublish = 'none' | 'asked' | 'declined' | 'published' | 'withdrawn';

export type FeedbackItem = {
    id: string;
    request_id: string | null;
    topic: string;
    giver: FeedbackPerson;
    receiver: FeedbackPerson;
    strengths: string;
    suggestions: string;
    publish: FeedbackPublish;

    // recognition_post_id is set only while published.
    recognition_post_id: string | null;
    created_at: number;
};

export type FeedbackAsk = {
    user: FeedbackPerson;
    answered: boolean;
};

// FeedbackToAnswer is a request the viewer was asked and has not answered.
export type FeedbackToAnswer = {
    id: string;
    requester: FeedbackPerson;
    topic: string;
    due_on: string;
    source_post_id: string | null;
};

// FeedbackMyRequest is a request of the viewer: who answered, never what.
export type FeedbackMyRequest = {
    id: string;
    topic: string;
    due_on: string;
    status: 'open' | 'closed';
    source_post_id: string | null;
    created_at: number;
    asks: FeedbackAsk[];
};

export type FeedbackTab = {
    today: string;
    due: {default: string; min: string; max: string};
    can_publish: boolean;
    to_answer: FeedbackToAnswer[];
    my_requests: FeedbackMyRequest[];
    received: FeedbackItem[];
    sent: FeedbackItem[];
};

// FeedbackRequestView is one request, for its requester and the people asked. asks is only for
// the requester.
export type FeedbackRequestView = {
    id: string;
    requester: FeedbackPerson;
    topic: string;
    due_on: string;
    status: 'open' | 'closed';
    source_post_id: string | null;
    open: boolean;
    is_requester: boolean;
    answered: boolean;
    asks?: FeedbackAsk[];
};

export type FeedbackRequestInput = {
    topic: string;
    user_ids: string[];
    due_on: string;
    source_post_id: string | null;
};

export type FeedbackAnswerInput = {
    strengths: string;
    suggestions: string;
};

export type FeedbackGiveInput = FeedbackAnswerInput & {
    receiver_id: string;
    topic: string;
};

// Admin analytics (specs/026-admin-analytics/contracts/api.md). The answer names no person.
export type AnalyticsRelations = {up: number; down: number; peer: number; unknown: number};
export type AnalyticsPairUnits = {same: number; cross: number; unknown: number};

export type AnalyticsCounts = {
    recognitions: number;
    participants: number;
    recipients: number;
    relations?: AnalyticsRelations;
    units?: AnalyticsPairUnits;
};

export type AnalyticsUnit = {id: string; name: string; parent_id: string};
export type AnalyticsFlowUnit = {kind: 'unit' | 'small' | 'gone'; name: string};
export type AnalyticsFlow = {from: AnalyticsFlowUnit; to: AnalyticsFlowUnit; count: number};

export type AnalyticsSummary = {
    range: {from: string; to: string; days: number; previous_from: string; previous_to: string};

    // viewer says whose view this is; a leader sees their own scope and cannot choose a unit (027).
    viewer?: 'admin' | 'leader';
    org_available: boolean;
    units: AnalyticsUnit[];
    unit: {id: string; name: string} | null;
    members: number;
    too_few: boolean;
    current?: AnalyticsCounts;
    previous?: AnalyticsCounts;
    values?: Array<{id: string; name: string; count: number}>;
    no_value?: number;
    flows?: AnalyticsFlow[];
    idle_units?: Array<{name: string; members: number}>;
    weeks?: Array<{start: string; count: number}>;
};

// AnalyticsRange is what a request asks for: the last days ending today, or two dates.
export type AnalyticsRange = {days: 7 | 30 | 90} | {from: string; to: string};

// StarterBadges is the starter badge set and which of its badges exist
// (specs/031-onboarding/contracts/api.md).
export type StarterBadges = {
    badges: Array<{key: string; emoji: string; name: string; description: string; exists: boolean}>;
    existing: number;
    created?: number;
};
