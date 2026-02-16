package usecases

import (
	"context"

	"crossxhub_project/services/games-api/internal/application/ports"
	"crossxhub_project/services/games-api/internal/domain/entities"
)

type PilotUseCase struct {
	repo ports.PilotRepository
}

func NewPilotUseCase(repo ports.PilotRepository) *PilotUseCase {
	return &PilotUseCase{repo: repo}
}

func (u *PilotUseCase) Create(ctx context.Context, name string, number int, team string) (entities.Pilot, error) {
	pilot := entities.NewPilot(name, number, team)
	return u.repo.Create(ctx, pilot)
}

func (u *PilotUseCase) List(ctx context.Context) ([]entities.Pilot, error) {
	return u.repo.List(ctx)
}
