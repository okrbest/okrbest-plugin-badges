ALTER TABLE rr_recognition_recipients
    ADD COLUMN IF NOT EXISTS relation VARCHAR(16) NOT NULL DEFAULT 'unknown'
        CHECK (relation IN ('up', 'down', 'peer', 'unknown'));
ALTER TABLE rr_recognition_recipients ADD COLUMN IF NOT EXISTS same_unit BOOLEAN NULL;
ALTER TABLE rr_recognition_recipients ADD COLUMN IF NOT EXISTS sender_unit_id VARCHAR(26) NULL;
ALTER TABLE rr_recognition_recipients ADD COLUMN IF NOT EXISTS recipient_unit_id VARCHAR(26) NULL;

CREATE INDEX IF NOT EXISTS idx_rr_recognition_recipients_recipient_unit
    ON rr_recognition_recipients(recipient_unit_id) WHERE recipient_unit_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_rr_recognition_recipients_sender_unit
    ON rr_recognition_recipients(sender_unit_id) WHERE sender_unit_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS rr_leader_duties (
    team_id VARCHAR(26) NOT NULL,
    duty_id VARCHAR(26) NOT NULL,
    PRIMARY KEY (team_id, duty_id)
);
