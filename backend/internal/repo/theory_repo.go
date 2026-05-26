package repo

import (
	"context"
	"vectors_curs/internal/domain"

	"github.com/google/uuid"
)

type TheoryRepo interface {
	Create(ctx context.Context, m *domain.TheoryMaterial) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.TheoryMaterial, error)
	List(ctx context.Context, query string) ([]domain.TheoryMaterial, error)
	Update(ctx context.Context, m *domain.TheoryMaterial) error
	Delete(ctx context.Context, id uuid.UUID) error
	ToggleBookmark(ctx context.Context, userID, theoryID uuid.UUID) (bool, error)
	ListBookmarks(ctx context.Context, userID uuid.UUID) ([]domain.TheoryMaterial, error)
}
