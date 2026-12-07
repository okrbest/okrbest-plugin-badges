package sqlstore

import (
	"database/sql"

	"github.com/pkg/errors"
)

// DefaultRecognitionTimezone is the time zone of a team that has not chosen one.
const DefaultRecognitionTimezone = "Asia/Seoul"

// TeamRecognitionSettings is a team's row in rr_team_settings.
// See specs/007-recognition-foundation/data-model.md.
type TeamRecognitionSettings struct {
	TeamID               string  `db:"team_id"`
	RecognitionChannelID *string `db:"recognition_channel_id"`
	Timezone             string  `db:"timezone"`
	UpdatedBy            string  `db:"updated_by"`
	UpdatedAt            int64   `db:"updated_at"`
}

func defaultTeamRecognitionSettings(teamID string) *TeamRecognitionSettings {
	return &TeamRecognitionSettings{TeamID: teamID, Timezone: DefaultRecognitionTimezone}
}

// GetTeamRecognitionSettings returns the team's settings, or the defaults when the team
// has none saved.
func (s *SQLStore) GetTeamRecognitionSettings(teamID string) (*TeamRecognitionSettings, error) {
	var settings TeamRecognitionSettings
	err := s.db.Get(&settings,
		`SELECT team_id, recognition_channel_id, timezone, updated_by, updated_at
		 FROM rr_team_settings WHERE team_id = $1`, teamID)
	if err == sql.ErrNoRows {
		return defaultTeamRecognitionSettings(teamID), nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get team recognition settings")
	}
	return &settings, nil
}

// SaveTeamRecognitionSettings stores both settings of the team, replacing any saved before.
func (s *SQLStore) SaveTeamRecognitionSettings(settings *TeamRecognitionSettings) error {
	_, err := s.db.Exec(
		`INSERT INTO rr_team_settings (team_id, recognition_channel_id, timezone, updated_by, updated_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (team_id) DO UPDATE SET
		     recognition_channel_id = EXCLUDED.recognition_channel_id,
		     timezone = EXCLUDED.timezone,
		     updated_by = EXCLUDED.updated_by,
		     updated_at = EXCLUDED.updated_at`,
		settings.TeamID, settings.RecognitionChannelID, settings.Timezone, settings.UpdatedBy, settings.UpdatedAt,
	)
	return errors.Wrap(err, "failed to save team recognition settings")
}
