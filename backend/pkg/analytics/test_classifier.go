package analytics

import (
	"math"
	"sort"

	"vectors_curs/internal/domain"
)

const defaultK = 3

type testFeatures struct {
	timeMinutes       float64
	averageDifficulty float64
	exerciseCount     float64
}

type trainingSample struct {
	features   testFeatures
	difficulty domain.Difficulty
}

type neighbor struct {
	difficulty domain.Difficulty
	distance   float64
}

var trainingSamples = []trainingSample{
	{testFeatures{timeMinutes: 2.5, averageDifficulty: 1.0, exerciseCount: 3}, domain.DifficultyEasy},
	{testFeatures{timeMinutes: 4.0, averageDifficulty: 1.2, exerciseCount: 5}, domain.DifficultyEasy},
	{testFeatures{timeMinutes: 5.0, averageDifficulty: 1.3, exerciseCount: 6}, domain.DifficultyEasy},
	{testFeatures{timeMinutes: 6.5, averageDifficulty: 1.4, exerciseCount: 8}, domain.DifficultyEasy},

	{testFeatures{timeMinutes: 7.0, averageDifficulty: 1.7, exerciseCount: 5}, domain.DifficultyMedium},
	{testFeatures{timeMinutes: 9.0, averageDifficulty: 2.0, exerciseCount: 6}, domain.DifficultyMedium},
	{testFeatures{timeMinutes: 11.0, averageDifficulty: 2.1, exerciseCount: 8}, domain.DifficultyMedium},
	{testFeatures{timeMinutes: 12.5, averageDifficulty: 2.2, exerciseCount: 10}, domain.DifficultyMedium},

	{testFeatures{timeMinutes: 14.0, averageDifficulty: 2.5, exerciseCount: 7}, domain.DifficultyHard},
	{testFeatures{timeMinutes: 17.0, averageDifficulty: 2.7, exerciseCount: 9}, domain.DifficultyHard},
	{testFeatures{timeMinutes: 20.0, averageDifficulty: 2.9, exerciseCount: 10}, domain.DifficultyHard},
	{testFeatures{timeMinutes: 24.0, averageDifficulty: 3.0, exerciseCount: 12}, domain.DifficultyHard},
}

func ClassifyTest(exercises []domain.VectorExercise) domain.TestClassification {
	if len(exercises) == 0 {
		return domain.TestClassification{Difficulty: domain.DifficultyEasy}
	}

	features := featuresFromExercises(exercises)
	neighbors := nearestNeighbors(features, defaultK)
	weights := map[domain.Difficulty]float64{}
	totalWeight := 0.0
	for _, item := range neighbors {
		weight := 1 / (item.distance + 0.0001)
		weights[item.difficulty] += weight
		totalWeight += weight
	}

	difficulty := domain.DifficultyEasy
	bestWeight := -1.0
	for _, candidate := range []domain.Difficulty{domain.DifficultyEasy, domain.DifficultyMedium, domain.DifficultyHard} {
		if weights[candidate] > bestWeight {
			difficulty = candidate
			bestWeight = weights[candidate]
		}
	}

	publicNeighbors := make([]domain.ClassificationNeighbor, 0, len(neighbors))
	for _, item := range neighbors {
		publicNeighbors = append(publicNeighbors, domain.ClassificationNeighbor{
			Difficulty: item.difficulty,
			Distance:   round(item.distance, 4),
		})
	}

	confidence := 0.0
	if totalWeight > 0 {
		confidence = bestWeight / totalWeight
	}

	return domain.TestClassification{
		Difficulty:        difficulty,
		Confidence:        round(confidence, 4),
		EstimatedTimeSec:  int(math.Round(features.timeMinutes * 60)),
		AverageDifficulty: round(features.averageDifficulty, 2),
		ExerciseCount:     int(features.exerciseCount),
		Neighbors:         publicNeighbors,
	}
}

func featuresFromExercises(exercises []domain.VectorExercise) testFeatures {
	if len(exercises) == 0 {
		return testFeatures{}
	}

	totalDifficulty := 0.0
	totalSeconds := 0
	for _, exercise := range exercises {
		totalDifficulty += difficultyScore(exercise.Difficulty)
		totalSeconds += estimatedExerciseSeconds(exercise)
	}

	return testFeatures{
		timeMinutes:       float64(totalSeconds) / 60,
		averageDifficulty: totalDifficulty / float64(len(exercises)),
		exerciseCount:     float64(len(exercises)),
	}
}

func nearestNeighbors(features testFeatures, k int) []neighbor {
	items := make([]neighbor, 0, len(trainingSamples))
	for _, sample := range trainingSamples {
		items = append(items, neighbor{
			difficulty: sample.difficulty,
			distance:   normalizedDistance(features, sample.features),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].distance < items[j].distance
	})
	if k > len(items) {
		k = len(items)
	}
	return items[:k]
}

func normalizedDistance(a, b testFeatures) float64 {
	dt := (a.timeMinutes - b.timeMinutes) / 24
	dd := (a.averageDifficulty - b.averageDifficulty) / 3
	dc := (a.exerciseCount - b.exerciseCount) / 12
	return math.Sqrt(dt*dt + dd*dd + dc*dc)
}

func estimatedExerciseSeconds(exercise domain.VectorExercise) int {
	seconds := map[domain.Difficulty]int{
		domain.DifficultyEasy:   45,
		domain.DifficultyMedium: 75,
		domain.DifficultyHard:   115,
	}[exercise.Difficulty]
	if seconds == 0 {
		seconds = 75
	}

	switch exercise.Operation {
	case domain.OpAngle:
		seconds += 25
	case domain.OpCrossProduct, domain.OpMixedProduct, domain.OpCoplanarity:
		seconds += 20
	}
	return seconds
}

func difficultyScore(difficulty domain.Difficulty) float64 {
	switch difficulty {
	case domain.DifficultyEasy:
		return 1
	case domain.DifficultyHard:
		return 3
	default:
		return 2
	}
}

func round(value float64, precision int) float64 {
	scale := math.Pow10(precision)
	return math.Round(value*scale) / scale
}
