package repo

import (
	"context"
	"vectors_curs/internal/domain"

	"github.com/google/uuid"
)

type DisciplineRepo interface {
	Create(ctx context.Context, name, description string) (*domain.Discipline, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Discipline, error)
	List(ctx context.Context) ([]domain.Discipline, error)
	Update(ctx context.Context, id uuid.UUID, name, description string) error
	Delete(ctx context.Context, id uuid.UUID) error
}
