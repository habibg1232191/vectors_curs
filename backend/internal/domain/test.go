package domain

import (
	"time"

	"github.com/google/uuid"
)

type Test struct {
	ID             uuid.UUID
	GroupID        uuid.UUID
	DisciplineID   *uuid.UUID
	Name           string
	Description    string
	Count          int
	CreatedBy      *uuid.UUID
	StartDate      *time.Time
	EndDate        *time.Time
	CreatedAt      time.Time
	Classification *TestClassification
}

type TestExercise struct {
	ID         uuid.UUID
	TestID     uuid.UUID
	ExerciseID uuid.UUID
	Points     int
	SortOrder  int
}

type TestResult struct {
	AttemptID    uuid.UUID
	TestID       uuid.UUID
	TestName     string
	Score        int
	MaxScore     int
	ScorePercent float64
	CompletedAt  time.Time
	TimeSpentSec int
}

type TestClassification struct {
	Difficulty        Difficulty
	Confidence        float64
	EstimatedTimeSec  int
	AverageDifficulty float64
	ExerciseCount     int
	Neighbors         []ClassificationNeighbor
}

type ClassificationNeighbor struct {
	Difficulty Difficulty
	Distance   float64
}

type TrendPoint struct {
	Index        int
	TestName     string
	ScorePercent float64
	TrendPercent float64
	CompletedAt  time.Time
}

type StudentStats struct {
	SolvedExercises int          `json:"solved_exercises"`
	AverageScore    float64      `json:"average_score"`
	AttemptsCount   int          `json:"attempts_count"`
	ErrorRate       float64      `json:"error_rate_percent"`
	CorrectAnswers  int          `json:"correct_answers"`
	TotalAnswers    int          `json:"total_answers"`
	Trend           []TrendPoint `json:"trend"`
}

func (t *Test) IsAvailable(now time.Time) bool {
	if t.StartDate != nil && now.Before(*t.StartDate) {
		return false
	}
	if t.EndDate != nil && now.After(*t.EndDate) {
		return false
	}
	return true
}
