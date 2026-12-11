ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS thanks_time_enabled BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS thanks_time_weekday SMALLINT NOT NULL DEFAULT 5;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS thanks_time_start_minute SMALLINT NOT NULL DEFAULT 900;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS thanks_time_end_minute SMALLINT NOT NULL DEFAULT 1080;
ALTER TABLE rr_team_settings ADD COLUMN IF NOT EXISTS weekly_summary_enabled BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE rr_team_settings DROP CONSTRAINT IF EXISTS rr_team_settings_thanks_time_check;
ALTER TABLE rr_team_settings ADD CONSTRAINT rr_team_settings_thanks_time_check CHECK (
    thanks_time_weekday BETWEEN 0 AND 6
    AND thanks_time_start_minute BETWEEN 0 AND 1439
    AND thanks_time_end_minute BETWEEN 0 AND 1439
    AND thanks_time_end_minute > thanks_time_start_minute
);
