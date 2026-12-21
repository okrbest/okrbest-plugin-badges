package main

import (
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The daily job of award programs (specs/023-award-programs/research.md R4, R5).

// awardCyclePostType is the post type of a cycle's channel posts, drawn by the webapp.
const awardCyclePostType = "custom_rr_award_cycle"

// awardsKind is the scheduled job's kind. Its messages are channel posts and notices to the
// committee, not personal notifications, so they do not go through the notification gate.
const awardsKind = "awards"

func awardsJob() NotificationJob {
	return NotificationJob{
		Kind:     awardsKind,
		Schedule: Daily{Hour: 9},
		Run:      func(p *Plugin, teamID, _ string) error { return p.runAwards(teamID) },
	}
}

// awardClock is now in a team's time zone.
type awardClock struct {
	loc   *time.Location
	today civilDate
	now   int64
}

func newAwardClock(settings *sqlstore.TeamRecognitionSettings) (awardClock, error) {
	loc, err := settingsLocation(settings)
	if err != nil {
		return awardClock{}, err
	}
	now := notificationNow()
	return awardClock{loc: loc, today: civilDateOf(now.In(loc)), now: now.UnixMilli()}, nil
}

// awardFailures collects what went wrong in a run, so that one program does not stop the others.
// An error never carries a nomination (FR-019).
type awardFailures []string

func (f *awardFailures) add(what, id string, err error) {
	*f = append(*f, what+" "+id+": "+err.Error())
}

func (f awardFailures) err() error {
	if len(f) == 0 {
		return nil
	}
	return errors.Errorf("%d award steps failed: %s", len(f), strings.Join(f[:min(len(f), 5)], "; "))
}

// runAwards opens the cycles that start, ends the nominations that are due, then announces and
// reminds, and posts the award cards an earlier try left out. A step that fails returns an
// error, which makes the runner try the day again; steps already done are not repeated.
func (p *Plugin) runAwards(teamID string) error {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		return err
	}
	clock, err := newAwardClock(settings)
	if err != nil {
		return err
	}
	programs, err := p.store.AwardPrograms(teamID)
	if err != nil {
		return err
	}
	var failed awardFailures
	byID := map[string]*sqlstore.AwardProgram{}
	for _, program := range programs {
		byID[program.ID] = program
		if err = p.openDueAwardCycle(program, clock); err != nil {
			failed.add("open", program.ID, err)
		}
	}
	cycles, err := p.store.OpenAwardCycles(teamID)
	if err != nil {
		return err
	}
	still := make([]*sqlstore.AwardCycle, 0, len(cycles))
	for _, c := range cycles {
		if clock.now < c.NominateUntil || byID[c.ProgramID] == nil {
			still = append(still, c)
			continue
		}
		closed, err := p.endAwardNominations(c, byID[c.ProgramID], clock)
		if err != nil {
			failed.add("end nominations", c.ID, err)
		}
		if !closed {
			still = append(still, c)
		}
	}
	if err = p.postAwardCycles(settings, still, clock, &failed); err != nil {
		failed.add("post", teamID, err)
	}
	decided, err := p.store.UnpostedAwardCycles(teamID)
	if err != nil {
		return err
	}
	for _, c := range decided {
		if _, err = p.publishAwardCycle(c, clock.now); err != nil {
			failed.add("publish", c.ID, err)
		}
	}
	return failed.err()
}

// awardProgramPeriod is the program's base period.
func awardProgramPeriod(program *sqlstore.AwardProgram) (awardPeriod, error) {
	start, err := parseCivilDate(program.StartOn)
	if err != nil {
		return awardPeriod{}, err
	}
	end, err := parseCivilDate(program.EndOn)
	return awardPeriod{Start: start, End: end}, err
}

// openDueAwardCycle opens the program's next cycle when its first day has come. Periods that
// ended while nothing ran are passed over.
func (p *Plugin) openDueAwardCycle(program *sqlstore.AwardProgram, clock awardClock) error {
	if !program.Active {
		return nil
	}
	base, err := awardProgramPeriod(program)
	if err != nil {
		return err
	}
	next, n, ok := nextAwardPeriod(program.Cadence, base, program.Opened, clock.today)
	if !ok || clock.today.before(next.Start) {
		return nil
	}
	dates := sqlstore.AwardCycleDates{
		StartsOn: next.Start.String(), EndsOn: next.End.String(),
		NominateUntil: awardNominateUntil(next.End, clock.loc), Opened: n + 1,
	}
	if program.VoteDays != nil {
		dates.VoteUntil = model.NewPointer(awardVoteUntil(next.End, *program.VoteDays, clock.loc))
	}
	_, err = p.store.OpenAwardCycle(*program, dates, clock.now)
	return err
}

// awardChannel is the team's recognition channel when the bot can post there, or "".
func (p *Plugin) awardChannel(settings *sqlstore.TeamRecognitionSettings) (string, error) {
	if settings.RecognitionChannelID == nil || *settings.RecognitionChannelID == "" {
		return "", nil
	}
	usable, err := p.thanksTimeChannelUsable(settings.TeamID, *settings.RecognitionChannelID)
	if err != nil || !usable {
		return "", err
	}
	return *settings.RecognitionChannelID, nil
}

// awardStepDue is the channel post a cycle needs now, or "". The start is announced any day of
// the period. The reminder goes out the day before the last, when the period has a day before
// that and the start was announced on an earlier day. A vote is announced any day it is open
// (specs/024-award-voting research R14).
func awardStepDue(c *sqlstore.AwardCycle, clock awardClock) string {
	if clock.now >= c.NominateUntil {
		if c.VoteAnnouncedAt == nil && awardStatus(c, clock.now) == awardVoting {
			return sqlstore.AwardStepVoteAnnounced
		}
		return ""
	}
	if c.AnnouncedAt == nil {
		return sqlstore.AwardStepAnnounced
	}
	announced := civilDateOf(time.UnixMilli(*c.AnnouncedAt).In(clock.loc))
	if c.RemindedAt == nil && clock.today.addDays(1).String() == c.EndsOn && c.StartsOn < clock.today.String() && announced.before(clock.today) {
		return sqlstore.AwardStepReminded
	}
	return ""
}

// postAwardCycles posts what the cycles need in the recognition channel. Without a channel it
// posts nothing and leaves the announcement for a later day.
func (p *Plugin) postAwardCycles(settings *sqlstore.TeamRecognitionSettings, cycles []*sqlstore.AwardCycle, clock awardClock, failed *awardFailures) error {
	channelID, err := p.awardChannel(settings)
	if err != nil || channelID == "" {
		return err
	}
	for _, c := range cycles {
		step := awardStepDue(c, clock)
		if step == "" {
			continue
		}
		post, err := p.awardCyclePost(channelID, c, step, clock.loc)
		if err != nil {
			failed.add(step, c.ID, err)
			continue
		}
		if err := p.awardStepOnce(c.ID, step, clock.now, func() error { return p.mm.Post.CreatePost(post) }); err != nil {
			failed.add(step, c.ID, err)
		}
	}
	return nil
}

// awardStepOnce claims a message of the cycle, then sends it. A message that fails is released to
// be tried again; a server that stops in between leaves it unsent, which is better than twice.
func (p *Plugin) awardStepOnce(cycleID, step string, now int64, send func() error) error {
	claimed, err := p.store.ClaimAwardStep(cycleID, step, now)
	if err != nil || !claimed {
		return err
	}
	if err = send(); err != nil {
		if relErr := p.store.ReleaseAwardStep(cycleID, step); relErr != nil {
			p.API.LogError("Failed to release an award message; it will not be sent again",
				"cycle_id", cycleID, "step", step, "error", relErr.Error())
		}
	}
	return err
}

// awardCyclePost writes the start, the reminder or the vote in the server's language
// (contracts/messages.md). The webapp draws it as a card.
func (p *Plugin) awardCyclePost(channelID string, c *sqlstore.AwardCycle, step string, loc *time.Location) (*model.Post, error) {
	t := p.serverT()
	end, err := parseCivilDate(c.EndsOn)
	if err != nil {
		return nil, err
	}
	kind := "reminder"
	lines := []string{t("badges.server.rr.awards.ending", c.Name, awardDateLabel(t, end))}
	if step == sqlstore.AwardStepVoteAnnounced {
		kind = "vote"
		lines = []string{t("badges.server.rr.awards.vote_started", c.Name, awardDateLabel(t, awardVoteLastDayOf(*c.VoteUntil, loc))),
			t("badges.server.rr.awards.vote_where")}
	}
	if step == sqlstore.AwardStepAnnounced {
		kind = "start"
		lines = []string{t("badges.server.rr.awards.started", c.Name, awardDateLabel(t, end))}
		if c.VoteUntil != nil {
			lines = append(lines, t("badges.server.rr.awards.started_vote", awardDateLabel(t, awardVoteLastDayOf(*c.VoteUntil, loc))))
		}
		if c.Description != "" {
			lines = append(lines, quote(c.Description))
		}
		if c.ScopeUnitID != nil {
			units, err := p.awardUnits(c.TeamID)
			if err != nil {
				return nil, err
			}
			if name := units[*c.ScopeUnitID].Name; name != "" {
				lines = append(lines, t("badges.server.rr.awards.scope", name))
			}
		}
	}
	if step != sqlstore.AwardStepVoteAnnounced {
		lines = append(lines, t("badges.server.rr.awards.where"))
	}
	post := &model.Post{UserId: p.BotUserID, ChannelId: channelID, Type: awardCyclePostType, Message: strings.Join(lines, "\n")}
	post.AddProp("from_plugin", true)
	post.AddProp("rr_award_cycle_id", c.ID)
	post.AddProp("rr_award_kind", kind)
	return post, nil
}

// awardDateLabel writes a day without its year: "1월 10일", "January 10". The catalog holds the
// layout for time.Format.
func awardDateLabel(t i18n.Func, d civilDate) string {
	return d.time().Format(t("badges.server.rr.awards.date_layout"))
}

// awardUnits are the team's active units by ID, none when there is no org data.
func (p *Plugin) awardUnits(teamID string) (map[string]sqlstore.OrgUnit, error) {
	byID := map[string]sqlstore.OrgUnit{}
	if orgFlagOff() {
		return byID, nil
	}
	units, err := p.store.OrgUnits(teamID)
	for _, u := range units {
		byID[u.ID] = u
	}
	return byID, orgUnavailableIsNil(err)
}

// endAwardNominations ends a cycle no one was nominated in, and says so, or asks the committee
// to decide it once its vote, if any, ended. With no committee member left to ask it waits for a
// later day.
func (p *Plugin) endAwardNominations(c *sqlstore.AwardCycle, program *sqlstore.AwardProgram, clock awardClock) (bool, error) {
	closed, err := p.store.CloseEmptyAwardCycle(c.ID, clock.now)
	if err != nil || closed || c.NotifiedAt != nil || clock.now < awardDecidableAt(c) {
		return closed, err
	}
	committee := []string{}
	for _, id := range program.CommitteeIDs {
		if p.activeCelebrationMember(c.TeamID, id) {
			committee = append(committee, id)
		}
	}
	if len(committee) == 0 {
		p.mm.Log.Warn("No committee member can decide an award cycle", "cycle_id", c.ID)
		return false, nil
	}
	nominations, err := p.store.AwardNominations(c.ID)
	if err != nil {
		return false, err
	}
	nominees := map[string]bool{}
	for _, n := range nominations {
		nominees[n.NomineeID] = true
	}
	voters := -1
	if c.VoteUntil != nil {
		counts, err := p.store.AwardVoters([]string{c.ID})
		if err != nil {
			return false, err
		}
		voters = counts[c.ID]
	}
	return false, p.awardStepOnce(c.ID, sqlstore.AwardStepNotified, clock.now, func() error {
		return p.askAwardCommittee(c, committee, len(nominees), voters)
	})
}

// askAwardCommittee sends the committee a DM in their language; voters is -1 for a cycle without a
// vote. It fails only when no one got it.
func (p *Plugin) askAwardCommittee(c *sqlstore.AwardCycle, committee []string, nominees, voters int) error {
	var last error
	sent := 0
	for _, id := range committee {
		t := p.userT(id)
		message := t("badges.server.rr.awards.dm.select", c.Name, nominees)
		if voters >= 0 {
			message = t("badges.server.rr.awards.dm.select_vote", c.Name, nominees, voters)
		}
		post := &model.Post{Message: message}
		if err := p.mm.Post.DM(p.BotUserID, id, post); err != nil {
			p.mm.Log.Warn("Failed to tell a committee member about an award cycle", "cycle_id", c.ID, "user_id", id, "error", err.Error())
			last = err
			continue
		}
		sent++
	}
	if sent > 0 {
		return nil
	}
	return last
}
