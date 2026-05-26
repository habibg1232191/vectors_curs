package repo

import (
	"context"
	"vectors_curs/internal/domain"

	"github.com/google/uuid"
)

type ExerciseRepo interface {
	Create(ctx context.Context, ex *domain.VectorExercise) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.VectorExercise, error)
	ListByTeacher(ctx context.Context, teacherID uuid.UUID) ([]domain.VectorExercise, error)
	ListAll(ctx context.Context) ([]domain.VectorExercise, error)
	Update(ctx context.Context, ex *domain.VectorExercise) error
	Delete(ctx context.Context, id, teacherID uuid.UUID) error
}
