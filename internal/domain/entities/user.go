package entities

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID
	SupabaseUID string
	DisplayName string
	CreatedAt   time.Time
}

func NewUser(supabaseUID, displayName string) User {
	return User{
		ID:          uuid.New(),
		SupabaseUID: supabaseUID,
		DisplayName: displayName,
		CreatedAt:   time.Now().UTC(),
	}
}
