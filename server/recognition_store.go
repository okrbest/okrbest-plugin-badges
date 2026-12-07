package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// RecognitionStore holds team recognition settings and company values.
type RecognitionStore interface {
	GetTeamRecognitionSettings(teamID string) (*sqlstore.TeamRecognitionSettings, error)
	SaveTeamRecognitionSettings(settings *sqlstore.TeamRecognitionSettings) error
}

func (s *sqlStoreAdapter) GetTeamRecognitionSettings(teamID string) (*sqlstore.TeamRecognitionSettings, error) {
	return s.sql.GetTeamRecognitionSettings(teamID)
}

func (s *sqlStoreAdapter) SaveTeamRecognitionSettings(settings *sqlstore.TeamRecognitionSettings) error {
	return s.sql.SaveTeamRecognitionSettings(settings)
}
