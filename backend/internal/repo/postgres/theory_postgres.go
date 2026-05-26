package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
)

type theoryPostgres struct {
	db *sql.DB
}

func NewTheoryPostgresRepo(db *sql.DB) repo.TheoryRepo {
	return &theoryPostgres{db: db}
}

func (r *theoryPostgres) Create(ctx context.Context, m *domain.TheoryMaterial) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO theory_materials(title, content, keywords, discipline_id, created_by)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, created_at, updated_at`,
		m.Title, m.Content, m.Keywords, m.DisciplineID, m.CreatedBy,
	).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)
}

func (r *theoryPostgres) GetByID(ctx context.Context, id uuid.UUID) (*domain.TheoryMaterial, error) {
	return scanTheory(r.db.QueryRowContext(ctx, `
		SELECT id, title, content, keywords, discipline_id, created_by, created_at, updated_at
		FROM theory_materials WHERE id = $1`, id))
}

func (r *theoryPostgres) List(ctx context.Context, query string) ([]domain.TheoryMaterial, error) {
	query = strings.TrimSpace(query)
	var rows *sql.Rows
	var err error
	if query == "" {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, title, content, keywords, discipline_id, created_by, created_at, updated_at
			FROM theory_materials ORDER BY updated_at DESC`)
	} else {
		pattern := "%" + query + "%"
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, title, content, keywords, discipline_id, created_by, created_at, updated_at
			FROM theory_materials
			WHERE title ILIKE $1 OR content ILIKE $1 OR keywords ILIKE $1
			ORDER BY updated_at DESC`, pattern)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTheoryRows(rows)
}

func (r *theoryPostgres) Update(ctx context.Context, m *domain.TheoryMaterial) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE theory_materials SET title=$2, content=$3, keywords=$4, discipline_id=$5, updated_at=NOW()
		WHERE id = $1`,
		m.ID, m.Title, m.Content, m.Keywords, m.DisciplineID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *theoryPostgres) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM theory_materials WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *theoryPostgres) ToggleBookmark(ctx context.Context, userID, theoryID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM theory_bookmarks WHERE user_id = $1 AND theory_id = $2)`,
		userID, theoryID,
	).Scan(&exists)
	if err != nil {
		return false, err
	}
	if exists {
		_, err = r.db.ExecContext(ctx, `DELETE FROM theory_bookmarks WHERE user_id = $1 AND theory_id = $2`, userID, theoryID)
		return false, err
	}
	_, err = r.db.ExecContext(ctx, `INSERT INTO theory_bookmarks(user_id, theory_id) VALUES ($1,$2)`, userID, theoryID)
	return true, err
}

func (r *theoryPostgres) ListBookmarks(ctx context.Context, userID uuid.UUID) ([]domain.TheoryMaterial, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT tm.id, tm.title, tm.content, tm.keywords, tm.discipline_id, tm.created_by, tm.created_at, tm.updated_at
		FROM theory_materials tm
		JOIN theory_bookmarks tb ON tb.theory_id = tm.id
		WHERE tb.user_id = $1
		ORDER BY tb.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTheoryRows(rows)
}

func scanTheory(row *sql.Row) (*domain.TheoryMaterial, error) {
	var m domain.TheoryMaterial
	err := row.Scan(&m.ID, &m.Title, &m.Content, &m.Keywords, &m.DisciplineID, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &m, err
}

func scanTheoryRows(rows *sql.Rows) ([]domain.TheoryMaterial, error) {
	var out []domain.TheoryMaterial
	for rows.Next() {
		var m domain.TheoryMaterial
		if err := rows.Scan(&m.ID, &m.Title, &m.Content, &m.Keywords, &m.DisciplineID, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
