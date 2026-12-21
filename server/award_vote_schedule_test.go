package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The dates of a vote (specs/024-award-voting/research.md R1·R13).

func TestValidAwardVotePeriod(t *testing.T) {
	for name, tc := range map[string]struct {
		cadence, start, end string
		days                int
		want                bool
	}{
		"room for the vote":            {sqlstore.AwardMonthly, "2027-01-01", "2027-01-10", 14, true},
		"the vote ends the day before": {sqlstore.AwardMonthly, "2027-01-01", "2027-01-24", 4, true},
		"the vote reaches the next":    {sqlstore.AwardMonthly, "2027-01-01", "2027-01-24", 5, false},
		"only February is too short":   {sqlstore.AwardMonthly, "2027-01-01", "2027-01-20", 9, false},
		"quarter":                      {sqlstore.AwardQuarterly, "2027-01-01", "2027-03-20", 10, true},
		"quarter too long":             {sqlstore.AwardQuarterly, "2027-01-01", "2027-03-25", 7, false},
		"once has no next":             {sqlstore.AwardOnce, "2027-01-01", "2027-03-31", 14, true},
		"the period itself is wrong":   {sqlstore.AwardOnce, "2027-01-01", "2027-04-01", 1, false},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, validAwardVotePeriod(tc.cadence, awardPeriod{awardDate(t, tc.start), awardDate(t, tc.end)}, tc.days))
		})
	}
}

func TestAwardVoteUntil(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	// Nominations end on the 10th; three days of voting are the 11th to the 13th.
	require.Equal(t, time.Date(2027, 1, 14, 0, 0, 0, 0, seoul).UnixMilli(), awardVoteUntil(awardDate(t, "2027-01-10"), 3, seoul))
	require.Equal(t, "2027-01-13", awardVoteLastDay(awardDate(t, "2027-01-10"), 3).String())
	require.Equal(t, "2027-03-01", awardVoteLastDay(awardDate(t, "2027-02-28"), 1).String())
}
