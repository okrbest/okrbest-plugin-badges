-- The points left to people whose account is off or who left the team, as an admin closed them
-- (specs/022-departed-points/data-model.md). Append only: the plugin inserts into this table and
-- never updates or deletes a line.
CREATE TABLE IF NOT EXISTS rr_departed_settlements (
    id         VARCHAR(26) PRIMARY KEY,
    team_id    VARCHAR(26) NOT NULL,
    user_id    VARCHAR(26) NOT NULL,
    outcome    VARCHAR(16) NOT NULL CHECK (outcome IN ('paid', 'none')),
    points     INTEGER NOT NULL CHECK (points > 0),
    krw_value  INTEGER NULL CHECK (krw_value BETWEEN 1 AND 1000000),
    actor_id   VARCHAR(26) NOT NULL,
    created_at BIGINT NOT NULL,
    CONSTRAINT rr_departed_settlements_actor_check CHECK (actor_id <> user_id)
);

CREATE INDEX IF NOT EXISTS idx_rr_departed_settlements_paid
    ON rr_departed_settlements (team_id, created_at DESC, id DESC) WHERE outcome = 'paid';

ALTER TABLE rr_point_ledger DROP CONSTRAINT IF EXISTS rr_point_ledger_kind_check;
ALTER TABLE rr_point_ledger ADD CONSTRAINT rr_point_ledger_kind_check
    CHECK (kind IN ('recognition', 'recognition_cancel', 'redemption', 'redemption_refund', 'adjustment',
        'departed_settlement'));

ALTER TABLE rr_audit_log DROP CONSTRAINT IF EXISTS rr_audit_log_category_check;
ALTER TABLE rr_audit_log ADD CONSTRAINT rr_audit_log_category_check
    CHECK (category IN ('adjustment', 'settings', 'reward', 'redemption', 'recognition', 'review', 'departure'));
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
        'departed_settled'));
