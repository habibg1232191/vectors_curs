package usecase

import (
	"context"
	"time"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"
	"vectors_curs/pkg/vector"

	"github.com/google/uuid"
)

type TeacherService interface {
	CreateExercise(ctx context.Context, teacherID uuid.UUID, ex *domain.VectorExercise) (*domain.VectorExercise, error)
	UpdateExercise(ctx context.Context, teacherID uuid.UUID, ex *domain.VectorExercise) error
	DeleteExercise(ctx context.Context, teacherID, exerciseID uuid.UUID) error
	ListExercises(ctx context.Context, teacherID uuid.UUID) ([]domain.VectorExercise, error)
	RandomExercise(ctx context.Context, teacherID uuid.UUID, diff domain.Difficulty, op domain.Operation) (*domain.VectorExercise, error)
	CheckExercisePreview(ctx context.Context, ex *domain.VectorExercise, sub domain.AnswerSubmission) domain.CheckResult

	CreateTest(ctx context.Context, teacherID uuid.UUID, t *domain.Test, exerciseIDs []uuid.UUID) (*domain.Test, error)
	UpdateTest(ctx context.Context, t *domain.Test, exerciseIDs []uuid.UUID) error
	DeleteTest(ctx context.Context, testID uuid.UUID) error
	GetTest(ctx context.Context, testID uuid.UUID) (*domain.Test, []domain.VectorExercise, error)
	ListTests(ctx context.Context, teacherID uuid.UUID) ([]domain.Test, error)

	CreateTheory(ctx context.Context, teacherID uuid.UUID, m *domain.TheoryMaterial) (*domain.TheoryMaterial, error)
	UpdateTheory(ctx context.Context, m *domain.TheoryMaterial) error
	DeleteTheory(ctx context.Context, id uuid.UUID) error
	ListTheory(ctx context.Context, q string) ([]domain.TheoryMaterial, error)

	ListResults(ctx context.Context, testID, groupID, studentID *uuid.UUID) ([]domain.TestResult, error)

	ListGroups(ctx context.Context) ([]domain.Group, error)
	ListDisciplines(ctx context.Context) ([]domain.Discipline, error)
	ListStudents(ctx context.Context, groupID *uuid.UUID) ([]domain.User, error)
}

type teacherService struct {
	exercises   repo.ExerciseRepo
	tests       repo.TestRepo
	theory      repo.TheoryRepo
	attempts    repo.AttemptRepo
	roles       repo.RoleRepo
	logs        repo.LogRepo
	groups      repo.GroupRepo
	disciplines repo.DisciplineRepo
	users       repo.UserRepo
}

func NewTeacherService(
	exercises repo.ExerciseRepo,
	tests repo.TestRepo,
	theory repo.TheoryRepo,
	attempts repo.AttemptRepo,
	roles repo.RoleRepo,
	logs repo.LogRepo,
	groups repo.GroupRepo,
	disciplines repo.DisciplineRepo,
	users repo.UserRepo,
) TeacherService {
	return &teacherService{
		exercises: exercises, tests: tests, theory: theory,
		attempts: attempts, roles: roles, logs: logs,
		groups: groups, disciplines: disciplines, users: users,
	}
}

func (s *teacherService) ensureTeacher(ctx context.Context, userID uuid.UUID) error {
	roles, err := s.roles.GetRoleByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if !domain.UserIsTeacher(roles) && !domain.UserIsAdmin(roles) {
		return domain.ErrForbidden
	}
	return nil
}

func (s *teacherService) CreateExercise(ctx context.Context, teacherID uuid.UUID, ex *domain.VectorExercise) (*domain.VectorExercise, error) {
	if err := s.ensureTeacher(ctx, teacherID); err != nil {
		return nil, err
	}
	computed, err := vector.Compute(ex.VectorA(), ex.VectorB(), ex.Operation)
	if err != nil {
		return nil, err
	}
	vector.ApplyComputed(ex, computed)
	if ex.Difficulty == "" {
		ex.Difficulty = vector.ClassifyDifficulty(ex.Operation, ex.VectorA(), ex.VectorB())
	}
	ex.CreatedBy = teacherID
	if err := s.exercises.Create(ctx, ex); err != nil {
		return nil, err
	}
	_ = s.logs.Write(ctx, &teacherID, "exercise_create", ex.ID.String())
	return ex, nil
}

func (s *teacherService) UpdateExercise(ctx context.Context, teacherID uuid.UUID, ex *domain.VectorExercise) error {
	if err := s.ensureTeacher(ctx, teacherID); err != nil {
		return err
	}
	computed, err := vector.Compute(ex.VectorA(), ex.VectorB(), ex.Operation)
	if err != nil {
		return err
	}
	vector.ApplyComputed(ex, computed)
	ex.CreatedBy = teacherID
	return s.exercises.Update(ctx, ex)
}

func (s *teacherService) DeleteExercise(ctx context.Context, teacherID, exerciseID uuid.UUID) error {
	if err := s.ensureTeacher(ctx, teacherID); err != nil {
		return err
	}
	return s.exercises.Delete(ctx, exerciseID, teacherID)
}

func (s *teacherService) ListExercises(ctx context.Context, teacherID uuid.UUID) ([]domain.VectorExercise, error) {
	if err := s.ensureTeacher(ctx, teacherID); err != nil {
		return nil, err
	}
	return s.exercises.ListByTeacher(ctx, teacherID)
}

func (s *teacherService) RandomExercise(ctx context.Context, teacherID uuid.UUID, diff domain.Difficulty, op domain.Operation) (*domain.VectorExercise, error) {
	if err := s.ensureTeacher(ctx, teacherID); err != nil {
		return nil, err
	}
	if diff == "" {
		diff = domain.DifficultyMedium
	}
	if op == "" {
		op = vector.RandomOperation(diff)
	}
	a, b := vector.RandomVectorsForOperation(diff, op)
	ex := &domain.VectorExercise{
		AX: a.X, AY: a.Y, AZ: a.Z,
		BX: b.X, BY: b.Y, BZ: b.Z,
		Operation:  op,
		Difficulty: diff,
	}
	computed, err := vector.Compute(ex.VectorA(), ex.VectorB(), ex.Operation)
	if err != nil {
		return nil, err
	}
	vector.ApplyComputed(ex, computed)
	return ex, nil
}

func (s *teacherService) CheckExercisePreview(ctx context.Context, ex *domain.VectorExercise, sub domain.AnswerSubmission) domain.CheckResult {
	start := time.Now()
	computed, err := vector.Compute(ex.VectorA(), ex.VectorB(), ex.Operation)
	if err != nil {
		return domain.CheckResult{Correct: false, OperationType: string(ex.Operation)}
	}
	vector.ApplyComputed(ex, computed)
	correct := vector.CheckAnswer(ex, sub)
	return domain.CheckResult{
		Correct:       correct,
		CorrectAnswer: vector.FormatCorrectAnswer(ex),
		UserAnswer:    formatUserAnswer(sub),
		OperationType: string(ex.Operation),
		Difficulty:    string(ex.Difficulty),
		TimeMs:        time.Since(start).Milliseconds(),
	}
}

func (s *teacherService) CreateTest(ctx context.Context, teacherID uuid.UUID, t *domain.Test, exerciseIDs []uuid.UUID) (*domain.Test, error) {
	if err := s.ensureTeacher(ctx, teacherID); err != nil {
		return nil, err
	}
	t.CreatedBy = &teacherID
	t.Count = len(exerciseIDs)
	if err := s.tests.Create(ctx, t); err != nil {
		return nil, err
	}
	if len(exerciseIDs) > 0 {
		if err := s.tests.AddExercises(ctx, t.ID, exerciseIDs); err != nil {
			return nil, err
		}
	}
	if err := classifyTest(ctx, s.tests, s.exercises, t); err != nil {
		return nil, err
	}
	_ = s.logs.Write(ctx, &teacherID, "test_create", t.ID.String())
	return t, nil
}

func (s *teacherService) UpdateTest(ctx context.Context, t *domain.Test, exerciseIDs []uuid.UUID) error {
	if err := s.tests.Update(ctx, t); err != nil {
		return err
	}
	if exerciseIDs != nil {
		t.Count = len(exerciseIDs)
		return s.tests.AddExercises(ctx, t.ID, exerciseIDs)
	}
	return nil
}

func (s *teacherService) DeleteTest(ctx context.Context, testID uuid.UUID) error {
	return s.tests.Delete(ctx, testID)
}

func (s *teacherService) GetTest(ctx context.Context, testID uuid.UUID) (*domain.Test, []domain.VectorExercise, error) {
	t, err := s.tests.GetByID(ctx, testID)
	if err != nil {
		return nil, nil, err
	}
	ids, err := s.tests.ListExerciseIDs(ctx, testID)
	if err != nil {
		return nil, nil, err
	}
	var exercises []domain.VectorExercise
	for _, id := range ids {
		ex, err := s.exercises.GetByID(ctx, id)
		if err != nil {
			return nil, nil, err
		}
		exercises = append(exercises, *ex)
	}
	classifyTestWithExercises(t, exercises)
	return t, exercises, nil
}

func (s *teacherService) ListTests(ctx context.Context, teacherID uuid.UUID) ([]domain.Test, error) {
	if err := s.ensureTeacher(ctx, teacherID); err != nil {
		return nil, err
	}
	tests, err := s.tests.ListByTeacher(ctx, teacherID)
	if err != nil {
		return nil, err
	}
	return classifyTests(ctx, s.tests, s.exercises, tests)
}

func (s *teacherService) CreateTheory(ctx context.Context, teacherID uuid.UUID, m *domain.TheoryMaterial) (*domain.TheoryMaterial, error) {
	if err := s.ensureTeacher(ctx, teacherID); err != nil {
		return nil, err
	}
	m.CreatedBy = teacherID
	if err := s.theory.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *teacherService) UpdateTheory(ctx context.Context, m *domain.TheoryMaterial) error {
	return s.theory.Update(ctx, m)
}

func (s *teacherService) DeleteTheory(ctx context.Context, id uuid.UUID) error {
	return s.theory.Delete(ctx, id)
}

func (s *teacherService) ListTheory(ctx context.Context, q string) ([]domain.TheoryMaterial, error) {
	return s.theory.List(ctx, q)
}

func (s *teacherService) ListResults(ctx context.Context, testID, groupID, studentID *uuid.UUID) ([]domain.TestResult, error) {
	return s.attempts.ListForTeacher(ctx, testID, groupID, studentID)
}

func (s *teacherService) ListGroups(ctx context.Context) ([]domain.Group, error) {
	return s.groups.List(ctx)
}

func (s *teacherService) ListDisciplines(ctx context.Context) ([]domain.Discipline, error) {
	return s.disciplines.List(ctx)
}

func (s *teacherService) ListStudents(ctx context.Context, groupID *uuid.UUID) ([]domain.User, error) {
	users, err := s.users.ListUsers(ctx, "student")
	if err != nil {
		return nil, err
	}
	if groupID == nil {
		for i := range users {
			users[i].Password = ""
		}
		return users, nil
	}
	var out []domain.User
	for _, u := range users {
		if u.GroupID != nil && *u.GroupID == *groupID {
			u.Password = ""
			out = append(out, u)
		}
	}
	return out, nil
}

func formatUserAnswer(sub domain.AnswerSubmission) interface{} {
	if sub.Scalar != nil {
		return *sub.Scalar
	}
	return domain.Vec3{X: derefF(sub.X), Y: derefF(sub.Y), Z: derefF(sub.Z)}
}

func derefF(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}
