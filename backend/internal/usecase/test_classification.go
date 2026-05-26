package usecase

import (
	"context"

	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"
	"vectors_curs/pkg/analytics"

	"github.com/google/uuid"
)

func classifyTests(ctx context.Context, tests repo.TestRepo, exercises repo.ExerciseRepo, items []domain.Test) ([]domain.Test, error) {
	for i := range items {
		if err := classifyTest(ctx, tests, exercises, &items[i]); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func classifyTest(ctx context.Context, tests repo.TestRepo, exercises repo.ExerciseRepo, test *domain.Test) error {
	list, err := testExercises(ctx, tests, exercises, test.ID)
	if err != nil {
		return err
	}
	test.Count = len(list)
	classification := analytics.ClassifyTest(list)
	test.Classification = &classification
	return nil
}

func classifyTestWithExercises(test *domain.Test, exercises []domain.VectorExercise) {
	test.Count = len(exercises)
	classification := analytics.ClassifyTest(exercises)
	test.Classification = &classification
}

func testExercises(ctx context.Context, tests repo.TestRepo, exercises repo.ExerciseRepo, testID uuid.UUID) ([]domain.VectorExercise, error) {
	ids, err := tests.ListExerciseIDs(ctx, testID)
	if err != nil {
		return nil, err
	}
	list := make([]domain.VectorExercise, 0, len(ids))
	for _, id := range ids {
		exercise, err := exercises.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		list = append(list, *exercise)
	}
	return list, nil
}
