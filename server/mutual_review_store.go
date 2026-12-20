package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// MutualReviewStore reads the pairs of people who sent each other points and keeps an admin's
// reviews of them (specs/021-abuse-review/data-model.md). UserA is always the smaller ID.
type MutualReviewStore interface {
	ListMutualPairs(teamID string, since int64, after *sqlstore.MutualCursor, limit int) ([]*sqlstore.MutualPair, error)
	ListMutualRecognitions(teamID, userA, userB string, since, throughAt int64, before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.MutualRecognition, error)
	// CheckMutualPair and ReviewMutualPair return sqlstore.ErrMutualAlreadyReviewed or
	// sqlstore.ErrMutualNotListed when there is nothing to review.
	CheckMutualPair(teamID, userA, userB string, since, throughAt int64) error
	ReviewMutualPair(req sqlstore.MutualReviewRequest) error
}

func (s *sqlStoreAdapter) ListMutualPairs(teamID string, since int64, after *sqlstore.MutualCursor, limit int) ([]*sqlstore.MutualPair, error) {
	return s.sql.ListMutualPairs(teamID, since, after, limit)
}

func (s *sqlStoreAdapter) ListMutualRecognitions(teamID, userA, userB string, since, throughAt int64, before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.MutualRecognition, error) {
	return s.sql.ListMutualRecognitions(teamID, userA, userB, since, throughAt, before, limit)
}

func (s *sqlStoreAdapter) CheckMutualPair(teamID, userA, userB string, since, throughAt int64) error {
	return s.sql.CheckMutualPair(teamID, userA, userB, since, throughAt)
}

func (s *sqlStoreAdapter) ReviewMutualPair(req sqlstore.MutualReviewRequest) error {
	return s.sql.ReviewMutualPair(req)
}
