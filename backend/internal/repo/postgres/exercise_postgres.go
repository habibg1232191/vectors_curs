package postgres

import (
	"context"
	"database/sql"
	"errors"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
)

type exercisePostgres struct {
	db *sql.DB
}

func NewExercisePostgresRepo(db *sql.DB) repo.ExerciseRepo {
	return &exercisePostgres{db: db}
}

func (r *exercisePostgres) Create(ctx context.Context, ex *domain.VectorExercise) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO vector_exercises(
			ax, ay, az, bx, by, bz, operation,
			answer_scalar, answer_x, answer_y, answer_z,
			difficulty, created_by
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, created_at`,
		ex.AX, ex.AY, ex.AZ, ex.BX, ex.BY, ex.BZ, ex.Operation,
		ex.AnswerScalar, ex.AnswerX, ex.AnswerY, ex.AnswerZ,
		ex.Difficulty, ex.CreatedBy,
	).Scan(&ex.ID, &ex.CreatedAt)
}

func (r *exercisePostgres) GetByID(ctx context.Context, id uuid.UUID) (*domain.VectorExercise, error) {
	return scanExercise(r.db.QueryRowContext(ctx, `
		SELECT id, ax, ay, az, bx, by, bz, operation,
		       answer_scalar, answer_x, answer_y, answer_z,
		       difficulty, created_by, created_at
		FROM vector_exercises WHERE id = $1`, id))
}

func (r *exercisePostgres) ListByTeacher(ctx context.Context, teacherID uuid.UUID) ([]domain.VectorExercise, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, ax, ay, az, bx, by, bz, operation,
		       answer_scalar, answer_x, answer_y, answer_z,
		       difficulty, created_by, created_at
		FROM vector_exercises WHERE created_by = $1 ORDER BY created_at DESC`, teacherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanExerciseRows(rows)
}

func (r *exercisePostgres) ListAll(ctx context.Context) ([]domain.VectorExercise, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, ax, ay, az, bx, by, bz, operation,
		       answer_scalar, answer_x, answer_y, answer_z,
		       difficulty, created_by, created_at
		FROM vector_exercises ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanExerciseRows(rows)
}

func (r *exercisePostgres) Update(ctx context.Context, ex *domain.VectorExercise) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE vector_exercises SET
			ax=$2, ay=$3, az=$4, bx=$5, by=$6, bz=$7, operation=$8,
			answer_scalar=$9, answer_x=$10, answer_y=$11, answer_z=$12, difficulty=$13
		WHERE id = $1 AND created_by = $14`,
		ex.ID, ex.AX, ex.AY, ex.AZ, ex.BX, ex.BY, ex.BZ, ex.Operation,
		ex.AnswerScalar, ex.AnswerX, ex.AnswerY, ex.AnswerZ, ex.Difficulty, ex.CreatedBy,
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

func (r *exercisePostgres) Delete(ctx context.Context, id, teacherID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM vector_exercises WHERE id = $1 AND created_by = $2`, id, teacherID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanExercise(row *sql.Row) (*domain.VectorExercise, error) {
	var ex domain.VectorExercise
	var op string
	var diff string
	err := row.Scan(
		&ex.ID, &ex.AX, &ex.AY, &ex.AZ, &ex.BX, &ex.BY, &ex.BZ, &op,
		&ex.AnswerScalar, &ex.AnswerX, &ex.AnswerY, &ex.AnswerZ,
		&diff, &ex.CreatedBy, &ex.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	ex.Operation = domain.Operation(op)
	ex.Difficulty = domain.Difficulty(diff)
	return &ex, nil
}

func scanExerciseRows(rows *sql.Rows) ([]domain.VectorExercise, error) {
	var out []domain.VectorExercise
	for rows.Next() {
		var ex domain.VectorExercise
		var op, diff string
		if err := rows.Scan(
			&ex.ID, &ex.AX, &ex.AY, &ex.AZ, &ex.BX, &ex.BY, &ex.BZ, &op,
			&ex.AnswerScalar, &ex.AnswerX, &ex.AnswerY, &ex.AnswerZ,
			&diff, &ex.CreatedBy, &ex.CreatedAt,
		); err != nil {
			return nil, err
		}
		ex.Operation = domain.Operation(op)
		ex.Difficulty = domain.Difficulty(diff)
		out = append(out, ex)
	}
	return out, rows.Err()
}
