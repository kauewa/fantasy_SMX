package entities

import (
	"time"

	"github.com/google/uuid"
)

type GameCycleStatus string

const (
	GameCycleStatusOpen    GameCycleStatus = "open"
	GameCycleStatusLocked  GameCycleStatus = "locked"
	GameCycleStatusSettled GameCycleStatus = "settled"
)

type GameCycle struct {
	ID             uuid.UUID
	WeekKey        string
	Status         GameCycleStatus
	BettingOpenAt  time.Time
	BettingCloseAt time.Time
	SettledAt      *time.Time
	CreatedAt      time.Time
}

func NewGameCycle(weekKey string, bettingOpenAt, bettingCloseAt time.Time) GameCycle {
	return GameCycle{
		ID:             uuid.New(),
		WeekKey:        weekKey,
		Status:         GameCycleStatusOpen,
		BettingOpenAt:  bettingOpenAt.UTC(),
		BettingCloseAt: bettingCloseAt.UTC(),
		CreatedAt:      time.Now().UTC(),
	}
}

type Game1Prediction struct {
	PilotID           uuid.UUID
	PredictedPosition int
}

type Game2CategoryPrediction struct {
	Category          string
	PositionToPilotID map[int]uuid.UUID
}

type Game3Prediction struct {
	PilotID           uuid.UUID
	PredictedPosition int
}

type UserCyclePicks struct {
	CycleID uuid.UUID
	UserID  uuid.UUID
	Game1   []Game1Prediction
	Game2   []Game2CategoryPrediction
	Game3   Game3Prediction
}

type CategoryTop5Result struct {
	Category string
	Top5     []uuid.UUID
}

type CycleSettlementInput struct {
	CycleID               uuid.UUID
	FeaturedPilotPosition map[uuid.UUID]int
	CategoryTop5          []CategoryTop5Result
	PilotFinalPosition    map[uuid.UUID]int
}

type CycleUserSettlement struct {
	CycleID      uuid.UUID
	UserID       uuid.UUID
	Game1Penalty int
	Game1Score   int
	Game2Score   int
	Game3Score   int
	TotalScore   int
	CalculatedAt time.Time
}
