DROP INDEX IF EXISTS idx_rr_recognitions_post_missing;
DROP INDEX IF EXISTS idx_rr_recognition_cosigns_range;
DROP INDEX IF EXISTS idx_rr_recognition_values_range;
DROP INDEX IF EXISTS idx_rr_recognition_recipients_range;

DROP TRIGGER IF EXISTS rr_copy_recognition_facts_cosigns ON rr_recognition_cosigns;
DROP TRIGGER IF EXISTS rr_copy_recognition_facts_values ON rr_recognition_values;
DROP TRIGGER IF EXISTS rr_copy_recognition_facts_recipients ON rr_recognition_recipients;
DROP FUNCTION IF EXISTS rr_copy_recognition_facts();

ALTER TABLE rr_recognition_cosigns DROP COLUMN IF EXISTS visibility;
ALTER TABLE rr_recognition_cosigns DROP COLUMN IF EXISTS team_id;
ALTER TABLE rr_recognition_values DROP COLUMN IF EXISTS recognized_at;
ALTER TABLE rr_recognition_values DROP COLUMN IF EXISTS team_id;
ALTER TABLE rr_recognition_recipients DROP COLUMN IF EXISTS recognized_at;
ALTER TABLE rr_recognition_recipients DROP COLUMN IF EXISTS team_id;
