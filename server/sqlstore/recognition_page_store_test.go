package sqlstore

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// Tests for the panel's list query (specs/010-recognition-panel/data-model.md "목록 조회").

const (
	pageTeam  = "pageteamaaaaaaaaaaaaaaaaaa"
	pageOther = "pageotheraaaaaaaaaaaaaaaaa"
	pageAlice = "alicebbbbbbbbbbbbbbbbbbbbb"
	pageBob   = "bobbbbbbbbbbbbbbbbbbbbbbbb"
	pageCarol = "carolbbbbbbbbbbbbbbbbbbbbb"
)

// pageID makes a recognition ID that sorts by n.
func pageID(n int) string {
	return fmt.Sprintf("rec%023d", n)
}

type pageRecognition struct {
	n          int
	team       string
	sender     string
	recipients []string
	private    bool
	at         int64
	noPost     bool
	missing    bool
	values     []string
	org        map[string]RecipientOrg
}

// addPageRecognition stores a recognition as the send flow leaves it: public ones posted unless
// noPost, hidden when missing.
func addPageRecognition(t *testing.T, s *SQLStore, p pageRecognition) string {
	t.Helper()
	if p.team == "" {
		p.team = pageTeam
	}
	r := Recognition{
		ID: pageID(p.n), TeamID: p.team, SenderID: p.sender, Message: "thank you so much",
		Visibility: RecognitionPublic, CreatedAt: p.at, RecipientOrg: p.org,
	}
	if p.private {
		r.Visibility = RecognitionPrivate
	}
	require.NoError(t, s.CreateRecognition(r, p.recipients, p.values))
	if !p.private && !p.noPost {
		require.NoError(t, s.SetRecognitionPost(r.ID, "channelaaaaaaaaaaaaaaaaaaa", fmt.Sprintf("post%022d", p.n)))
	}
	if p.missing {
		require.NoError(t, s.MarkRecognitionPostMissing(r.ID, p.at+1))
	}
	return r.ID
}

func pageIDs(t *testing.T, s *SQLStore, f RecognitionPageFilter) []string {
	t.Helper()
	list, err := s.ListRecognitionPage(f)
	require.NoError(t, err)
	ids := []string{}
	for _, r := range list {
		ids = append(ids, r.ID)
	}
	return ids
}

func TestListRecognitionPageByTab(t *testing.T) {
	s := newTestStore(t)
	addPageRecognition(t, s, pageRecognition{n: 1, sender: pageAlice, recipients: []string{pageBob}, at: 10})
	addPageRecognition(t, s, pageRecognition{n: 2, sender: pageAlice, recipients: []string{pageBob}, private: true, at: 20})
	addPageRecognition(t, s, pageRecognition{n: 3, sender: pageBob, recipients: []string{pageCarol}, at: 30})
	addPageRecognition(t, s, pageRecognition{n: 4, sender: pageCarol, recipients: []string{pageAlice, pageBob}, at: 40})
	addPageRecognition(t, s, pageRecognition{n: 5, team: pageOther, sender: pageAlice, recipients: []string{pageBob}, at: 50})

	all := RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabAll, Limit: 50}
	require.Equal(t, []string{pageID(4), pageID(3), pageID(1)}, pageIDs(t, s, all), "public ones of the team, newest first")

	received := RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabReceived, UserID: pageBob, Limit: 50}
	require.Equal(t, []string{pageID(4), pageID(2), pageID(1)}, pageIDs(t, s, received), "public and thank-you messages Bob received")

	sent := RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabSent, UserID: pageAlice, Limit: 50}
	require.Equal(t, []string{pageID(2), pageID(1)}, pageIDs(t, s, sent), "what Alice sent in this team only")
}

func TestListRecognitionPageHidesWhatCardsHide(t *testing.T) {
	s := newTestStore(t)
	addPageRecognition(t, s, pageRecognition{n: 1, sender: pageAlice, recipients: []string{pageBob}, at: 10})
	addPageRecognition(t, s, pageRecognition{n: 2, sender: pageAlice, recipients: []string{pageBob}, at: 20, noPost: true})
	addPageRecognition(t, s, pageRecognition{n: 3, sender: pageAlice, recipients: []string{pageBob}, at: 30, missing: true})
	addPageRecognition(t, s, pageRecognition{n: 4, sender: pageAlice, recipients: []string{pageBob}, private: true, at: 40})

	for _, tab := range []string{RecognitionTabReceived, RecognitionTabSent} {
		user := pageBob
		if tab == RecognitionTabSent {
			user = pageAlice
		}
		f := RecognitionPageFilter{TeamID: pageTeam, Tab: tab, UserID: user, Limit: 50}
		require.Equal(t, []string{pageID(4), pageID(1)}, pageIDs(t, s, f), tab)
	}
	require.Equal(t, []string{pageID(1)}, pageIDs(t, s, RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabAll, Limit: 50}))
}

func TestListRecognitionPageCursor(t *testing.T) {
	s := newTestStore(t)
	// Three recognitions share a time and straddle the page boundary.
	for n, at := range map[int]int64{1: 10, 2: 20, 3: 20, 4: 20, 5: 30} {
		addPageRecognition(t, s, pageRecognition{n: n, sender: pageAlice, recipients: []string{pageBob}, at: at})
	}
	f := RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabAll, Limit: 2}

	first := pageIDs(t, s, f)
	require.Equal(t, []string{pageID(5), pageID(4)}, first)

	f.Before = &RecognitionCursor{CreatedAt: 20, ID: pageID(4)}
	// A recognition sent after the first page must not shift the next one.
	addPageRecognition(t, s, pageRecognition{n: 6, sender: pageAlice, recipients: []string{pageBob}, at: 40})
	require.Equal(t, []string{pageID(3), pageID(2)}, pageIDs(t, s, f))

	f.Before = &RecognitionCursor{CreatedAt: 20, ID: pageID(2)}
	require.Equal(t, []string{pageID(1)}, pageIDs(t, s, f))

	f.Before = &RecognitionCursor{CreatedAt: 10, ID: pageID(1)}
	require.Empty(t, pageIDs(t, s, f))
}

func TestListRecognitionPageFillsRecipientsAndValues(t *testing.T) {
	s := newTestStore(t)
	fire := addValue(t, s, pageTeam, "주도성")
	team := addValue(t, s, pageTeam, "협업")
	addPageRecognition(t, s, pageRecognition{n: 1, sender: pageAlice, recipients: []string{pageCarol, pageBob}, at: 10, values: []string{team.ID, fire.ID}})
	addPageRecognition(t, s, pageRecognition{n: 2, sender: pageAlice, recipients: []string{pageBob}, at: 20})

	list, err := s.ListRecognitionPage(RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabAll, Limit: 50})
	require.NoError(t, err)
	require.Len(t, list, 2)
	for _, r := range list {
		want, err := s.GetRecognition(r.ID)
		require.NoError(t, err)
		require.Equal(t, want, r, "the same recognition GetRecognition returns")
	}
	require.Equal(t, []string{}, list[0].ValueIDs)
}

func TestListRecognitionPageRejectsBadFilters(t *testing.T) {
	s := newTestStore(t)
	for name, f := range map[string]RecognitionPageFilter{
		"unknown tab":              {TeamID: pageTeam, Tab: "mine", Limit: 20},
		"received without user":    {TeamID: pageTeam, Tab: RecognitionTabReceived, Limit: 20},
		"sent without user":        {TeamID: pageTeam, Tab: RecognitionTabSent, Limit: 20},
		"no team":                  {Tab: RecognitionTabAll, Limit: 20},
		"department without units": {TeamID: pageTeam, Tab: RecognitionTabDepartment, Limit: 20},
		"zero limit":               {TeamID: pageTeam, Tab: RecognitionTabAll, Limit: 0},
		"limit too big":            {TeamID: pageTeam, Tab: RecognitionTabAll, Limit: 101},
	} {
		_, err := s.ListRecognitionPage(f)
		require.ErrorIs(t, err, ErrInvalidRecognitionPage, name)
	}
}

// units records the sender's and every recipient's unit.
func units(sender, recipient string) map[string]RecipientOrg {
	rec := RecipientOrg{Relation: RelationUnknown}
	if sender != "" {
		rec.SenderUnitID = &sender
	}
	if recipient != "" {
		rec.RecipientUnitID = &recipient
	}
	return map[string]RecipientOrg{pageBob: rec, pageCarol: rec}
}

func TestListRecognitionPageDepartment(t *testing.T) {
	s := newTestStore(t)
	addPageRecognition(t, s, pageRecognition{n: 1, sender: pageAlice, recipients: []string{pageBob}, at: 10, org: units("dev", "dev")})
	addPageRecognition(t, s, pageRecognition{n: 2, sender: pageAlice, recipients: []string{pageBob}, at: 20, org: units("sales", "dev")})
	addPageRecognition(t, s, pageRecognition{n: 3, sender: pageAlice, recipients: []string{pageBob}, at: 30, org: units("dev", "sales")})
	addPageRecognition(t, s, pageRecognition{n: 4, sender: pageAlice, recipients: []string{pageBob}, at: 40, org: units("sales", "sales")})
	addPageRecognition(t, s, pageRecognition{n: 5, sender: pageAlice, recipients: []string{pageBob}, at: 50, org: units("dev", "dev"), private: true})
	addPageRecognition(t, s, pageRecognition{n: 6, sender: pageAlice, recipients: []string{pageBob}, at: 60, org: units("dev", "dev"), missing: true})
	addPageRecognition(t, s, pageRecognition{n: 7, sender: pageAlice, recipients: []string{pageBob}, at: 70})
	addPageRecognition(t, s, pageRecognition{n: 8, sender: pageAlice, recipients: []string{pageBob}, at: 80, org: units("ops", "")})
	addPageRecognition(t, s, pageRecognition{n: 9, team: pageOther, sender: pageAlice, recipients: []string{pageBob}, at: 90, org: units("dev", "dev")})

	dev := RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabDepartment, UnitIDs: []string{"dev"}, Limit: 50}
	require.Equal(t, []string{pageID(3), pageID(2), pageID(1)}, pageIDs(t, s, dev),
		"public ones the unit received or sent, without thank-you messages, hidden cards or other teams")

	division := RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabDepartment, UnitIDs: []string{"dev", "ops"}, Limit: 50}
	require.Equal(t, []string{pageID(8), pageID(3), pageID(2), pageID(1)}, pageIDs(t, s, division))

	division.Limit, division.Before = 1, &RecognitionCursor{CreatedAt: 30, ID: pageID(3)}
	require.Equal(t, []string{pageID(2)}, pageIDs(t, s, division), "the cursor works as on other tabs")
}
