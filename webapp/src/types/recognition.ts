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
};

export type SaveTeamRecognitionSettings = {
    recognition_channel_id: string | null;
    timezone: string;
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
    | 'rr.internal';

export type RecognitionErrorBody = {
    id: RecognitionErrorID | string;
    message: string;
    status_code: number;
    field?: string;
    existing_value?: Pick<CompanyValue, 'id' | 'name' | 'active'>;
};
