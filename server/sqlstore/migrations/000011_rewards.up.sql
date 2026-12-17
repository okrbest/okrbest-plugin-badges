ALTER TABLE rr_point_ledger DROP CONSTRAINT IF EXISTS rr_point_ledger_kind_check;
ALTER TABLE rr_point_ledger ADD CONSTRAINT rr_point_ledger_kind_check
    CHECK (kind IN ('recognition', 'recognition_cancel', 'redemption', 'redemption_refund'));

CREATE TABLE IF NOT EXISTS rr_reward_managers (
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    PRIMARY KEY (team_id, user_id)
);

CREATE TABLE IF NOT EXISTS rr_rewards (
    id VARCHAR(26) PRIMARY KEY,
    team_id VARCHAR(26) NOT NULL,
    name VARCHAR(64) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    emoji VARCHAR(64) NULL,
    price INTEGER NOT NULL CONSTRAINT rr_rewards_price_check CHECK (price BETWEEN 1 AND 1000000),
    stock INTEGER NULL CONSTRAINT rr_rewards_stock_check CHECK (stock BETWEEN 0 AND 1000000),
    limit_count INTEGER NULL CONSTRAINT rr_rewards_limit_count_check CHECK (limit_count BETWEEN 1 AND 100),
    limit_period VARCHAR(16) NULL
        CONSTRAINT rr_rewards_limit_period_check CHECK (limit_period IN ('month', 'quarter', 'year')),
    fulfill_note TEXT NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    image_updated_at BIGINT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    CONSTRAINT rr_rewards_limit_pair_check CHECK ((limit_count IS NULL) = (limit_period IS NULL))
);

CREATE INDEX IF NOT EXISTS idx_rr_rewards_team_active_name ON rr_rewards (team_id, active, name);
CREATE UNIQUE INDEX IF NOT EXISTS idx_rr_rewards_team_active_lower_name
    ON rr_rewards (team_id, lower(name)) WHERE active;

CREATE TABLE IF NOT EXISTS rr_reward_images (
    reward_id VARCHAR(26) PRIMARY KEY REFERENCES rr_rewards (id) ON DELETE CASCADE,
    content_type VARCHAR(32) NOT NULL
        CONSTRAINT rr_reward_images_content_type_check CHECK (content_type IN ('image/png', 'image/jpeg')),
    data BYTEA NOT NULL
        CONSTRAINT rr_reward_images_data_check CHECK (octet_length(data) BETWEEN 1 AND 1048576),
    updated_at BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS rr_redemptions (
    id VARCHAR(26) PRIMARY KEY,
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    reward_id VARCHAR(26) NOT NULL,
    reward_name VARCHAR(64) NOT NULL,
    price INTEGER NOT NULL CONSTRAINT rr_redemptions_price_check CHECK (price >= 1),
    status VARCHAR(16) NOT NULL
        CONSTRAINT rr_redemptions_status_check
        CHECK (status IN ('requested', 'approved', 'fulfilled', 'rejected', 'cancelled')),
    request_key VARCHAR(64) NOT NULL,
    requested_at BIGINT NOT NULL,
    decided_by VARCHAR(26) NULL,
    decided_at BIGINT NULL,
    decision_note TEXT NULL,
    fulfilled_by VARCHAR(26) NULL,
    fulfilled_at BIGINT NULL,
    fulfill_memo TEXT NULL,
    cancelled_at BIGINT NULL,
    CONSTRAINT rr_redemptions_request_key_key UNIQUE (team_id, user_id, request_key)
);

CREATE INDEX IF NOT EXISTS idx_rr_redemptions_team_status_requested
    ON rr_redemptions (team_id, status, requested_at);
CREATE INDEX IF NOT EXISTS idx_rr_redemptions_team_user_requested
    ON rr_redemptions (team_id, user_id, requested_at DESC);
CREATE INDEX IF NOT EXISTS idx_rr_redemptions_team_reward_user_requested
    ON rr_redemptions (team_id, reward_id, user_id, requested_at);
