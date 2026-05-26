package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ActionLog struct {
	ID        uuid.UUID
	UserID    *uuid.UUID
	Action    string
	Details   string
	CreatedAt time.Time
}

type LogRepo interface {
	Write(ctx context.Context, userID *uuid.UUID, action, details string) error
	List(ctx context.Context, limit int) ([]ActionLog, error)
}
