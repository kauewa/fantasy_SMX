package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/domain/entities"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) UpsertBySupabaseUID(ctx context.Context, user entities.User) (entities.User, error) {
	query := `
		INSERT INTO users (id, supabase_uid, display_name, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (supabase_uid)
		DO UPDATE SET display_name = EXCLUDED.display_name
		RETURNING id, supabase_uid, display_name, created_at
	`

	var created entities.User
	if err := r.db.QueryRowContext(ctx, query, user.ID, user.SupabaseUID, user.DisplayName, user.CreatedAt).Scan(
		&created.ID,
		&created.SupabaseUID,
		&created.DisplayName,
		&created.CreatedAt,
	); err != nil {
		return entities.User{}, err
	}

	return created, nil
}

func (r *UserRepository) GetBySupabaseUID(ctx context.Context, supabaseUID string) (entities.User, error) {
	query := `SELECT id, supabase_uid, display_name, created_at FROM users WHERE supabase_uid = $1`

	var user entities.User
	err := r.db.QueryRowContext(ctx, query, supabaseUID).Scan(
		&user.ID,
		&user.SupabaseUID,
		&user.DisplayName,
		&user.CreatedAt,
	)
	if err != nil {
		return entities.User{}, err
	}

	return user, nil
}

func parseUUID(raw string) (uuid.UUID, error) {
	return uuid.Parse(raw)
}
