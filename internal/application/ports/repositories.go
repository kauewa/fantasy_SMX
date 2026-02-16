package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/domain/entities"
)

type UserRepository interface {
	UpsertByFirebaseUID(ctx context.Context, user entities.User) (entities.User, error)
	GetByFirebaseUID(ctx context.Context, firebaseUID string) (entities.User, error)
}

type PilotRepository interface {
	Create(ctx context.Context, pilot entities.Pilot) (entities.Pilot, error)
	List(ctx context.Context) ([]entities.Pilot, error)
	GetByID(ctx context.Context, id uuid.UUID) (entities.Pilot, error)
}

type ResultRepository interface {
	Create(ctx context.Context, result entities.RaceResult) (entities.RaceResult, error)
}

type ScoreRepository interface {
	AddUserScore(ctx context.Context, userID uuid.UUID, score int) error
	UpsertCycleScore(ctx context.Context, cycleID uuid.UUID, userID uuid.UUID, score int, source string) error
	ListLeaderboard(ctx context.Context) ([]entities.LeaderboardEntry, error)
}

type GameCycleRepository interface {
	CreateCycle(ctx context.Context, cycle entities.GameCycle, featuredPilotIDs []uuid.UUID) (entities.GameCycle, error)
	GetActiveCycle(ctx context.Context, now time.Time) (entities.GameCycle, error)
	LockCycle(ctx context.Context, cycleID uuid.UUID) error
	SaveUserPicks(ctx context.Context, picks entities.UserCyclePicks) error
	ListCycleUserIDs(ctx context.Context, cycleID uuid.UUID) ([]uuid.UUID, error)
	GetUserPicks(ctx context.Context, cycleID uuid.UUID, userID uuid.UUID) (entities.UserCyclePicks, error)
	UpsertCycleSettlement(ctx context.Context, settlement entities.CycleUserSettlement) error
	MarkCycleSettled(ctx context.Context, cycleID uuid.UUID, settledAt time.Time) error
}
