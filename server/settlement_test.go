package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSettlementMonthBounds(t *testing.T) {
	load := func(name string) *time.Location {
		loc, err := time.LoadLocation(name)
		require.NoError(t, err)
		return loc
	}
	seoul, newYork := load("Asia/Seoul"), load("America/New_York")
	at := func(loc *time.Location, y int, m time.Month, d, h, min int) int64 {
		return time.Date(y, m, d, h, min, 0, 0, loc).UnixMilli()
	}

	month, ok := parseSettlementMonth("2026-11")
	require.True(t, ok)
	start, end := month.bounds(seoul)
	require.Equal(t, at(seoul, 2026, 11, 1, 0, 0), start)
	require.Equal(t, at(seoul, 2026, 12, 1, 0, 0), end)

	// SC-003: a minute before and after midnight, in the team's time zone.
	before, after := at(seoul, 2026, 11, 30, 23, 59), at(seoul, 2026, 12, 1, 0, 1)
	require.True(t, before >= start && before < end)
	require.False(t, after < end)
	require.Equal(t, "2026-11", settlementMonthAt(before, seoul).String())
	require.Equal(t, "2026-12", settlementMonthAt(after, seoul).String())
	require.Equal(t, "2026-11-30", settlementDate(before, seoul))
	require.Equal(t, "2026-12-01", settlementDate(after, seoul))
	require.Equal(t, "2026-11-30", settlementDate(after, newYork), "the date is the team's, not UTC's or the viewer's")

	// December ends with January of the next year.
	month, ok = parseSettlementMonth("2026-12")
	require.True(t, ok)
	start, end = month.bounds(seoul)
	require.Equal(t, at(seoul, 2026, 12, 1, 0, 0), start)
	require.Equal(t, at(seoul, 2027, 1, 1, 0, 0), end)

	// Clocks go forward on 2026-03-08 and back on 2026-11-01 in New York.
	for s, hours := range map[string]int64{"2026-03": 31*24 - 1, "2026-11": 30*24 + 1} {
		month, ok = parseSettlementMonth(s)
		require.True(t, ok)
		start, end = month.bounds(newYork)
		require.Equal(t, hours*int64(time.Hour/time.Millisecond), end-start, s)
	}
}

func TestParseSettlementMonthRefusesOtherForms(t *testing.T) {
	for _, s := range []string{"", "2026-13", "2026-00", "2026-1", "2026-011", "2026-11-01", "2026-11x", " 2026-11", "26-11", "0000-01", "2026/11"} {
		_, ok := parseSettlementMonth(s)
		require.False(t, ok, "%q", s)
	}
}
