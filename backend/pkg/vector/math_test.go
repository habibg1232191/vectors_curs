package vector

import (
	"math"
	"testing"

	"vectors_curs/internal/domain"
)

func TestScalarProduct(t *testing.T) {
	a := domain.Vec3{X: 1, Y: 2, Z: 3}
	b := domain.Vec3{X: 4, Y: 5, Z: 6}
	got, err := Compute(a, b, domain.OpScalarProduct)
	if err != nil {
		t.Fatal(err)
	}
	if got.Scalar == nil || *got.Scalar != 32 {
		t.Fatalf("expected 32, got %v", got.Scalar)
	}
}

func TestCrossProduct(t *testing.T) {
	a := domain.Vec3{X: 1, Y: 0, Z: 0}
	b := domain.Vec3{X: 0, Y: 1, Z: 0}
	got, err := Compute(a, b, domain.OpCrossProduct)
	if err != nil {
		t.Fatal(err)
	}
	if got.Z == nil || *got.Z != 1 {
		t.Fatalf("expected z=1, got %+v", got)
	}
}

func TestAddition(t *testing.T) {
	a := domain.Vec3{X: 1, Y: 2, Z: 3}
	b := domain.Vec3{X: 4, Y: 5, Z: 6}
	got, err := Compute(a, b, domain.OpAddition)
	if err != nil {
		t.Fatal(err)
	}
	if *got.X != 5 || *got.Y != 7 || *got.Z != 9 {
		t.Fatalf("unexpected %+v", got)
	}
}

func TestCheckAnswerScalar(t *testing.T) {
	s := 14.0
	ex := &domain.VectorExercise{
		Operation:    domain.OpScalarProduct,
		AnswerScalar: &s,
	}
	ok := CheckAnswer(ex, domain.AnswerSubmission{Scalar: &s})
	if !ok {
		t.Fatal("expected correct scalar answer")
	}
}

func TestRandomVectorsForOperationProduceIntegerAnswers(t *testing.T) {
	operations := []domain.Operation{
		domain.OpAddition,
		domain.OpSubtraction,
		domain.OpScalarProduct,
		domain.OpCrossProduct,
		domain.OpAngle,
	}
	difficulties := []domain.Difficulty{
		domain.DifficultyEasy,
		domain.DifficultyMedium,
		domain.DifficultyHard,
	}

	for _, diff := range difficulties {
		for _, op := range operations {
			a, b := RandomVectorsForOperation(diff, op)
			got, err := Compute(a, b, op)
			if err != nil {
				t.Fatalf("%s/%s: %v", diff, op, err)
			}
			if got.Scalar != nil && !isWhole(*got.Scalar) {
				t.Fatalf("%s/%s: expected integer scalar, got %v for a=%+v b=%+v", diff, op, *got.Scalar, a, b)
			}
			for _, value := range []*float64{got.X, got.Y, got.Z} {
				if value != nil && !isWhole(*value) {
					t.Fatalf("%s/%s: expected integer vector answer, got %+v for a=%+v b=%+v", diff, op, got, a, b)
				}
			}
		}
	}
}

func isWhole(v float64) bool {
	return math.Abs(v-math.Round(v)) < Epsilon
}
