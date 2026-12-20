package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// AwardStore keeps award programs, cycles, nominations and winners
// (specs/023-award-programs/data-model.md).
type AwardStore interface {
	AwardPrograms(teamID string) ([]*sqlstore.AwardProgram, error)
	// AwardProgram returns sqlstore.ErrAwardNotFound for another team's program too.
	AwardProgram(teamID, id string) (*sqlstore.AwardProgram, error)
	CreateAwardProgram(p sqlstore.AwardProgram) error
	// UpdateAwardProgram returns sqlstore.ErrAwardNotFound, ErrAwardEnded or ErrAwardChanged when
	// it changed nothing.
	UpdateAwardProgram(p sqlstore.AwardProgram, wasOpened int) error
	EndAwardProgram(teamID, id, by string, at int64) error

	OpenAwardCycle(p sqlstore.AwardProgram, dates sqlstore.AwardCycleDates, at int64) (bool, error)
	OpenAwardCycles(teamID string) ([]*sqlstore.AwardCycle, error)
	AwardProgramCycles(teamID string) ([]*sqlstore.AwardCycle, error)
	AwardCycle(id string) (*sqlstore.AwardCycle, error)
	ClaimAwardStep(cycleID, step string, at int64) (bool, error)
	ReleaseAwardStep(cycleID, step string) error
}

func (s *sqlStoreAdapter) AwardPrograms(teamID string) ([]*sqlstore.AwardProgram, error) {
	return s.sql.AwardPrograms(teamID)
}

func (s *sqlStoreAdapter) AwardProgram(teamID, id string) (*sqlstore.AwardProgram, error) {
	return s.sql.AwardProgram(teamID, id)
}

func (s *sqlStoreAdapter) CreateAwardProgram(p sqlstore.AwardProgram) error {
	return s.sql.CreateAwardProgram(p)
}

func (s *sqlStoreAdapter) UpdateAwardProgram(p sqlstore.AwardProgram, wasOpened int) error {
	return s.sql.UpdateAwardProgram(p, wasOpened)
}

func (s *sqlStoreAdapter) EndAwardProgram(teamID, id, by string, at int64) error {
	return s.sql.EndAwardProgram(teamID, id, by, at)
}

func (s *sqlStoreAdapter) OpenAwardCycle(p sqlstore.AwardProgram, dates sqlstore.AwardCycleDates, at int64) (bool, error) {
	return s.sql.OpenAwardCycle(p, dates, at)
}

func (s *sqlStoreAdapter) OpenAwardCycles(teamID string) ([]*sqlstore.AwardCycle, error) {
	return s.sql.OpenAwardCycles(teamID)
}

func (s *sqlStoreAdapter) AwardProgramCycles(teamID string) ([]*sqlstore.AwardCycle, error) {
	return s.sql.AwardProgramCycles(teamID)
}

func (s *sqlStoreAdapter) AwardCycle(id string) (*sqlstore.AwardCycle, error) {
	return s.sql.AwardCycle(id)
}

func (s *sqlStoreAdapter) ClaimAwardStep(cycleID, step string, at int64) (bool, error) {
	return s.sql.ClaimAwardStep(cycleID, step, at)
}

func (s *sqlStoreAdapter) ReleaseAwardStep(cycleID, step string) error {
	return s.sql.ReleaseAwardStep(cycleID, step)
}
