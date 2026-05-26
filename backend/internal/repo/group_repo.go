package repo

import (
	"context"
	"vectors_curs/internal/domain"

	"github.com/google/uuid"
)

type GroupRepo interface {
	CreateGroup(ctx context.Context, name string, curatorID, disciplineID uuid.UUID) (*domain.Group, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Group, error)
	List(ctx context.Context) ([]domain.Group, error)
	Update(ctx context.Context, id uuid.UUID, name string, curatorID, disciplineID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountStudents(ctx context.Context, groupID uuid.UUID) (int, error)
}
