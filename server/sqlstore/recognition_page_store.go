package sqlstore

import (
	"fmt"

	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// The panel's list query (specs/010-recognition-panel/data-model.md "목록 조회").

// Tabs of the recognition panel that list recognitions.
const (
	RecognitionTabAll      = "all"
	RecognitionTabReceived = "received"
	RecognitionTabSent     = "sent"
	// RecognitionTabDepartment lists public recognitions a unit in UnitIDs received or sent
	// (specs/012-org-adapter/research.md R6).
	RecognitionTabDepartment = "department"
)

// maxRecognitionPageLimit bounds one read of ListRecognitionPage.
const maxRecognitionPageLimit = 100

// ErrInvalidRecognitionPage reports a filter ListRecognitionPage cannot run.
var ErrInvalidRecognitionPage = errors.New("invalid recognition page filter")

// RecognitionCursor is the last recognition looked at, in (created_at, id) order.
type RecognitionCursor struct {
	CreatedAt int64
	ID        string
}

// RecognitionPageFilter chooses which recognitions a page lists.
type RecognitionPageFilter struct {
	TeamID string
	Tab    string
	// UserID is the recipient (received) or sender (sent).
	UserID string
	// UnitIDs is the viewer's unit scope (department). It must not be empty.
	UnitIDs []string
	// Before starts the page after this recognition; nil starts from the newest.
	Before *RecognitionCursor
	Limit  int
}

func (f RecognitionPageFilter) check() error {
	if f.TeamID == "" || f.Limit < 1 || f.Limit > maxRecognitionPageLimit {
		return ErrInvalidRecognitionPage
	}
	switch f.Tab {
	case RecognitionTabAll:
		return nil
	case RecognitionTabReceived, RecognitionTabSent:
		if f.UserID == "" {
			return ErrInvalidRecognitionPage
		}
		return nil
	case RecognitionTabDepartment:
		if len(f.UnitIDs) == 0 {
			return ErrInvalidRecognitionPage
		}
		return nil
	default:
		return ErrInvalidRecognitionPage
	}
}

// ListRecognitionPage returns up to Limit recognitions of the filter, newest first, with their
// recipients and values. It leaves out what cards hide: public recognitions without a card or
// whose card was deleted after the edit window. Canceled recognitions have no rows.
func (s *SQLStore) ListRecognitionPage(f RecognitionPageFilter) ([]*Recognition, error) {
	if err := f.check(); err != nil {
		return nil, err
	}
	query := s.builder.
		Select("id", "team_id", "sender_id", "message", "visibility", "channel_id", "post_id", "source_post_id",
			"created_at", "badge_id", "post_missing_at").
		From("rr_recognitions r").
		Where("r.team_id = ?", f.TeamID).
		Where("(r.visibility = ? OR (r.post_id IS NOT NULL AND r.post_id <> '' AND r.post_missing_at IS NULL))", RecognitionPrivate).
		OrderBy("r.created_at DESC", "r.id DESC").
		Suffix("LIMIT ?", f.Limit)
	switch f.Tab {
	case RecognitionTabAll:
		query = query.Where("r.visibility = ?", RecognitionPublic)
	case RecognitionTabReceived:
		query = query.Where("EXISTS (SELECT 1 FROM rr_recognition_recipients rr WHERE rr.recognition_id = r.id AND rr.user_id = ?)", f.UserID)
	case RecognitionTabSent:
		query = query.Where("r.sender_id = ?", f.UserID)
	case RecognitionTabDepartment:
		query = query.Where("r.visibility = ?", RecognitionPublic).
			Where(`EXISTS (SELECT 1 FROM rr_recognition_recipients rr WHERE rr.recognition_id = r.id
			        AND (rr.sender_unit_id = ANY(?) OR rr.recipient_unit_id = ANY(?)))`,
				pq.Array(f.UnitIDs), pq.Array(f.UnitIDs))
	}
	if f.Before != nil {
		query = query.Where("(r.created_at, r.id) < (?, ?)", f.Before.CreatedAt, f.Before.ID)
	}
	sqlText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "failed to build recognition page query")
	}

	list := []*Recognition{}
	if err := s.db.Select(&list, sqlText, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list recognitions")
	}
	if len(list) == 0 {
		return list, nil
	}

	ids := make([]string, 0, len(list))
	byID := map[string]*Recognition{}
	for _, r := range list {
		r.RecipientIDs, r.ValueIDs = []string{}, []string{}
		ids = append(ids, r.ID)
		byID[r.ID] = r
	}
	if err := s.fillRecognitionLinks(byID, ids, "rr_recognition_recipients", "user_id", func(r *Recognition, id string) {
		r.RecipientIDs = append(r.RecipientIDs, id)
	}); err != nil {
		return nil, err
	}
	if err := s.fillRecognitionLinks(byID, ids, "rr_recognition_values", "value_id", func(r *Recognition, id string) {
		r.ValueIDs = append(r.ValueIDs, id)
	}); err != nil {
		return nil, err
	}
	var points []struct {
		RecognitionID string `db:"recognition_id"`
		Points        int    `db:"points"`
	}
	if err := s.db.Select(&points,
		`SELECT recognition_id, MAX(points) AS points FROM rr_recognition_recipients
		 WHERE recognition_id = ANY($1) AND points > 0 GROUP BY recognition_id`, pq.Array(ids)); err != nil {
		return nil, errors.Wrap(err, "failed to read recognition points")
	}
	for _, row := range points {
		byID[row.RecognitionID].Points = row.Points
	}
	return list, nil
}

// fillRecognitionLinks reads column of table for every recognition in ids at once, in the order
// GetRecognition uses.
func (s *SQLStore) fillRecognitionLinks(byID map[string]*Recognition, ids []string, table, column string, add func(*Recognition, string)) error {
	var rows []struct {
		RecognitionID string `db:"recognition_id"`
		Linked        string `db:"linked"`
	}
	query := fmt.Sprintf(`SELECT recognition_id, %[2]s AS linked FROM %[1]s WHERE recognition_id = ANY($1) ORDER BY recognition_id, %[2]s`, table, column)
	if err := s.db.Select(&rows, query, pq.Array(ids)); err != nil {
		return errors.Wrapf(err, "failed to read %s", table)
	}
	for _, row := range rows {
		add(byID[row.RecognitionID], row.Linked)
	}
	return nil
}
