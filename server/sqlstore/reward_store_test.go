package sqlstore

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRewardsMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	// A 017 ledger line written before the migration stays as it was.
	_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
		VALUES ('l1', 'team1', 'u1', 'recognition', 10, 'recognition:r1:u1', 1)`)
	require.NoError(t, err)

	down, err := Assets.ReadFile("migrations/000011_rewards.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000011_rewards.up.sql")
	require.NoError(t, err)

	count := func(query string) int {
		var n int
		require.NoError(t, s.db.Get(&n, query))
		return n
	}
	tables := func() int {
		return count(`SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema()
			  AND table_name IN ('rr_reward_managers', 'rr_rewards', 'rr_reward_images', 'rr_redemptions')`)
	}
	ledgerKind := func(id, kind string) error {
		_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
			VALUES ($1, 'team1', 'u1', $2, -5, $1, 1)`, id, kind)
		return err
	}

	require.Equal(t, 4, tables())
	require.NoError(t, ledgerKind("l2", "redemption"))
	require.NoError(t, ledgerKind("l3", "redemption_refund"))
	require.Error(t, ledgerKind("l4", "gift"), "only the four kinds are allowed")

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, tables())
	require.Equal(t, 1, count(`SELECT count(*) FROM rr_point_ledger WHERE id = 'l1'`), "017 lines survive down")
	require.Equal(t, 0, count(`SELECT count(*) FROM rr_point_ledger WHERE kind LIKE 'redemption%'`))
	require.Error(t, ledgerKind("l5", "redemption"), "down restores the 017 kinds")

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 4, tables())
	require.Equal(t, 1, count(`SELECT count(*) FROM rr_point_ledger WHERE id = 'l1'`))
	require.NoError(t, ledgerKind("l6", "redemption"))
}

func TestRewardTableRules(t *testing.T) {
	s := newTestStore(t)
	reward := func(id, name string, active bool, price int, stock, limitCount any, limitPeriod any) error {
		_, err := s.db.Exec(`INSERT INTO rr_rewards (id, team_id, name, description, price, stock, limit_count, limit_period,
				fulfill_note, active, created_at, updated_at)
			VALUES ($1, 'team1', $2, '', $3, $4, $5, $6, '', $7, 1, 1)`, id, name, price, stock, limitCount, limitPeriod, active)
		return err
	}

	require.NoError(t, reward("w1", "Coffee", true, 10, nil, nil, nil))
	require.Error(t, reward("w2", "coffee", true, 10, nil, nil, nil), "active names are unique ignoring case")
	require.NoError(t, reward("w3", "COFFEE", false, 10, nil, nil, nil), "a hidden item may share the name")
	require.Error(t, reward("w4", "Zero", true, 0, nil, nil, nil), "price is at least 1")
	require.Error(t, reward("w5", "Neg", true, 10, -1, nil, nil), "stock never goes below 0")
	require.Error(t, reward("w6", "Half", true, 10, nil, 2, nil), "limit count and period come together")
	require.Error(t, reward("w7", "Week", true, 10, nil, 2, "week"), "only month, quarter and year")
	require.NoError(t, reward("w8", "Lunch", true, 10, 3, 2, "quarter"))

	redemption := func(id, status, key string) error {
		_, err := s.db.Exec(`INSERT INTO rr_redemptions (id, team_id, user_id, reward_id, reward_name, price, status,
				request_key, requested_at)
			VALUES ($1, 'team1', 'u1', 'w1', 'Coffee', 10, $2, $3, 1)`, id, status, key)
		return err
	}
	require.NoError(t, redemption("d1", "requested", "k1"))
	require.Error(t, redemption("d2", "requested", "k1"), "a request key is used once per person")
	require.Error(t, redemption("d3", "pending", "k3"), "unknown status")
}

func TestRedemptionLedgerLineIsKeyedByRedemption(t *testing.T) {
	s := newTestStore(t)
	tx, err := s.db.Beginx()
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	require.NoError(t, lockPointBalances(tx, "team1", []string{"u1"}, 1))
	require.NoError(t, addPointLine(tx, "team1", "u1", PointKindRedemption, -5, pointRefRedemption, "d1", "u1", "", 1))
	require.NoError(t, addPointLine(tx, "team1", "u1", PointKindRedemption, -5, pointRefRedemption, "d1", "u1", "", 2),
		"the same redemption is taken once")
	require.NoError(t, addPointLine(tx, "team1", "u1", PointKindRedemptionRefund, 5, pointRefRedemption, "d1", "boss", "", 3))

	type line struct {
		Kind    string `db:"kind"`
		Delta   int    `db:"delta"`
		RefType string `db:"ref_type"`
		RefID   string `db:"ref_id"`
		ActorID string `db:"actor_id"`
		Key     string `db:"idempotency_key"`
	}
	var lines []line
	require.NoError(t, tx.Select(&lines,
		`SELECT kind, delta, ref_type, ref_id, actor_id, idempotency_key FROM rr_point_ledger ORDER BY created_at`))
	require.Equal(t, []line{
		{"redemption", -5, "redemption", "d1", "u1", "redemption:d1:u1"},
		{"redemption_refund", 5, "redemption", "d1", "boss", "redemption_refund:d1:u1"},
	}, lines)

	var balance int
	require.NoError(t, tx.Get(&balance, `SELECT balance FROM rr_point_balances WHERE team_id = 'team1' AND user_id = 'u1'`))
	require.Equal(t, 0, balance)
}

func TestDBNowMillisMovesWithinATransaction(t *testing.T) {
	s := newTestStore(t)
	tx, err := s.db.Beginx()
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	before := time.Now().UnixMilli()
	first, err := dbNowMillis(tx)
	require.NoError(t, err)
	time.Sleep(20 * time.Millisecond)
	second, err := dbNowMillis(tx)
	require.NoError(t, err)

	require.InDelta(t, before, first, 5000, "the database clock is the wall clock")
	require.Greater(t, second, first, "the clock is read now, not at the start of the transaction")
}

func TestRewardManagerIDs(t *testing.T) {
	s := newTestStore(t)

	ids, err := s.RewardManagerIDs("t1")
	require.NoError(t, err)
	require.NotNil(t, ids, "an empty list, not null")
	require.Empty(t, ids)

	_, err = s.db.Exec(`INSERT INTO rr_reward_managers (team_id, user_id) VALUES ('t1', 'u2'), ('t1', 'u1'), ('t2', 'u9')`)
	require.NoError(t, err)
	ids, err = s.RewardManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u2"}, ids, "sorted, this team only")
}

func newReward(teamID, name string, price int) *Reward {
	return &Reward{TeamID: teamID, Name: name, Price: price, Active: true, CreatedAt: 10, UpdatedAt: 10}
}

func TestCreateAndGetReward(t *testing.T) {
	s := newTestStore(t)

	// US4 AC1: a name and a price are enough.
	created, err := s.CreateReward(newReward("t1", "Coffee", 50), "hr")
	require.NoError(t, err)
	require.Len(t, created.ID, 26)

	got, err := s.GetReward("t1", created.ID)
	require.NoError(t, err)
	require.Equal(t, created, got)
	require.Nil(t, got.Stock, "unlimited stock")
	require.Nil(t, got.LimitCount, "no limit")
	require.Nil(t, got.ImageUpdatedAt, "no image")
	require.True(t, got.Active)

	_, err = s.GetReward("t2", created.ID)
	require.ErrorIs(t, err, ErrRewardNotFound, "another team's item is not found")

	// US4 AC4: an active item with the same name, ignoring case.
	_, err = s.CreateReward(newReward("t1", "COFFEE", 10), "hr")
	require.ErrorIs(t, err, ErrRewardNameTaken)
	_, err = s.CreateReward(newReward("t2", "Coffee", 10), "hr")
	require.NoError(t, err, "names are per team")
}

func TestUpdateRewardChangesOnlyWhatIsSent(t *testing.T) {
	s := newTestStore(t)
	stock, count, period, emoji := 10, 1, "month", "coffee"
	r := newReward("t1", "Coffee", 50)
	r.Stock, r.LimitCount, r.LimitPeriod, r.Emoji, r.FulfillNote = &stock, &count, &period, &emoji, "Ask HR"
	created, err := s.CreateReward(r, "hr")
	require.NoError(t, err)

	price := 70
	updated, err := s.UpdateReward("t1", created.ID, RewardPatch{Price: &price}, 20, "hr")
	require.NoError(t, err)
	want := *created
	want.Price, want.UpdatedAt = 70, 20
	require.Equal(t, &want, updated)

	// Setting stock and limit to none, and the emoji to none.
	none := ""
	updated, err = s.UpdateReward("t1", created.ID, RewardPatch{Stock: &OptionalInt{}, Limit: &RewardLimit{}, Emoji: &none}, 30, "hr")
	require.NoError(t, err)
	require.Nil(t, updated.Stock)
	require.Nil(t, updated.LimitCount)
	require.Nil(t, updated.LimitPeriod)
	require.Nil(t, updated.Emoji)
	require.Equal(t, "Ask HR", updated.FulfillNote)

	got, err := s.GetReward("t1", created.ID)
	require.NoError(t, err)
	require.Equal(t, updated, got)

	_, err = s.UpdateReward("t2", created.ID, RewardPatch{Price: &price}, 40, "hr")
	require.ErrorIs(t, err, ErrRewardNotFound)
}

func TestHiddenRewardNames(t *testing.T) {
	s := newTestStore(t)
	coffee, err := s.CreateReward(newReward("t1", "Coffee", 50), "hr")
	require.NoError(t, err)
	tea, err := s.CreateReward(newReward("t1", "Tea", 50), "hr")
	require.NoError(t, err)

	off := false
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Active: &off}, 20, "hr")
	require.NoError(t, err)

	// A hidden item's name may be used again.
	_, err = s.CreateReward(newReward("t1", "coffee", 60), "hr")
	require.NoError(t, err)

	// Showing the hidden one again now clashes.
	on := true
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Active: &on}, 30, "hr")
	require.ErrorIs(t, err, ErrRewardNameTaken)

	// Renaming into an active name clashes.
	name := "COFFEE"
	_, err = s.UpdateReward("t1", tea.ID, RewardPatch{Name: &name}, 30, "hr")
	require.ErrorIs(t, err, ErrRewardNameTaken)
}

func TestListRewards(t *testing.T) {
	s := newTestStore(t)
	for _, r := range []*Reward{
		newReward("t1", "Lunch", 100),
		newReward("t1", "Coffee", 50),
		newReward("t1", "Book", 50),
		newReward("t2", "Other team", 1),
	} {
		_, err := s.CreateReward(r, "hr")
		require.NoError(t, err)
	}
	hidden, err := s.CreateReward(newReward("t1", "Cheap but hidden", 1), "hr")
	require.NoError(t, err)
	off := false
	_, err = s.UpdateReward("t1", hidden.ID, RewardPatch{Active: &off}, 20, "hr")
	require.NoError(t, err)

	names := func(rs []*Reward) []string {
		out := []string{}
		for _, r := range rs {
			out = append(out, r.Name)
		}
		return out
	}

	// US4 AC5: a hidden item leaves the member list.
	active, err := s.ListRewards("t1", false)
	require.NoError(t, err)
	require.Equal(t, []string{"Book", "Coffee", "Lunch"}, names(active), "by price, then name")

	all, err := s.ListRewards("t1", true)
	require.NoError(t, err)
	require.Equal(t, []string{"Book", "Coffee", "Lunch", "Cheap but hidden"}, names(all), "active first")

	empty, err := s.ListRewards("t3", true)
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Empty(t, empty)
}

func TestRewardImages(t *testing.T) {
	s := newTestStore(t)
	r, err := s.CreateReward(newReward("t1", "Coffee", 50), "hr")
	require.NoError(t, err)

	_, err = s.GetRewardImage("t1", r.ID)
	require.ErrorIs(t, err, ErrRewardImageNotFound)

	require.NoError(t, s.PutRewardImage("t1", r.ID, "image/png", []byte{1, 2, 3}, 100, "hr"))
	img, err := s.GetRewardImage("t1", r.ID)
	require.NoError(t, err)
	require.Equal(t, &RewardImage{ContentType: "image/png", Data: []byte{1, 2, 3}, UpdatedAt: 100}, img)
	got, err := s.GetReward("t1", r.ID)
	require.NoError(t, err)
	require.Equal(t, int64(100), *got.ImageUpdatedAt, "the item knows its image version")

	require.NoError(t, s.PutRewardImage("t1", r.ID, "image/jpeg", []byte{9}, 200, "hr"), "replaces the image")
	img, err = s.GetRewardImage("t1", r.ID)
	require.NoError(t, err)
	require.Equal(t, &RewardImage{ContentType: "image/jpeg", Data: []byte{9}, UpdatedAt: 200}, img)
	got, err = s.GetReward("t1", r.ID)
	require.NoError(t, err)
	require.Equal(t, int64(200), *got.ImageUpdatedAt)

	_, err = s.GetRewardImage("t2", r.ID)
	require.ErrorIs(t, err, ErrRewardImageNotFound, "another team's image is not found")
	require.ErrorIs(t, s.PutRewardImage("t2", r.ID, "image/png", []byte{1}, 300, "hr"), ErrRewardNotFound)
	require.ErrorIs(t, s.DeleteRewardImage("t2", r.ID, 1, "hr"), ErrRewardNotFound)

	require.NoError(t, s.DeleteRewardImage("t1", r.ID, 1, "hr"))
	_, err = s.GetRewardImage("t1", r.ID)
	require.ErrorIs(t, err, ErrRewardImageNotFound)
	got, err = s.GetReward("t1", r.ID)
	require.NoError(t, err)
	require.Nil(t, got.ImageUpdatedAt)
	require.NoError(t, s.DeleteRewardImage("t1", r.ID, 1, "hr"), "deleting no image is fine")
}

// US5: reward managers are saved with the settings, replaced as a whole; nil keeps them.
func TestRewardManagersAreSavedWithTheSettings(t *testing.T) {
	s := newTestStore(t)
	settings := &TeamRecognitionSettings{TeamID: "t1", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: 5,
		RewardManagerIDs: &[]string{"u2", "u1", "u2"}}
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, nil))
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(
		&TeamRecognitionSettings{TeamID: "t2", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: 5, RewardManagerIDs: &[]string{"u9"}}, nil))

	ids, err := s.RewardManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u2"}, ids, "each once, sorted")

	settings.RewardManagerIDs = nil
	settings.CelebrationManagerIDs = &[]string{"h1"}
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, nil))
	ids, err = s.RewardManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u2"}, ids, "nil keeps them")

	settings.RewardManagerIDs = &[]string{}
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, nil))
	ids, err = s.RewardManagerIDs("t1")
	require.NoError(t, err)
	require.Empty(t, ids, "an empty list clears them")

	other, err := s.RewardManagerIDs("t2")
	require.NoError(t, err)
	require.Equal(t, []string{"u9"}, other, "another team keeps its own")

	// A failed save rolls the whole settings change back.
	require.Error(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "t2", Timezone: "Asia/Seoul",
		UpdatedBy: "admin", UpdatedAt: 6, RewardManagerIDs: &[]string{strings.Repeat("x", 27)}}, nil))
	other, err = s.RewardManagerIDs("t2")
	require.NoError(t, err)
	require.Equal(t, []string{"u9"}, other)
}

// rewardAudit returns the team's reward audit lines, oldest first, with their detail decoded.
func rewardAudit(t *testing.T, s *SQLStore, teamID string) ([]*AuditLine, []map[string]any) {
	t.Helper()
	lines, err := s.ListAuditLines(teamID, AuditFilter{Category: AuditCategoryReward}, nil, 50)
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

func TestRewardChangesAreAudited(t *testing.T) {
	s := newTestStore(t)
	r := newReward("t1", "Coffee", 50)
	stock, one, month := 2, 1, "month"
	r.Stock, r.LimitCount, r.LimitPeriod = &stock, &one, &month
	coffee, err := s.CreateReward(r, "hr")
	require.NoError(t, err)

	lines, details := rewardAudit(t, s, "t1")
	require.Len(t, lines, 1)
	require.Equal(t, "hr", lines[0].ActorID)
	require.Equal(t, "", lines[0].SubjectID)
	require.Equal(t, AuditActionRewardCreated, lines[0].Action)
	require.Equal(t, "reward", lines[0].EntityType)
	require.Equal(t, coffee.ID, lines[0].EntityID)
	require.Equal(t, int64(10), lines[0].CreatedAt)
	require.Equal(t, map[string]any{
		"name": "Coffee", "price": float64(50), "stock": float64(2),
		"limit": map[string]any{"count": float64(1), "period": "month"},
	}, details[0])

	price := 60
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Price: &price}, 20, "hr")
	require.NoError(t, err)
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Price: &price}, 21, "hr")
	require.NoError(t, err, "the same price again")
	off, on := false, true
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Active: &off}, 30, "hr")
	require.NoError(t, err)
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Active: &on}, 40, "admin")
	require.NoError(t, err)
	price = 70
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Active: &off, Price: &price, Stock: &OptionalInt{}, Limit: &RewardLimit{}}, 50, "hr")
	require.NoError(t, err)

	lines, details = rewardAudit(t, s, "t1")
	require.Len(t, lines, 5, "the same value adds nothing (FR-014)")
	require.Equal(t, AuditActionRewardUpdated, lines[1].Action)
	require.Equal(t, int64(20), lines[1].CreatedAt)
	require.Equal(t, map[string]any{"name": "Coffee", "changes": map[string]any{
		"price": map[string]any{"from": float64(50), "to": float64(60)},
	}}, details[1])
	require.Equal(t, AuditActionRewardHidden, lines[2].Action)
	require.Equal(t, map[string]any{"name": "Coffee"}, details[2])
	require.Equal(t, AuditActionRewardShown, lines[3].Action)
	require.Equal(t, "admin", lines[3].ActorID)
	require.Equal(t, map[string]any{"name": "Coffee"}, details[3])
	require.Equal(t, AuditActionRewardUpdated, lines[4].Action, "hiding with another change is one update")
	require.Equal(t, map[string]any{"name": "Coffee", "changes": map[string]any{
		"active": map[string]any{"from": true, "to": false},
		"price":  map[string]any{"from": float64(60), "to": float64(70)},
		"stock":  map[string]any{"from": float64(2), "to": nil},
		"limit":  map[string]any{"from": map[string]any{"count": float64(1), "period": "month"}, "to": nil},
	}}, details[4])

	require.NoError(t, s.PutRewardImage("t1", coffee.ID, "image/png", []byte{1}, 60, "hr"))
	require.NoError(t, s.DeleteRewardImage("t1", coffee.ID, 70, "hr"))
	require.NoError(t, s.DeleteRewardImage("t1", coffee.ID, 80, "hr"), "deleting no image is fine")
	require.ErrorIs(t, s.PutRewardImage("t2", coffee.ID, "image/png", []byte{1}, 90, "hr"), ErrRewardNotFound)
	lines, details = rewardAudit(t, s, "t1")
	require.Len(t, lines, 7, "no line for removing no image or for another team's item")
	require.Equal(t, AuditActionRewardImageSet, lines[5].Action)
	require.Equal(t, int64(60), lines[5].CreatedAt)
	require.Equal(t, map[string]any{"name": "Coffee"}, details[5])
	require.Equal(t, AuditActionRewardImageRemoved, lines[6].Action)
	require.Equal(t, int64(70), lines[6].CreatedAt)
	other, err := s.ListAuditLines("t2", AuditFilter{}, nil, 50)
	require.NoError(t, err)
	require.Empty(t, other)
}

func TestRewardUpdateAuditsEachField(t *testing.T) {
	s := newTestStore(t)
	coffee, err := s.CreateReward(newReward("t1", "Coffee", 50), "hr")
	require.NoError(t, err)
	name, desc, emoji, note, stock, two, quarter := "Latte", "Hot", "coffee", "Ask HR", 5, 2, "quarter"
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{
		Name: &name, Description: &desc, Emoji: &emoji, FulfillNote: &note,
		Stock: &OptionalInt{Value: &stock}, Limit: &RewardLimit{Count: &two, Period: &quarter},
	}, 20, "hr")
	require.NoError(t, err)

	_, details := rewardAudit(t, s, "t1")
	require.Len(t, details, 2)
	require.Equal(t, map[string]any{"name": "Latte", "changes": map[string]any{
		"name":         map[string]any{"from": "Coffee", "to": "Latte"},
		"description":  map[string]any{"from": "", "to": "Hot"},
		"emoji":        map[string]any{"from": nil, "to": "coffee"},
		"fulfill_note": map[string]any{"from": "", "to": "Ask HR"},
		"stock":        map[string]any{"from": nil, "to": float64(5)},
		"limit":        map[string]any{"from": nil, "to": map[string]any{"count": float64(2), "period": "quarter"}},
	}}, details[1])
	require.Equal(t, map[string]any{"name": "Coffee", "price": float64(50), "stock": nil, "limit": nil}, details[0])
}
