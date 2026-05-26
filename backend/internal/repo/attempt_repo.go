package repo

import (
	"context"
	"vectors_curs/internal/domain"

	"github.com/google/uuid"
)

type AttemptRepo interface {
	Create(ctx context.Context, a *domain.TestAttempt) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.TestAttempt, error)
	GetActive(ctx context.Context, userID, testID uuid.UUID) (*domain.TestAttempt, error)
	Update(ctx context.Context, a *domain.TestAttempt) error
	SaveAnswer(ctx context.Context, ans *domain.AttemptAnswer) error
	ListAnswers(ctx context.Context, attemptID uuid.UUID) ([]domain.AttemptAnswer, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.TestResult, error)
	ListForTeacher(ctx context.Context, testID, groupID, studentID *uuid.UUID) ([]domain.TestResult, error)
	StatsByUser(ctx context.Context, userID uuid.UUID) (*domain.StudentStats, error)
}
