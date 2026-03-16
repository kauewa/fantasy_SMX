package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/domain/entities"
)

type UserRepository interface {
	UpsertBySupabaseUID(ctx context.Context, user entities.User) (entities.User, error)
	GetBySupabaseUID(ctx context.Context, supabaseUID string) (entities.User, error)
}

type PilotRepository interface {
	List(ctx context.Context) ([]entities.Pilot, error)
	GetByID(ctx context.Context, id int64) (entities.Pilot, error)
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
	CreateCycle(ctx context.Context, cycle entities.GameCycle, featuredPilotIDs []int64) (entities.GameCycle, error)
	GetActiveCycle(ctx context.Context, now time.Time) (entities.GameCycleWithPilots, error)
	LockCycle(ctx context.Context, cycleID uuid.UUID) error
	SaveUserPicks(ctx context.Context, picks entities.UserCyclePicks) error
	ListCycleUserIDs(ctx context.Context, cycleID uuid.UUID) ([]uuid.UUID, error)
	GetUserPicks(ctx context.Context, cycleID uuid.UUID, userID uuid.UUID) (entities.UserCyclePicks, error)
	UpsertCycleSettlement(ctx context.Context, settlement entities.CycleUserSettlement) error
	MarkCycleSettled(ctx context.Context, cycleID uuid.UUID, settledAt time.Time) error
}
