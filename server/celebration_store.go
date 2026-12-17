package main

import (
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// CelebrationStore holds the birthday and work anniversary data of 016 (specs/016-celebrations/data-model.md).
type CelebrationStore interface {
	CelebrationProfiles(teamID string) ([]sqlstore.CelebrationProfile, error)
	CelebrationProfile(teamID, userID string) (*sqlstore.CelebrationProfile, error)
	SaveCelebrationProfile(p sqlstore.CelebrationProfile) error
	DeleteCelebrationProfile(teamID, userID string) error
	// SaveCelebrationProfiles saves an import in one transaction.
	SaveCelebrationProfiles(profiles []sqlstore.CelebrationProfile) error
	// CelebrationCSVUsers finds the people an import names, by lowercase username and email.
	CelebrationCSVUsers(teamID string, usernames, emails []string) ([]sqlstore.CelebrationCSVUser, error)
	// CelebrationManagerIDs lists the team's HR managers, who may have left (research R6).
	CelebrationManagerIDs(teamID string) ([]string, error)
	// CelebrationPeople lists the team's members who can be celebrated, with their own settings.
	CelebrationPeople(teamID, preferenceCategory string) ([]sqlstore.CelebrationPerson, error)

	// Card records: one card per person, kind and year in a team (research R2).
	ClaimCelebrationPost(key sqlstore.CelebrationPostKey, date string, now int64) (bool, error)
	MarkCelebrationPosted(key sqlstore.CelebrationPostKey, postID string) error
	ReleaseCelebrationPost(key sqlstore.CelebrationPostKey) error
	PendingCelebrationPostsBetween(from, to int64) ([]sqlstore.CelebrationPostKey, error)
	DeleteCelebrationPostsBefore(cutoff int64) error
	CelebrationPostKeysFor(teamID string, fromYear, toYear int) ([]sqlstore.CelebrationPostKey, error)
}

func (s *sqlStoreAdapter) CelebrationProfiles(teamID string) ([]sqlstore.CelebrationProfile, error) {
	return s.sql.CelebrationProfiles(teamID)
}

func (s *sqlStoreAdapter) CelebrationProfile(teamID, userID string) (*sqlstore.CelebrationProfile, error) {
	return s.sql.CelebrationProfile(teamID, userID)
}

func (s *sqlStoreAdapter) SaveCelebrationProfile(p sqlstore.CelebrationProfile) error {
	return s.sql.SaveCelebrationProfile(p)
}

func (s *sqlStoreAdapter) DeleteCelebrationProfile(teamID, userID string) error {
	return s.sql.DeleteCelebrationProfile(teamID, userID)
}

func (s *sqlStoreAdapter) CelebrationPeople(teamID, preferenceCategory string) ([]sqlstore.CelebrationPerson, error) {
	return s.sql.CelebrationPeople(teamID, preferenceCategory)
}

func (s *sqlStoreAdapter) ClaimCelebrationPost(key sqlstore.CelebrationPostKey, date string, now int64) (bool, error) {
	return s.sql.ClaimCelebrationPost(key, date, now)
}

func (s *sqlStoreAdapter) MarkCelebrationPosted(key sqlstore.CelebrationPostKey, postID string) error {
	return s.sql.MarkCelebrationPosted(key, postID)
}

func (s *sqlStoreAdapter) ReleaseCelebrationPost(key sqlstore.CelebrationPostKey) error {
	return s.sql.ReleaseCelebrationPost(key)
}

func (s *sqlStoreAdapter) PendingCelebrationPostsBetween(from, to int64) ([]sqlstore.CelebrationPostKey, error) {
	return s.sql.PendingCelebrationPostsBetween(from, to)
}

func (s *sqlStoreAdapter) CelebrationPostKeysFor(teamID string, fromYear, toYear int) ([]sqlstore.CelebrationPostKey, error) {
	return s.sql.CelebrationPostKeysFor(teamID, fromYear, toYear)
}

func (s *sqlStoreAdapter) DeleteCelebrationPostsBefore(cutoff int64) error {
	return s.sql.DeleteCelebrationPostsBefore(cutoff)
}

func (s *sqlStoreAdapter) CelebrationManagerIDs(teamID string) ([]string, error) {
	return s.sql.CelebrationManagerIDs(teamID)
}

func (s *sqlStoreAdapter) SaveCelebrationProfiles(profiles []sqlstore.CelebrationProfile) error {
	return s.sql.SaveCelebrationProfiles(profiles)
}

func (s *sqlStoreAdapter) CelebrationCSVUsers(teamID string, usernames, emails []string) ([]sqlstore.CelebrationCSVUser, error) {
	return s.sql.CelebrationCSVUsers(teamID, usernames, emails)
}
