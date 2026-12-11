CREATE TABLE IF NOT EXISTS rr_notification_log (
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    kind VARCHAR(64) NOT NULL,
    period_key VARCHAR(64) NOT NULL,
    status VARCHAR(16) NOT NULL
        CHECK (status IN ('pending', 'sent', 'skipped_off', 'skipped_cap')),
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    PRIMARY KEY (team_id, user_id, kind, period_key)
);

CREATE INDEX IF NOT EXISTS idx_rr_notification_log_user_created
    ON rr_notification_log(user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_rr_notification_log_created
    ON rr_notification_log(created_at);

CREATE TABLE IF NOT EXISTS rr_notification_runs (
    kind VARCHAR(64) NOT NULL,
    team_id VARCHAR(26) NOT NULL,
    period_key VARCHAR(64) NOT NULL,
    finished_at BIGINT NOT NULL,
    PRIMARY KEY (kind, team_id, period_key)
);

CREATE INDEX IF NOT EXISTS idx_rr_notification_runs_finished
    ON rr_notification_runs(finished_at);
