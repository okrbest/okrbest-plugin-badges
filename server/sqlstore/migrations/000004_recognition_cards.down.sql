DROP INDEX IF EXISTS idx_badge_ownership_recognition;
ALTER TABLE badge_ownership DROP COLUMN IF EXISTS recognition_id;

DROP TABLE IF EXISTS rr_recognition_posts;
DROP TABLE IF EXISTS rr_recognition_cosigns;

ALTER TABLE rr_recognitions DROP COLUMN IF EXISTS post_missing_at;
ALTER TABLE rr_recognitions DROP COLUMN IF EXISTS badge_id;
