package postgres

import (
	"context"
	"database/sql"
	"errors"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
)

type disciplinePostgres struct {
	db *sql.DB
}

func NewDisciplinePostgresRepo(db *sql.DB) repo.DisciplineRepo {
	return &disciplinePostgres{db: db}
}

func (r *disciplinePostgres) Create(ctx context.Context, name, description string) (*domain.Discipline, error) {
	var d domain.Discipline
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO disciplines(name, description) VALUES ($1, $2)
		RETURNING id, name, COALESCE(description, ''), created_at`, name, description,
	).Scan(&d.ID, &d.Name, &d.Description, &d.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *disciplinePostgres) GetByID(ctx context.Context, id uuid.UUID) (*domain.Discipline, error) {
	var d domain.Discipline
	err := r.db.QueryRowContext(ctx, `SELECT id, name, COALESCE(description, ''), created_at FROM disciplines WHERE id = $1`, id).
		Scan(&d.ID, &d.Name, &d.Description, &d.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &d, err
}

func (r *disciplinePostgres) List(ctx context.Context) ([]domain.Discipline, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, COALESCE(description, ''), created_at FROM disciplines ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Discipline
	for rows.Next() {
		var d domain.Discipline
		if err := rows.Scan(&d.ID, &d.Name, &d.Description, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *disciplinePostgres) Update(ctx context.Context, id uuid.UUID, name, description string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE disciplines SET name = $2, description = $3 WHERE id = $1`, id, name, description)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *disciplinePostgres) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM disciplines WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
