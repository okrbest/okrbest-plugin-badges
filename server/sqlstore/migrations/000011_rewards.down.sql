-- Development only. Deleting the redemption lines leaves balances that no longer match the ledger,
-- so run this only when no redemption has been made.
DROP TABLE IF EXISTS rr_redemptions;
DROP TABLE IF EXISTS rr_reward_images;
DROP TABLE IF EXISTS rr_rewards;
DROP TABLE IF EXISTS rr_reward_managers;

DELETE FROM rr_point_ledger WHERE kind IN ('redemption', 'redemption_refund');
ALTER TABLE rr_point_ledger DROP CONSTRAINT IF EXISTS rr_point_ledger_kind_check;
ALTER TABLE rr_point_ledger ADD CONSTRAINT rr_point_ledger_kind_check
    CHECK (kind IN ('recognition', 'recognition_cancel'));
