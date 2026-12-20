-- How far a team admin has reviewed the recognitions two people sent each other
-- (specs/021-abuse-review/data-model.md). Who reviewed and why is in the audit log.
CREATE TABLE IF NOT EXISTS rr_mutual_reviews (
    team_id    VARCHAR(26) NOT NULL,
    user_a     VARCHAR(26) NOT NULL,
    user_b     VARCHAR(26) NOT NULL,
    through_at BIGINT NOT NULL,
    PRIMARY KEY (team_id, user_a, user_b),
    CONSTRAINT rr_mutual_reviews_order_check CHECK (user_a COLLATE "C" < user_b COLLATE "C")
);

ALTER TABLE rr_audit_log DROP CONSTRAINT IF EXISTS rr_audit_log_category_check;
ALTER TABLE rr_audit_log ADD CONSTRAINT rr_audit_log_category_check
    CHECK (category IN ('adjustment', 'settings', 'reward', 'redemption', 'recognition', 'review'));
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
        'mutual_reviewed'));
