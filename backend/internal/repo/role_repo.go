package repo

import (
	"context"

	"github.com/google/uuid"
)

type RoleRepo interface {
	GetRoleByUserID(ctx context.Context, userID uuid.UUID) ([]string, error)
	AddRoleToUser(ctx context.Context, userID uuid.UUID, role string) error
	SetUserRoles(ctx context.Context, userID uuid.UUID, roles []string) error
}
