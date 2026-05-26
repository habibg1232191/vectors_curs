package domain

import (
	"time"

	"github.com/google/uuid"
)

type Discipline struct {
	ID          uuid.UUID
	Name        string
	Description string
	CreatedAt   time.Time
}