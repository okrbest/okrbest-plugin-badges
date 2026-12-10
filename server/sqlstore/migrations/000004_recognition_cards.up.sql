ALTER TABLE rr_recognitions ADD COLUMN IF NOT EXISTS badge_id VARCHAR(26) NULL;
ALTER TABLE rr_recognitions ADD COLUMN IF NOT EXISTS post_missing_at BIGINT NULL;

CREATE TABLE IF NOT EXISTS rr_recognition_cosigns (
    recognition_id VARCHAR(26) NOT NULL REFERENCES rr_recognitions(id) ON DELETE CASCADE,
    user_id        VARCHAR(26) NOT NULL,
    created_at     BIGINT NOT NULL,
    PRIMARY KEY (recognition_id, user_id)
);

CREATE TABLE IF NOT EXISTS rr_recognition_posts (
    post_id        VARCHAR(26) PRIMARY KEY,
    recognition_id VARCHAR(26) NOT NULL REFERENCES rr_recognitions(id) ON DELETE CASCADE,
    kind           VARCHAR(16) NOT NULL CHECK (kind IN (
        'card', 'reply', 'notice_dm', 'cosign_dm', 'private_card', 'sender_copy', 'badge_notice')),
    user_id        VARCHAR(26) NULL
);

CREATE INDEX IF NOT EXISTS idx_rr_recognition_posts_recognition
    ON rr_recognition_posts(recognition_id);

ALTER TABLE badge_ownership ADD COLUMN IF NOT EXISTS recognition_id VARCHAR(26) NULL;

CREATE INDEX IF NOT EXISTS idx_badge_ownership_recognition
    ON badge_ownership(recognition_id) WHERE recognition_id IS NOT NULL;
