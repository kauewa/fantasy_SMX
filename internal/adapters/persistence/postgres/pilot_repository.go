package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/domain/entities"
)

type PilotRepository struct {
	db *sql.DB
}

func NewPilotRepository(db *sql.DB) *PilotRepository {
	return &PilotRepository{db: db}
}

func (r *PilotRepository) Create(ctx context.Context, pilot entities.Pilot) (entities.Pilot, error) {
	query := `
		INSERT INTO pilots (id, name, number, team, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, number, team, created_at
	`

	var created entities.Pilot
	if err := r.db.QueryRowContext(ctx, query, pilot.ID, pilot.Name, pilot.Number, pilot.Team, pilot.CreatedAt).Scan(
		&created.ID,
		&created.Name,
		&created.Number,
		&created.Team,
		&created.CreatedAt,
	); err != nil {
		return entities.Pilot{}, err
	}

	return created, nil
}

func (r *PilotRepository) List(ctx context.Context) ([]entities.Pilot, error) {
	query := `SELECT id, name, number, team, created_at FROM pilots ORDER BY number ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pilots []entities.Pilot
	for rows.Next() {
		var pilot entities.Pilot
		if err := rows.Scan(&pilot.ID, &pilot.Name, &pilot.Number, &pilot.Team, &pilot.CreatedAt); err != nil {
			return nil, err
		}
		pilots = append(pilots, pilot)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pilots, nil
}

func (r *PilotRepository) GetByID(ctx context.Context, id uuid.UUID) (entities.Pilot, error) {
	query := `SELECT id, name, number, team, created_at FROM pilots WHERE id = $1`

	var pilot entities.Pilot
	err := r.db.QueryRowContext(ctx, query, id).Scan(&pilot.ID, &pilot.Name, &pilot.Number, &pilot.Team, &pilot.CreatedAt)
	if err != nil {
		return entities.Pilot{}, err
	}

	return pilot, nil
}
