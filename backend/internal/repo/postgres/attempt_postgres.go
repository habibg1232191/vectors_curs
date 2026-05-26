package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
)

type attemptPostgres struct {
	db *sql.DB
}

func NewAttemptPostgresRepo(db *sql.DB) repo.AttemptRepo {
	return &attemptPostgres{db: db}
}

func (r *attemptPostgres) Create(ctx context.Context, a *domain.TestAttempt) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO test_attempts(user_id, test_id, score, max_score, current_index, status)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, started_at`,
		a.UserID, a.TestID, a.Score, a.MaxScore, a.CurrentIndex, a.Status,
	).Scan(&a.ID, &a.StartedAt)
}

func (r *attemptPostgres) GetByID(ctx context.Context, id uuid.UUID) (*domain.TestAttempt, error) {
	return scanAttempt(r.db.QueryRowContext(ctx, `
		SELECT id, user_id, test_id, score, max_score, current_index, status,
		       started_at, completed_at, time_spent_sec
		FROM test_attempts WHERE id = $1`, id))
}

func (r *attemptPostgres) GetActive(ctx context.Context, userID, testID uuid.UUID) (*domain.TestAttempt, error) {
	return scanAttempt(r.db.QueryRowContext(ctx, `
		SELECT id, user_id, test_id, score, max_score, current_index, status,
		       started_at, completed_at, time_spent_sec
		FROM test_attempts
		WHERE user_id = $1 AND test_id = $2 AND status = 'in_progress'
		ORDER BY started_at DESC LIMIT 1`, userID, testID))
}

func (r *attemptPostgres) Update(ctx context.Context, a *domain.TestAttempt) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE test_attempts SET score=$2, max_score=$3, current_index=$4, status=$5,
			completed_at=$6, time_spent_sec=$7
		WHERE id = $1`,
		a.ID, a.Score, a.MaxScore, a.CurrentIndex, a.Status, a.CompletedAt, a.TimeSpentSec,
	)
	return err
}

func (r *attemptPostgres) SaveAnswer(ctx context.Context, ans *domain.AttemptAnswer) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO attempt_answers(attempt_id, exercise_id, is_correct, user_scalar, user_x, user_y, user_z)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, answered_at`,
		ans.AttemptID, ans.ExerciseID, ans.IsCorrect,
		ans.UserScalar, ans.UserX, ans.UserY, ans.UserZ,
	).Scan(&ans.ID, &ans.AnsweredAt)
}

func (r *attemptPostgres) ListAnswers(ctx context.Context, attemptID uuid.UUID) ([]domain.AttemptAnswer, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, attempt_id, exercise_id, is_correct, user_scalar, user_x, user_y, user_z, answered_at
		FROM attempt_answers WHERE attempt_id = $1 ORDER BY answered_at`, attemptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.AttemptAnswer
	for rows.Next() {
		var a domain.AttemptAnswer
		if err := rows.Scan(
			&a.ID, &a.AttemptID, &a.ExerciseID, &a.IsCorrect,
			&a.UserScalar, &a.UserX, &a.UserY, &a.UserZ, &a.AnsweredAt,
		); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *attemptPostgres) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.TestResult, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ta.id, ta.test_id, t.name, ta.score, ta.max_score, ta.completed_at, ta.time_spent_sec
		FROM test_attempts ta
		JOIN tests t ON t.id = ta.test_id
		WHERE ta.user_id = $1 AND ta.status = 'completed'
		ORDER BY ta.completed_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanResultRows(rows)
}

func (r *attemptPostgres) ListForTeacher(ctx context.Context, testID, groupID, studentID *uuid.UUID) ([]domain.TestResult, error) {
	q := `
		SELECT ta.id, ta.test_id, t.name, ta.score, ta.max_score, ta.completed_at, ta.time_spent_sec
		FROM test_attempts ta
		JOIN tests t ON t.id = ta.test_id
		JOIN users u ON u.id = ta.user_id
		WHERE ta.status = 'completed'`
	var args []any
	var conds []string
	i := 1
	if testID != nil {
		conds = append(conds, fmt.Sprintf("ta.test_id = $%d", i))
		args = append(args, *testID)
		i++
	}
	if groupID != nil {
		conds = append(conds, fmt.Sprintf("u.group_id = $%d", i))
		args = append(args, *groupID)
		i++
	}
	if studentID != nil {
		conds = append(conds, fmt.Sprintf("ta.user_id = $%d", i))
		args = append(args, *studentID)
		i++
	}
	if len(conds) > 0 {
		q += " AND " + strings.Join(conds, " AND ")
	}
	q += " ORDER BY ta.completed_at DESC"

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanResultRows(rows)
}

func scanAttempt(row *sql.Row) (*domain.TestAttempt, error) {
	var a domain.TestAttempt
	var status string
	var completed sql.NullTime
	err := row.Scan(
		&a.ID, &a.UserID, &a.TestID, &a.Score, &a.MaxScore, &a.CurrentIndex, &status,
		&a.StartedAt, &completed, &a.TimeSpentSec,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.Status = domain.AttemptStatus(status)
	if completed.Valid {
		a.CompletedAt = &completed.Time
	}
	return &a, nil
}

func (r *attemptPostgres) StatsByUser(ctx context.Context, userID uuid.UUID) (*domain.StudentStats, error) {
	stats := &domain.StudentStats{}
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(DISTINCT ta.id),
			COALESCE(COUNT(aa.id), 0),
			COALESCE(COUNT(aa.id) FILTER (WHERE aa.is_correct), 0)
		FROM test_attempts ta
		LEFT JOIN attempt_answers aa ON aa.attempt_id = ta.id
		WHERE ta.user_id = $1 AND ta.status = 'completed'`,
		userID,
	).Scan(&stats.AttemptsCount, &stats.TotalAnswers, &stats.CorrectAnswers)
	if err != nil {
		return nil, err
	}
	stats.SolvedExercises = stats.CorrectAnswers
	if stats.TotalAnswers > 0 {
		stats.AverageScore = float64(stats.CorrectAnswers) / float64(stats.TotalAnswers) * 100
		stats.ErrorRate = float64(stats.TotalAnswers-stats.CorrectAnswers) / float64(stats.TotalAnswers) * 100
	}
	stats.Trend, err = r.trendByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func scanResultRows(rows *sql.Rows) ([]domain.TestResult, error) {
	var out []domain.TestResult
	for rows.Next() {
		var r domain.TestResult
		var completed sql.NullTime
		if err := rows.Scan(&r.AttemptID, &r.TestID, &r.TestName, &r.Score, &r.MaxScore, &completed, &r.TimeSpentSec); err != nil {
			return nil, err
		}
		if completed.Valid {
			r.CompletedAt = completed.Time
		}
		if r.MaxScore > 0 {
			r.ScorePercent = roundPercent(float64(r.Score) / float64(r.MaxScore) * 100)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (r *attemptPostgres) trendByUser(ctx context.Context, userID uuid.UUID) ([]domain.TrendPoint, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.name, ta.score, ta.max_score, ta.completed_at
		FROM test_attempts ta
		JOIN tests t ON t.id = ta.test_id
		WHERE ta.user_id = $1 AND ta.status = 'completed'
		ORDER BY ta.completed_at ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points []domain.TrendPoint
	for rows.Next() {
		var point domain.TrendPoint
		var score, maxScore int
		var completed sql.NullTime
		if err := rows.Scan(&point.TestName, &score, &maxScore, &completed); err != nil {
			return nil, err
		}
		point.Index = len(points) + 1
		if maxScore > 0 {
			point.ScorePercent = roundPercent(float64(score) / float64(maxScore) * 100)
		}
		if completed.Valid {
			point.CompletedAt = completed.Time
		}
		points = append(points, point)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	applyLinearTrend(points)
	return points, nil
}

func applyLinearTrend(points []domain.TrendPoint) {
	if len(points) == 0 {
		return
	}
	if len(points) == 1 {
		points[0].TrendPercent = points[0].ScorePercent
		return
	}

	var sumX, sumY, sumXY, sumXX float64
	for _, point := range points {
		x := float64(point.Index)
		y := point.ScorePercent
		sumX += x
		sumY += y
		sumXY += x * y
		sumXX += x * x
	}

	n := float64(len(points))
	denominator := n*sumXX - sumX*sumX
	if denominator == 0 {
		for i := range points {
			points[i].TrendPercent = points[i].ScorePercent
		}
		return
	}

	slope := (n*sumXY - sumX*sumY) / denominator
	intercept := (sumY - slope*sumX) / n
	for i := range points {
		value := intercept + slope*float64(points[i].Index)
		points[i].TrendPercent = clampPercent(roundPercent(value))
	}
}

func roundPercent(value float64) float64 {
	return math.Round(value*10) / 10
}

func clampPercent(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}
