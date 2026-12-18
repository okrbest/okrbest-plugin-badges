-- Development only. Deleting the adjustment lines leaves balances that no longer match the ledger,
-- so run this only when no adjustment has been made.
DROP TABLE IF EXISTS rr_audit_log;

DELETE FROM rr_point_ledger WHERE kind = 'adjustment';
ALTER TABLE rr_point_ledger DROP CONSTRAINT IF EXISTS rr_point_ledger_kind_check;
ALTER TABLE rr_point_ledger ADD CONSTRAINT rr_point_ledger_kind_check
    CHECK (kind IN ('recognition', 'recognition_cancel', 'redemption', 'redemption_refund'));
