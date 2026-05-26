package domain

import (
	"time"

	"github.com/google/uuid"
)

type AttemptStatus string

const (
	AttemptInProgress AttemptStatus = "in_progress"
	AttemptCompleted  AttemptStatus = "completed"
)

type TestAttempt struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	TestID        uuid.UUID
	Score         int
	MaxScore      int
	CurrentIndex  int
	Status        AttemptStatus
	StartedAt     time.Time
	CompletedAt   *time.Time
	TimeSpentSec  int
}

type AttemptAnswer struct {
	ID          uuid.UUID
	AttemptID   uuid.UUID
	ExerciseID  uuid.UUID
	IsCorrect   bool
	UserScalar  *float64
	UserX       *float64
	UserY       *float64
	UserZ       *float64
	AnsweredAt  time.Time
}
