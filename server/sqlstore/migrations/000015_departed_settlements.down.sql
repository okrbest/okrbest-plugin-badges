-- Development only. The settlements are lost: their ledger lines go and the balances come back.
DROP TABLE IF EXISTS rr_departed_settlements;

UPDATE rr_point_balances b SET balance = b.balance - l.total
    FROM (SELECT team_id, user_id, SUM(delta) AS total FROM rr_point_ledger
          WHERE kind = 'departed_settlement' GROUP BY team_id, user_id) l
    WHERE b.team_id = l.team_id AND b.user_id = l.user_id;
DELETE FROM rr_point_ledger WHERE kind = 'departed_settlement';
ALTER TABLE rr_point_ledger DROP CONSTRAINT IF EXISTS rr_point_ledger_kind_check;
ALTER TABLE rr_point_ledger ADD CONSTRAINT rr_point_ledger_kind_check
    CHECK (kind IN ('recognition', 'recognition_cancel', 'redemption', 'redemption_refund', 'adjustment'));

DELETE FROM rr_audit_log WHERE category = 'departure' OR action = 'departed_settled';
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
