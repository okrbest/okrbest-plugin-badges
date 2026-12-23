package main

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The range of an analytics request (specs/026-admin-analytics/research.md R6).

func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	return loc
}

func TestAnalyticsRangeFromDays(t *testing.T) {
	seoul := mustLocation(t, "Asia/Seoul")
	now := time.Date(2026, 12, 23, 0, 30, 0, 0, seoul) // still December 22 in UTC

	got, ok := analyticsRangeOf(url.Values{}, now, seoul)
	require.True(t, ok)
	require.Equal(t, 30, got.Days, "30 days when nothing is asked")
	require.Equal(t, time.Date(2026, 11, 24, 0, 0, 0, 0, seoul), got.From, "today is the last of the 30 days")
	require.Equal(t, time.Date(2026, 12, 24, 0, 0, 0, 0, seoul), got.To, "the end is the start of tomorrow")
	require.Equal(t, time.Date(2026, 10, 25, 0, 0, 0, 0, seoul), got.PreviousFrom)
	require.Equal(t, "2026-11-24", got.fromDate())
	require.Equal(t, "2026-12-23", got.toDate())
	require.Equal(t, "2026-10-25", got.previousFromDate())
	require.Equal(t, "2026-11-23", got.previousToDate())

	for _, days := range []string{"7", "30", "90"} {
		got, ok = analyticsRangeOf(url.Values{"days": {days}}, now, seoul)
		require.True(t, ok, days)
		require.Equal(t, days, strconv.Itoa(got.Days))
	}
	for _, bad := range []string{"1", "31", "0", "-7", "x", "7.0", ""} {
		_, ok = analyticsRangeOf(url.Values{"days": {bad}}, now, seoul)
		require.False(t, ok, "days=%q", bad)
	}
}

func TestAnalyticsRangeFromDates(t *testing.T) {
	seoul := mustLocation(t, "Asia/Seoul")
	now := time.Date(2026, 12, 23, 15, 0, 0, 0, seoul)
	ask := func(from, to string) (analyticsRange, bool) {
		return analyticsRangeOf(url.Values{"from": {from}, "to": {to}}, now, seoul)
	}

	got, ok := ask("2026-12-01", "2026-12-10")
	require.True(t, ok)
	require.Equal(t, 10, got.Days, "both days count")
	require.Equal(t, time.Date(2026, 12, 1, 0, 0, 0, 0, seoul), got.From)
	require.Equal(t, time.Date(2026, 12, 11, 0, 0, 0, 0, seoul), got.To)
	require.Equal(t, time.Date(2026, 11, 21, 0, 0, 0, 0, seoul), got.PreviousFrom)

	got, ok = ask("2026-12-23", "2026-12-23")
	require.True(t, ok, "one day, today")
	require.Equal(t, 1, got.Days)
	got, ok = ask("2025-12-23", "2026-12-23")
	require.True(t, ok)
	require.Equal(t, 366, got.Days)

	for _, bad := range [][2]string{
		{"2026-12-10", "2026-12-01"}, // the start after the end
		{"2026-12-01", "2026-12-24"}, // the end after today
		{"2025-12-22", "2026-12-23"}, // 367 days
		{"2026-12-01", ""}, {"", "2026-12-10"},
		{"2026-13-01", "2026-12-10"}, {"2026-12-1", "2026-12-10"}, {"12/01/2026", "2026-12-10"}, {"2026-02-30", "2026-12-10"},
	} {
		_, ok = ask(bad[0], bad[1])
		require.False(t, ok, "%v", bad)
	}
	_, ok = analyticsRangeOf(url.Values{"from": {"2026-12-01"}, "to": {"2026-12-10"}, "days": {"7"}}, now, seoul)
	require.False(t, ok, "dates and days together")
}

func TestAnalyticsRangeKeepsLocalDaysAcrossDST(t *testing.T) {
	berlin := mustLocation(t, "Europe/Berlin")
	now := time.Date(2026, 4, 5, 12, 0, 0, 0, berlin) // the clocks changed on March 29
	got, ok := analyticsRangeOf(url.Values{"days": {"30"}}, now, berlin)
	require.True(t, ok)
	require.Equal(t, time.Date(2026, 3, 7, 0, 0, 0, 0, berlin), got.From)
	require.Equal(t, time.Date(2026, 4, 6, 0, 0, 0, 0, berlin), got.To)
	require.Equal(t, time.Date(2026, 2, 5, 0, 0, 0, 0, berlin), got.PreviousFrom)
}
