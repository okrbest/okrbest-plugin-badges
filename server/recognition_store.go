package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// RecognitionStore holds team recognition settings, company values and recognitions.
type RecognitionStore interface {
	GetTeamRecognitionSettings(teamID string) (*sqlstore.TeamRecognitionSettings, error)
	SaveTeamRecognitionSettings(settings *sqlstore.TeamRecognitionSettings) error

	ListCompanyValues(teamID string, includeInactive bool) ([]*sqlstore.CompanyValue, error)
	GetCompanyValue(id string) (*sqlstore.CompanyValue, error)
	AddCompanyValue(v *sqlstore.CompanyValue) (*sqlstore.CompanyValue, error)
	UpdateCompanyValue(teamID, id string, patch sqlstore.CompanyValuePatch, updatedBy string, updatedAt int64) (*sqlstore.CompanyValue, error)
	ReorderCompanyValues(teamID string, ids []string) error

	CreateRecognition(r sqlstore.Recognition, recipientIDs, valueIDs []string) error
	SetRecognitionPost(id, channelID, postID string) error
	DeleteRecognition(id string) error
	GetRecognition(id string) (*sqlstore.Recognition, error)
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

func (s *sqlStoreAdapter) CreateRecognition(r sqlstore.Recognition, recipientIDs, valueIDs []string) error {
	return s.sql.CreateRecognition(r, recipientIDs, valueIDs)
}

func (s *sqlStoreAdapter) SetRecognitionPost(id, channelID, postID string) error {
	return s.sql.SetRecognitionPost(id, channelID, postID)
}

func (s *sqlStoreAdapter) DeleteRecognition(id string) error {
	return s.sql.DeleteRecognition(id)
}

func (s *sqlStoreAdapter) GetRecognition(id string) (*sqlstore.Recognition, error) {
	return s.sql.GetRecognition(id)
}
