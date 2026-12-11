DROP TABLE IF EXISTS rr_leader_duties;

DROP INDEX IF EXISTS idx_rr_recognition_recipients_sender_unit;
DROP INDEX IF EXISTS idx_rr_recognition_recipients_recipient_unit;

ALTER TABLE rr_recognition_recipients DROP COLUMN IF EXISTS recipient_unit_id;
ALTER TABLE rr_recognition_recipients DROP COLUMN IF EXISTS sender_unit_id;
ALTER TABLE rr_recognition_recipients DROP COLUMN IF EXISTS same_unit;
ALTER TABLE rr_recognition_recipients DROP COLUMN IF EXISTS relation;
