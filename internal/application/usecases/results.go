package usecases

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/application/ports"
	"crossxhub_project/services/games-api/internal/domain/entities"
)

type ResultUseCase struct {
	results ports.ResultRepository
	scores  ports.ScoreRepository
}

func NewResultUseCase(results ports.ResultRepository, scores ports.ScoreRepository) *ResultUseCase {
	return &ResultUseCase{results: results, scores: scores}
}

func (u *ResultUseCase) RegisterResult(ctx context.Context, championship, stageName string, pilotID uuid.UUID, position int, points int) (entities.RaceResult, error) {
	if position <= 0 {
		return entities.RaceResult{}, errors.New("position must be greater than 0")
	}
	result := entities.NewRaceResult(championship, stageName, pilotID, position, points)
	return u.results.Create(ctx, result)
}

func (u *ResultUseCase) AddUserScore(ctx context.Context, userID uuid.UUID, score int) error {
	if score == 0 {
		return errors.New("score must be non-zero")
	}
	return u.scores.AddUserScore(ctx, userID, score)
}

type LeaderboardUseCase struct {
	repo ports.ScoreRepository
}

func NewLeaderboardUseCase(repo ports.ScoreRepository) *LeaderboardUseCase {
	return &LeaderboardUseCase{repo: repo}
}

func (u *LeaderboardUseCase) List(ctx context.Context) ([]entities.LeaderboardEntry, error) {
	return u.repo.ListLeaderboard(ctx)
}
