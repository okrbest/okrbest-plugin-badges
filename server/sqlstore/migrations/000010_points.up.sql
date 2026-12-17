ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS points_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS points_monthly_allowance INTEGER NOT NULL DEFAULT 100;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS points_per_recipient_max INTEGER NOT NULL DEFAULT 30;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS points_krw_value INTEGER NULL;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS points_show_on_card BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE rr_recognition_recipients ADD COLUMN IF NOT EXISTS points INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_rr_recognitions_team_sender_created
    ON rr_recognitions (team_id, sender_id, created_at);

CREATE TABLE IF NOT EXISTS rr_point_ledger (
    id VARCHAR(26) PRIMARY KEY,
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    kind VARCHAR(32) NOT NULL
        CONSTRAINT rr_point_ledger_kind_check CHECK (kind IN ('recognition', 'recognition_cancel')),
    delta INTEGER NOT NULL CONSTRAINT rr_point_ledger_delta_check CHECK (delta <> 0),
    ref_type VARCHAR(32) NULL,
    ref_id VARCHAR(26) NULL,
    actor_id VARCHAR(26) NULL,
    memo TEXT NULL,
    idempotency_key VARCHAR(128) NOT NULL CONSTRAINT rr_point_ledger_idempotency_key_key UNIQUE,
    created_at BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_rr_point_ledger_user_created
    ON rr_point_ledger (team_id, user_id, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS rr_point_balances (
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    balance INTEGER NOT NULL DEFAULT 0,
    updated_at BIGINT NOT NULL,
    PRIMARY KEY (team_id, user_id)
);
