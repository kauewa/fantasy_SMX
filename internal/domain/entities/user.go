package entities

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID
	FirebaseUID string
	DisplayName string
	CreatedAt   time.Time
}

func NewUser(firebaseUID, displayName string) User {
	return User{
		ID:          uuid.New(),
		FirebaseUID: firebaseUID,
		DisplayName: displayName,
		CreatedAt:   time.Now().UTC(),
	}
}
