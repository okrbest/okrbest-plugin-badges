-- Award programs, their cycles, nominations and winners (specs/023-award-programs/data-model.md).
CREATE TABLE IF NOT EXISTS rr_award_programs (
    id            VARCHAR(26) PRIMARY KEY,
    team_id       VARCHAR(26) NOT NULL,
    name          VARCHAR(40) NOT NULL CHECK (name <> ''),
    description   VARCHAR(300) NOT NULL,
    cadence       VARCHAR(16) NOT NULL CHECK (cadence IN ('monthly', 'quarterly', 'once')),
    start_on      DATE NOT NULL,
    end_on        DATE NOT NULL,
    opened        INTEGER NOT NULL DEFAULT 0 CHECK (opened >= 0),
    scope_unit_id VARCHAR(26) NULL,
    badge_id      VARCHAR(26) NOT NULL,
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_by    VARCHAR(26) NOT NULL,
    created_at    BIGINT NOT NULL,
    updated_by    VARCHAR(26) NOT NULL,
    updated_at    BIGINT NOT NULL,
    CONSTRAINT rr_award_programs_period_check CHECK (start_on <= end_on)
);

CREATE INDEX IF NOT EXISTS idx_rr_award_programs_team ON rr_award_programs (team_id);

CREATE TABLE IF NOT EXISTS rr_award_committee (
    program_id VARCHAR(26) NOT NULL REFERENCES rr_award_programs (id) ON DELETE CASCADE,
    user_id    VARCHAR(26) NOT NULL,
    PRIMARY KEY (program_id, user_id)
);

-- A cycle copies the program's name, description, scope and badge when it opens, so changes to
-- the program apply from the next one.
CREATE TABLE IF NOT EXISTS rr_award_cycles (
    id             VARCHAR(26) PRIMARY KEY,
    program_id     VARCHAR(26) NOT NULL REFERENCES rr_award_programs (id) ON DELETE CASCADE,
    team_id        VARCHAR(26) NOT NULL,
    name           VARCHAR(40) NOT NULL,
    description    VARCHAR(300) NOT NULL,
    scope_unit_id  VARCHAR(26) NULL,
    badge_id       VARCHAR(26) NOT NULL,
    starts_on      DATE NOT NULL,
    ends_on        DATE NOT NULL,
    nominate_until BIGINT NOT NULL,
    status         VARCHAR(16) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'decided', 'no_award')),
    announced_at   BIGINT NULL,
    reminded_at    BIGINT NULL,
    notified_at    BIGINT NULL,
    decided_by     VARCHAR(26) NULL,
    decided_at     BIGINT NULL,
    created_at     BIGINT NOT NULL,
    CONSTRAINT rr_award_cycles_start_key UNIQUE (program_id, starts_on),
    CONSTRAINT rr_award_cycles_decided_check CHECK ((status = 'open') = (decided_at IS NULL))
);

CREATE INDEX IF NOT EXISTS idx_rr_award_cycles_team_status ON rr_award_cycles (team_id, status);

CREATE TABLE IF NOT EXISTS rr_nominations (
    cycle_id     VARCHAR(26) NOT NULL REFERENCES rr_award_cycles (id) ON DELETE CASCADE,
    nominator_id VARCHAR(26) NOT NULL,
    nominee_id   VARCHAR(26) NOT NULL,
    reason       VARCHAR(500) NOT NULL,
    created_at   BIGINT NOT NULL,
    updated_at   BIGINT NOT NULL,
    PRIMARY KEY (cycle_id, nominator_id),
    CONSTRAINT rr_nominations_self_check CHECK (nominee_id <> nominator_id)
);

CREATE INDEX IF NOT EXISTS idx_rr_nominations_nominee ON rr_nominations (cycle_id, nominee_id);

-- recognition_id is made when the winner is decided, before the card is posted. It stays when the
-- card is cancelled, so it has no foreign key.
CREATE TABLE IF NOT EXISTS rr_award_winners (
    cycle_id       VARCHAR(26) NOT NULL REFERENCES rr_award_cycles (id) ON DELETE CASCADE,
    user_id        VARCHAR(26) NOT NULL,
    recognition_id VARCHAR(26) NOT NULL CONSTRAINT rr_award_winners_recognition_key UNIQUE,
    posted_at      BIGINT NULL,
    PRIMARY KEY (cycle_id, user_id)
);
