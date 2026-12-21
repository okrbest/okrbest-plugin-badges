-- Award votes and bonus points (specs/024-award-voting/data-model.md). Programs saved before keep
-- the committee and no bonus.
ALTER TABLE rr_award_programs ADD COLUMN IF NOT EXISTS selection VARCHAR(16) NOT NULL DEFAULT 'committee'
    CONSTRAINT rr_award_programs_selection_check CHECK (selection IN ('committee', 'vote'));
ALTER TABLE rr_award_programs ADD COLUMN IF NOT EXISTS vote_days INTEGER NOT NULL DEFAULT 3
    CONSTRAINT rr_award_programs_vote_days_check CHECK (vote_days BETWEEN 1 AND 14);
ALTER TABLE rr_award_programs ADD COLUMN IF NOT EXISTS bonus_points INTEGER NOT NULL DEFAULT 0
    CONSTRAINT rr_award_programs_bonus_check CHECK (bonus_points BETWEEN 0 AND 10000);

-- A cycle copies the program's values when it opens. vote_until is when the vote ends.
ALTER TABLE rr_award_cycles ADD COLUMN IF NOT EXISTS selection VARCHAR(16) NOT NULL DEFAULT 'committee'
    CONSTRAINT rr_award_cycles_selection_check CHECK (selection IN ('committee', 'vote'));
ALTER TABLE rr_award_cycles ADD COLUMN IF NOT EXISTS bonus_points INTEGER NOT NULL DEFAULT 0
    CONSTRAINT rr_award_cycles_bonus_check CHECK (bonus_points BETWEEN 0 AND 10000);
ALTER TABLE rr_award_cycles ADD COLUMN IF NOT EXISTS vote_until BIGINT NULL;
ALTER TABLE rr_award_cycles ADD COLUMN IF NOT EXISTS vote_announced_at BIGINT NULL;
ALTER TABLE rr_award_cycles DROP CONSTRAINT IF EXISTS rr_award_cycles_vote_check;
ALTER TABLE rr_award_cycles ADD CONSTRAINT rr_award_cycles_vote_check
    CHECK ((selection = 'vote') = (vote_until IS NOT NULL) AND (vote_until IS NULL OR vote_until > nominate_until));

-- The points each winner was given.
ALTER TABLE rr_award_winners ADD COLUMN IF NOT EXISTS bonus_points INTEGER NOT NULL DEFAULT 0
    CONSTRAINT rr_award_winners_bonus_check CHECK (bonus_points BETWEEN 0 AND 10000);

-- One vote a person in a cycle. No foreign key: cycles are never deleted, and one would keep the
-- development down of 000016 from dropping the cycles.
CREATE TABLE IF NOT EXISTS rr_award_votes (
    cycle_id   VARCHAR(26) NOT NULL,
    voter_id   VARCHAR(26) NOT NULL,
    nominee_id VARCHAR(26) NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    PRIMARY KEY (cycle_id, voter_id),
    CONSTRAINT rr_award_votes_self_check CHECK (nominee_id <> voter_id)
);

CREATE INDEX IF NOT EXISTS idx_rr_award_votes_nominee ON rr_award_votes (cycle_id, nominee_id);

ALTER TABLE rr_point_ledger DROP CONSTRAINT IF EXISTS rr_point_ledger_kind_check;
ALTER TABLE rr_point_ledger ADD CONSTRAINT rr_point_ledger_kind_check
    CHECK (kind IN ('recognition', 'recognition_cancel', 'redemption', 'redemption_refund', 'adjustment',
        'departed_settlement', 'award_bonus'));

ALTER TABLE rr_audit_log DROP CONSTRAINT IF EXISTS rr_audit_log_category_check;
ALTER TABLE rr_audit_log ADD CONSTRAINT rr_audit_log_category_check
    CHECK (category IN ('adjustment', 'settings', 'reward', 'redemption', 'recognition', 'review', 'departure', 'award'));
ALTER TABLE rr_audit_log DROP CONSTRAINT IF EXISTS rr_audit_log_action_check;
ALTER TABLE rr_audit_log ADD CONSTRAINT rr_audit_log_action_check
    CHECK (action IN (
        'points_adjusted',
        'points_settings_changed', 'reward_manager_added', 'reward_manager_removed',
        'settlement_manager_added', 'settlement_manager_removed',
        'reward_created', 'reward_updated', 'reward_hidden', 'reward_shown',
        'reward_image_set', 'reward_image_removed',
        'redemption_requested', 'redemption_approved', 'redemption_rejected',
        'redemption_fulfilled', 'redemption_cancelled',
        'recognition_hidden',
        'mutual_reviewed',
        'departed_settled',
        'award_bonus_paid'));
