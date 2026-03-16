package usecases

import (
	"context"

	"crossxhub_project/services/games-api/internal/application/ports"
	"crossxhub_project/services/games-api/internal/domain/entities"
)

type UserUseCase struct {
	repo ports.UserRepository
}

func NewUserUseCase(repo ports.UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

func (u *UserUseCase) UpsertBySupabaseUID(ctx context.Context, supabaseUID, displayName string) (entities.User, error) {
	user := entities.NewUser(supabaseUID, displayName)
	return u.repo.UpsertBySupabaseUID(ctx, user)
}
