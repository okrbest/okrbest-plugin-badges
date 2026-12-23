//go:build scale

package sqlstore

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The launch scale of the roadmap (stage 6): one team of 5,000 people with a million
// recognitions over two years. Run with `go test -tags scale -run TestAtLaunchScale ./sqlstore`.
const (
	scaleUsers        = 5000
	scaleRecognitions = 1000000
	scaleUnits        = 100
	scaleDay          = int64(24 * 60 * 60 * 1000)
	scaleSpan         = 730 * scaleDay
	scaleNow          = int64(2000000000000)
	scaleRuns         = 40

	// scaleLimit is the launch criterion: p95 within 500 ms. The analytics count the source on
	// every request, so their time grows with the range; a quarter and a year have their own
	// limits (specs/029-performance, decided 2026-12-23).
	scaleLimit        = 500 * time.Millisecond
	scaleLimitQuarter = time.Second
	scaleLimitYear    = 3 * time.Second

	// A read slower than scaleSlow is measured a few times only, and one that passes scaleGiveUp
	// is stopped by the database and reported as such, so a run always ends.
	scaleSlow     = 3 * time.Second
	scaleSlowRuns = 5
	scaleGiveUp   = 20 * time.Second
)

// scaleAt is when recognition g was sent: r1 is the newest, and they are spread evenly.
func scaleAt(g int) int64 {
	return scaleNow - int64(g-1)*(scaleSpan/scaleRecognitions)
}

func seedLaunchScale(t *testing.T, s *SQLStore) []string {
	t.Helper()
	values := make([]string, 8)
	for i := range values {
		values[i] = addValue(t, s, "team1", fmt.Sprintf("Value %d", i)).ID
	}
	step := scaleSpan / scaleRecognitions
	for _, stmt := range []string{
		// Senders are skewed: a few people send far more than the rest. One in seven is a private
		// thank-you; public ones have their card in one of twenty channels.
		fmt.Sprintf(`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, channel_id, post_id, created_at)
		 SELECT 'r' || g, 'team1', 'u' || floor(%d * power(random(), 2))::int,
		        'Thank you for the careful help with the release this week',
		        CASE WHEN g %% 7 = 0 THEN 'private' ELSE 'public' END,
		        CASE WHEN g %% 7 = 0 THEN NULL ELSE 'c' || (g %% 20) END,
		        CASE WHEN g %% 7 = 0 THEN NULL ELSE 'p' || g END,
		        %d - (g - 1)::bigint * %d
		 FROM generate_series(1, %d) g`, scaleUsers, scaleNow, step, scaleRecognitions),
		// One recipient each, a second one for three in ten.
		fmt.Sprintf(`INSERT INTO rr_recognition_recipients (recognition_id, user_id, relation, same_unit, sender_unit_id, recipient_unit_id, points)
		 SELECT 'r' || g, 'u' || ((g::bigint * 7919 + k * 2473) %% %d), (ARRAY['up','down','peer','unknown'])[1 + g %% 4], g %% 3 = 0,
		        'unit' || (g %% %d), 'unit' || ((g + k * (g %% 3)) %% %d), CASE WHEN g %% 5 = 0 THEN 10 ELSE 0 END
		 FROM generate_series(1, %d) g, generate_series(1, 2) k
		 WHERE k = 1 OR g %% 10 < 3
		 ON CONFLICT DO NOTHING`, scaleUsers, scaleUnits, scaleUnits, scaleRecognitions),
		fmt.Sprintf(`INSERT INTO rr_recognition_cosigns (recognition_id, user_id, created_at)
		 SELECT 'r' || g, 'u' || ((g * 13 + k * 101) %% %d), %d - (g - 1)::bigint * %d
		 FROM generate_series(1, %d) g, generate_series(1, 2) k
		 WHERE g %% 7 <> 0 AND g %% 5 = 0
		 ON CONFLICT DO NOTHING`, scaleUsers, scaleNow, step, scaleRecognitions),
		fmt.Sprintf(`INSERT INTO rr_recognition_posts (post_id, recognition_id, kind, user_id)
		 SELECT 'p' || g, 'r' || g, 'card', NULL FROM generate_series(1, %d) g WHERE g %% 7 <> 0`, scaleRecognitions),
		fmt.Sprintf(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, ref_type, ref_id, actor_id, idempotency_key, created_at)
		 SELECT 'l' || g, 'team1', 'u' || ((g::bigint * 7919 + 2473) %% %d), 'recognition', 10, 'recognition', 'r' || g, 'u0', 'k' || g,
		        %d - (g - 1)::bigint * %d
		 FROM generate_series(1, %d) g WHERE g %% 5 = 0`, scaleUsers, scaleNow, step, scaleRecognitions),
		`INSERT INTO rr_point_balances (team_id, user_id, balance, updated_at)
		 SELECT team_id, user_id, SUM(delta), MAX(created_at) FROM rr_point_ledger GROUP BY team_id, user_id`,
	} {
		_, err := s.db.Exec(stmt)
		require.NoError(t, err, stmt[:60])
	}
	// Six in ten name a value, some of them two.
	for i, v := range values[:2] {
		_, err := s.db.Exec(fmt.Sprintf(`INSERT INTO rr_recognition_values (recognition_id, value_id)
			SELECT 'r' || g, $1 FROM generate_series(1, %d) g WHERE g %% 10 < $2 AND g %% 2 = $3`, scaleRecognitions), v, 6, i)
		require.NoError(t, err)
	}
	for i, v := range values[2:] {
		_, err := s.db.Exec(fmt.Sprintf(`INSERT INTO rr_recognition_values (recognition_id, value_id)
			SELECT 'r' || g, $1 FROM generate_series(1, %d) g WHERE g %% 60 = $2`, scaleRecognitions), v, i)
		require.NoError(t, err)
	}
	// A few cards are gone and a few are award cards, so the reads pay for leaving them out.
	cycle := openAwardCycle(t, s, createAwardProgram(t, s, "team1", "Award"), time.Hour)
	_, err := s.db.Exec(fmt.Sprintf(`UPDATE rr_recognitions SET post_missing_at = created_at + 1
		WHERE id IN (SELECT 'r' || g FROM generate_series(1, %d, 400) g)`, scaleRecognitions))
	require.NoError(t, err)
	_, err = s.db.Exec(fmt.Sprintf(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id)
		SELECT $1, 'u' || g, 'r' || (g * 500 + 3) FROM generate_series(1, %d) g`, scaleRecognitions/500-1), cycle.ID)
	require.NoError(t, err)

	// The host's tables the summary reads: the team's members and where each one works.
	createCoreMemberTables(t, s)
	createCoreOrgTables(t, s, true)
	for _, stmt := range []string{
		fmt.Sprintf(`INSERT INTO users (id, username) SELECT 'u' || g, 'user' || g FROM generate_series(0, %d) g`, scaleUsers-1),
		fmt.Sprintf(`INSERT INTO teammembers (teamid, userid, schemeguest, createat)
		 SELECT 'team1', 'u' || g, false, 1 FROM generate_series(0, %d) g`, scaleUsers-1),
		// Ten divisions of ten departments; everyone works in a department.
		`INSERT INTO orgunits (id, teamid, name, type, parentid) SELECT 'div' || g, 'team1', 'Division ' || g, 'division', '' FROM generate_series(0, 9) g`,
		fmt.Sprintf(`INSERT INTO orgunits (id, teamid, name, type, parentid)
		 SELECT 'unit' || g, 'team1', 'Department ' || g, 'department', 'div' || (g %% 10) FROM generate_series(0, %d) g`, scaleUnits-1),
		`INSERT INTO positiondefinitions (id, teamid, name, rank, kind)
		 SELECT 'pos' || g, 'team1', 'Grade ' || g, g, 'position' FROM generate_series(1, 6) g`,
		`INSERT INTO positiondefinitions (id, teamid, name, rank, kind) VALUES ('lead', 'team1', 'Lead', 0, 'duty')`,
		fmt.Sprintf(`INSERT INTO userorgprofiles (teamid, userid, primaryorgunitid, primarypositionid, primarydutyid)
		 SELECT 'team1', 'u' || g, 'unit' || (g %% %d), 'pos' || (1 + g %% 6), CASE WHEN g < %d THEN 'lead' ELSE '' END
		 FROM generate_series(0, %d) g`, scaleUnits, scaleUnits, scaleUsers-1),
	} {
		_, err := s.db.Exec(stmt)
		require.NoError(t, err, stmt[:60])
	}
	_, err = s.db.Exec(`ANALYZE`)
	require.NoError(t, err)
	return values
}

type scaleResult struct {
	name     string
	required bool
	limit    time.Duration
	p50, p95 time.Duration
	max      time.Duration
	runs     int
	gaveUp   bool
	skipped  bool
}

// scaleLimitOf is the criterion of a read, by its name.
func scaleLimitOf(name string) time.Duration {
	switch {
	case strings.HasPrefix(name, "analytics:") && strings.HasSuffix(name, "366 days"):
		return scaleLimitYear
	case strings.HasPrefix(name, "analytics:") && strings.HasSuffix(name, "90 days"):
		return scaleLimitQuarter
	}
	return scaleLimit
}

// scaleStopped tells that the statement was stopped at scaleGiveUp.
func scaleStopped(err error) bool {
	return err != nil && strings.Contains(err.Error(), "57014")
}

// scaleStore is the store under measure, for scaleRun to stop its statements.
var scaleStore *SQLStore

// scaleRun runs fn and, when it passes scaleGiveUp, cancels what this database user is running
// so that fn returns. The scale test runs alone, so nothing else is stopped.
func scaleRun(fn func(run int) error, run int) error {
	done := make(chan error, 1)
	go func() { done <- fn(run) }()
	select {
	case err := <-done:
		return err
	case <-time.After(scaleGiveUp):
		_, _ = scaleStore.db.Exec(`SELECT pg_cancel_backend(pid) FROM pg_stat_activity
			WHERE pid <> pg_backend_pid() AND state = 'active' AND usename = current_user AND datname = current_database()`)
		return <-done
	}
}

// scaleMeasure runs fn scaleRuns times after one warm-up, each time with another run number so a
// case can vary who asks and for what, and returns the median, the 95th percentile and the worst.
func scaleMeasure(t *testing.T, name string, required bool, fn func(run int) error) scaleResult {
	t.Helper()
	result := scaleResult{name: name, required: required, limit: scaleLimitOf(name)}
	// RR_SCALE_ONLY narrows a run to the reads whose name has the text, while working on one.
	if only := os.Getenv("RR_SCALE_ONLY"); only != "" && !strings.Contains(name, only) {
		result.skipped = true
		return result
	}
	start := time.Now()
	err := scaleRun(fn, 0)
	warmUp := time.Since(start)
	if scaleStopped(err) {
		result.gaveUp, result.p50, result.p95, result.max = true, scaleGiveUp, scaleGiveUp, scaleGiveUp
		t.Logf("%s: stopped after %s", name, scaleGiveUp)
		return result
	}
	require.NoError(t, err, name)
	runs := scaleRuns
	if warmUp > scaleSlow {
		runs = scaleSlowRuns
	}
	took := make([]time.Duration, runs)
	for i := range took {
		start := time.Now()
		err := scaleRun(fn, i+1)
		took[i] = time.Since(start)
		if scaleStopped(err) {
			took[i], result.gaveUp = scaleGiveUp, true
			continue
		}
		require.NoError(t, err, name)
	}
	sort.Slice(took, func(a, b int) bool { return took[a] < took[b] })
	result.runs = runs
	result.p50, result.p95, result.max = took[len(took)/2], took[int(math.Ceil(0.95*float64(len(took))))-1], took[len(took)-1]
	t.Logf("%s: p50 %s, p95 %s, max %s (%d runs)", name, result.p50.Round(100*time.Microsecond),
		result.p95.Round(100*time.Microsecond), result.max.Round(100*time.Microsecond), runs)
	return result
}

func TestAtLaunchScale(t *testing.T) {
	s := newTestStore(t)
	seeded := time.Now()
	seedLaunchScale(t, s)
	t.Logf("seeded %d recognitions for %d people in %s", scaleRecognitions, scaleUsers, time.Since(seeded).Round(time.Second))

	scaleStore = s

	members := make([]string, scaleUsers)
	for i := range members {
		members[i] = fmt.Sprintf("u%d", i)
	}
	user := func(run int) string { return fmt.Sprintf("u%d", (run*397)%scaleUsers) }
	weeksOf := func(from, to int64) []int64 {
		starts := []int64{}
		for at := from; at < to; at += 7 * scaleDay {
			starts = append(starts, at)
		}
		return starts
	}
	// What one request for the analytics summary (or its CSV) reads: the team's members, where
	// they work, and the counts of the range and of the range before it.
	analytics := func(days int64, scoped bool) func(int) error {
		return func(run int) error {
			people, err := s.NudgeMembers("team1")
			if err != nil {
				return err
			}
			ids := make([]string, len(people))
			for i, m := range people {
				ids[i] = m.UserID
			}
			if _, err = s.OrgProfiles("team1", ids); err != nil {
				return err
			}
			if _, err = s.OrgUnits("team1"); err != nil {
				return err
			}
			if _, err = s.OrgPositions("team1"); err != nil {
				return err
			}
			if _, err = s.LeaderDutyIDs("team1"); err != nil {
				return err
			}
			from := scaleNow - days*scaleDay
			q := AnalyticsQuery{TeamID: "team1", From: from, To: scaleNow + 1, Members: ids, WeekStarts: weeksOf(from, scaleNow)}
			if scoped {
				// A division of 250 people.
				start := (run * 250) % (scaleUsers - 250)
				q.Members, q.Scoped = members[start:start+250], true
			}
			now, err := s.AnalyticsCounts(q)
			if err != nil {
				return err
			}
			q.From, q.To, q.WeekStarts, q.TotalsOnly = from-days*scaleDay, from, nil, true
			before, err := s.AnalyticsCounts(q)
			if err != nil {
				return err
			}
			// A read that counts nothing is fast and proves nothing.
			if now.Recognitions == 0 || before.Recognitions == 0 || len(now.ParticipantIDs) == 0 || len(now.RecipientIDs) == 0 ||
				len(now.Values) == 0 || len(now.Flows) == 0 || now.Relations.Peer == 0 {
				return fmt.Errorf("the analytics counted nothing: %d and %d recognitions", now.Recognitions, before.Recognitions)
			}
			return nil
		}
	}
	// What one request for the dashboard summary reads: the range and the one before it.
	culture := func(days int64) func(int) error {
		return func(int) error {
			from := scaleNow - days*scaleDay
			stats, err := s.CultureStats("team1", from, scaleNow+1)
			if err != nil {
				return err
			}
			before, err := s.CultureRecognitions("team1", from-days*scaleDay, from)
			if err != nil {
				return err
			}
			if stats.Recognitions == 0 || stats.Participants == 0 || len(stats.TopValues) == 0 || before == 0 {
				return fmt.Errorf("the culture summary counted nothing: %d and %d recognitions", stats.Recognitions, before)
			}
			return nil
		}
	}
	page := func(tab string, deep bool) func(int) error {
		return func(run int) error {
			f := RecognitionPageFilter{TeamID: "team1", Tab: tab, Limit: 20}
			if tab == RecognitionTabReceived || tab == RecognitionTabSent {
				f.UserID = user(run)
			}
			if tab == RecognitionTabDepartment {
				f.UnitIDs = []string{fmt.Sprintf("unit%d", run%scaleUnits)}
			}
			if deep {
				g := 1000 + run*20000
				f.Before = &RecognitionCursor{CreatedAt: scaleAt(g), ID: fmt.Sprintf("r%d", g)}
			}
			_, err := s.ListRecognitionPage(f)
			return err
		}
	}

	results := []scaleResult{
		// The feed (recognition panel) and one card.
		scaleMeasure(t, "feed: all, first page", true, page(RecognitionTabAll, false)),
		scaleMeasure(t, "feed: all, deep page", true, page(RecognitionTabAll, true)),
		scaleMeasure(t, "feed: received, first page", true, page(RecognitionTabReceived, false)),
		scaleMeasure(t, "feed: received, deep page", true, page(RecognitionTabReceived, true)),
		scaleMeasure(t, "feed: sent, first page", true, page(RecognitionTabSent, false)),
		scaleMeasure(t, "feed: sent, deep page", true, page(RecognitionTabSent, true)),
		scaleMeasure(t, "feed: department, first page", true, page(RecognitionTabDepartment, false)),
		scaleMeasure(t, "feed: department, deep page", true, page(RecognitionTabDepartment, true)),
		scaleMeasure(t, "card: recognition, cosigns, posts", true, func(run int) error {
			id := fmt.Sprintf("r%d", 5+run*24000)
			if _, err := s.GetRecognition(id); err != nil {
				return err
			}
			if _, err := s.GetCosignSummary(id); err != nil {
				return err
			}
			_, err := s.ListRecognitionPosts(id)
			return err
		}),

		// The analytics tab (admins and leaders), its export, and the dashboard summary.
		scaleMeasure(t, "analytics: team, 7 days", true, analytics(7, false)),
		scaleMeasure(t, "analytics: team, 30 days", true, analytics(30, false)),
		scaleMeasure(t, "analytics: team, 90 days", true, analytics(90, false)),
		scaleMeasure(t, "analytics: team, 366 days", true, analytics(366, false)),
		scaleMeasure(t, "analytics: unit of 250, 7 days", true, analytics(7, true)),
		scaleMeasure(t, "analytics: unit of 250, 30 days", true, analytics(30, true)),
		scaleMeasure(t, "analytics: unit of 250, 90 days", true, analytics(90, true)),
		scaleMeasure(t, "analytics: unit of 250, 366 days", true, analytics(366, true)),
		scaleMeasure(t, "culture summary: week", true, culture(7)),
		scaleMeasure(t, "culture summary: month", true, culture(30)),

		// Other reads that grow with the same data. Measured for the record, not part of the criterion.
		scaleMeasure(t, "weekly summary: one person", false, func(run int) error {
			_, err := s.WeeklySummaryFor("team1", user(run), scaleNow-7*scaleDay, scaleNow+1, 3)
			return err
		}),
		scaleMeasure(t, "weekly summary: who received", false, func(int) error {
			_, err := s.WeeklySummaryRecipients("team1", scaleNow-7*scaleDay, scaleNow+1)
			return err
		}),
		scaleMeasure(t, "points: summary", false, func(run int) error {
			_, err := s.PointsSummary("team1", user(run), scaleNow-30*scaleDay)
			return err
		}),
		scaleMeasure(t, "points: history, first page", false, func(run int) error {
			_, err := s.ListPointEntries("team1", user(run), nil, 20)
			return err
		}),
		scaleMeasure(t, "mutual review: pairs, 90 days", false, func(int) error {
			_, err := s.ListMutualPairs("team1", scaleNow-90*scaleDay, nil, 20)
			return err
		}),
	}

	var out strings.Builder
	out.WriteString("| read | p50 | p95 | max | runs | criterion |\n|---|---|---|---|---|---|\n")
	over := []string{}
	for _, r := range results {
		if r.skipped {
			continue
		}
		verdict := "for the record"
		if r.required {
			verdict = fmt.Sprintf("within %s", r.limit)
			if r.p95 > r.limit {
				verdict = fmt.Sprintf("OVER %s", r.limit)
				over = append(over, fmt.Sprintf("%s (p95 %s)", r.name, r.p95.Round(time.Millisecond)))
			}
		}
		if r.gaveUp {
			verdict += fmt.Sprintf(" (stopped at %s)", scaleGiveUp)
		}
		fmt.Fprintf(&out, "| %s | %s | %s | %s | %d | %s |\n", r.name,
			r.p50.Round(100*time.Microsecond), r.p95.Round(100*time.Microsecond), r.max.Round(100*time.Microsecond), r.runs, verdict)
	}
	t.Log("\n" + out.String())
	if path := os.Getenv("RR_SCALE_REPORT"); path != "" {
		require.NoError(t, os.WriteFile(path, []byte(out.String()), 0o600)) //nolint:gosec // the person running the test names the file
	}
	require.Empty(t, over, "reads over the launch criterion at p95")
}

// How long migration 000019 takes on a database that already holds the launch-scale data: the
// tables under a recognition are locked while it runs, so this is the upgrade window.
func TestRangeReadsMigrationAtLaunchScale(t *testing.T) {
	s := newTestStore(t)
	seedLaunchScale(t, s)
	down, err := Assets.ReadFile("migrations/000019_range_reads.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000019_range_reads.up.sql")
	require.NoError(t, err)
	_, err = s.db.Exec(string(down))
	require.NoError(t, err)

	start := time.Now()
	tx, err := s.db.Begin()
	require.NoError(t, err)
	_, err = tx.Exec(string(up))
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	took := time.Since(start)

	var rows, empty int
	require.NoError(t, s.db.Get(&rows, `SELECT (SELECT COUNT(*) FROM rr_recognition_recipients) + (SELECT COUNT(*) FROM rr_recognition_values)
		+ (SELECT COUNT(*) FROM rr_recognition_cosigns)`))
	require.NoError(t, s.db.Get(&empty, `SELECT (SELECT COUNT(*) FROM rr_recognition_recipients WHERE team_id IS NULL OR recognized_at IS NULL)
		+ (SELECT COUNT(*) FROM rr_recognition_values WHERE team_id IS NULL OR recognized_at IS NULL)
		+ (SELECT COUNT(*) FROM rr_recognition_cosigns WHERE team_id IS NULL OR visibility IS NULL)`))
	t.Logf("migration 000019 filled %d rows under %d recognitions in %s", rows, scaleRecognitions, took.Round(time.Second))
	require.Zero(t, empty, "every row carries its recognition's team and time")
}
