package domain

import (
	"time"

	"github.com/google/uuid"
)

type TheoryMaterial struct {
	ID           uuid.UUID
	Title        string
	Content      string
	Keywords     string
	DisciplineID *uuid.UUID
	CreatedBy    uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
