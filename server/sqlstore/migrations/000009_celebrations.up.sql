ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS celebrations_enabled BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS anniversary_years VARCHAR(16) NOT NULL DEFAULT 'default'
    CONSTRAINT rr_team_settings_anniversary_years_check CHECK (anniversary_years IN ('default', 'every'));

CREATE TABLE IF NOT EXISTS rr_celebration_profiles (
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    birth_month SMALLINT NULL,
    birth_day SMALLINT NULL,
    hire_date DATE NULL,
    updated_by VARCHAR(26) NOT NULL,
    updated_at BIGINT NOT NULL,
    PRIMARY KEY (team_id, user_id),
    CONSTRAINT rr_celebration_profiles_birthday_pair CHECK ((birth_month IS NULL) = (birth_day IS NULL)),
    CONSTRAINT rr_celebration_profiles_birth_month CHECK (birth_month BETWEEN 1 AND 12),
    CONSTRAINT rr_celebration_profiles_birth_day CHECK (birth_day BETWEEN 1 AND 31),
    CONSTRAINT rr_celebration_profiles_hire_date CHECK (hire_date >= DATE '1900-01-01')
);

CREATE TABLE IF NOT EXISTS rr_celebration_managers (
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    PRIMARY KEY (team_id, user_id)
);

CREATE TABLE IF NOT EXISTS rr_celebration_posts (
    team_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    kind VARCHAR(16) NOT NULL CHECK (kind IN ('birthday', 'anniversary')),
    year INTEGER NOT NULL,
    status VARCHAR(16) NOT NULL CHECK (status IN ('pending', 'posted')),
    post_id VARCHAR(26) NULL,
    celebration_date DATE NOT NULL,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (team_id, user_id, kind, year)
);

CREATE INDEX IF NOT EXISTS idx_rr_celebration_posts_created_at ON rr_celebration_posts (created_at);
