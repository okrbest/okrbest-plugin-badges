-- Development only. The won values kept with deliveries, the settlement managers and the audit
-- lines about them are lost.
DROP INDEX IF EXISTS idx_rr_redemptions_team_fulfilled;
ALTER TABLE rr_redemptions DROP CONSTRAINT IF EXISTS rr_redemptions_krw_check;
ALTER TABLE rr_redemptions DROP COLUMN IF EXISTS krw_recorded;
ALTER TABLE rr_redemptions DROP COLUMN IF EXISTS fulfilled_krw_value;
DROP TABLE IF EXISTS rr_settlement_managers;

DELETE FROM rr_audit_log WHERE action IN ('settlement_manager_added', 'settlement_manager_removed');
ALTER TABLE rr_audit_log DROP CONSTRAINT IF EXISTS rr_audit_log_action_check;
ALTER TABLE rr_audit_log ADD CONSTRAINT rr_audit_log_action_check
    CHECK (action IN (
        'points_adjusted',
        'points_settings_changed', 'reward_manager_added', 'reward_manager_removed',
        'reward_created', 'reward_updated', 'reward_hidden', 'reward_shown',
        'reward_image_set', 'reward_image_removed',
        'redemption_requested', 'redemption_approved', 'redemption_rejected',
        'redemption_fulfilled', 'redemption_cancelled',
        'recognition_hidden'));
