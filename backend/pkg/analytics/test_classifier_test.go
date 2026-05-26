package analytics

import (
	"testing"

	"vectors_curs/internal/domain"
)

func TestClassifyTestByNearestNeighbors(t *testing.T) {
	tests := []struct {
		name      string
		exercises []domain.VectorExercise
		want      domain.Difficulty
	}{
		{
			name: "easy short test",
			exercises: []domain.VectorExercise{
				{Operation: domain.OpAddition, Difficulty: domain.DifficultyEasy},
				{Operation: domain.OpSubtraction, Difficulty: domain.DifficultyEasy},
				{Operation: domain.OpAddition, Difficulty: domain.DifficultyEasy},
			},
			want: domain.DifficultyEasy,
		},
		{
			name: "medium mixed test",
			exercises: []domain.VectorExercise{
				{Operation: domain.OpScalarProduct, Difficulty: domain.DifficultyMedium},
				{Operation: domain.OpAngle, Difficulty: domain.DifficultyMedium},
				{Operation: domain.OpAddition, Difficulty: domain.DifficultyEasy},
				{Operation: domain.OpScalarProduct, Difficulty: domain.DifficultyMedium},
				{Operation: domain.OpSubtraction, Difficulty: domain.DifficultyMedium},
				{Operation: domain.OpAngle, Difficulty: domain.DifficultyMedium},
			},
			want: domain.DifficultyMedium,
		},
		{
			name: "hard long test",
			exercises: []domain.VectorExercise{
				{Operation: domain.OpCrossProduct, Difficulty: domain.DifficultyHard},
				{Operation: domain.OpMixedProduct, Difficulty: domain.DifficultyHard},
				{Operation: domain.OpCoplanarity, Difficulty: domain.DifficultyHard},
				{Operation: domain.OpAngle, Difficulty: domain.DifficultyHard},
				{Operation: domain.OpCrossProduct, Difficulty: domain.DifficultyHard},
				{Operation: domain.OpMixedProduct, Difficulty: domain.DifficultyHard},
				{Operation: domain.OpCoplanarity, Difficulty: domain.DifficultyHard},
				{Operation: domain.OpCrossProduct, Difficulty: domain.DifficultyHard},
				{Operation: domain.OpMixedProduct, Difficulty: domain.DifficultyHard},
			},
			want: domain.DifficultyHard,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyTest(tc.exercises)
			if got.Difficulty != tc.want {
				t.Fatalf("ClassifyTest() difficulty = %s, want %s", got.Difficulty, tc.want)
			}
			if got.Confidence <= 0 || got.Confidence > 1 {
				t.Fatalf("confidence should be in (0,1], got %v", got.Confidence)
			}
			if got.EstimatedTimeSec <= 0 {
				t.Fatalf("estimated time should be positive, got %d", got.EstimatedTimeSec)
			}
			if len(got.Neighbors) != defaultK {
				t.Fatalf("neighbors len = %d, want %d", len(got.Neighbors), defaultK)
			}
		})
	}
}
