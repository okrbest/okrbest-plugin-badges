-- Analytics read a range of time (specs/029-performance). The rows under a recognition did not
-- say when it was sent, so a range had to look each one up through its recognition. They now
-- carry the recognition's team and time (and, for a cosign, whether it is public). The three
-- values never change on a recognition, and a trigger copies them on insert, whichever way a row
-- is added.

ALTER TABLE rr_recognition_recipients ADD COLUMN IF NOT EXISTS team_id VARCHAR(26) NULL;
ALTER TABLE rr_recognition_recipients ADD COLUMN IF NOT EXISTS recognized_at BIGINT NULL;
ALTER TABLE rr_recognition_values ADD COLUMN IF NOT EXISTS team_id VARCHAR(26) NULL;
ALTER TABLE rr_recognition_values ADD COLUMN IF NOT EXISTS recognized_at BIGINT NULL;
ALTER TABLE rr_recognition_cosigns ADD COLUMN IF NOT EXISTS team_id VARCHAR(26) NULL;
ALTER TABLE rr_recognition_cosigns ADD COLUMN IF NOT EXISTS visibility VARCHAR(16) NULL;

CREATE OR REPLACE FUNCTION rr_copy_recognition_facts() RETURNS trigger AS $rr$
BEGIN
    IF TG_TABLE_NAME = 'rr_recognition_cosigns' THEN
        SELECT r.team_id, r.visibility INTO NEW.team_id, NEW.visibility
        FROM rr_recognitions r WHERE r.id = NEW.recognition_id;
    ELSE
        SELECT r.team_id, r.created_at INTO NEW.team_id, NEW.recognized_at
        FROM rr_recognitions r WHERE r.id = NEW.recognition_id;
    END IF;
    RETURN NEW;
END;
$rr$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS rr_copy_recognition_facts_recipients ON rr_recognition_recipients;
CREATE TRIGGER rr_copy_recognition_facts_recipients BEFORE INSERT ON rr_recognition_recipients
    FOR EACH ROW EXECUTE FUNCTION rr_copy_recognition_facts();
DROP TRIGGER IF EXISTS rr_copy_recognition_facts_values ON rr_recognition_values;
CREATE TRIGGER rr_copy_recognition_facts_values BEFORE INSERT ON rr_recognition_values
    FOR EACH ROW EXECUTE FUNCTION rr_copy_recognition_facts();
DROP TRIGGER IF EXISTS rr_copy_recognition_facts_cosigns ON rr_recognition_cosigns;
CREATE TRIGGER rr_copy_recognition_facts_cosigns BEFORE INSERT ON rr_recognition_cosigns
    FOR EACH ROW EXECUTE FUNCTION rr_copy_recognition_facts();

-- Rows from before this migration.
UPDATE rr_recognition_recipients x SET team_id = r.team_id, recognized_at = r.created_at
FROM rr_recognitions r WHERE r.id = x.recognition_id AND x.recognized_at IS NULL;
UPDATE rr_recognition_values x SET team_id = r.team_id, recognized_at = r.created_at
FROM rr_recognitions r WHERE r.id = x.recognition_id AND x.recognized_at IS NULL;
UPDATE rr_recognition_cosigns x SET team_id = r.team_id, visibility = r.visibility
FROM rr_recognitions r WHERE r.id = x.recognition_id AND x.team_id IS NULL;

-- A range is read from the index alone.
CREATE INDEX IF NOT EXISTS idx_rr_recognition_recipients_range
    ON rr_recognition_recipients (team_id, recognized_at)
    INCLUDE (recognition_id, user_id, relation, same_unit, sender_unit_id, recipient_unit_id);
CREATE INDEX IF NOT EXISTS idx_rr_recognition_values_range
    ON rr_recognition_values (team_id, recognized_at) INCLUDE (recognition_id, value_id);
CREATE INDEX IF NOT EXISTS idx_rr_recognition_cosigns_range
    ON rr_recognition_cosigns (team_id, created_at) INCLUDE (recognition_id, user_id)
    WHERE visibility = 'public';

-- The few recognitions whose card is gone, to leave their cosigns out without a lookup each.
CREATE INDEX IF NOT EXISTS idx_rr_recognitions_post_missing
    ON rr_recognitions (id) WHERE post_missing_at IS NOT NULL;

-- The planner needs the new columns' statistics to read a range from the indexes right away.
ANALYZE rr_recognition_recipients;
ANALYZE rr_recognition_values;
ANALYZE rr_recognition_cosigns;
