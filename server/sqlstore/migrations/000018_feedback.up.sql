-- Peer feedback (specs/025-peer-feedback/data-model.md). No foreign keys, as in 000017.
CREATE TABLE IF NOT EXISTS rr_feedback_requests (
    id             VARCHAR(26) PRIMARY KEY,
    team_id        VARCHAR(26) NOT NULL,
    requester_id   VARCHAR(26) NOT NULL,
    topic          VARCHAR(400) NOT NULL,
    source_post_id VARCHAR(26) NULL,
    due_on         DATE NOT NULL,
    -- The start of the day after due_on in the team's time zone: answers are taken before it.
    due_until      BIGINT NOT NULL,
    status         VARCHAR(16) NOT NULL DEFAULT 'open'
        CONSTRAINT rr_feedback_requests_status_check CHECK (status IN ('open', 'closed')),
    reminded_at    BIGINT NULL,
    closed_at      BIGINT NULL,
    created_at     BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_rr_feedback_requests_requester ON rr_feedback_requests (team_id, requester_id, created_at);
CREATE INDEX IF NOT EXISTS idx_rr_feedback_requests_due ON rr_feedback_requests (status, due_until);

CREATE TABLE IF NOT EXISTS rr_feedback_asks (
    request_id VARCHAR(26) NOT NULL,
    user_id    VARCHAR(26) NOT NULL,
    PRIMARY KEY (request_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_rr_feedback_asks_user ON rr_feedback_asks (user_id);

CREATE TABLE IF NOT EXISTS rr_feedback (
    id                 VARCHAR(26) PRIMARY KEY,
    team_id            VARCHAR(26) NOT NULL,
    request_id         VARCHAR(26) NULL,
    giver_id           VARCHAR(26) NOT NULL,
    receiver_id        VARCHAR(26) NOT NULL,
    topic              VARCHAR(400) NULL,
    strengths          TEXT NOT NULL,
    suggestions        TEXT NOT NULL DEFAULT '',
    publish_state      VARCHAR(16) NULL
        CONSTRAINT rr_feedback_publish_check CHECK (publish_state IN ('asked', 'declined', 'published')),
    publish_asked_at   BIGINT NULL,
    publish_decided_at BIGINT NULL,
    recognition_id     VARCHAR(26) NULL,
    created_at         BIGINT NOT NULL,
    CONSTRAINT rr_feedback_self_check CHECK (giver_id <> receiver_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_rr_feedback_answer ON rr_feedback (request_id, giver_id) WHERE request_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_rr_feedback_receiver ON rr_feedback (team_id, receiver_id, created_at);
CREATE INDEX IF NOT EXISTS idx_rr_feedback_giver ON rr_feedback (team_id, giver_id, created_at);
