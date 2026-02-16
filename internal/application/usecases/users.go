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

func (u *UserUseCase) UpsertByFirebaseUID(ctx context.Context, firebaseUID, displayName string) (entities.User, error) {
	user := entities.NewUser(firebaseUID, displayName)
	return u.repo.UpsertByFirebaseUID(ctx, user)
}
