package sqlstore

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPointsMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	// A recognition stored before the migration keeps working and gets no points.
	_, err := s.db.Exec(`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, created_at)
		VALUES ('r1', 'team1', 'sender', 'thanks a lot', 'public', 1)`)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id) VALUES ('r1', 'u1')`)
	require.NoError(t, err)

	down, err := Assets.ReadFile("migrations/000010_points.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000010_points.up.sql")
	require.NoError(t, err)

	count := func(query string) int {
		var n int
		require.NoError(t, s.db.Get(&n, query))
		return n
	}
	columns := func() int {
		return count(`SELECT count(*) FROM information_schema.columns
			WHERE table_schema = current_schema()
			  AND ((table_name = 'rr_team_settings' AND column_name IN
			        ('points_enabled', 'points_monthly_allowance', 'points_per_recipient_max', 'points_krw_value', 'points_show_on_card'))
			    OR (table_name = 'rr_recognition_recipients' AND column_name = 'points'))`)
	}
	tables := func() int {
		return count(`SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name IN ('rr_point_ledger', 'rr_point_balances')`)
	}

	require.Equal(t, 6, columns())
	require.Equal(t, 2, tables())
	require.Equal(t, 0, count(`SELECT points FROM rr_recognition_recipients WHERE recognition_id = 'r1'`))

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, columns())
	require.Equal(t, 0, tables())

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 6, columns())
	require.Equal(t, 2, tables())
}

func TestPointLedgerRules(t *testing.T) {
	s := newTestStore(t)
	insert := func(id, key string, delta int) error {
		_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
			VALUES ($1, 'team1', 'u1', 'recognition', $2, $3, 1)`, id, delta, key)
		return err
	}

	require.NoError(t, insert("l1", "recognition:r1:u1", 10))
	require.Error(t, insert("l2", "recognition:r1:u1", 10), "an idempotency key is used once")
	require.Error(t, insert("l3", "recognition:r2:u1", 0), "a ledger line always changes the balance")

	_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
		VALUES ('l4', 'team1', 'u1', 'gift', 5, 'gift:1', 1)`)
	require.Error(t, err, "017 knows only the recognition kinds")
}

func TestPointSettingsDefaultsAndSave(t *testing.T) {
	s := newTestStore(t)

	want := PointSettings{Enabled: false, MonthlyAllowance: 100, PerRecipientMax: 30, KRWValue: nil, ShowOnCard: true}
	require.Equal(t, want, DefaultPointSettings())

	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &want, got.Points, "a team with no saved settings gets the defaults")

	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1}))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &want, got.Points, "a row saved without point settings takes the column defaults")

	krw := 100
	custom := PointSettings{Enabled: true, MonthlyAllowance: 50, PerRecipientMax: 20, KRWValue: &krw, ShowOnCard: false}
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 2, Points: &custom}))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &custom, got.Points)
	require.Equal(t, DefaultWeeklySettings(), *got.Weekly, "saving point settings leaves the weekly settings alone")

	// A save without point settings keeps them, also with weekly settings and leader duties.
	weekly := DefaultWeeklySettings()
	weekly.LeaderNudgeEnabled = false
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 3, Weekly: &weekly}))
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 4}, nil))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &custom, got.Points)
	require.False(t, got.Weekly.LeaderNudgeEnabled)

	// Point settings saved with leader duties are written too.
	custom.Enabled = false
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 5, Points: &custom}, nil))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.False(t, got.Points.Enabled)
}

func pointedRecognition(teamID, senderID string, points int, createdAt int64) Recognition {
	r := newRecognition(teamID)
	r.SenderID = senderID
	r.CreatedAt = createdAt
	r.Points = points
	r.PointsLimit = &PointsLimit{MonthStart: 1000, Allowance: 100, PerRecipientMax: 30}
	return r
}

func balanceOf(t *testing.T, s *SQLStore, teamID, userID string) int {
	t.Helper()
	var b int
	err := s.db.Get(&b, `SELECT balance FROM rr_point_balances WHERE team_id = $1 AND user_id = $2`, teamID, userID)
	if err != nil {
		return 0
	}
	return b
}

func ledgerCount(t *testing.T, s *SQLStore) int {
	t.Helper()
	var n int
	require.NoError(t, s.db.Get(&n, `SELECT count(*) FROM rr_point_ledger`))
	return n
}

func TestCreateRecognitionWithPoints(t *testing.T) {
	s := newTestStore(t)

	r := pointedRecognition("team1", "sender1", 10, 2000)
	require.NoError(t, s.CreateRecognition(r, []string{"u2", "u1"}, nil))

	got, err := s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, 10, got.Points)
	require.Equal(t, 10, balanceOf(t, s, "team1", "u1"))
	require.Equal(t, 10, balanceOf(t, s, "team1", "u2"))
	require.Equal(t, 0, balanceOf(t, s, "team1", "sender1"), "sending does not change the sender's balance")

	type line struct {
		UserID  string  `db:"user_id"`
		Kind    string  `db:"kind"`
		Delta   int     `db:"delta"`
		RefType *string `db:"ref_type"`
		RefID   *string `db:"ref_id"`
		ActorID *string `db:"actor_id"`
		Key     string  `db:"idempotency_key"`
		At      int64   `db:"created_at"`
	}
	var lines []line
	require.NoError(t, s.db.Select(&lines, `SELECT user_id, kind, delta, ref_type, ref_id, actor_id, idempotency_key, created_at
		FROM rr_point_ledger ORDER BY user_id`))
	require.Len(t, lines, 2)
	for i, uid := range []string{"u1", "u2"} {
		require.Equal(t, uid, lines[i].UserID)
		require.Equal(t, "recognition", lines[i].Kind)
		require.Equal(t, 10, lines[i].Delta)
		require.Equal(t, strPtr("recognition"), lines[i].RefType)
		require.Equal(t, &r.ID, lines[i].RefID)
		require.Equal(t, strPtr("sender1"), lines[i].ActorID)
		require.Equal(t, "recognition:"+r.ID+":"+uid, lines[i].Key)
		require.Equal(t, int64(2000), lines[i].At)
	}
}

func TestCreateRecognitionWithoutPointsLeavesNoLedger(t *testing.T) {
	s := newTestStore(t)

	r := pointedRecognition("team1", "sender1", 0, 2000)
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))
	plain := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(plain, []string{"u1"}, nil))

	require.Equal(t, 0, ledgerCount(t, s))
	got, err := s.GetRecognition(plain.ID)
	require.NoError(t, err)
	require.Equal(t, 0, got.Points)
}

func TestCreateRecognitionStaysWithinTheAllowance(t *testing.T) {
	s := newTestStore(t)

	// 30 to two people uses 60 of 100.
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "sender1", 30, 2000), []string{"u1", "u2"}, nil))
	// A recognition from last month does not count.
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "sender1", 30, 500), []string{"u3"}, nil))
	// Another team's allowance is separate.
	require.NoError(t, s.CreateRecognition(pointedRecognition("team2", "sender1", 30, 2000), []string{"u3"}, nil))

	rows := countRecognitionRows(t, s)
	lines := ledgerCount(t, s)
	over := pointedRecognition("team1", "sender1", 25, 3000)
	err := s.CreateRecognition(over, []string{"u3", "u4"}, nil)
	var allowanceErr *PointsAllowanceError
	require.True(t, errors.As(err, &allowanceErr), "50 is more than the 40 left: %v", err)
	require.Equal(t, 40, allowanceErr.Remaining)
	require.Equal(t, rows, countRecognitionRows(t, s), "nothing is stored when the allowance is exceeded")
	require.Equal(t, lines, ledgerCount(t, s))
	require.Equal(t, 0, balanceOf(t, s, "team1", "u4"))

	// Exactly what is left fits.
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "sender1", 20, 3000), []string{"u3", "u4"}, nil))

	tooMany := pointedRecognition("team1", "sender2", 31, 3000)
	require.ErrorIs(t, s.CreateRecognition(tooMany, []string{"u1"}, nil), ErrPointsOverMax)
}

type pointLine struct {
	UserID string `db:"user_id"`
	Kind   string `db:"kind"`
	Delta  int    `db:"delta"`
	Key    string `db:"idempotency_key"`
}

func pointLines(t *testing.T, s *SQLStore, kind string) []pointLine {
	t.Helper()
	var lines []pointLine
	require.NoError(t, s.db.Select(&lines,
		`SELECT user_id, kind, delta, idempotency_key FROM rr_point_ledger WHERE kind = $1 ORDER BY user_id`, kind))
	return lines
}

func TestDeleteRecognitionGivesPointsBack(t *testing.T) {
	s := newTestStore(t)
	r := pointedRecognition("team1", "sender1", 10, 2000)
	require.NoError(t, s.CreateRecognition(r, []string{"u1", "u2"}, nil))
	other := pointedRecognition("team1", "sender1", 5, 2000)
	require.NoError(t, s.CreateRecognition(other, []string{"u1"}, nil))

	require.NoError(t, s.DeleteRecognition(r.ID, 0))

	require.Equal(t, 5, balanceOf(t, s, "team1", "u1"), "only the deleted recognition's points go back")
	require.Equal(t, 0, balanceOf(t, s, "team1", "u2"))
	require.Equal(t, []pointLine{
		{UserID: "u1", Kind: PointKindRecognitionCancel, Delta: -10, Key: "recognition_cancel:" + r.ID + ":u1"},
		{UserID: "u2", Kind: PointKindRecognitionCancel, Delta: -10, Key: "recognition_cancel:" + r.ID + ":u2"},
	}, pointLines(t, s, PointKindRecognitionCancel))
	require.Len(t, pointLines(t, s, PointKindRecognition), 3, "the ledger keeps the original lines")

	used, err := pointsUsed(s.db, "team1", "sender1", 1000)
	require.NoError(t, err)
	require.Equal(t, 5, used, "the allowance comes back")

	require.NoError(t, s.DeleteRecognition(r.ID, 0), "deleting again changes nothing")
	require.Len(t, pointLines(t, s, PointKindRecognitionCancel), 2)
}

func TestPointsSummary(t *testing.T) {
	s := newTestStore(t)

	got, err := s.PointsSummary("team1", "u1", 1000)
	require.NoError(t, err)
	require.Equal(t, &PointsSummary{}, got, "someone who never had points")

	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "u1", 10, 2000), []string{"u2", "u3"}, nil))
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "u1", 5, 500), []string{"u2"}, nil))
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "u2", 7, 2000), []string{"u1"}, nil))
	require.NoError(t, s.CreateRecognition(pointedRecognition("team2", "u3", 9, 2000), []string{"u1"}, nil))

	got, err = s.PointsSummary("team1", "u1", 1000)
	require.NoError(t, err)
	require.Equal(t, &PointsSummary{Balance: 7, Used: 20}, got, "last month and other teams are left out of used; balance is this team's")

	got, err = s.PointsSummary("team1", "u2", 1000)
	require.NoError(t, err)
	require.Equal(t, &PointsSummary{Balance: 15, Used: 7}, got)
}

func TestListRecognitionPageGivesPoints(t *testing.T) {
	s := newTestStore(t)
	pointed := pointedRecognition(pageTeam, pageAlice, 10, 2000)
	require.NoError(t, s.CreateRecognition(pointed, []string{pageBob, pageCarol}, nil))
	require.NoError(t, s.SetRecognitionPost(pointed.ID, "channelaaaaaaaaaaaaaaaaaaa", "postpointed"))
	plain := addPageRecognition(t, s, pageRecognition{n: 1, sender: pageAlice, recipients: []string{pageBob}, at: 1500})

	list, err := s.ListRecognitionPage(RecognitionPageFilter{TeamID: pageTeam, Tab: RecognitionTabAll, UserID: pageBob, Limit: 10})
	require.NoError(t, err)
	got := map[string]int{}
	for _, r := range list {
		got[r.ID] = r.Points
	}
	require.Equal(t, map[string]int{pointed.ID: 10, plain: 0}, got)
}

func TestCancelRecognitionGivesPointsBack(t *testing.T) {
	s := newTestStore(t)
	r := pointedRecognition("team1", "sender1", 10, 2000)
	require.NoError(t, s.CreateRecognition(r, []string{"u1", "u2"}, nil))

	// Points turned off since make no difference: the store does not read the settings.
	off := DefaultPointSettings()
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedAt: 1, Points: &off}))

	require.NoError(t, s.CancelRecognition(r.ID, 0))
	require.Equal(t, 0, balanceOf(t, s, "team1", "u1"))
	require.Equal(t, 0, balanceOf(t, s, "team1", "u2"))
	require.Len(t, pointLines(t, s, PointKindRecognitionCancel), 2)
	used, err := pointsUsed(s.db, "team1", "sender1", 1000)
	require.NoError(t, err)
	require.Equal(t, 0, used)

	require.ErrorIs(t, s.CancelRecognition(r.ID, 0), ErrRecognitionNotFound, "a second cancel finds nothing")
	require.Len(t, pointLines(t, s, PointKindRecognitionCancel), 2, "and adds no line")
}

// editWindow is the 15 minutes the plugin passes to CancelRecognition and DeleteRecognition.
const editWindow = int64(15 * 60 * 1000)

// US6 AC3, AC4: points are taken back only while they are still too new to spend, judged by the
// database clock after the balances are locked (018 research R2).
func TestCancelRecognitionRefundsOnlyWithinTheWindow(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UnixMilli()
	old := pointedRecognition("team1", "sender1", 10, now-editWindow-60_000)
	old.PointsLimit.MonthStart = 0
	require.NoError(t, s.CreateRecognition(old, []string{"u1"}, nil))
	fresh := pointedRecognition("team1", "sender1", 7, now-editWindow+60_000)
	fresh.PointsLimit.MonthStart = 0
	require.NoError(t, s.CreateRecognition(fresh, []string{"u1"}, nil))

	require.ErrorIs(t, s.CancelRecognition(old.ID, editWindow), ErrEditWindowClosed)
	require.Equal(t, 17, balanceOf(t, s, "team1", "u1"), "nothing goes back")
	require.Empty(t, pointLines(t, s, PointKindRecognitionCancel))
	_, err := s.GetRecognition(old.ID)
	require.NoError(t, err, "the recognition stays")

	require.ErrorIs(t, s.DeleteRecognition(old.ID, editWindow), ErrEditWindowClosed)
	_, err = s.GetRecognition(old.ID)
	require.NoError(t, err)

	require.NoError(t, s.CancelRecognition(fresh.ID, editWindow))
	require.Equal(t, 10, balanceOf(t, s, "team1", "u1"))

	// A window of 0 does not check, for callers that judged the time themselves.
	require.NoError(t, s.CancelRecognition(old.ID, 0))
	require.Equal(t, 0, balanceOf(t, s, "team1", "u1"))
}

// A recognition without points touches no balance, so only the plugin's own check applies.
func TestCancelRecognitionWithoutPointsIgnoresTheWindow(t *testing.T) {
	s := newTestStore(t)
	r := pointedRecognition("team1", "sender1", 0, time.Now().UnixMilli()-editWindow-60_000)
	r.Points = 0
	r.PointsLimit = nil
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))
	require.NoError(t, s.CancelRecognition(r.ID, editWindow))
	require.ErrorIs(t, s.CancelRecognition(r.ID, editWindow), ErrRecognitionNotFound)
}

func TestCancelAcrossTheMonthLeavesThisMonthAlone(t *testing.T) {
	s := newTestStore(t)
	// Sent on the last day of last month (before 1000), canceled this month.
	last := pointedRecognition("team1", "sender1", 30, 900)
	last.PointsLimit.MonthStart = 0
	require.NoError(t, s.CreateRecognition(last, []string{"u1"}, nil))
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "sender1", 20, 1500), []string{"u1"}, nil))

	require.NoError(t, s.CancelRecognition(last.ID, 0))

	used, err := pointsUsed(s.db, "team1", "sender1", 1000)
	require.NoError(t, err)
	require.Equal(t, 20, used, "this month's use is unchanged")
	require.Equal(t, 20, balanceOf(t, s, "team1", "u1"))
}

func TestListPointEntries(t *testing.T) {
	s := newTestStore(t)
	first := pointedRecognition("team1", "a", 10, 2000)
	require.NoError(t, s.CreateRecognition(first, []string{"me", "other"}, nil))
	second := pointedRecognition("team1", "b", 5, 3000)
	require.NoError(t, s.CreateRecognition(second, []string{"me"}, nil))
	require.NoError(t, s.CreateRecognition(pointedRecognition("team2", "a", 7, 4000), []string{"me"}, nil))
	require.NoError(t, s.CancelRecognition(first.ID, 0))

	all, err := s.ListPointEntries("team1", "me", nil, 10)
	require.NoError(t, err)
	require.Len(t, all, 3, "only my lines in this team")
	require.Equal(t, PointKindRecognitionCancel, all[0].Kind, "newest first")
	require.Equal(t, -10, all[0].Delta)
	require.Equal(t, strPtr("a"), all[0].ActorID)
	require.Equal(t, &first.ID, all[0].RecognitionID)
	require.Equal(t, PointKindRecognition, all[1].Kind)
	require.Equal(t, 5, all[1].Delta)
	require.Equal(t, &second.ID, all[1].RecognitionID)
	require.Equal(t, int64(3000), all[1].CreatedAt)
	require.Equal(t, 10, all[2].Delta)
	require.Equal(t, int64(2000), all[2].CreatedAt)

	page, err := s.ListPointEntries("team1", "me", nil, 2)
	require.NoError(t, err)
	require.Len(t, page, 2)
	last := page[1]
	rest, err := s.ListPointEntries("team1", "me", &PointCursor{CreatedAt: last.CreatedAt, ID: last.ID}, 2)
	require.NoError(t, err)
	require.Len(t, rest, 1)
	require.Equal(t, all[2].ID, rest[0].ID, "the cursor continues after the last line")

	none, err := s.ListPointEntries("team1", "nobody", nil, 10)
	require.NoError(t, err)
	require.Empty(t, none)
	require.NotNil(t, none)
}

// Concurrent requests against the real database (US5 AC1~AC3, SC-001~SC-003).

// requireLedgerMatchesBalances checks that every person's balance is the sum of their ledger lines.
func requireLedgerMatchesBalances(t *testing.T, s *SQLStore) {
	t.Helper()
	var off []string
	require.NoError(t, s.db.Select(&off, `
		SELECT COALESCE(b.user_id, l.user_id) FROM rr_point_balances b
		FULL OUTER JOIN (SELECT team_id, user_id, SUM(delta) AS total FROM rr_point_ledger GROUP BY team_id, user_id) l
			ON l.team_id = b.team_id AND l.user_id = b.user_id
		WHERE COALESCE(b.balance, 0) <> COALESCE(l.total, 0)`))
	require.Empty(t, off, "balances that differ from their ledger")
}

// runTogether starts every job at once and fails the test when they do not all end in time.
func runTogether(t *testing.T, jobs []func() error) []error {
	t.Helper()
	errs := make([]error, len(jobs))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, job := range jobs {
		wg.Add(1)
		go func(i int, job func() error) {
			defer wg.Done()
			<-start
			errs[i] = job()
		}(i, job)
	}
	close(start)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("concurrent requests did not finish: a lock is stuck")
	}
	return errs
}

func TestConcurrentSendsStayWithinTheAllowance(t *testing.T) {
	s := newTestStore(t)
	// 70 of 100 used leaves 30.
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "sender1", 30, 2000), []string{"u1", "u2"}, nil))
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "sender1", 10, 2000), []string{"u3"}, nil))

	jobs := make([]func() error, 5)
	for i := range jobs {
		to := fmt.Sprintf("r%d", i)
		jobs[i] = func() error {
			return s.CreateRecognition(pointedRecognition("team1", "sender1", 10, 3000), []string{to}, nil)
		}
	}
	ok, refused := 0, 0
	for _, err := range runTogether(t, jobs) {
		var allowanceErr *PointsAllowanceError
		switch {
		case err == nil:
			ok++
		case errors.As(err, &allowanceErr):
			refused++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	require.Equal(t, 3, ok, "30 left fits three sends of 10")
	require.Equal(t, 2, refused)
	used, err := pointsUsed(s.db, "team1", "sender1", 1000)
	require.NoError(t, err)
	require.Equal(t, 100, used, "the allowance is never exceeded")
	requireLedgerMatchesBalances(t, s)
}

func TestCrossSendsDoNotDeadlock(t *testing.T) {
	s := newTestStore(t)
	const rounds = 20
	jobs := make([]func() error, 0, 2*rounds)
	for i := 0; i < rounds; i++ {
		jobs = append(jobs,
			func() error {
				return s.CreateRecognition(pointedRecognition("team1", "a", 1, 2000), []string{"b", "c"}, nil)
			},
			func() error {
				return s.CreateRecognition(pointedRecognition("team1", "b", 1, 2000), []string{"c", "a"}, nil)
			},
		)
	}
	for _, err := range runTogether(t, jobs) {
		require.NoError(t, err)
	}
	require.Equal(t, rounds, balanceOf(t, s, "team1", "a"))
	require.Equal(t, rounds, balanceOf(t, s, "team1", "b"))
	require.Equal(t, 2*rounds, balanceOf(t, s, "team1", "c"))
	requireLedgerMatchesBalances(t, s)
}

func TestGrantsAndCancelsOverlap(t *testing.T) {
	s := newTestStore(t)
	var old []Recognition
	for i := 0; i < 6; i++ {
		r := pointedRecognition("team1", fmt.Sprintf("s%d", i%3), 5, 2000)
		require.NoError(t, s.CreateRecognition(r, []string{"u1", "u2"}, nil))
		old = append(old, r)
	}

	var jobs []func() error
	for i, r := range old {
		id := r.ID
		// Each old recognition is taken back twice at once, by a cancel and a delete or by two deletes.
		if i%2 == 0 {
			jobs = append(jobs, func() error { return s.CancelRecognition(id, 0) })
		} else {
			jobs = append(jobs, func() error { return s.DeleteRecognition(id, 0) })
		}
		jobs = append(jobs, func() error { return s.DeleteRecognition(id, 0) })
		sender := fmt.Sprintf("s%d", i%3)
		jobs = append(jobs, func() error {
			return s.CreateRecognition(pointedRecognition("team1", sender, 3, 3000), []string{"u1", "u3"}, nil)
		})
	}
	for _, err := range runTogether(t, jobs) {
		if err != nil {
			require.ErrorIs(t, err, ErrRecognitionNotFound, "only a cancel that came second finds nothing")
		}
	}

	require.Len(t, pointLines(t, s, PointKindRecognitionCancel), 2*len(old), "each recognition is taken back once per person")
	require.Equal(t, 6*3, balanceOf(t, s, "team1", "u1"), "only the new recognitions remain")
	require.Equal(t, 0, balanceOf(t, s, "team1", "u2"))
	require.Equal(t, 6*3, balanceOf(t, s, "team1", "u3"))
	var left int
	require.NoError(t, s.db.Get(&left, `SELECT COUNT(*) FROM rr_recognitions WHERE created_at = 2000`))
	require.Zero(t, left, "no recognition stays without its points or the other way round")
	requireLedgerMatchesBalances(t, s)
}

func TestPointMismatches(t *testing.T) {
	s := newTestStore(t)
	require.NoError(t, s.CreateRecognition(pointedRecognition("team1", "sender1", 10, 2000), []string{"u1", "u2"}, nil))
	require.NoError(t, s.CreateRecognition(pointedRecognition("team2", "sender1", 10, 2000), []string{"u1"}, nil))

	off, err := s.PointMismatches("team1")
	require.NoError(t, err)
	require.Empty(t, off, "a ledger kept in step has no mismatch")

	// A balance changed outside the ledger, and a balance with no ledger lines at all.
	_, err = s.db.Exec(`UPDATE rr_point_balances SET balance = balance + 1 WHERE team_id = 'team1' AND user_id = 'u2'`)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_point_balances (team_id, user_id, balance, updated_at) VALUES ('team1', 'u0', 5, 1)`)
	require.NoError(t, err)

	off, err = s.PointMismatches("team1")
	require.NoError(t, err)
	require.Equal(t, []string{"u0", "u2"}, off)
	require.Equal(t, 11, balanceOf(t, s, "team1", "u2"), "nothing is fixed")

	off, err = s.PointMismatches("team2")
	require.NoError(t, err)
	require.Empty(t, off, "another team's balances are not read")
}

// Cosigning and the 15-minute edit leave points alone (FR-022, research R12).
func TestCosignAndEditLeavePointsAlone(t *testing.T) {
	s := newTestStore(t)
	r := pointedRecognition("team1", "sender1", 10, 2000)
	require.NoError(t, s.CreateRecognition(r, []string{"u1", "u2"}, nil))
	lines := ledgerCount(t, s)

	added, err := s.AddCosign(r.ID, "u3", 2100)
	require.NoError(t, err)
	require.True(t, added)
	require.NoError(t, s.UpdateRecognitionContent(r.ID, "thanks again for the help", nil))
	removed, err := s.RemoveCosign(r.ID, "u3")
	require.NoError(t, err)
	require.True(t, removed)

	require.Equal(t, lines, ledgerCount(t, s), "no ledger line is added")
	require.Equal(t, 10, balanceOf(t, s, "team1", "u1"))
	require.Equal(t, 10, balanceOf(t, s, "team1", "u2"))
	require.Equal(t, 0, balanceOf(t, s, "team1", "u3"), "a cosigner neither gives nor gets points")
	got, err := s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, 10, got.Points)
	used, err := pointsUsed(s.db, "team1", "sender1", 1000)
	require.NoError(t, err)
	require.Equal(t, 20, used)
	used, err = pointsUsed(s.db, "team1", "u3", 1000)
	require.NoError(t, err)
	require.Zero(t, used)
	requireLedgerMatchesBalances(t, s)
}

func TestListPointEntriesShowsPrivacyAndMemo(t *testing.T) {
	s := newTestStore(t)
	public := pointedRecognition("team1", "a", 10, 2000)
	require.NoError(t, s.CreateRecognition(public, []string{"me"}, nil))
	private := pointedRecognition("team1", "b", 5, 3000)
	private.Visibility = RecognitionPrivate
	require.NoError(t, s.CreateRecognition(private, []string{"me"}, nil))

	tx, err := s.db.Beginx()
	require.NoError(t, err)
	require.NoError(t, lockPointBalances(tx, "team1", []string{"me"}, 4000))
	require.NoError(t, addPointLine(tx, "team1", "me", PointKindAdjustment, 7, pointRefAdjustment, "adj1", "admin", "missed prize", 4000))
	require.NoError(t, tx.Commit())

	all, err := s.ListPointEntries("team1", "me", nil, 10)
	require.NoError(t, err)
	require.Len(t, all, 3)

	require.Equal(t, PointKindAdjustment, all[0].Kind)
	require.Equal(t, 7, all[0].Delta)
	require.Equal(t, strPtr("admin"), all[0].ActorID)
	require.Equal(t, "missed prize", all[0].Memo)
	require.Nil(t, all[0].RecognitionID, "an adjustment is not about a recognition")
	require.False(t, all[0].Private)

	require.True(t, all[1].Private, "a thank-you message line is marked private")
	require.Equal(t, &private.ID, all[1].RecognitionID)
	require.Empty(t, all[1].Memo)

	require.False(t, all[2].Private)
	require.Equal(t, 22, balanceOf(t, s, "team1", "me"), "10 + 5 + the adjustment of 7")
}

// Canceling deletes the recognition, so its lines can no longer say whether it was a thank-you
// message. They are private from then on: the sender never reaches an admin (019 FR-004).
func TestCanceledRecognitionLinesArePrivate(t *testing.T) {
	s := newTestStore(t)
	thanks := pointedRecognition("team1", "b", 5, 2000)
	thanks.Visibility = RecognitionPrivate
	require.NoError(t, s.CreateRecognition(thanks, []string{"me"}, nil))
	public := pointedRecognition("team1", "a", 10, 3000)
	require.NoError(t, s.CreateRecognition(public, []string{"me"}, nil))
	require.NoError(t, s.CancelRecognition(thanks.ID, 0))
	require.NoError(t, s.CancelRecognition(public.ID, 0))

	all, err := s.ListPointEntries("team1", "me", nil, 10)
	require.NoError(t, err)
	require.Len(t, all, 4)
	for _, e := range all {
		require.True(t, e.Private, "%s of a canceled recognition", e.Kind)
	}
}
