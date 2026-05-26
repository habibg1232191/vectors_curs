package domain

import (
	"time"

	"github.com/google/uuid"
)

type Group struct {
	ID uuid.UUID
	Name string
	Curator uuid.UUID
	Discipline uuid.UUID
	CreatedAt time.Time
}