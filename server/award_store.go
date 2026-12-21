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

	// SaveNomination and DeleteNomination return sqlstore.ErrAwardClosed once nominations ended.
	SaveNomination(n sqlstore.Nomination) error
	DeleteNomination(cycleID, nominatorID string) error
	NominationsBy(nominatorID string, cycleIDs []string) (map[string]*sqlstore.Nomination, error)
	AwardNominations(cycleID string) ([]*sqlstore.Nomination, error)

	// SaveVote and DeleteVote return sqlstore.ErrAwardNotVoting outside the vote; SaveVote returns
	// ErrAwardCandidateInvalid for someone not nominated or the voter (specs/024-award-voting).
	SaveVote(v sqlstore.AwardVote) error
	DeleteVote(cycleID, voterID string) error
	VotesBy(voterID string, cycleIDs []string) (map[string]string, error)
	AwardCandidates(cycleID string) ([]string, error)
	AwardVoteCounts(cycleID string) (map[string]int, error)
	// EndedAwardVoteCounts is AwardVoteCounts once the vote ended by the database's clock, else nil.
	EndedAwardVoteCounts(cycleID string) (map[string]int, error)
	AwardVoters(cycleIDs []string) (map[string]int, error)

	// DecideAwardCycle returns sqlstore.ErrAwardStillOpen, ErrAwardDecided or ErrAwardWinnersInvalid
	// when it changed nothing.
	DecideAwardCycle(cycleID, by string, winnerIDs []string, at int64) error
	CloseEmptyAwardCycle(cycleID string, at int64) (bool, error)
	AwardWinners(cycleIDs []string) ([]*sqlstore.AwardWinner, error)
	FinishedAwardCycles(teamID string, all bool, userID string, limit int) ([]*sqlstore.AwardCycle, error)
	ChangeAwardCommittee(teamID, programID string, committeeIDs []string, by string, at int64) error
	UnpostedAwardCycles(teamID string) ([]*sqlstore.AwardCycle, error)
	MarkAwardPosted(recognitionID string, at int64) error
	RecognitionBadgeGiven(recognitionID, userID string) (bool, error)
	// RecognitionAward returns "" for a recognition that is not an award's card.
	RecognitionAward(recognitionID string) (string, error)
	// RecognitionAwardBonus returns the bonus paid with the award, or 0 (specs/024-award-voting R8).
	RecognitionAwardBonus(recognitionID string) (int, error)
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

func (s *sqlStoreAdapter) SaveNomination(n sqlstore.Nomination) error { return s.sql.SaveNomination(n) }

func (s *sqlStoreAdapter) DeleteNomination(cycleID, nominatorID string) error {
	return s.sql.DeleteNomination(cycleID, nominatorID)
}

func (s *sqlStoreAdapter) NominationsBy(nominatorID string, cycleIDs []string) (map[string]*sqlstore.Nomination, error) {
	return s.sql.NominationsBy(nominatorID, cycleIDs)
}

func (s *sqlStoreAdapter) AwardNominations(cycleID string) ([]*sqlstore.Nomination, error) {
	return s.sql.AwardNominations(cycleID)
}

func (s *sqlStoreAdapter) DecideAwardCycle(cycleID, by string, winnerIDs []string, at int64) error {
	return s.sql.DecideAwardCycle(cycleID, by, winnerIDs, at)
}

func (s *sqlStoreAdapter) CloseEmptyAwardCycle(cycleID string, at int64) (bool, error) {
	return s.sql.CloseEmptyAwardCycle(cycleID, at)
}

func (s *sqlStoreAdapter) AwardWinners(cycleIDs []string) ([]*sqlstore.AwardWinner, error) {
	return s.sql.AwardWinners(cycleIDs)
}

func (s *sqlStoreAdapter) UnpostedAwardCycles(teamID string) ([]*sqlstore.AwardCycle, error) {
	return s.sql.UnpostedAwardCycles(teamID)
}

func (s *sqlStoreAdapter) MarkAwardPosted(recognitionID string, at int64) error {
	return s.sql.MarkAwardPosted(recognitionID, at)
}

func (s *sqlStoreAdapter) RecognitionBadgeGiven(recognitionID, userID string) (bool, error) {
	return s.sql.RecognitionBadgeGiven(recognitionID, userID)
}

func (s *sqlStoreAdapter) RecognitionAward(recognitionID string) (string, error) {
	return s.sql.RecognitionAward(recognitionID)
}

func (s *sqlStoreAdapter) RecognitionAwardBonus(recognitionID string) (int, error) {
	return s.sql.RecognitionAwardBonus(recognitionID)
}

func (s *sqlStoreAdapter) FinishedAwardCycles(teamID string, all bool, userID string, limit int) ([]*sqlstore.AwardCycle, error) {
	return s.sql.FinishedAwardCycles(teamID, all, userID, limit)
}

func (s *sqlStoreAdapter) ChangeAwardCommittee(teamID, programID string, committeeIDs []string, by string, at int64) error {
	return s.sql.ChangeAwardCommittee(teamID, programID, committeeIDs, by, at)
}

func (s *sqlStoreAdapter) SaveVote(v sqlstore.AwardVote) error {
	return s.sql.SaveVote(v)
}

func (s *sqlStoreAdapter) DeleteVote(cycleID, voterID string) error {
	return s.sql.DeleteVote(cycleID, voterID)
}

func (s *sqlStoreAdapter) VotesBy(voterID string, cycleIDs []string) (map[string]string, error) {
	return s.sql.VotesBy(voterID, cycleIDs)
}

func (s *sqlStoreAdapter) AwardCandidates(cycleID string) ([]string, error) {
	return s.sql.AwardCandidates(cycleID)
}

func (s *sqlStoreAdapter) AwardVoteCounts(cycleID string) (map[string]int, error) {
	return s.sql.AwardVoteCounts(cycleID)
}

func (s *sqlStoreAdapter) EndedAwardVoteCounts(cycleID string) (map[string]int, error) {
	return s.sql.EndedAwardVoteCounts(cycleID)
}

func (s *sqlStoreAdapter) AwardVoters(cycleIDs []string) (map[string]int, error) {
	return s.sql.AwardVoters(cycleIDs)
}
