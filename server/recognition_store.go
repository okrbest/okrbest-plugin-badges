package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// RecognitionStore holds team recognition settings and company values.
type RecognitionStore interface {
	GetTeamRecognitionSettings(teamID string) (*sqlstore.TeamRecognitionSettings, error)
	SaveTeamRecognitionSettings(settings *sqlstore.TeamRecognitionSettings) error

	ListCompanyValues(teamID string, includeInactive bool) ([]*sqlstore.CompanyValue, error)
	GetCompanyValue(id string) (*sqlstore.CompanyValue, error)
	AddCompanyValue(v *sqlstore.CompanyValue) (*sqlstore.CompanyValue, error)
	UpdateCompanyValue(teamID, id string, patch sqlstore.CompanyValuePatch, updatedBy string, updatedAt int64) (*sqlstore.CompanyValue, error)
	ReorderCompanyValues(teamID string, ids []string) error
}

func (s *sqlStoreAdapter) GetTeamRecognitionSettings(teamID string) (*sqlstore.TeamRecognitionSettings, error) {
	return s.sql.GetTeamRecognitionSettings(teamID)
}

func (s *sqlStoreAdapter) SaveTeamRecognitionSettings(settings *sqlstore.TeamRecognitionSettings) error {
	return s.sql.SaveTeamRecognitionSettings(settings)
}

func (s *sqlStoreAdapter) ListCompanyValues(teamID string, includeInactive bool) ([]*sqlstore.CompanyValue, error) {
	return s.sql.ListCompanyValues(teamID, includeInactive)
}

func (s *sqlStoreAdapter) GetCompanyValue(id string) (*sqlstore.CompanyValue, error) {
	return s.sql.GetCompanyValue(id)
}

func (s *sqlStoreAdapter) AddCompanyValue(v *sqlstore.CompanyValue) (*sqlstore.CompanyValue, error) {
	return s.sql.AddCompanyValue(v)
}

func (s *sqlStoreAdapter) UpdateCompanyValue(teamID, id string, patch sqlstore.CompanyValuePatch, updatedBy string, updatedAt int64) (*sqlstore.CompanyValue, error) {
	return s.sql.UpdateCompanyValue(teamID, id, patch, updatedBy, updatedAt)
}

func (s *sqlStoreAdapter) ReorderCompanyValues(teamID string, ids []string) error {
	return s.sql.ReorderCompanyValues(teamID, ids)
}
