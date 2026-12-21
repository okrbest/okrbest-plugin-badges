-- Development only. Votes and bonuses are lost: their ledger lines go and the balances come back.
DROP TABLE IF EXISTS rr_award_votes;

UPDATE rr_point_balances b SET balance = b.balance - l.total
    FROM (SELECT team_id, user_id, SUM(delta) AS total FROM rr_point_ledger
          WHERE kind = 'award_bonus' GROUP BY team_id, user_id) l
    WHERE b.team_id = l.team_id AND b.user_id = l.user_id;
DELETE FROM rr_point_ledger WHERE kind = 'award_bonus';
ALTER TABLE rr_point_ledger DROP CONSTRAINT IF EXISTS rr_point_ledger_kind_check;
ALTER TABLE rr_point_ledger ADD CONSTRAINT rr_point_ledger_kind_check
    CHECK (kind IN ('recognition', 'recognition_cancel', 'redemption', 'redemption_refund', 'adjustment',
        'departed_settlement'));

DELETE FROM rr_audit_log WHERE category = 'award' OR action = 'award_bonus_paid';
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

ALTER TABLE rr_award_winners DROP COLUMN IF EXISTS bonus_points;
ALTER TABLE rr_award_cycles DROP CONSTRAINT IF EXISTS rr_award_cycles_vote_check;
ALTER TABLE rr_award_cycles DROP COLUMN IF EXISTS vote_announced_at;
ALTER TABLE rr_award_cycles DROP COLUMN IF EXISTS vote_until;
ALTER TABLE rr_award_cycles DROP COLUMN IF EXISTS bonus_points;
ALTER TABLE rr_award_cycles DROP COLUMN IF EXISTS selection;
ALTER TABLE rr_award_programs DROP COLUMN IF EXISTS bonus_points;
ALTER TABLE rr_award_programs DROP COLUMN IF EXISTS vote_days;
ALTER TABLE rr_award_programs DROP COLUMN IF EXISTS selection;
