CREATE TABLE IF NOT EXISTS rr_recognitions (
    id             VARCHAR(26) PRIMARY KEY,
    team_id        VARCHAR(26) NOT NULL,
    sender_id      VARCHAR(26) NOT NULL,
    message        TEXT NOT NULL,
    visibility     VARCHAR(16) NOT NULL CHECK (visibility IN ('public', 'private')),
    channel_id     VARCHAR(26) NULL,
    post_id        VARCHAR(26) NULL,
    source_post_id VARCHAR(26) NULL,
    created_at     BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_rr_recognitions_team_created
    ON rr_recognitions(team_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_rr_recognitions_sender
    ON rr_recognitions(sender_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_rr_recognitions_post
    ON rr_recognitions(post_id) WHERE post_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS rr_recognition_recipients (
    recognition_id VARCHAR(26) NOT NULL REFERENCES rr_recognitions(id) ON DELETE CASCADE,
    user_id        VARCHAR(26) NOT NULL,
    PRIMARY KEY (recognition_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_rr_recognition_recipients_user
    ON rr_recognition_recipients(user_id);

CREATE TABLE IF NOT EXISTS rr_recognition_values (
    recognition_id VARCHAR(26) NOT NULL REFERENCES rr_recognitions(id) ON DELETE CASCADE,
    value_id       VARCHAR(26) NOT NULL REFERENCES rr_values(id),
    PRIMARY KEY (recognition_id, value_id)
);
