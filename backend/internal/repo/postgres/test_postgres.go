package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
)

type testPostgres struct {
	db *sql.DB
}

func NewTestPostgresRepo(db *sql.DB) repo.TestRepo {
	return &testPostgres{db: db}
}

func (r *testPostgres) Create(ctx context.Context, t *domain.Test) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO tests(group_id, name, description, count, discipline_id, created_by, start_date, end_date)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at`,
		t.GroupID, t.Name, t.Description, t.Count, t.DisciplineID, t.CreatedBy, t.StartDate, t.EndDate,
	).Scan(&t.ID, &t.CreatedAt)
}

func (r *testPostgres) GetByID(ctx context.Context, id uuid.UUID) (*domain.Test, error) {
	return scanTest(r.db.QueryRowContext(ctx, `
		SELECT id, group_id, name, description, count, discipline_id, created_by, start_date, end_date, created_at
		FROM tests WHERE id = $1`, id))
}

func (r *testPostgres) ListByGroup(ctx context.Context, groupID uuid.UUID) ([]domain.Test, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, name, description, count, discipline_id, created_by, start_date, end_date, created_at
		FROM tests WHERE group_id = $1 ORDER BY created_at DESC`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTestRows(rows)
}

func (r *testPostgres) ListByTeacher(ctx context.Context, teacherID uuid.UUID) ([]domain.Test, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, name, description, count, discipline_id, created_by, start_date, end_date, created_at
		FROM tests WHERE created_by = $1 ORDER BY created_at DESC`, teacherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTestRows(rows)
}

func (r *testPostgres) ListAvailableForStudent(ctx context.Context, groupID uuid.UUID) ([]domain.Test, error) {
	now := time.Now()
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, name, description, count, discipline_id, created_by, start_date, end_date, created_at
		FROM tests
		WHERE group_id = $1
		  AND (start_date IS NULL OR start_date <= $2)
		  AND (end_date IS NULL OR end_date >= $2)
		ORDER BY created_at DESC`, groupID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTestRows(rows)
}

func (r *testPostgres) Update(ctx context.Context, t *domain.Test) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE tests SET name=$2, description=$3, count=$4, discipline_id=$5,
			start_date=$6, end_date=$7, group_id=$8
		WHERE id = $1`,
		t.ID, t.Name, t.Description, t.Count, t.DisciplineID, t.StartDate, t.EndDate, t.GroupID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrTestNotFound
	}
	return nil
}

func (r *testPostgres) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM tests WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrTestNotFound
	}
	return nil
}

func (r *testPostgres) AddExercises(ctx context.Context, testID uuid.UUID, exerciseIDs []uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM test_exercises WHERE test_id = $1`, testID); err != nil {
		return err
	}
	for i, exID := range exerciseIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO test_exercises(test_id, exercise_id, points, sort_order)
			VALUES ($1, $2, 1, $3)`, testID, exID, i); err != nil {
			return err
		}
	}
	count := len(exerciseIDs)
	if _, err := tx.ExecContext(ctx, `UPDATE tests SET count = $2 WHERE id = $1`, testID, count); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *testPostgres) ListExerciseIDs(ctx context.Context, testID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT exercise_id FROM test_exercises WHERE test_id = $1 ORDER BY sort_order`, testID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *testPostgres) GetExerciseAt(ctx context.Context, testID uuid.UUID, index int) (*domain.VectorExercise, error) {
	return scanExercise(r.db.QueryRowContext(ctx, `
		SELECT ve.id, ve.ax, ve.ay, ve.az, ve.bx, ve.by, ve.bz, ve.operation,
		       ve.answer_scalar, ve.answer_x, ve.answer_y, ve.answer_z,
		       ve.difficulty, ve.created_by, ve.created_at
		FROM test_exercises te
		JOIN vector_exercises ve ON ve.id = te.exercise_id
		WHERE te.test_id = $1
		ORDER BY te.sort_order
		OFFSET $2 LIMIT 1`, testID, index))
}

func (r *testPostgres) CountExercises(ctx context.Context, testID uuid.UUID) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM test_exercises WHERE test_id = $1`, testID).Scan(&n)
	return n, err
}

func scanTest(row *sql.Row) (*domain.Test, error) {
	var t domain.Test
	var discID, createdBy uuid.NullUUID
	var start, end sql.NullTime
	err := row.Scan(
		&t.ID, &t.GroupID, &t.Name, &t.Description, &t.Count,
		&discID, &createdBy, &start, &end, &t.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTestNotFound
	}
	if err != nil {
		return nil, err
	}
	if discID.Valid {
		id := discID.UUID
		t.DisciplineID = &id
	}
	if createdBy.Valid {
		id := createdBy.UUID
		t.CreatedBy = &id
	}
	if start.Valid {
		t.StartDate = &start.Time
	}
	if end.Valid {
		t.EndDate = &end.Time
	}
	return &t, nil
}

func scanTestRows(rows *sql.Rows) ([]domain.Test, error) {
	var out []domain.Test
	for rows.Next() {
		var t domain.Test
		var discID, createdBy uuid.NullUUID
		var start, end sql.NullTime
		if err := rows.Scan(
			&t.ID, &t.GroupID, &t.Name, &t.Description, &t.Count,
			&discID, &createdBy, &start, &end, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		if discID.Valid {
			id := discID.UUID
			t.DisciplineID = &id
		}
		if createdBy.Valid {
			id := createdBy.UUID
			t.CreatedBy = &id
		}
		if start.Valid {
			t.StartDate = &start.Time
		}
		if end.Valid {
			t.EndDate = &end.Time
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
