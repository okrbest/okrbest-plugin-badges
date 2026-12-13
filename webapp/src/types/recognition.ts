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
    | 'rr.internal';

export type RecognitionErrorBody = {
    id: RecognitionErrorID | string;
    message: string;
    status_code: number;
    field?: string;
    existing_value?: Pick<CompanyValue, 'id' | 'name' | 'active'>;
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

// RecognitionCardState is a recognition as the viewer's card shows it.
export type RecognitionCardState = {
    id: string;
    visibility: 'public' | 'private';
    team_id: string;
    channel_id: string;
    post_id: string;
    sender: RecognitionCardUser;
    recipients: RecognitionCardUser[];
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
