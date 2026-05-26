package domain

import (
	"time"

	"github.com/google/uuid"
)

type Operation string

const (
	OpAddition      Operation = "addition"
	OpSubtraction   Operation = "subtraction"
	OpScalarProduct Operation = "scalar_product"
	OpCrossProduct  Operation = "cross_product"
	OpAngle         Operation = "angle"
	OpMixedProduct  Operation = "mixed_product"
	OpCoplanarity   Operation = "coplanarity"
)

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

type Vec3 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type VectorExercise struct {
	ID           uuid.UUID
	AX, AY, AZ   float64
	BX, BY, BZ   float64
	Operation    Operation
	AnswerScalar *float64
	AnswerX      *float64
	AnswerY      *float64
	AnswerZ      *float64
	Difficulty   Difficulty
	CreatedBy    uuid.UUID
	CreatedAt    time.Time
}

func (e *VectorExercise) VectorA() Vec3 {
	return Vec3{X: e.AX, Y: e.AY, Z: e.AZ}
}

func (e *VectorExercise) VectorB() Vec3 {
	return Vec3{X: e.BX, Y: e.BY, Z: e.BZ}
}

type AnswerSubmission struct {
	Scalar *float64
	X      *float64
	Y      *float64
	Z      *float64
}

type CheckResult struct {
	Correct        bool        `json:"correct"`
	CorrectAnswer  interface{} `json:"correct_answer"`
	UserAnswer     interface{} `json:"user_answer"`
	OperationType  string      `json:"operation_type"`
	Difficulty     string      `json:"difficulty"`
	TimeMs         int64       `json:"time_ms"`
}
