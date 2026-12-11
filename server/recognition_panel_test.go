package main

import (
	"fmt"
	"sort"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for assembling the panel's pages (specs/010-recognition-panel research R4·R6).

// ListRecognitionPage lists the stored recognitions the way the SQL store does.
func (m *memCardStore) ListRecognitionPage(f sqlstore.RecognitionPageFilter) ([]*sqlstore.Recognition, error) {
	list := []*sqlstore.Recognition{}
	for _, r := range m.recognitions {
		if r.TeamID != f.TeamID || !recognitionVisible(r) {
			continue
		}
		switch f.Tab {
		case sqlstore.RecognitionTabAll:
			if r.Visibility != sqlstore.RecognitionPublic {
				continue
			}
		case sqlstore.RecognitionTabReceived:
			if !isRecognitionRecipient(r, f.UserID) {
				continue
			}
		case sqlstore.RecognitionTabSent:
			if r.SenderID != f.UserID {
				continue
			}
		case sqlstore.RecognitionTabDepartment:
			if r.Visibility != sqlstore.RecognitionPublic || !recordedInUnits(r, f.UnitIDs) {
				continue
			}
		}
		if f.Before != nil && !recognitionBefore(r, *f.Before) {
			continue
		}
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool { return recognitionBefore(list[j], cursorOf(list[i])) })
	if len(list) > f.Limit {
		list = list[:f.Limit]
	}
	return list, nil
}

// recordedInUnits reports whether a recipient row of r records a sender or recipient unit in units.
func recordedInUnits(r *sqlstore.Recognition, units []string) bool {
	for _, rec := range r.RecipientOrg {
		for _, u := range units {
			if (rec.SenderUnitID != nil && *rec.SenderUnitID == u) || (rec.RecipientUnitID != nil && *rec.RecipientUnitID == u) {
				return true
			}
		}
	}
	return false
}

// recognitionBefore reports whether r comes after c in newest-first order.
func recognitionBefore(r *sqlstore.Recognition, c sqlstore.RecognitionCursor) bool {
	return r.CreatedAt < c.CreatedAt || (r.CreatedAt == c.CreatedAt && r.ID < c.ID)
}

func cursorOf(r *sqlstore.Recognition) sqlstore.RecognitionCursor {
	return sqlstore.RecognitionCursor{CreatedAt: r.CreatedAt, ID: r.ID}
}

// numberedRecognitions are n public recognitions in chPublic, newest first, one millisecond apart.
func numberedRecognitions(n int) []*sqlstore.Recognition {
	list := []*sqlstore.Recognition{}
	for i := n; i >= 1; i-- {
		r := publicRecognition()
		r.ID = fmt.Sprintf("rec%023d", i)
		r.CreatedAt = int64(1000 + i)
		list = append(list, r)
	}
	return list
}

// sliceReader reads from a newest-first slice the way ListRecognitionPage does, and counts reads.
type sliceReader struct {
	list  []*sqlstore.Recognition
	reads int
}

func (s *sliceReader) read(before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.Recognition, error) {
	s.reads++
	out := []*sqlstore.Recognition{}
	for _, r := range s.list {
		if before != nil && !recognitionBefore(r, *before) {
			continue
		}
		out = append(out, r)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func TestRecognitionCursor(t *testing.T) {
	c := sqlstore.RecognitionCursor{CreatedAt: 1765349000000, ID: model.NewId()}
	decoded, err := decodeRecognitionCursor(encodeRecognitionCursor(c))
	require.NoError(t, err)
	require.Equal(t, &c, decoded)

	decoded, err = decodeRecognitionCursor("")
	require.NoError(t, err)
	require.Nil(t, decoded, "no cursor starts from the newest")

	for _, bad := range []string{"x", "123", "_" + model.NewId(), "abc_" + model.NewId(), "-5_" + model.NewId(), "123_short", "123_" + model.NewId() + "_x"} {
		_, err := decodeRecognitionCursor(bad)
		require.ErrorIs(t, err, errInvalidRecognitionCursor, bad)
	}
}

func TestCollectRecognitionPageStopsWhenFull(t *testing.T) {
	src := &sliceReader{list: numberedRecognitions(25)}
	items, next, err := collectRecognitionPage(src.read, func(*sqlstore.Recognition) bool { return true }, nil)
	require.NoError(t, err)
	require.Len(t, items, recognitionPageSize)
	require.Equal(t, src.list[0].ID, items[0].ID)
	require.Equal(t, &sqlstore.RecognitionCursor{CreatedAt: items[19].CreatedAt, ID: items[19].ID}, next)

	rest, next, err := collectRecognitionPage(src.read, func(*sqlstore.Recognition) bool { return true }, next)
	require.NoError(t, err)
	require.Len(t, rest, 5)
	require.Nil(t, next, "nothing is left")
}

func TestCollectRecognitionPageEndsWithTheCandidates(t *testing.T) {
	src := &sliceReader{list: numberedRecognitions(10)}
	items, next, err := collectRecognitionPage(src.read, func(*sqlstore.Recognition) bool { return true }, nil)
	require.NoError(t, err)
	require.Len(t, items, 10)
	require.Nil(t, next)
}

func TestCollectRecognitionPageLooksAtMostTwoHundred(t *testing.T) {
	src := &sliceReader{list: numberedRecognitions(253)}
	visible := map[string]bool{}
	for _, r := range src.list[250:] {
		visible[r.ID] = true // only the three oldest can be seen
	}
	canSee := func(r *sqlstore.Recognition) bool { return visible[r.ID] }

	items, next, err := collectRecognitionPage(src.read, canSee, nil)
	require.NoError(t, err)
	require.Empty(t, items)
	require.Equal(t, &sqlstore.RecognitionCursor{CreatedAt: src.list[199].CreatedAt, ID: src.list[199].ID}, next, "it stops where it stopped looking")
	require.Equal(t, 4, src.reads, "four reads of fifty")

	items, next, err = collectRecognitionPage(src.read, canSee, next)
	require.NoError(t, err)
	require.Len(t, items, 3)
	require.Nil(t, next)
}

func TestRecognitionPanelItems(t *testing.T) {
	env := newCardEnv(t)
	viewer := env.addTeamUser("viewerbaaaaaaaaaaaaaaaaaaa", "viewer", "ko", nil)
	env.readAccess(chPublic, viewer.Id, true)
	env.readAccess(chPrivate, viewer.Id, false)
	env.publicReadAccess(viewer.Id, true)

	for i, ch := range []string{chPublic, chPublic, chPublic, chPrivate} {
		r := publicRecognition()
		r.ID, r.ChannelID, r.CreatedAt = fmt.Sprintf("rec%023d", i+1), model.NewPointer(ch), int64(1000+i)
		r.PostID = model.NewPointer(fmt.Sprintf("post%022d", i+1))
		env.storeRecognition(r)
	}

	page, err := env.p.recognitionPage(rrTeam, sqlstore.RecognitionTabAll, viewer.Id, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 3, "not the one in the private channel")
	require.Equal(t, "", page.NextCursor)
	first := page.Items[0]
	require.Equal(t, fmt.Sprintf("rec%023d", 3), first.ID)
	require.Equal(t, &recognitionPanelChannel{ID: chPublic, Name: chPublic[:8], DisplayName: "채널 " + chPublic[:8]}, first.Channel)
	require.Equal(t, env.p.permalink(rrTeam, fmt.Sprintf("post%022d", 3)), first.PostLink)
	require.True(t, first.Viewer.CanCosign)
	env.api.AssertNumberOfCalls(t, "HasPermissionToChannel", 2) // once for each channel
}

func TestRecognitionPanelItemOfAnUnreadableChannel(t *testing.T) {
	env := newCardEnv(t)
	env.readAccess(chMissing, rrMember, true)
	r := publicRecognition()
	r.ChannelID = model.NewPointer(chMissing)
	env.storeRecognition(r)

	page, err := env.p.recognitionPage(rrTeam, sqlstore.RecognitionTabAll, rrMember, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	require.Equal(t, &recognitionPanelChannel{ID: chMissing}, page.Items[0].Channel, "the item stays without the channel's name")
}

func TestRecognitionPanelRejectsBadCursor(t *testing.T) {
	env := newCardEnv(t)
	_, err := env.p.recognitionPage(rrTeam, sqlstore.RecognitionTabAll, rrMember, "nope")
	require.ErrorIs(t, err, errInvalidRecognitionCursor)
}
