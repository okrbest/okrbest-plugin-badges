DROP TABLE IF EXISTS rr_celebration_posts;
DROP TABLE IF EXISTS rr_celebration_managers;
DROP TABLE IF EXISTS rr_celebration_profiles;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS anniversary_years;
ALTER TABLE rr_team_settings DROP COLUMN IF EXISTS celebrations_enabled;
