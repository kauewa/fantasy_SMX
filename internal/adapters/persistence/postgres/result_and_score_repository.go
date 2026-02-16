package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/domain/entities"
)

type ResultRepository struct {
	db *sql.DB
}

func NewResultRepository(db *sql.DB) *ResultRepository {
	return &ResultRepository{db: db}
}

func (r *ResultRepository) Create(ctx context.Context, result entities.RaceResult) (entities.RaceResult, error) {
	query := `
		INSERT INTO race_results (id, championship, stage_name, pilot_id, position, points, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, championship, stage_name, pilot_id, position, points, created_at
	`

	var created entities.RaceResult
	if err := r.db.QueryRowContext(
		ctx,
		query,
		result.ID,
		result.Championship,
		result.StageName,
		result.PilotID,
		result.Position,
		result.Points,
		result.CreatedAt,
	).Scan(
		&created.ID,
		&created.Championship,
		&created.StageName,
		&created.PilotID,
		&created.Position,
		&created.Points,
		&created.CreatedAt,
	); err != nil {
		return entities.RaceResult{}, err
	}

	return created, nil
}

type ScoreRepository struct {
	db *sql.DB
}

func NewScoreRepository(db *sql.DB) *ScoreRepository {
	return &ScoreRepository{db: db}
}

func (r *ScoreRepository) AddUserScore(ctx context.Context, userID uuid.UUID, score int) error {
	query := `
		INSERT INTO user_scores (id, user_id, score, created_at)
		VALUES ($1, $2, $3, NOW())
	`
	_, err := r.db.ExecContext(ctx, query, uuid.New(), userID, score)
	return err
}

func (r *ScoreRepository) UpsertCycleScore(ctx context.Context, cycleID uuid.UUID, userID uuid.UUID, score int, source string) error {
	query := `
		INSERT INTO user_scores (id, cycle_id, user_id, score, source, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (cycle_id, user_id, source)
		DO UPDATE SET score = EXCLUDED.score
	`
	_, err := r.db.ExecContext(ctx, query, uuid.New(), cycleID, userID, score, source)
	return err
}

func (r *ScoreRepository) ListLeaderboard(ctx context.Context) ([]entities.LeaderboardEntry, error) {
	query := `
		SELECT u.id, u.display_name, COALESCE(SUM(s.score), 0) AS total_score
		FROM users u
		LEFT JOIN user_scores s ON s.user_id = u.id
		GROUP BY u.id, u.display_name
		ORDER BY total_score DESC, u.display_name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []entities.LeaderboardEntry
	for rows.Next() {
		var entry entities.LeaderboardEntry
		if err := rows.Scan(&entry.UserID, &entry.UserName, &entry.TotalScore); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}
