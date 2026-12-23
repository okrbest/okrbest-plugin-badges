package main

import (
	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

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
	// DeleteRecognition and CancelRecognition give the points back only while the recognition is
	// within window (0: no check) by the database clock, else sqlstore.ErrEditWindowClosed.
	DeleteRecognition(id string, window int64) error
	GetRecognition(id string) (*sqlstore.Recognition, error)
	ListRecognitionPage(f sqlstore.RecognitionPageFilter) ([]*sqlstore.Recognition, error)

	MarkRecognitionPostMissing(id string, at int64) error
	AddRecognitionPost(recognitionID, postID, kind, userID string) error
	DeleteRecognitionPost(postID string) error
	ListRecognitionPosts(recognitionID string) ([]*sqlstore.RecognitionPost, error)
	FindRecognitionPost(recognitionID, kind, userID string) (*sqlstore.RecognitionPost, error)
	GetRecognitionPost(postID string) (*sqlstore.RecognitionPost, error)
	AddCosign(recognitionID, userID string, at int64) (bool, error)
	RemoveCosign(recognitionID, userID string) (bool, error)
	HasCosigned(recognitionID, userID string) (bool, error)
	GetCosignSummary(recognitionID string) (*sqlstore.CosignSummary, error)
	UpdateRecognitionContent(id, message string, valueIDs []string) error
	CancelRecognition(id string, window int64) error
	GrantRecognitionBadge(badgeID badgesmodel.BadgeID, userID, grantedBy, recognitionID string, at int64) (bool, error)

	OrgProfiles(teamID string, userIDs []string) ([]sqlstore.OrgProfile, error)
	OrgUnits(teamID string) ([]sqlstore.OrgUnit, error)
	OrgPositions(teamID string) ([]sqlstore.OrgPosition, error)
	LeaderDutyIDs(teamID string) ([]string, error)
	SaveTeamRecognitionSettingsWithLeaders(settings *sqlstore.TeamRecognitionSettings, dutyIDs *[]string) error

	NotificationStore
	WeeklyStore
	CelebrationStore
	PointsStore
	RewardStore
	AuditStore
	SettlementStore
	MutualReviewStore
	DepartedStore
	AwardStore
	FeedbackStore
	AnalyticsStore
	CultureStore
}

func (s *sqlStoreAdapter) OrgProfiles(teamID string, userIDs []string) ([]sqlstore.OrgProfile, error) {
	return s.sql.OrgProfiles(teamID, userIDs)
}

func (s *sqlStoreAdapter) OrgUnits(teamID string) ([]sqlstore.OrgUnit, error) {
	return s.sql.OrgUnits(teamID)
}

func (s *sqlStoreAdapter) OrgPositions(teamID string) ([]sqlstore.OrgPosition, error) {
	return s.sql.OrgPositions(teamID)
}

func (s *sqlStoreAdapter) LeaderDutyIDs(teamID string) ([]string, error) {
	return s.sql.LeaderDutyIDs(teamID)
}

func (s *sqlStoreAdapter) SaveTeamRecognitionSettingsWithLeaders(settings *sqlstore.TeamRecognitionSettings, dutyIDs *[]string) error {
	return s.sql.SaveTeamRecognitionSettingsWithLeaders(settings, dutyIDs)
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

func (s *sqlStoreAdapter) DeleteRecognition(id string, window int64) error {
	return s.sql.DeleteRecognition(id, window)
}

func (s *sqlStoreAdapter) GetRecognition(id string) (*sqlstore.Recognition, error) {
	return s.sql.GetRecognition(id)
}

func (s *sqlStoreAdapter) ListRecognitionPage(f sqlstore.RecognitionPageFilter) ([]*sqlstore.Recognition, error) {
	return s.sql.ListRecognitionPage(f)
}

func (s *sqlStoreAdapter) MarkRecognitionPostMissing(id string, at int64) error {
	return s.sql.MarkRecognitionPostMissing(id, at)
}

func (s *sqlStoreAdapter) AddRecognitionPost(recognitionID, postID, kind, userID string) error {
	return s.sql.AddRecognitionPost(recognitionID, postID, kind, userID)
}

func (s *sqlStoreAdapter) DeleteRecognitionPost(postID string) error {
	return s.sql.DeleteRecognitionPost(postID)
}

func (s *sqlStoreAdapter) ListRecognitionPosts(recognitionID string) ([]*sqlstore.RecognitionPost, error) {
	return s.sql.ListRecognitionPosts(recognitionID)
}

func (s *sqlStoreAdapter) FindRecognitionPost(recognitionID, kind, userID string) (*sqlstore.RecognitionPost, error) {
	return s.sql.FindRecognitionPost(recognitionID, kind, userID)
}

func (s *sqlStoreAdapter) GetRecognitionPost(postID string) (*sqlstore.RecognitionPost, error) {
	return s.sql.GetRecognitionPost(postID)
}

func (s *sqlStoreAdapter) AddCosign(recognitionID, userID string, at int64) (bool, error) {
	return s.sql.AddCosign(recognitionID, userID, at)
}

func (s *sqlStoreAdapter) RemoveCosign(recognitionID, userID string) (bool, error) {
	return s.sql.RemoveCosign(recognitionID, userID)
}

func (s *sqlStoreAdapter) HasCosigned(recognitionID, userID string) (bool, error) {
	return s.sql.HasCosigned(recognitionID, userID)
}

func (s *sqlStoreAdapter) GetCosignSummary(recognitionID string) (*sqlstore.CosignSummary, error) {
	return s.sql.GetCosignSummary(recognitionID)
}

func (s *sqlStoreAdapter) UpdateRecognitionContent(id, message string, valueIDs []string) error {
	return s.sql.UpdateRecognitionContent(id, message, valueIDs)
}

func (s *sqlStoreAdapter) CancelRecognition(id string, window int64) error {
	return s.sql.CancelRecognition(id, window)
}

func (s *sqlStoreAdapter) GrantRecognitionBadge(badgeID badgesmodel.BadgeID, userID, grantedBy, recognitionID string, at int64) (bool, error) {
	return s.sql.GrantRecognitionBadge(badgeID, userID, grantedBy, recognitionID, at)
}
