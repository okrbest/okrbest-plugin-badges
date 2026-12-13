package sqlstore

import (
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func claim(t *testing.T, s *SQLStore, team, user, kind, period string, off bool, now int64) ClaimResult {
	t.Helper()
	got, err := s.ClaimNotification(NotificationClaim{
		Key:      NotificationKey{TeamID: team, UserID: user, Kind: kind, PeriodKey: period},
		Off:      off,
		DayStart: 1000,
		DayEnd:   2000,
		DailyCap: 2,
		Now:      now,
	})
	require.NoError(t, err)
	return got
}

func logStatus(t *testing.T, s *SQLStore, team, user, kind, period string) string {
	t.Helper()
	var status string
	err := s.db.Get(&status,
		`SELECT status FROM rr_notification_log WHERE team_id = $1 AND user_id = $2 AND kind = $3 AND period_key = $4`,
		team, user, kind, period)
	if err != nil {
		return ""
	}
	return status
}

func TestClaimNotificationRecordsEachOutcome(t *testing.T) {
	s := newTestStore(t)

	require.Equal(t, ClaimPending, claim(t, s, "t1", "u1", "a", "p1", false, 1100))
	require.Equal(t, "pending", logStatus(t, s, "t1", "u1", "a", "p1"))
	require.Equal(t, ClaimDuplicate, claim(t, s, "t1", "u1", "a", "p1", false, 1110), "the same period is claimed once")
	require.Equal(t, ClaimDuplicate, claim(t, s, "t1", "u1", "a", "p1", true, 1110), "a duplicate is reported before the setting")

	require.Equal(t, ClaimSkippedOff, claim(t, s, "t1", "u1", "b", "p1", true, 1120))
	require.Equal(t, "skipped_off", logStatus(t, s, "t1", "u1", "b", "p1"))
	require.Equal(t, ClaimDuplicate, claim(t, s, "t1", "u1", "b", "p1", false, 1130), "turning it back on waits for the next period")
}

func TestClaimNotificationCountsTodayAcrossTeams(t *testing.T) {
	s := newTestStore(t)

	require.Equal(t, ClaimSkippedOff, claim(t, s, "t1", "u1", "off", "p1", true, 1100))
	require.Equal(t, ClaimPending, claim(t, s, "t1", "u1", "a", "p1", false, 1100))
	require.NoError(t, s.MarkNotificationSent(NotificationKey{TeamID: "t1", UserID: "u1", Kind: "a", PeriodKey: "p1"}, 1101))
	require.Equal(t, ClaimPending, claim(t, s, "t2", "u1", "b", "p1", false, 1200), "skipped rows are not counted")
	require.Equal(t, ClaimSkippedCap, claim(t, s, "t1", "u1", "c", "p1", false, 1300), "sent and pending rows of every team count")
	require.Equal(t, "skipped_cap", logStatus(t, s, "t1", "u1", "c", "p1"))

	require.Equal(t, ClaimPending, claim(t, s, "t1", "u2", "c", "p1", false, 1300), "the cap is per person")

	// Rows outside the day do not count.
	_, err := s.db.Exec(`UPDATE rr_notification_log SET created_at = 999 WHERE user_id = 'u1' AND kind = 'a'`)
	require.NoError(t, err)
	require.Equal(t, ClaimPending, claim(t, s, "t1", "u1", "d", "p1", false, 1400))
	_, err = s.db.Exec(`UPDATE rr_notification_log SET created_at = 2000 WHERE user_id = 'u1' AND kind = 'd'`)
	require.NoError(t, err)
	require.Equal(t, ClaimPending, claim(t, s, "t1", "u1", "e", "p1", false, 1500), "the day ends before DayEnd")
}

func TestClaimNotificationHoldsTheCapUnderConcurrency(t *testing.T) {
	s := newTestStore(t)

	results := make(chan ClaimResult, 10)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got, err := s.ClaimNotification(NotificationClaim{
				Key:      NotificationKey{TeamID: "t" + strconv.Itoa(i%2), UserID: "u1", Kind: "k" + strconv.Itoa(i), PeriodKey: "p1"},
				DayStart: 1000, DayEnd: 2000, DailyCap: 2, Now: 1500,
			})
			assert.NoError(t, err)
			results <- got
		}(i)
	}
	wg.Wait()
	close(results)
	pending := 0
	for r := range results {
		if r == ClaimPending {
			pending++
		} else {
			require.Equal(t, ClaimSkippedCap, r)
		}
	}
	require.Equal(t, 2, pending)
}

func TestClaimNotificationSameKeyUnderConcurrency(t *testing.T) {
	s := newTestStore(t)

	results := make(chan ClaimResult, 8)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := s.ClaimNotification(NotificationClaim{
				Key:      NotificationKey{TeamID: "t1", UserID: "u1", Kind: "k", PeriodKey: "p1"},
				DayStart: 1000, DayEnd: 2000, DailyCap: 2, Now: 1500,
			})
			assert.NoError(t, err)
			results <- got
		}()
	}
	wg.Wait()
	close(results)
	counts := map[ClaimResult]int{}
	for r := range results {
		counts[r]++
	}
	require.Equal(t, map[ClaimResult]int{ClaimPending: 1, ClaimDuplicate: 7}, counts)
}

func TestNotificationClaimSentAndRelease(t *testing.T) {
	s := newTestStore(t)
	key := NotificationKey{TeamID: "t1", UserID: "u1", Kind: "a", PeriodKey: "p1"}

	require.Equal(t, ClaimPending, claim(t, s, "t1", "u1", "a", "p1", false, 1100))
	require.NoError(t, s.DeleteNotificationClaim(key))
	require.Equal(t, "", logStatus(t, s, "t1", "u1", "a", "p1"), "a released claim can be tried again")

	require.Equal(t, ClaimPending, claim(t, s, "t1", "u1", "a", "p1", false, 1200))
	require.NoError(t, s.MarkNotificationSent(key, 1201))
	require.Equal(t, "sent", logStatus(t, s, "t1", "u1", "a", "p1"))
	require.NoError(t, s.DeleteNotificationClaim(key))
	require.Equal(t, "sent", logStatus(t, s, "t1", "u1", "a", "p1"), "only pending claims are released")

	var updated int64
	require.NoError(t, s.db.Get(&updated, `SELECT updated_at FROM rr_notification_log WHERE kind = 'a'`))
	require.Equal(t, int64(1201), updated)
}

func TestNotificationDecided(t *testing.T) {
	s := newTestStore(t)
	key := NotificationKey{TeamID: "t1", UserID: "u1", Kind: "a", PeriodKey: "p1"}

	decided, err := s.NotificationDecided(key)
	require.NoError(t, err)
	require.False(t, decided)

	require.Equal(t, ClaimSkippedOff, claim(t, s, "t1", "u1", "a", "p1", true, 1100))
	decided, err = s.NotificationDecided(key)
	require.NoError(t, err)
	require.True(t, decided)

	other := key
	other.TeamID = "t2"
	decided, err = s.NotificationDecided(other)
	require.NoError(t, err)
	require.False(t, decided)
}

func TestNotificationRuns(t *testing.T) {
	s := newTestStore(t)

	done, err := s.NotificationRunFinished("k", "t1", "p1")
	require.NoError(t, err)
	require.False(t, done)

	require.NoError(t, s.FinishNotificationRun("k", "t1", "p1", 100))
	require.NoError(t, s.FinishNotificationRun("k", "t1", "p1", 200), "finishing twice is harmless")
	done, err = s.NotificationRunFinished("k", "t1", "p1")
	require.NoError(t, err)
	require.True(t, done)

	done, err = s.NotificationRunFinished("k", "t2", "p1")
	require.NoError(t, err)
	require.False(t, done, "runs are per team")
}

func TestDeleteNotificationRecordsBefore(t *testing.T) {
	s := newTestStore(t)

	require.Equal(t, ClaimPending, claim(t, s, "t1", "u1", "old", "p1", false, 1100))
	_, err := s.db.Exec(`UPDATE rr_notification_log SET created_at = 50 WHERE kind = 'old'`)
	require.NoError(t, err)
	require.Equal(t, ClaimPending, claim(t, s, "t1", "u1", "new", "p1", false, 1100))
	require.NoError(t, s.FinishNotificationRun("old", "t1", "p1", 50))
	require.NoError(t, s.FinishNotificationRun("new", "t1", "p1", 100))

	require.NoError(t, s.DeleteNotificationRecordsBefore(100))

	require.Equal(t, "", logStatus(t, s, "t1", "u1", "old", "p1"))
	require.Equal(t, "pending", logStatus(t, s, "t1", "u1", "new", "p1"))
	done, err := s.NotificationRunFinished("old", "t1", "p1")
	require.NoError(t, err)
	require.False(t, done)
	done, err = s.NotificationRunFinished("new", "t1", "p1")
	require.NoError(t, err)
	require.True(t, done)
}

func TestNotificationMigrationCreatesTables(t *testing.T) {
	s := newTestStore(t)

	insertLog := func(status string) error {
		_, err := s.db.Exec(
			`INSERT INTO rr_notification_log (team_id, user_id, kind, period_key, status, created_at, updated_at)
			 VALUES ('t1', 'u1', 'k1', $1, $2, 1, 1)`, "p-"+status, status)
		return err
	}
	for _, status := range []string{"pending", "sent", "skipped_off", "skipped_cap"} {
		require.NoError(t, insertLog(status), status)
	}
	require.Error(t, insertLog("lost"), "status is one of the listed values")
	require.Error(t, insertLog("sent"), "a period is recorded once per team, user and kind")

	insertRun := func() error {
		_, err := s.db.Exec(
			`INSERT INTO rr_notification_runs (kind, team_id, period_key, finished_at) VALUES ('k1', 't1', 'p1', 1)`)
		return err
	}
	require.NoError(t, insertRun())
	require.Error(t, insertRun(), "a run is finished once per kind, team and period")

	for _, index := range []string{
		"idx_rr_notification_log_user_created",
		"idx_rr_notification_log_created",
		"idx_rr_notification_runs_finished",
	} {
		var exists bool
		require.NoError(t, s.db.Get(&exists, "SELECT to_regclass($1) IS NOT NULL", index))
		require.True(t, exists, index)
	}
}

func TestNotificationMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	down, err := Assets.ReadFile("migrations/000006_notifications.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000006_notifications.up.sql")
	require.NoError(t, err)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	for _, table := range []string{"rr_notification_log", "rr_notification_runs"} {
		var exists bool
		require.NoError(t, s.db.Get(&exists, "SELECT to_regclass($1) IS NOT NULL", table))
		require.False(t, exists, table)
	}

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	var exists bool
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_notification_log') IS NOT NULL"))
	require.True(t, exists)
}

func TestClaimNotificationUncappedKind(t *testing.T) {
	s := newTestStore(t)
	uncounted := []string{"leader_nudge"}
	claim := func(user, team, kind string, uncapped, off bool) ClaimResult {
		t.Helper()
		got, err := s.ClaimNotification(NotificationClaim{
			Key:      NotificationKey{TeamID: team, UserID: user, Kind: kind, PeriodKey: "p1"},
			Off:      off,
			DayStart: 1000, DayEnd: 2000, DailyCap: 2, Now: 1500,
			Uncapped: uncapped, UncountedKinds: uncounted,
		})
		require.NoError(t, err)
		return got
	}

	// u1 already got two scheduled notifications today.
	require.Equal(t, ClaimPending, claim("u1", "t1", "weekly_summary", false, false))
	require.Equal(t, ClaimPending, claim("u1", "t2", "weekly_summary", false, false))
	require.Equal(t, ClaimPending, claim("u1", "t1", "leader_nudge", true, false), "the cap does not hold back the uncapped kind")
	require.Equal(t, ClaimDuplicate, claim("u1", "t1", "leader_nudge", true, false), "it is still once per period")

	// u2 got the leader nudge first; it does not count toward the day.
	require.Equal(t, ClaimPending, claim("u2", "t1", "leader_nudge", true, false))
	require.NoError(t, s.MarkNotificationSent(NotificationKey{TeamID: "t1", UserID: "u2", Kind: "leader_nudge", PeriodKey: "p1"}, 1600))
	require.Equal(t, ClaimPending, claim("u2", "t1", "weekly_summary", false, false))
	require.Equal(t, ClaimPending, claim("u2", "t2", "weekly_summary", false, false))
	require.Equal(t, ClaimSkippedCap, claim("u2", "t1", "thanks_digest", false, false), "other kinds keep the cap")

	require.Equal(t, ClaimSkippedOff, claim("u3", "t1", "leader_nudge", true, true), "the off setting still holds")
}
