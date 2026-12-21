package main

import (
	"slices"
	"sort"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Votes in memory with the semantics of the SQL store (specs/024-award-voting).

// voting checks that the cycle's vote is open, as the SQL store does with its own clock.
func (m *memAwards) voting(cycleID string) error {
	for _, c := range m.cycles {
		if c.ID == cycleID {
			now := notificationNow().UnixMilli()
			if c.Status != sqlstore.AwardOpen || c.VoteUntil == nil || now < c.NominateUntil || now >= *c.VoteUntil {
				return sqlstore.ErrAwardNotVoting
			}
			return nil
		}
	}
	return sqlstore.ErrAwardNotFound
}

func (m *memAwards) withdrawVote(cycleID, voterID string) *sqlstore.AwardVote {
	for i, v := range m.votes {
		if v.CycleID == cycleID && v.VoterID == voterID {
			m.votes = append(m.votes[:i:i], m.votes[i+1:]...)
			return v
		}
	}
	return nil
}

func (m *memRecognitionStore) SaveVote(v sqlstore.AwardVote) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	if err := m.awards.voting(v.CycleID); err != nil {
		return err
	}
	nominated := false
	for _, n := range m.awards.nominations {
		nominated = nominated || (n.CycleID == v.CycleID && n.NomineeID == v.NomineeID)
	}
	if !nominated || v.NomineeID == v.VoterID {
		return sqlstore.ErrAwardCandidateInvalid
	}
	v.CreatedAt = v.UpdatedAt
	if old := m.awards.withdrawVote(v.CycleID, v.VoterID); old != nil {
		v.CreatedAt = old.CreatedAt
	}
	m.awards.votes = append(m.awards.votes, &v)
	return nil
}

func (m *memRecognitionStore) DeleteVote(cycleID, voterID string) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	if err := m.awards.voting(cycleID); err != nil {
		return err
	}
	m.awards.withdrawVote(cycleID, voterID)
	return nil
}

func (m *memRecognitionStore) VotesBy(voterID string, cycleIDs []string) (map[string]string, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	out := map[string]string{}
	for _, v := range m.awards.votes {
		if v.VoterID == voterID && slices.Contains(cycleIDs, v.CycleID) {
			out[v.CycleID] = v.NomineeID
		}
	}
	return out, nil
}

func (m *memRecognitionStore) AwardCandidates(cycleID string) ([]string, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	seen := map[string]bool{}
	out := []string{}
	for _, n := range m.awards.nominations {
		if n.CycleID == cycleID && !seen[n.NomineeID] {
			seen[n.NomineeID] = true
			out = append(out, n.NomineeID)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (m *memRecognitionStore) AwardVoteCounts(cycleID string) (map[string]int, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	out := map[string]int{}
	for _, v := range m.awards.votes {
		if v.CycleID == cycleID {
			out[v.NomineeID]++
		}
	}
	return out, nil
}

func (m *memRecognitionStore) AwardVoters(cycleIDs []string) (map[string]int, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	out := map[string]int{}
	for _, v := range m.awards.votes {
		if slices.Contains(cycleIDs, v.CycleID) {
			out[v.CycleID]++
		}
	}
	return out, nil
}

// pointsOn says whether the team gives points, as the decision reads it.
func (m *memRecognitionStore) pointsOn(teamID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.settings[teamID]
	return ok && s.Points != nil && s.Points.Enabled
}

func (m *memRecognitionStore) RecognitionAwardBonus(recognitionID string) (int, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	for _, w := range m.awards.winners {
		if w.RecognitionID == recognitionID {
			return w.BonusPoints, nil
		}
	}
	return 0, nil
}

// EndedAwardVoteCounts reads the fake's clock; endedVoteOpen plays a database clock still in the vote.
func (m *memRecognitionStore) EndedAwardVoteCounts(cycleID string) (map[string]int, error) {
	if m.awards.endedVoteOpen {
		return nil, nil
	}
	return m.AwardVoteCounts(cycleID)
}
