package sqlstore

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// Award programs and their cycles (specs/023-award-programs/data-model.md). Nominations and
// winners are in nomination_store.go.

// How often a program runs.
const (
	AwardMonthly   = "monthly"
	AwardQuarterly = "quarterly"
	AwardOnce      = "once"
)

// Where a cycle is. An open one takes nominations until NominateUntil, then waits for the committee.
const (
	AwardOpen    = "open"
	AwardDecided = "decided"
	AwardNoAward = "no_award"
)

// Messages a cycle sends once; each names the column that records when.
const (
	AwardStepAnnounced = "announced_at"
	AwardStepReminded  = "reminded_at"
	AwardStepNotified  = "notified_at"
	// AwardStepVoteAnnounced is the post that opens a vote (specs/024-award-voting).
	AwardStepVoteAnnounced = "vote_announced_at"
)

var (
	// ErrAwardNotFound: no such program or cycle in the team.
	ErrAwardNotFound = errors.New("award not found")
	// ErrAwardEnded: the program was ended and cannot change.
	ErrAwardEnded = errors.New("award program ended")
	// ErrAwardChanged: a cycle opened since the caller read the program.
	ErrAwardChanged = errors.New("award program changed")
)

// AwardProgram is a program as its admins set it. StartOn and EndOn are the first nomination
// period (YYYY-MM-DD); Opened is how many periods since then were opened or passed.
type AwardProgram struct {
	ID          string  `db:"id"`
	TeamID      string  `db:"team_id"`
	Name        string  `db:"name"`
	Description string  `db:"description"`
	Cadence     string  `db:"cadence"`
	StartOn     string  `db:"start_on"`
	EndOn       string  `db:"end_on"`
	Opened      int     `db:"opened"`
	ScopeUnitID *string `db:"scope_unit_id"`
	BadgeID     string  `db:"badge_id"`
	Active      bool    `db:"active"`
	CreatedBy   string  `db:"created_by"`
	CreatedAt   int64   `db:"created_at"`
	UpdatedBy   string  `db:"updated_by"`
	UpdatedAt   int64   `db:"updated_at"`
	// VoteDays is how long members vote after nominations; nil when the committee decides alone
	// (specs/024-award-voting). BonusPoints go to each winner, 0 for none.
	VoteDays     *int     `db:"vote_days"`
	BonusPoints  int      `db:"bonus_points"`
	CommitteeIDs []string `db:"-"`
}

// AwardCycle is one run of a program, with the values the program had when it opened.
type AwardCycle struct {
	ID            string  `db:"id"`
	ProgramID     string  `db:"program_id"`
	TeamID        string  `db:"team_id"`
	Name          string  `db:"name"`
	Description   string  `db:"description"`
	ScopeUnitID   *string `db:"scope_unit_id"`
	BadgeID       string  `db:"badge_id"`
	StartsOn      string  `db:"starts_on"`
	EndsOn        string  `db:"ends_on"`
	NominateUntil int64   `db:"nominate_until"`
	Status        string  `db:"status"`
	AnnouncedAt   *int64  `db:"announced_at"`
	RemindedAt    *int64  `db:"reminded_at"`
	NotifiedAt    *int64  `db:"notified_at"`
	DecidedBy     *string `db:"decided_by"`
	DecidedAt     *int64  `db:"decided_at"`
	CreatedAt     int64   `db:"created_at"`
	// VoteUntil is when the vote ends, nil when the committee decides alone. BonusPoints and the
	// vote were copied from the program when the cycle opened (specs/024-award-voting).
	VoteUntil       *int64 `db:"vote_until"`
	VoteAnnouncedAt *int64 `db:"vote_announced_at"`
	BonusPoints     int    `db:"bonus_points"`
	// Nominations is how many people nominated someone.
	Nominations int `db:"nominations"`
}

// AwardCycleDates are the dates of a cycle to open. Opened is the program's count afterwards.
type AwardCycleDates struct {
	StartsOn      string
	EndsOn        string
	NominateUntil int64
	// VoteUntil is when the vote ends, nil for a program without a vote.
	VoteUntil *int64
	Opened    int
}

const awardProgramColumns = `id, team_id, name, description, cadence, to_char(start_on, 'YYYY-MM-DD') AS start_on,
	to_char(end_on, 'YYYY-MM-DD') AS end_on, opened, scope_unit_id, badge_id, active, created_by, created_at, updated_by, updated_at,
	CASE WHEN selection = 'vote' THEN vote_days END AS vote_days, bonus_points`

const awardCycleSelect = `SELECT c.id, c.program_id, c.team_id, c.name, c.description, c.scope_unit_id, c.badge_id,
	to_char(c.starts_on, 'YYYY-MM-DD') AS starts_on, to_char(c.ends_on, 'YYYY-MM-DD') AS ends_on, c.nominate_until, c.status,
	c.announced_at, c.reminded_at, c.notified_at, c.decided_by, c.decided_at, c.created_at,
	c.vote_until, c.vote_announced_at, c.bonus_points,
	(SELECT count(*) FROM rr_nominations n WHERE n.cycle_id = c.id) AS nominations
	FROM rr_award_cycles c `

// AwardPrograms lists the team's programs, running ones first, then the newest.
func (s *SQLStore) AwardPrograms(teamID string) ([]*AwardProgram, error) {
	programs := []*AwardProgram{}
	if err := s.db.Select(&programs, `SELECT `+awardProgramColumns+` FROM rr_award_programs
		WHERE team_id = $1 ORDER BY active DESC, created_at DESC, id`, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to list award programs")
	}
	return programs, s.loadAwardCommittees(programs)
}

// AwardProgram returns a program of the team, or ErrAwardNotFound.
func (s *SQLStore) AwardProgram(teamID, id string) (*AwardProgram, error) {
	var p AwardProgram
	err := s.db.Get(&p, `SELECT `+awardProgramColumns+` FROM rr_award_programs WHERE id = $1 AND team_id = $2`, id, teamID)
	if err == sql.ErrNoRows {
		return nil, ErrAwardNotFound
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get an award program")
	}
	return &p, s.loadAwardCommittees([]*AwardProgram{&p})
}

func (s *SQLStore) loadAwardCommittees(programs []*AwardProgram) error {
	ids := make([]string, 0, len(programs))
	byID := make(map[string]*AwardProgram, len(programs))
	for _, p := range programs {
		p.CommitteeIDs = []string{}
		ids = append(ids, p.ID)
		byID[p.ID] = p
	}
	rows := []struct {
		ProgramID string `db:"program_id"`
		UserID    string `db:"user_id"`
	}{}
	if err := s.db.Select(&rows, `SELECT program_id, user_id FROM rr_award_committee
		WHERE program_id = ANY($1) ORDER BY program_id, user_id`, pq.Array(ids)); err != nil {
		return errors.Wrap(err, "failed to list award committees")
	}
	for _, r := range rows {
		byID[r.ProgramID].CommitteeIDs = append(byID[r.ProgramID].CommitteeIDs, r.UserID)
	}
	return nil
}

// CreateAwardProgram stores a program with its committee.
func (s *SQLStore) CreateAwardProgram(p AwardProgram) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.Exec(`INSERT INTO rr_award_programs
		(id, team_id, name, description, cadence, start_on, end_on, opened, scope_unit_id, badge_id, active, created_by, created_at, updated_by, updated_at,
		 selection, vote_days, bonus_points)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7::date, $8, $9, $10, TRUE, $11, $12, $11, $12,
		 CASE WHEN $13::int IS NULL THEN 'committee' ELSE 'vote' END, COALESCE($13::int, 3), $14)`,
		p.ID, p.TeamID, p.Name, p.Description, p.Cadence, p.StartOn, p.EndOn, p.Opened, p.ScopeUnitID, p.BadgeID, p.CreatedBy, p.CreatedAt,
		p.VoteDays, p.BonusPoints); err != nil {
		return errors.Wrap(err, "failed to add an award program")
	}
	if err = saveAwardCommittee(tx, p.ID, p.CommitteeIDs); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit an award program")
}

// UpdateAwardProgram changes a running program. wasOpened is the count the caller read: when a
// cycle opened since, nothing changes and it returns ErrAwardChanged.
func (s *SQLStore) UpdateAwardProgram(p AwardProgram, wasOpened int) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	var now struct {
		Opened int  `db:"opened"`
		Active bool `db:"active"`
	}
	err = tx.Get(&now, `SELECT opened, active FROM rr_award_programs WHERE id = $1 AND team_id = $2 FOR UPDATE`, p.ID, p.TeamID)
	switch {
	case err == sql.ErrNoRows:
		return ErrAwardNotFound
	case err != nil:
		return errors.Wrap(err, "failed to lock an award program")
	case !now.Active:
		return ErrAwardEnded
	case now.Opened != wasOpened:
		return ErrAwardChanged
	}
	if _, err = tx.Exec(`UPDATE rr_award_programs SET name = $2, description = $3, cadence = $4, start_on = $5::date, end_on = $6::date,
		opened = $7, scope_unit_id = $8, badge_id = $9, updated_by = $10, updated_at = $11,
		selection = CASE WHEN $12::int IS NULL THEN 'committee' ELSE 'vote' END, vote_days = COALESCE($12::int, vote_days), bonus_points = $13
		WHERE id = $1`,
		p.ID, p.Name, p.Description, p.Cadence, p.StartOn, p.EndOn, p.Opened, p.ScopeUnitID, p.BadgeID, p.UpdatedBy, p.UpdatedAt,
		p.VoteDays, p.BonusPoints); err != nil {
		return errors.Wrap(err, "failed to change an award program")
	}
	if err = saveAwardCommittee(tx, p.ID, p.CommitteeIDs); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit an award program")
}

// ChangeAwardCommittee replaces the committee of an ended program while one of its cycles is still
// open, so that someone can decide it. Without an open cycle it is ErrAwardEnded.
func (s *SQLStore) ChangeAwardCommittee(teamID, programID string, committeeIDs []string, by string, at int64) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	var open bool
	err = tx.Get(&open, `SELECT EXISTS (SELECT 1 FROM rr_award_cycles c WHERE c.program_id = p.id AND c.status = 'open')
		FROM rr_award_programs p WHERE p.id = $1 AND p.team_id = $2 FOR UPDATE OF p`, programID, teamID)
	switch {
	case err == sql.ErrNoRows:
		return ErrAwardNotFound
	case err != nil:
		return errors.Wrap(err, "failed to lock an award program")
	case !open:
		return ErrAwardEnded
	}
	if _, err = tx.Exec(`UPDATE rr_award_programs SET updated_by = $2, updated_at = $3 WHERE id = $1`, programID, by, at); err != nil {
		return errors.Wrap(err, "failed to change an award program")
	}
	if err = saveAwardCommittee(tx, programID, committeeIDs); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit an award committee")
}

func saveAwardCommittee(tx *sqlx.Tx, programID string, userIDs []string) error {
	if _, err := tx.Exec(`DELETE FROM rr_award_committee WHERE program_id = $1`, programID); err != nil {
		return errors.Wrap(err, "failed to clear an award committee")
	}
	_, err := tx.Exec(`INSERT INTO rr_award_committee (program_id, user_id) SELECT $1, unnest($2::text[])`, programID, pq.Array(userIDs))
	return errors.Wrap(err, "failed to save an award committee")
}

// EndAwardProgram stops a program: no cycle opens after. Ending it again changes nothing.
func (s *SQLStore) EndAwardProgram(teamID, id, by string, at int64) error {
	var found bool
	if err := s.db.Get(&found, `WITH ended AS (
			UPDATE rr_award_programs SET active = FALSE, updated_by = $3, updated_at = $4 WHERE id = $1 AND team_id = $2 AND active
		)
		SELECT EXISTS (SELECT 1 FROM rr_award_programs WHERE id = $1 AND team_id = $2)`, id, teamID, by, at); err != nil {
		return errors.Wrap(err, "failed to end an award program")
	}
	if !found {
		return ErrAwardNotFound
	}
	return nil
}

// OpenAwardCycle opens the cycle with the given dates, copying the program's current values. It
// returns false when the program ended, or its schedule or count is not what p says, so that of
// several callers one opens it (research R2).
func (s *SQLStore) OpenAwardCycle(p AwardProgram, dates AwardCycleDates, at int64) (bool, error) {
	res, err := s.db.Exec(`WITH program AS (
			UPDATE rr_award_programs SET opened = $6
			WHERE id = $1 AND active AND opened = $2 AND cadence = $3 AND start_on = $4::date AND end_on = $5::date
				AND (CASE WHEN selection = 'vote' THEN vote_days END) IS NOT DISTINCT FROM $12::int
				AND (selection = 'vote') = ($13::bigint IS NOT NULL)
			RETURNING id, team_id, name, description, scope_unit_id, badge_id, selection, bonus_points
		)
		INSERT INTO rr_award_cycles
			(id, program_id, team_id, name, description, scope_unit_id, badge_id, starts_on, ends_on, nominate_until, created_at,
			 selection, vote_until, bonus_points)
		SELECT $7, id, team_id, name, description, scope_unit_id, badge_id, $8::date, $9::date, $10, $11,
			selection, $13::bigint, bonus_points FROM program
		ON CONFLICT ON CONSTRAINT rr_award_cycles_start_key DO NOTHING`,
		p.ID, p.Opened, p.Cadence, p.StartOn, p.EndOn, dates.Opened,
		model.NewId(), dates.StartsOn, dates.EndsOn, dates.NominateUntil, at, p.VoteDays, dates.VoteUntil)
	if err != nil {
		return false, errors.Wrap(err, "failed to open an award cycle")
	}
	n, err := res.RowsAffected()
	return n == 1, errors.Wrap(err, "failed to open an award cycle")
}

// OpenAwardCycles lists the team's cycles not decided yet, the first to end first.
func (s *SQLStore) OpenAwardCycles(teamID string) ([]*AwardCycle, error) {
	cycles := []*AwardCycle{}
	err := s.db.Select(&cycles, awardCycleSelect+`WHERE c.team_id = $1 AND c.status = 'open'
		ORDER BY c.nominate_until, c.created_at, c.id`, teamID)
	return cycles, errors.Wrap(err, "failed to list open award cycles")
}

// AwardProgramCycles lists what an admin sees of the team's programs: each one's open cycles and
// the last finished one, newest first.
func (s *SQLStore) AwardProgramCycles(teamID string) ([]*AwardCycle, error) {
	cycles := []*AwardCycle{}
	err := s.db.Select(&cycles, awardCycleSelect+`WHERE c.team_id = $1 AND (c.status = 'open' OR c.id IN (
			SELECT DISTINCT ON (f.program_id) f.id FROM rr_award_cycles f
			WHERE f.team_id = $1 AND f.status <> 'open' ORDER BY f.program_id, f.starts_on DESC))
		ORDER BY c.starts_on DESC, c.id`, teamID)
	return cycles, errors.Wrap(err, "failed to list the cycles of award programs")
}

// AwardCycle returns a cycle, or ErrAwardNotFound.
func (s *SQLStore) AwardCycle(id string) (*AwardCycle, error) {
	var c AwardCycle
	err := s.db.Get(&c, awardCycleSelect+`WHERE c.id = $1`, id)
	if err == sql.ErrNoRows {
		return nil, ErrAwardNotFound
	}
	return &c, errors.Wrap(err, "failed to get an award cycle")
}

func validAwardStep(step string) error {
	switch step {
	case AwardStepAnnounced, AwardStepReminded, AwardStepNotified, AwardStepVoteAnnounced:
		return nil
	}
	return errors.Errorf("unknown award step %q", step)
}

// ClaimAwardStep records that a message of the cycle is about to be sent. It returns false when
// it was already claimed (research R4).
func (s *SQLStore) ClaimAwardStep(cycleID, step string, at int64) (bool, error) {
	if err := validAwardStep(step); err != nil {
		return false, err
	}
	res, err := s.db.Exec(`UPDATE rr_award_cycles SET `+step+` = $2 WHERE id = $1 AND `+step+` IS NULL`, cycleID, at)
	if err != nil {
		return false, errors.Wrap(err, "failed to claim an award message")
	}
	n, err := res.RowsAffected()
	return n == 1, errors.Wrap(err, "failed to claim an award message")
}

// ReleaseAwardStep takes back a claim whose message could not be sent.
func (s *SQLStore) ReleaseAwardStep(cycleID, step string) error {
	if err := validAwardStep(step); err != nil {
		return err
	}
	_, err := s.db.Exec(`UPDATE rr_award_cycles SET `+step+` = NULL WHERE id = $1`, cycleID)
	return errors.Wrap(err, "failed to release an award message")
}
