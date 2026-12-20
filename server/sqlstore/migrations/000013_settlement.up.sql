-- People a team admin named to see the settlement tab (specs/020-krw-settlement/data-model.md).
CREATE TABLE IF NOT EXISTS rr_settlement_managers (
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    PRIMARY KEY (team_id, user_id)
);

-- The won value of one point when a request was delivered. Deliveries from before this migration
-- keep krw_recorded = FALSE: what a point was worth then is unknown.
ALTER TABLE rr_redemptions ADD COLUMN IF NOT EXISTS fulfilled_krw_value INTEGER NULL;
ALTER TABLE rr_redemptions ADD COLUMN IF NOT EXISTS krw_recorded BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE rr_redemptions DROP CONSTRAINT IF EXISTS rr_redemptions_krw_check;
ALTER TABLE rr_redemptions ADD CONSTRAINT rr_redemptions_krw_check
    CHECK (fulfilled_krw_value IS NULL OR (krw_recorded AND fulfilled_krw_value BETWEEN 1 AND 1000000));

CREATE INDEX IF NOT EXISTS idx_rr_redemptions_team_fulfilled
    ON rr_redemptions (team_id, fulfilled_at DESC, id DESC) WHERE status = 'fulfilled';

-- 000012 left this constraint unnamed; PostgreSQL named it.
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
        'recognition_hidden'));
