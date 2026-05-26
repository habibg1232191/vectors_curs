package repo

import (
	"context"
	"vectors_curs/internal/domain"

	"github.com/google/uuid"
)

type TestRepo interface {
	Create(ctx context.Context, t *domain.Test) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Test, error)
	ListByGroup(ctx context.Context, groupID uuid.UUID) ([]domain.Test, error)
	ListByTeacher(ctx context.Context, teacherID uuid.UUID) ([]domain.Test, error)
	ListAvailableForStudent(ctx context.Context, groupID uuid.UUID) ([]domain.Test, error)
	Update(ctx context.Context, t *domain.Test) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddExercises(ctx context.Context, testID uuid.UUID, exerciseIDs []uuid.UUID) error
	ListExerciseIDs(ctx context.Context, testID uuid.UUID) ([]uuid.UUID, error)
	GetExerciseAt(ctx context.Context, testID uuid.UUID, index int) (*domain.VectorExercise, error)
	CountExercises(ctx context.Context, testID uuid.UUID) (int, error)
}
