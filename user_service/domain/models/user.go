package models

import (
	"time"

	"github.com/google/uuid"
)

// TODO remove passwordhash
// create a port for credentialchecks
type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	GroupID      uuid.UUID
	CreatedAt    time.Time
}
