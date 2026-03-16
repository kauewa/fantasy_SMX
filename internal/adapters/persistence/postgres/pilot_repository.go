package postgres

import (
	"context"
	"database/sql"

	"crossxhub_project/services/games-api/internal/domain/entities"
)

type PilotRepository struct {
	db *sql.DB
}

func NewPilotRepository(db *sql.DB) *PilotRepository {
	return &PilotRepository{db: db}
}

func (r *PilotRepository) List(ctx context.Context) ([]entities.Pilot, error) {
	query := `
		SELECT p.id, p.full_name, p.racing_number, t.name, p.manufacturer, p.photo_url
		FROM sx_pilots p
		LEFT JOIN sx_teams t ON p.team_id = t.id
		ORDER BY p.full_name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pilots []entities.Pilot
	for rows.Next() {
		var pilot entities.Pilot
		if err := rows.Scan(
			&pilot.ID,
			&pilot.FullName,
			&pilot.RacingNumber,
			&pilot.Team,
			&pilot.Manufacturer,
			&pilot.PhotoUrl,
		); err != nil {
			return nil, err
		}
		pilots = append(pilots, pilot)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pilots, nil
}

func (r *PilotRepository) GetByID(ctx context.Context, id int64) (entities.Pilot, error) {
	query := `
		SELECT p.id, p.full_name, p.racing_number, t.name, p.manufacturer, p.photo_url
		FROM sx_pilots p
		LEFT JOIN sx_teams t ON p.team_id = t.id
		WHERE p.id = $1
	`

	var pilot entities.Pilot
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&pilot.ID,
		&pilot.FullName,
		&pilot.RacingNumber,
		&pilot.Team,
		&pilot.Manufacturer,
		&pilot.PhotoUrl,
	)
	if err != nil {
		return entities.Pilot{}, err
	}

	return pilot, nil
}
