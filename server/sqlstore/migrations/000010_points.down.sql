DROP TABLE IF EXISTS rr_point_balances;
DROP TABLE IF EXISTS rr_point_ledger;
DROP INDEX IF EXISTS idx_rr_recognitions_team_sender_created;
ALTER TABLE rr_recognition_recipients DROP COLUMN IF EXISTS points;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS points_show_on_card;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS points_krw_value;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS points_per_recipient_max;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS points_monthly_allowance;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS points_enabled;
