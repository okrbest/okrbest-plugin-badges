ALTER TABLE rr_point_ledger DROP CONSTRAINT IF EXISTS rr_point_ledger_kind_check;
ALTER TABLE rr_point_ledger ADD CONSTRAINT rr_point_ledger_kind_check
    CHECK (kind IN ('recognition', 'recognition_cancel', 'redemption', 'redemption_refund', 'adjustment'));

-- Append only: the plugin inserts into this table and never updates or deletes a line.
CREATE TABLE IF NOT EXISTS rr_audit_log (
    id          VARCHAR(26) PRIMARY KEY,
    team_id     VARCHAR(26) NOT NULL,
    actor_id    VARCHAR(26),
    subject_id  VARCHAR(26),
    category    VARCHAR(32) NOT NULL
        CHECK (category IN ('adjustment', 'settings', 'reward', 'redemption', 'recognition')),
    action      VARCHAR(48) NOT NULL
        CHECK (action IN (
            'points_adjusted',
            'points_settings_changed', 'reward_manager_added', 'reward_manager_removed',
            'reward_created', 'reward_updated', 'reward_hidden', 'reward_shown',
            'reward_image_set', 'reward_image_removed',
            'redemption_requested', 'redemption_approved', 'redemption_rejected',
            'redemption_fulfilled', 'redemption_cancelled',
            'recognition_hidden')),
    entity_type VARCHAR(32) NOT NULL,
    entity_id   VARCHAR(26) NOT NULL,
    detail      JSONB NOT NULL DEFAULT '{}',
    request_key VARCHAR(64),
    created_at  BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_rr_audit_log_team_created ON rr_audit_log (team_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_rr_audit_log_team_actor ON rr_audit_log (team_id, actor_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_rr_audit_log_team_subject ON rr_audit_log (team_id, subject_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS uq_rr_audit_log_request ON rr_audit_log (team_id, actor_id, request_key)
    WHERE request_key IS NOT NULL;
