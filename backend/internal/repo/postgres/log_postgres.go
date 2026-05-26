package postgres

import (
	"context"
	"database/sql"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
)

type logPostgres struct {
	db *sql.DB
}

func NewLogPostgresRepo(db *sql.DB) repo.LogRepo {
	return &logPostgres{db: db}
}

func (r *logPostgres) Write(ctx context.Context, userID *uuid.UUID, action, details string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO action_logs(user_id, action, details) VALUES ($1, $2, $3)`,
		userID, action, details,
	)
	return err
}

func (r *logPostgres) List(ctx context.Context, limit int) ([]repo.ActionLog, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, action, details, created_at
		FROM action_logs ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []repo.ActionLog
	for rows.Next() {
		var l repo.ActionLog
		var uid sql.NullString
		if err := rows.Scan(&l.ID, &uid, &l.Action, &l.Details, &l.CreatedAt); err != nil {
			return nil, err
		}
		if uid.Valid {
			id, _ := uuid.Parse(uid.String)
			l.UserID = &id
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
