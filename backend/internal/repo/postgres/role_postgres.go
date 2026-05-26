package postgres

import (
	"context"
	"database/sql"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
)

type rolePostgres struct {
	db *sql.DB
}

var _ repo.RoleRepo = (*rolePostgres)(nil)

func NewRolePostgresRepo(db *sql.DB) repo.RoleRepo {
	return &rolePostgres{db: db}
}

func (r *rolePostgres) GetRoleByUserID(ctx context.Context, userID uuid.UUID) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT kind FROM roles WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := make([]string, 0, 3)
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *rolePostgres) AddRoleToUser(ctx context.Context, userID uuid.UUID, role string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO roles(kind, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		role, userID,
	)
	return err
}

func (r *rolePostgres) SetUserRoles(ctx context.Context, userID uuid.UUID, roles []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM roles WHERE user_id = $1`, userID); err != nil {
		return err
	}
	for _, role := range roles {
		if _, err := tx.ExecContext(ctx, `INSERT INTO roles(kind, user_id) VALUES ($1, $2)`, role, userID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
