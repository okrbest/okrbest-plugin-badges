package sqlstore

import (
	stderrors "errors"

	"github.com/lib/pq"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// ErrOrgUnavailable reports that the host has no org tables, or tables from before its
// migration 000153. Callers treat it as "no org data" (specs/012-org-adapter/research.md R1).
var ErrOrgUnavailable = errors.New("org data unavailable")

// OrgProfile is a member's valid org profile. An id that points at an inactive definition, one of
// another team or one of the wrong kind is empty (research R3).
type OrgProfile struct {
	UserID     string `db:"user_id"`
	UnitID     string `db:"unit_id"`
	PositionID string `db:"position_id"`
	DutyID     string `db:"duty_id"`
}

// OrgUnit is an active unit of the team.
type OrgUnit struct {
	ID       string `db:"id"`
	Name     string `db:"name"`
	Type     string `db:"type"`
	ParentID string `db:"parent_id"`
}

// OrgPosition is an active position or duty definition of the team.
type OrgPosition struct {
	ID   string `db:"id"`
	Name string `db:"name"`
	Rank int    `db:"rank"`
	Kind string `db:"kind"`
}

// Kinds of position definitions.
const (
	OrgKindPosition = "position"
	OrgKindDuty     = "duty"
)

// Relations from the sender to a recipient. RelationUp means the recipient is senior.
const (
	RelationUp      = "up"
	RelationDown    = "down"
	RelationPeer    = "peer"
	RelationUnknown = "unknown"
)

// RecipientOrg is the org record of one recipient at the time of the recognition. A nil pointer is
// stored as NULL (specs/012-org-adapter/data-model.md).
type RecipientOrg struct {
	Relation        string
	SameUnit        *bool
	SenderUnitID    *string
	RecipientUnitID *string
}

// orgReadError turns a missing host table (42P01) or column (42703) into ErrOrgUnavailable.
func orgReadError(err error, msg string) error {
	var pqErr *pq.Error
	if stderrors.As(err, &pqErr) && (pqErr.Code == "42P01" || pqErr.Code == "42703") {
		return ErrOrgUnavailable
	}
	return errors.Wrap(err, msg)
}

// OrgProfiles returns the valid profiles of the users in the team. A profile whose end time
// has passed is left out.
func (s *SQLStore) OrgProfiles(teamID string, userIDs []string) ([]OrgProfile, error) {
	profiles := []OrgProfile{}
	err := s.db.Select(&profiles,
		`SELECT p.userid AS user_id,
		        COALESCE(u.id, '') AS unit_id,
		        COALESCE(pos.id, '') AS position_id,
		        COALESCE(d.id, '') AS duty_id
		 FROM userorgprofiles p
		 LEFT JOIN orgunits u
		   ON u.id = p.primaryorgunitid AND u.teamid = p.teamid AND u.active
		 LEFT JOIN positiondefinitions pos
		   ON pos.id = p.primarypositionid AND pos.teamid = p.teamid AND pos.active AND pos.kind = 'position'
		 LEFT JOIN positiondefinitions d
		   ON d.id = p.primarydutyid AND d.teamid = p.teamid AND d.active AND d.kind = 'duty'
		 WHERE p.teamid = $1 AND p.userid = ANY($2)
		   AND (p.effectiveto = 0 OR p.effectiveto >= $3)`,
		teamID, pq.Array(userIDs), model.GetMillis())
	if err != nil {
		return nil, orgReadError(err, "failed to get org profiles")
	}
	return profiles, nil
}

// OrgUnits returns the team's active units.
func (s *SQLStore) OrgUnits(teamID string) ([]OrgUnit, error) {
	units := []OrgUnit{}
	err := s.db.Select(&units,
		`SELECT id, name, type, parentid AS parent_id FROM orgunits WHERE teamid = $1 AND active`, teamID)
	if err != nil {
		return nil, orgReadError(err, "failed to get org units")
	}
	return units, nil
}

// LeaderDutyIDs returns the duty ids the team counts as leaders, sorted. They may name duties that
// are no longer active; callers filter them against OrgPositions.
func (s *SQLStore) LeaderDutyIDs(teamID string) ([]string, error) {
	ids := []string{}
	err := s.db.Select(&ids, `SELECT duty_id FROM rr_leader_duties WHERE team_id = $1 ORDER BY duty_id`, teamID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get leader duties")
	}
	return ids, nil
}

// SaveTeamRecognitionSettingsWithLeaders saves the settings and, unless dutyIDs is nil, replaces
// the team's leader duties in the same transaction (research R9). Its HR managers are replaced
// the same way unless settings.CelebrationManagerIDs is nil (016 research R6).
func (s *SQLStore) SaveTeamRecognitionSettingsWithLeaders(settings *TeamRecognitionSettings, dutyIDs *[]string) (retErr error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()
	before, err := lockSettingsBefore(tx, settings)
	if err != nil {
		return err
	}
	if err := saveTeamRecognitionSettings(tx, settings); err != nil {
		return err
	}
	if dutyIDs != nil {
		if _, err := tx.Exec(`DELETE FROM rr_leader_duties WHERE team_id = $1`, settings.TeamID); err != nil {
			return errors.Wrap(err, "failed to clear leader duties")
		}
		if _, err := tx.Exec(
			`INSERT INTO rr_leader_duties (team_id, duty_id)
			 SELECT DISTINCT $1, duty_id FROM unnest($2::varchar[]) AS duty_id`,
			settings.TeamID, pq.Array(*dutyIDs)); err != nil {
			return errors.Wrap(err, "failed to save leader duties")
		}
	}
	if settings.CelebrationManagerIDs != nil {
		if err := replaceCelebrationManagers(tx, settings.TeamID, *settings.CelebrationManagerIDs); err != nil {
			return err
		}
	}
	if settings.RewardManagerIDs != nil {
		if err := replaceRewardManagers(tx, settings.TeamID, *settings.RewardManagerIDs); err != nil {
			return err
		}
	}
	if settings.SettlementManagerIDs != nil {
		if err := replaceSettlementManagers(tx, settings.TeamID, *settings.SettlementManagerIDs); err != nil {
			return err
		}
	}
	if err := addSettingsAudit(tx, settings, before); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit transaction")
}

// OrgPositions returns the team's active position and duty definitions, by name.
func (s *SQLStore) OrgPositions(teamID string) ([]OrgPosition, error) {
	positions := []OrgPosition{}
	err := s.db.Select(&positions,
		`SELECT id, name, rank, kind FROM positiondefinitions
		 WHERE teamid = $1 AND active AND kind IN ('position', 'duty')
		 ORDER BY name, id`, teamID)
	if err != nil {
		return nil, orgReadError(err, "failed to get org positions")
	}
	return positions, nil
}
