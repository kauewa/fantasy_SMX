package entities

import (
	"time"

	"github.com/google/uuid"
)

type Pilot struct {
	ID        uuid.UUID
	Name      string
	Number    int
	Team      string
	CreatedAt time.Time
}

func NewPilot(name string, number int, team string) Pilot {
	return Pilot{
		ID:        uuid.New(),
		Name:      name,
		Number:    number,
		Team:      team,
		CreatedAt: time.Now().UTC(),
	}
}
