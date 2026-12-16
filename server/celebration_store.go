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
	// CelebrationPeople lists the team's members who can be celebrated, with their own settings.
	CelebrationPeople(teamID, preferenceCategory string) ([]sqlstore.CelebrationPerson, error)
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
