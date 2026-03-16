package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/domain/entities"
)

type GameCycleRepository struct {
	db *sql.DB
}

func NewGameCycleRepository(db *sql.DB) *GameCycleRepository {
	return &GameCycleRepository{db: db}
}

func (r *GameCycleRepository) CreateCycle(ctx context.Context, cycle entities.GameCycle, featuredPilotIDs []int64) (entities.GameCycle, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return entities.GameCycle{}, err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO game_cycles (id, week_key, status, betting_open_at, betting_close_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, week_key, status, betting_open_at, betting_close_at, settled_at, created_at
	`

	var created entities.GameCycle
	if err := tx.QueryRowContext(
		ctx,
		query,
		cycle.ID,
		cycle.WeekKey,
		cycle.Status,
		cycle.BettingOpenAt,
		cycle.BettingCloseAt,
		cycle.CreatedAt,
	).Scan(
		&created.ID,
		&created.WeekKey,
		&created.Status,
		&created.BettingOpenAt,
		&created.BettingCloseAt,
		&created.SettledAt,
		&created.CreatedAt,
	); err != nil {
		return entities.GameCycle{}, err
	}

	for idx, pilotID := range featuredPilotIDs {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO game_cycle_featured_pilots (cycle_id, slot, pilot_id) VALUES ($1, $2, $3)`,
			created.ID,
			idx+1,
			pilotID,
		); err != nil {
			return entities.GameCycle{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return entities.GameCycle{}, err
	}

	return created, nil
}

func (r *GameCycleRepository) GetActiveCycle(ctx context.Context, now time.Time) (entities.GameCycleWithPilots, error) {
	var cycle entities.GameCycle
	err := r.db.QueryRowContext(ctx, `
		SELECT id, week_key, status, betting_open_at, betting_close_at, settled_at, created_at
		FROM game_cycles
		WHERE status = 'open' AND betting_open_at <= $1 AND betting_close_at >= $1
		ORDER BY betting_close_at ASC
		LIMIT 1
	`, now.UTC()).Scan(
		&cycle.ID,
		&cycle.WeekKey,
		&cycle.Status,
		&cycle.BettingOpenAt,
		&cycle.BettingCloseAt,
		&cycle.SettledAt,
		&cycle.CreatedAt,
	)
	if err != nil {
		return entities.GameCycleWithPilots{}, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.full_name, p.racing_number, t.name, p.manufacturer, p.photo_url
		FROM game_cycle_featured_pilots fp
		JOIN sx_pilots p ON fp.pilot_id = p.id
		LEFT JOIN sx_teams t ON p.team_id = t.id
		WHERE fp.cycle_id = $1
		ORDER BY fp.slot ASC
	`, cycle.ID)
	if err != nil {
		return entities.GameCycleWithPilots{}, err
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
			return entities.GameCycleWithPilots{}, err
		}
		pilots = append(pilots, pilot)
	}

	if err := rows.Err(); err != nil {
		return entities.GameCycleWithPilots{}, err
	}

	return entities.GameCycleWithPilots{
		GameCycle:      cycle,
		FeaturedPilots: pilots,
	}, nil
}

func (r *GameCycleRepository) LockCycle(ctx context.Context, cycleID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE game_cycles SET status = 'locked' WHERE id = $1 AND status = 'open'`,
		cycleID,
	)
	return err
}

func (r *GameCycleRepository) SaveUserPicks(ctx context.Context, picks entities.UserCyclePicks) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, game1 := range picks.Game1 {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO game1_predictions (cycle_id, user_id, pilot_id, predicted_position, updated_at)
			VALUES ($1, $2, $3, $4, NOW())
			ON CONFLICT (cycle_id, user_id, pilot_id)
			DO UPDATE SET predicted_position = EXCLUDED.predicted_position, updated_at = NOW()`,
			picks.CycleID, picks.UserID, game1.PilotID, game1.PredictedPosition,
		); err != nil {
			return err
		}
	}

	for _, category := range picks.Game2 {
		for position, pilotID := range category.PositionToPilotID {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO game2_predictions (cycle_id, user_id, category, predicted_position, pilot_id, updated_at)
				VALUES ($1, $2, $3, $4, $5, NOW())
				ON CONFLICT (cycle_id, user_id, category, predicted_position)
				DO UPDATE SET pilot_id = EXCLUDED.pilot_id, updated_at = NOW()`,
				picks.CycleID, picks.UserID, category.Category, position, pilotID,
			); err != nil {
				return err
			}
		}
	}

	if _, err = tx.ExecContext(ctx,
		`INSERT INTO game3_predictions (cycle_id, user_id, pilot_id, predicted_position, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (cycle_id, user_id)
		DO UPDATE SET pilot_id = EXCLUDED.pilot_id, predicted_position = EXCLUDED.predicted_position, updated_at = NOW()`,
		picks.CycleID, picks.UserID, picks.Game3.PilotID, picks.Game3.PredictedPosition,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *GameCycleRepository) ListCycleUserIDs(ctx context.Context, cycleID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT DISTINCT user_id FROM game3_predictions WHERE cycle_id = $1`, cycleID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, rows.Err()
}

func (r *GameCycleRepository) GetUserPicks(ctx context.Context, cycleID uuid.UUID, userID uuid.UUID) (entities.UserCyclePicks, error) {
	picks := entities.UserCyclePicks{CycleID: cycleID, UserID: userID}

	game1Rows, err := r.db.QueryContext(ctx,
		`SELECT pilot_id, predicted_position FROM game1_predictions WHERE cycle_id = $1 AND user_id = $2`,
		cycleID, userID,
	)
	if err != nil {
		return entities.UserCyclePicks{}, err
	}
	defer game1Rows.Close()

	for game1Rows.Next() {
		var item entities.Game1Prediction
		if err := game1Rows.Scan(&item.PilotID, &item.PredictedPosition); err != nil {
			return entities.UserCyclePicks{}, err
		}
		picks.Game1 = append(picks.Game1, item)
	}

	game2Rows, err := r.db.QueryContext(ctx,
		`SELECT category, predicted_position, pilot_id FROM game2_predictions WHERE cycle_id = $1 AND user_id = $2`,
		cycleID, userID,
	)
	if err != nil {
		return entities.UserCyclePicks{}, err
	}
	defer game2Rows.Close()

	byCategory := map[string]map[int]int64{}
	for game2Rows.Next() {
		var category string
		var position int
		var pilotID int64
		if err := game2Rows.Scan(&category, &position, &pilotID); err != nil {
			return entities.UserCyclePicks{}, err
		}
		if _, ok := byCategory[category]; !ok {
			byCategory[category] = map[int]int64{}
		}
		byCategory[category][position] = pilotID
	}

	for category, mapping := range byCategory {
		picks.Game2 = append(picks.Game2, entities.Game2CategoryPrediction{
			Category:          category,
			PositionToPilotID: mapping,
		})
	}

	if err = r.db.QueryRowContext(ctx,
		`SELECT pilot_id, predicted_position FROM game3_predictions WHERE cycle_id = $1 AND user_id = $2`,
		cycleID, userID,
	).Scan(&picks.Game3.PilotID, &picks.Game3.PredictedPosition); err != nil {
		return entities.UserCyclePicks{}, err
	}

	return picks, nil
}

func (r *GameCycleRepository) UpsertCycleSettlement(ctx context.Context, settlement entities.CycleUserSettlement) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO cycle_settlements (cycle_id, user_id, game1_penalty, game1_score, game2_score, game3_score, total_score, calculated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (cycle_id, user_id)
		DO UPDATE SET game1_penalty=EXCLUDED.game1_penalty, game1_score=EXCLUDED.game1_score,
			game2_score=EXCLUDED.game2_score, game3_score=EXCLUDED.game3_score,
			total_score=EXCLUDED.total_score, calculated_at=EXCLUDED.calculated_at`,
		settlement.CycleID, settlement.UserID, settlement.Game1Penalty,
		settlement.Game1Score, settlement.Game2Score, settlement.Game3Score,
		settlement.TotalScore, settlement.CalculatedAt,
	)
	return err
}

func (r *GameCycleRepository) MarkCycleSettled(ctx context.Context, cycleID uuid.UUID, settledAt time.Time) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE game_cycles SET status = 'settled', settled_at = $2 WHERE id = $1`,
		cycleID, settledAt.UTC(),
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("cycle %s not found", cycleID)
	}
	return nil
}
