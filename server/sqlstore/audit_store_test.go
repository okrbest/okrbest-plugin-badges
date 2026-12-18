package sqlstore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAuditMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	// A 017 ledger line and a 018 redemption line written before the migration stay as they were.
	_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
		VALUES ('l1', 'team1', 'u1', 'recognition', 10, 'recognition:r1:u1', 1),
		       ('l2', 'team1', 'u1', 'redemption', -5, 'redemption:d1:u1', 2)`)
	require.NoError(t, err)

	down, err := Assets.ReadFile("migrations/000012_audit.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000012_audit.up.sql")
	require.NoError(t, err)

	count := func(query string) int {
		var n int
		require.NoError(t, s.db.Get(&n, query))
		return n
	}
	auditTable := func() int {
		return count(`SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name = 'rr_audit_log'`)
	}
	ledgerKind := func(id, kind string) error {
		_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
			VALUES ($1, 'team1', 'u1', $2, 5, $1, 1)`, id, kind)
		return err
	}

	require.Equal(t, 1, auditTable())
	require.NoError(t, ledgerKind("l3", "adjustment"))
	require.Error(t, ledgerKind("l4", "gift"), "only the five kinds are allowed")

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, auditTable())
	require.Equal(t, 2, count(`SELECT count(*) FROM rr_point_ledger WHERE id IN ('l1', 'l2')`), "017 and 018 lines survive down")
	require.Equal(t, 0, count(`SELECT count(*) FROM rr_point_ledger WHERE kind = 'adjustment'`))
	require.Error(t, ledgerKind("l5", "adjustment"), "down restores the 018 kinds")
	require.NoError(t, ledgerKind("l6", "redemption_refund"))

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 1, auditTable())
	require.Equal(t, 2, count(`SELECT count(*) FROM rr_point_ledger WHERE id IN ('l1', 'l2')`))
	require.NoError(t, ledgerKind("l7", "adjustment"))
}

func TestAuditTableRules(t *testing.T) {
	s := newTestStore(t)
	line := func(id, category, action string, requestKey any) error {
		_, err := s.db.Exec(`INSERT INTO rr_audit_log (id, team_id, actor_id, subject_id, category, action,
				entity_type, entity_id, detail, request_key, created_at)
			VALUES ($1, 'team1', 'a1', NULL, $2, $3, 'adjustment', $1, '{}', $4, 1)`, id, category, action, requestKey)
		return err
	}

	require.NoError(t, line("x1", "adjustment", "points_adjusted", "key-1"))
	require.Error(t, line("x2", "adjustment", "points_adjusted", "key-1"), "a request key is used once per team and actor")
	require.NoError(t, line("x3", "adjustment", "points_adjusted", nil))
	require.NoError(t, line("x4", "adjustment", "points_adjusted", nil), "lines without a request key never collide")
	require.Error(t, line("x5", "badges", "points_adjusted", nil), "unknown category")
	require.Error(t, line("x6", "settings", "settings_deleted", nil), "unknown action")

	for i, action := range []string{
		"points_settings_changed", "reward_manager_added", "reward_manager_removed",
	} {
		require.NoError(t, line("s"+string(rune('a'+i)), "settings", action, nil), action)
	}
	for i, action := range []string{
		"reward_created", "reward_updated", "reward_hidden", "reward_shown", "reward_image_set", "reward_image_removed",
	} {
		require.NoError(t, line("w"+string(rune('a'+i)), "reward", action, nil), action)
	}
	for i, action := range []string{
		"redemption_requested", "redemption_approved", "redemption_rejected", "redemption_fulfilled", "redemption_cancelled", //nolint:misspell // value in migration 000012
	} {
		require.NoError(t, line("d"+string(rune('a'+i)), "redemption", action, nil), action)
	}
	require.NoError(t, line("r1", "recognition", "recognition_hidden", nil))

	var detail string
	require.NoError(t, s.db.Get(&detail, `SELECT detail::text FROM rr_audit_log WHERE id = 'x1'`))
	require.Equal(t, "{}", detail)
}

func TestAuditLinesWriteAndRead(t *testing.T) {
	s := newTestStore(t)
	write := func(lines ...AuditLine) {
		tx, err := s.db.Beginx()
		require.NoError(t, err)
		require.NoError(t, addAuditLines(tx, lines...))
		require.NoError(t, tx.Commit())
	}

	write() // no lines is fine and writes nothing
	write(
		AuditLine{TeamID: "team1", ActorID: "admin", SubjectID: "u1", Category: AuditCategoryAdjustment,
			Action: AuditActionPointsAdjusted, EntityType: "adjustment", EntityID: "e1",
			Detail: map[string]any{"delta": 10, "reason": "missed prize"}, CreatedAt: 100},
		AuditLine{TeamID: "team1", ActorID: "u1", Category: AuditCategorySettings,
			Action: AuditActionPointsSettingsChanged, EntityType: "team_settings", EntityID: "team1", CreatedAt: 200},
		AuditLine{TeamID: "team1", SubjectID: "u2", Category: AuditCategoryRecognition,
			Action: AuditActionRecognitionHidden, EntityType: "recognition", EntityID: "r1", CreatedAt: 300},
		AuditLine{TeamID: "team2", ActorID: "u1", Category: AuditCategorySettings,
			Action: AuditActionPointsSettingsChanged, EntityType: "team_settings", EntityID: "team2", CreatedAt: 400},
	)

	all, err := s.ListAuditLines("team1", AuditFilter{}, nil, 50)
	require.NoError(t, err)
	require.Len(t, all, 3, "another team's lines stay out")
	require.Equal(t, []string{"r1", "team1", "e1"}, []string{all[0].EntityID, all[1].EntityID, all[2].EntityID}, "newest first")
	require.Empty(t, all[0].ActorID, "no actor reads back empty")
	require.Equal(t, "u2", all[0].SubjectID)
	require.NotEmpty(t, all[2].ID)
	require.JSONEq(t, `{"delta": 10, "reason": "missed prize"}`, string(all[2].Detail.(json.RawMessage)))
	require.JSONEq(t, `{}`, string(all[1].Detail.(json.RawMessage)), "a line without detail reads back as an empty object")

	byCategory, err := s.ListAuditLines("team1", AuditFilter{Category: AuditCategorySettings}, nil, 50)
	require.NoError(t, err)
	require.Len(t, byCategory, 1)
	require.Equal(t, "team1", byCategory[0].EntityID)

	byPerson, err := s.ListAuditLines("team1", AuditFilter{UserID: "u1"}, nil, 50)
	require.NoError(t, err)
	require.Len(t, byPerson, 2, "the person is the actor or the subject")
	require.Equal(t, "team1", byPerson[0].EntityID)
	require.Equal(t, "e1", byPerson[1].EntityID)

	both, err := s.ListAuditLines("team1", AuditFilter{Category: AuditCategoryAdjustment, UserID: "u1"}, nil, 50)
	require.NoError(t, err)
	require.Len(t, both, 1)

	page, err := s.ListAuditLines("team1", AuditFilter{}, nil, 2)
	require.NoError(t, err)
	require.Len(t, page, 2)
	next, err := s.ListAuditLines("team1", AuditFilter{}, &AuditCursor{CreatedAt: page[1].CreatedAt, ID: page[1].ID}, 2)
	require.NoError(t, err)
	require.Len(t, next, 1)
	require.Equal(t, "e1", next[0].EntityID)
}

func TestAuditLinesAreNeverChangedByStoreCode(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	changing := regexp.MustCompile(`(?i)(UPDATE\s+rr_audit_log|DELETE\s+FROM\s+rr_audit_log|TRUNCATE\s+(TABLE\s+)?rr_audit_log)`)
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f) //nolint:gosec // the package's own source files, listed by the test
		require.NoError(t, err)
		require.False(t, changing.Match(src), "%s changes rr_audit_log; the audit log is append only", f)
		checked++
	}
	require.Positive(t, checked)
}

// settingsAudit returns the team's settings audit lines, oldest first, with their detail decoded.
func settingsAudit(t *testing.T, s *SQLStore, teamID string) ([]*AuditLine, []map[string]any) {
	t.Helper()
	lines, err := s.ListAuditLines(teamID, AuditFilter{Category: AuditCategorySettings}, nil, 50)
	require.NoError(t, err)
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	details := make([]map[string]any, len(lines))
	for i, l := range lines {
		require.NoError(t, json.Unmarshal(l.Detail.(json.RawMessage), &details[i]))
	}
	return lines, details
}

// failAuditWrites makes every INSERT into the audit table fail in this test's schema, and takes
// the trigger away when the test ends.
func failAuditWrites(t *testing.T, s *SQLStore) {
	t.Helper()
	_, err := s.db.Exec(`CREATE FUNCTION rr_test_fail_audit() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'audit write refused by the test'; END $$`)
	require.NoError(t, err)
	_, err = s.db.Exec(`CREATE TRIGGER rr_test_fail_audit BEFORE INSERT ON rr_audit_log
		FOR EACH ROW EXECUTE FUNCTION rr_test_fail_audit()`)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = s.db.Exec(`DROP TRIGGER IF EXISTS rr_test_fail_audit ON rr_audit_log`)
		_, _ = s.db.Exec(`DROP FUNCTION IF EXISTS rr_test_fail_audit()`)
	})
}

// When the audit line cannot be written, the change it describes is not kept either
// (specs/019-audit-adjustment SC-003, US4/AC1, FR-012).
func TestAuditFailureKeepsEverythingAsItWas(t *testing.T) {
	s := newTestStore(t)
	points := DefaultPointSettings()
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "t1", Timezone: "UTC", UpdatedBy: "a1", UpdatedAt: 1, Points: &points}))
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	five := 5
	coffee := stockReward(t, s, "t1", "Coffee", 30, &five)
	waiting := requested(t, s, coffee, "k1")
	shown := newRecognition("t1")
	require.NoError(t, s.CreateRecognition(shown, []string{"u2", "u3"}, nil))

	var ledgerBefore int
	require.NoError(t, s.db.Get(&ledgerBefore, `SELECT COUNT(*) FROM rr_point_ledger`))
	balanceBefore := balanceOf(t, s, "t1", "u1")
	var auditBefore int
	require.NoError(t, s.db.Get(&auditBefore, `SELECT COUNT(*) FROM rr_audit_log`))
	failAuditWrites(t, s)

	t.Run("settings save", func(t *testing.T) {
		changed := points
		changed.MonthlyAllowance = 200
		require.Error(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "t1", Timezone: "Asia/Seoul", UpdatedBy: "a1", UpdatedAt: 2, Points: &changed}))
		got, err := s.GetTeamRecognitionSettings("t1")
		require.NoError(t, err)
		require.Equal(t, 100, got.Points.MonthlyAllowance)
		require.Equal(t, "UTC", got.Timezone, "the rest of the save is undone too")
		require.Equal(t, int64(1), got.UpdatedAt)
	})

	t.Run("reward item change", func(t *testing.T) {
		price := 60
		_, err := s.UpdateReward("t1", coffee.ID, RewardPatch{Price: &price}, 20, "hr")
		require.Error(t, err)
		got, err := s.GetReward("t1", coffee.ID)
		require.NoError(t, err)
		require.Equal(t, 30, got.Price)
	})

	t.Run("redemption request", func(t *testing.T) {
		_, _, err := ask(s, "t1", "u1", coffee, "k2")
		require.Error(t, err)
		var n int
		require.NoError(t, s.db.Get(&n, `SELECT COUNT(*) FROM rr_redemptions WHERE team_id = 't1'`))
		require.Equal(t, 1, n, "only the request made before")
	})

	t.Run("redemption rejection", func(t *testing.T) {
		_, err := change(s, waiting, "hr", RedemptionRejected, strPtr("no"))
		require.Error(t, err)
		var status string
		require.NoError(t, s.db.Get(&status, `SELECT status FROM rr_redemptions WHERE id = $1`, waiting.ID))
		require.Equal(t, RedemptionRequested, status)
		require.Empty(t, pointLines(t, s, PointKindRedemptionRefund), "no refund")
	})

	t.Run("adjustment", func(t *testing.T) {
		_, _, err := adjust(s, "t1", "u1", "a1", 10, "행사 보상", adjustKey)
		require.Error(t, err)
		require.Empty(t, adjustmentLines(t, s, "t1", "u1"))
	})

	t.Run("recognition hiding", func(t *testing.T) {
		require.Error(t, s.MarkRecognitionPostMissing(shown.ID, 77))
		got, err := s.GetRecognition(shown.ID)
		require.NoError(t, err)
		require.Nil(t, got.PostMissingAt)
	})

	var ledgerAfter int
	require.NoError(t, s.db.Get(&ledgerAfter, `SELECT COUNT(*) FROM rr_point_ledger`))
	require.Equal(t, ledgerBefore, ledgerAfter, "no ledger line was kept")
	require.Equal(t, balanceBefore, balanceOf(t, s, "t1", "u1"))
	require.Equal(t, 5-1, *stockOf(t, s, "t1", coffee.ID), "stock as the one request left it")
	requireLedgerMatchesBalances(t, s)
	var auditAfter int
	require.NoError(t, s.db.Get(&auditAfter, `SELECT COUNT(*) FROM rr_audit_log`))
	require.Equal(t, auditBefore, auditAfter)
}
