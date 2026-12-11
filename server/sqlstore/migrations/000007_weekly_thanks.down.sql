ALTER TABLE rr_team_settings DROP CONSTRAINT IF EXISTS rr_team_settings_thanks_time_check;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS weekly_summary_enabled;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS thanks_time_end_minute;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS thanks_time_start_minute;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS thanks_time_weekday;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS thanks_time_enabled;
