package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPointsMonthStart(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	hawaii, err := time.LoadLocation("Pacific/Honolulu")
	require.NoError(t, err)

	cases := []struct {
		name string
		now  time.Time
		loc  *time.Location
		want time.Time
	}{
		{"last minute of January", time.Date(2027, 1, 31, 23, 59, 0, 0, seoul), seoul, time.Date(2027, 1, 1, 0, 0, 0, 0, seoul)},
		{"first minute of February", time.Date(2027, 2, 1, 0, 0, 0, 0, seoul), seoul, time.Date(2027, 2, 1, 0, 0, 0, 0, seoul)},
		{"Seoul is already in March", time.Date(2027, 2, 28, 16, 0, 0, 0, time.UTC), seoul, time.Date(2027, 3, 1, 0, 0, 0, 0, seoul)},
		{"UTC is still in February", time.Date(2027, 2, 28, 16, 0, 0, 0, time.UTC), time.UTC, time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)},
		{"Hawaii is still in February", time.Date(2027, 3, 1, 5, 0, 0, 0, time.UTC), hawaii, time.Date(2027, 2, 1, 0, 0, 0, 0, hawaii)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := pointsMonthStart(c.now, c.loc)
			require.Equal(t, c.want.UnixMilli(), got)
		})
	}
}

func TestPointsRemaining(t *testing.T) {
	cases := []struct {
		name            string
		allowance, used int
		want            int
	}{
		{"nothing used", 100, 0, 100},
		{"some used", 100, 30, 70},
		{"all used", 100, 100, 0},
		{"allowance lowered below what was used", 50, 80, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, pointsRemaining(c.allowance, c.used))
		})
	}
}
