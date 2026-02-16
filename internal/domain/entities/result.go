package entities

import (
	"time"

	"github.com/google/uuid"
)

type RaceResult struct {
	ID           uuid.UUID
	Championship string
	StageName    string
	PilotID      uuid.UUID
	Position     int
	Points       int
	CreatedAt    time.Time
}

func NewRaceResult(championship, stageName string, pilotID uuid.UUID, position int, points int) RaceResult {
	return RaceResult{
		ID:           uuid.New(),
		Championship: championship,
		StageName:    stageName,
		PilotID:      pilotID,
		Position:     position,
		Points:       points,
		CreatedAt:    time.Now().UTC(),
	}
}

type LeaderboardEntry struct {
	UserID     uuid.UUID
	UserName   string
	TotalScore int
}
