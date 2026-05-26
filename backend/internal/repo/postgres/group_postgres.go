package postgres

import (
	"context"
	"database/sql"
	"errors"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type groupPostgres struct {
	db *sql.DB
}

func NewGroupPostgresRepo(db *sql.DB) repo.GroupRepo {
	return &groupPostgres{db: db}
}

func (r *groupPostgres) CreateGroup(ctx context.Context, name string, curatorID, disciplineID uuid.UUID) (*domain.Group, error) {
	var g domain.Group
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO groups(name, curator_id, discipline_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, curator_id, discipline_id, created_at`,
		name, curatorID, disciplineID,
	).Scan(&g.ID, &g.Name, &g.Curator, &g.Discipline, &g.CreatedAt)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return nil, domain.ErrInvalidInput
		}
		return nil, err
	}
	return &g, nil
}

func (r *groupPostgres) GetByID(ctx context.Context, id uuid.UUID) (*domain.Group, error) {
	var g domain.Group
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, curator_id, discipline_id, created_at FROM groups WHERE id = $1`, id,
	).Scan(&g.ID, &g.Name, &g.Curator, &g.Discipline, &g.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrGroupNotFound
	}
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *groupPostgres) List(ctx context.Context) ([]domain.Group, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, curator_id, discipline_id, created_at FROM groups ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Group
	for rows.Next() {
		var g domain.Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Curator, &g.Discipline, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *groupPostgres) Update(ctx context.Context, id uuid.UUID, name string, curatorID, disciplineID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE groups SET name = $2, curator_id = $3, discipline_id = $4 WHERE id = $1`,
		id, name, curatorID, disciplineID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrGroupNotFound
	}
	return nil
}

func (r *groupPostgres) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM groups WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrGroupNotFound
	}
	return nil
}

func (r *groupPostgres) CountStudents(ctx context.Context, groupID uuid.UUID) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE group_id = $1`, groupID).Scan(&n)
	return n, err
}
