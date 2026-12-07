CREATE TABLE IF NOT EXISTS rr_team_settings (
    team_id                VARCHAR(26) PRIMARY KEY,
    recognition_channel_id VARCHAR(26) NULL,
    timezone               VARCHAR(64) NOT NULL,
    updated_by             VARCHAR(26) NOT NULL,
    updated_at             BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS rr_values (
    id          VARCHAR(26) PRIMARY KEY,
    team_id     VARCHAR(26) NOT NULL,
    name        VARCHAR(64) NOT NULL,
    description VARCHAR(512) NOT NULL DEFAULT '',
    emoji       VARCHAR(64) NOT NULL DEFAULT '',
    sort_order  INT NOT NULL,
    active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_by  VARCHAR(26) NOT NULL,
    created_at  BIGINT NOT NULL,
    updated_by  VARCHAR(26) NOT NULL,
    updated_at  BIGINT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_rr_values_team_name
    ON rr_values(team_id, lower(btrim(name)));

CREATE INDEX IF NOT EXISTS idx_rr_values_team_order
    ON rr_values(team_id, sort_order);
