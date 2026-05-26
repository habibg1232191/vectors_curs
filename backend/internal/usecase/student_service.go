package usecase

import (
	"context"
	"time"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"
	"vectors_curs/pkg/vector"

	"github.com/google/uuid"
)

type StudentService interface {
	GetAvailableTests(ctx context.Context, studentID uuid.UUID) ([]domain.Test, error)
	StartTest(ctx context.Context, studentID, testID uuid.UUID) (*domain.TestAttempt, *domain.VectorExercise, error)
	GetCurrentQuestion(ctx context.Context, studentID, attemptID uuid.UUID) (*domain.TestAttempt, *domain.VectorExercise, error)
	SubmitAnswer(ctx context.Context, studentID, attemptID uuid.UUID, sub domain.AnswerSubmission) (domain.CheckResult, error)
	FinishTest(ctx context.Context, studentID, attemptID uuid.UUID) (*domain.TestAttempt, error)
	ListResults(ctx context.Context, studentID uuid.UUID) ([]domain.TestResult, error)
	GetStats(ctx context.Context, studentID uuid.UUID) (*domain.StudentStats, error)

	ListTheory(ctx context.Context, q string) ([]domain.TheoryMaterial, error)
	GetTheory(ctx context.Context, id uuid.UUID) (*domain.TheoryMaterial, error)
	ToggleBookmark(ctx context.Context, studentID, theoryID uuid.UUID) (bool, error)
	ListBookmarks(ctx context.Context, studentID uuid.UUID) ([]domain.TheoryMaterial, error)
}

type studentService struct {
	users     repo.UserRepo
	tests     repo.TestRepo
	exercises repo.ExerciseRepo
	attempts  repo.AttemptRepo
	theory    repo.TheoryRepo
	roles     repo.RoleRepo
	logs      repo.LogRepo
}

func NewStudentService(
	users repo.UserRepo,
	tests repo.TestRepo,
	exercises repo.ExerciseRepo,
	attempts repo.AttemptRepo,
	theory repo.TheoryRepo,
	roles repo.RoleRepo,
	logs repo.LogRepo,
) StudentService {
	return &studentService{
		users: users, tests: tests, exercises: exercises,
		attempts: attempts, theory: theory, roles: roles, logs: logs,
	}
}

func (s *studentService) ensureStudent(ctx context.Context, userID uuid.UUID) error {
	roles, err := s.roles.GetRoleByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if !domain.UserIsStudent(roles) {
		return domain.ErrForbidden
	}
	return nil
}

func (s *studentService) GetAvailableTests(ctx context.Context, studentID uuid.UUID) ([]domain.Test, error) {
	u, err := s.users.GetUserByID(ctx, studentID)
	if err != nil {
		return nil, err
	}
	if u.GroupID == nil {
		return []domain.Test{}, nil
	}
	tests, err := s.tests.ListAvailableForStudent(ctx, *u.GroupID)
	if err != nil {
		return nil, err
	}
	completed, err := s.completedTestIDs(ctx, studentID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Test, 0, len(tests))
	for _, test := range tests {
		if !completed[test.ID] {
			out = append(out, test)
		}
	}
	return classifyTests(ctx, s.tests, s.exercises, out)
}

func (s *studentService) StartTest(ctx context.Context, studentID, testID uuid.UUID) (*domain.TestAttempt, *domain.VectorExercise, error) {
	if err := s.ensureStudent(ctx, studentID); err != nil {
		return nil, nil, err
	}
	completed, err := s.completedTestIDs(ctx, studentID)
	if err != nil {
		return nil, nil, err
	}
	if completed[testID] {
		return nil, nil, domain.ErrTestAlreadyFinished
	}
	if active, err := s.attempts.GetActive(ctx, studentID, testID); err == nil && active != nil {
		ex, err := s.tests.GetExerciseAt(ctx, testID, active.CurrentIndex)
		return active, ex, err
	}
	total, err := s.tests.CountExercises(ctx, testID)
	if err != nil {
		return nil, nil, err
	}
	if total == 0 {
		return nil, nil, domain.ErrInvalidInput
	}
	attempt := &domain.TestAttempt{
		UserID:       studentID,
		TestID:       testID,
		Score:        0,
		MaxScore:     total,
		CurrentIndex: 0,
		Status:       domain.AttemptInProgress,
	}
	if err := s.attempts.Create(ctx, attempt); err != nil {
		return nil, nil, err
	}
	ex, err := s.tests.GetExerciseAt(ctx, testID, 0)
	_ = s.logs.Write(ctx, &studentID, "test_start", testID.String())
	return attempt, ex, err
}

func (s *studentService) GetCurrentQuestion(ctx context.Context, studentID, attemptID uuid.UUID) (*domain.TestAttempt, *domain.VectorExercise, error) {
	attempt, err := s.attempts.GetByID(ctx, attemptID)
	if err != nil {
		return nil, nil, err
	}
	if attempt.UserID != studentID {
		return nil, nil, domain.ErrForbidden
	}
	if attempt.Status == domain.AttemptCompleted {
		return attempt, nil, nil
	}
	ex, err := s.tests.GetExerciseAt(ctx, attempt.TestID, attempt.CurrentIndex)
	return attempt, ex, err
}

func (s *studentService) SubmitAnswer(ctx context.Context, studentID, attemptID uuid.UUID, sub domain.AnswerSubmission) (domain.CheckResult, error) {
	start := time.Now()
	attempt, err := s.attempts.GetByID(ctx, attemptID)
	if err != nil {
		return domain.CheckResult{}, err
	}
	if attempt.UserID != studentID {
		return domain.CheckResult{}, domain.ErrForbidden
	}
	if attempt.Status == domain.AttemptCompleted {
		return domain.CheckResult{}, domain.ErrTestAlreadyFinished
	}

	ex, err := s.tests.GetExerciseAt(ctx, attempt.TestID, attempt.CurrentIndex)
	if err != nil {
		return domain.CheckResult{}, err
	}
	correct := vector.CheckAnswer(ex, sub)
	ans := &domain.AttemptAnswer{
		AttemptID:  attemptID,
		ExerciseID: ex.ID,
		IsCorrect:  correct,
		UserScalar: sub.Scalar,
		UserX:      sub.X,
		UserY:      sub.Y,
		UserZ:      sub.Z,
	}
	if err := s.attempts.SaveAnswer(ctx, ans); err != nil {
		return domain.CheckResult{}, err
	}
	if correct {
		attempt.Score++
	}
	attempt.CurrentIndex++
	total, _ := s.tests.CountExercises(ctx, attempt.TestID)
	if attempt.CurrentIndex >= total {
		now := time.Now()
		attempt.Status = domain.AttemptCompleted
		attempt.CompletedAt = &now
		attempt.TimeSpentSec = int(now.Sub(attempt.StartedAt).Seconds())
	}
	if err := s.attempts.Update(ctx, attempt); err != nil {
		return domain.CheckResult{}, err
	}

	result := domain.CheckResult{
		Correct:       correct,
		CorrectAnswer: vector.FormatCorrectAnswer(ex),
		UserAnswer:    formatUserAnswer(sub),
		OperationType: string(ex.Operation),
		Difficulty:    string(ex.Difficulty),
		TimeMs:        time.Since(start).Milliseconds(),
	}
	return result, nil
}

func (s *studentService) FinishTest(ctx context.Context, studentID, attemptID uuid.UUID) (*domain.TestAttempt, error) {
	attempt, err := s.attempts.GetByID(ctx, attemptID)
	if err != nil {
		return nil, err
	}
	if attempt.UserID != studentID {
		return nil, domain.ErrForbidden
	}
	now := time.Now()
	attempt.Status = domain.AttemptCompleted
	attempt.CompletedAt = &now
	attempt.TimeSpentSec = int(now.Sub(attempt.StartedAt).Seconds())
	if err := s.attempts.Update(ctx, attempt); err != nil {
		return nil, err
	}
	return attempt, nil
}

func (s *studentService) ListResults(ctx context.Context, studentID uuid.UUID) ([]domain.TestResult, error) {
	return s.attempts.ListByUser(ctx, studentID)
}

func (s *studentService) GetStats(ctx context.Context, studentID uuid.UUID) (*domain.StudentStats, error) {
	return s.attempts.StatsByUser(ctx, studentID)
}

func (s *studentService) ListTheory(ctx context.Context, q string) ([]domain.TheoryMaterial, error) {
	return s.theory.List(ctx, q)
}

func (s *studentService) GetTheory(ctx context.Context, id uuid.UUID) (*domain.TheoryMaterial, error) {
	return s.theory.GetByID(ctx, id)
}

func (s *studentService) ToggleBookmark(ctx context.Context, studentID, theoryID uuid.UUID) (bool, error) {
	return s.theory.ToggleBookmark(ctx, studentID, theoryID)
}

func (s *studentService) ListBookmarks(ctx context.Context, studentID uuid.UUID) ([]domain.TheoryMaterial, error) {
	return s.theory.ListBookmarks(ctx, studentID)
}

func (s *studentService) completedTestIDs(ctx context.Context, studentID uuid.UUID) (map[uuid.UUID]bool, error) {
	results, err := s.attempts.ListByUser(ctx, studentID)
	if err != nil {
		return nil, err
	}
	completed := make(map[uuid.UUID]bool, len(results))
	for _, result := range results {
		completed[result.TestID] = true
	}
	return completed, nil
}
