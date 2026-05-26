package vector

import (
	"math"
	"math/rand"

	"vectors_curs/internal/domain"
)

const Epsilon = 1e-4

type ComputedAnswer struct {
	Scalar *float64
	X      *float64
	Y      *float64
	Z      *float64
}

func Compute(a, b domain.Vec3, op domain.Operation) (ComputedAnswer, error) {
	switch op {
	case domain.OpAddition:
		v := add(a, b)
		return vectorResult(v), nil
	case domain.OpSubtraction:
		v := sub(a, b)
		return vectorResult(v), nil
	case domain.OpScalarProduct:
		s := dot(a, b)
		return scalarResult(s), nil
	case domain.OpCrossProduct:
		v := cross(a, b)
		return vectorResult(v), nil
	case domain.OpAngle:
		s := angleDeg(a, b)
		return scalarResult(s), nil
	case domain.OpMixedProduct:
		// смешанное произведение: (a × b) · c, где c = b для упражнения с двумя векторами — используем a·(b×a)
		s := dot(a, cross(b, a))
		return scalarResult(s), nil
	case domain.OpCoplanarity:
		s := math.Abs(dot(a, cross(a, b)))
		return scalarResult(s), nil
	default:
		return ComputedAnswer{}, domain.ErrInvalidInput
	}
}

func ClassifyDifficulty(op domain.Operation, a, b domain.Vec3) domain.Difficulty {
	switch op {
	case domain.OpAddition, domain.OpSubtraction:
		if isIntegerVec(a) && isIntegerVec(b) {
			return domain.DifficultyEasy
		}
		return domain.DifficultyMedium
	case domain.OpScalarProduct, domain.OpAngle:
		return domain.DifficultyMedium
	default:
		return domain.DifficultyHard
	}
}

func RandomVectors(diff domain.Difficulty) (domain.Vec3, domain.Vec3) {
	switch diff {
	case domain.DifficultyEasy:
		return randNonZeroIntVec(-5, 5), randNonZeroIntVec(-5, 5)
	case domain.DifficultyMedium:
		return randNonZeroIntVec(-10, 10), randNonZeroIntVec(-10, 10)
	default:
		return randNonZeroIntVec(-15, 15), randNonZeroIntVec(-15, 15)
	}
}

func RandomVectorsForOperation(diff domain.Difficulty, op domain.Operation) (domain.Vec3, domain.Vec3) {
	if op == domain.OpAngle {
		return randAngleVecs(diff)
	}
	return RandomVectors(diff)
}

func RandomOperation(diff domain.Difficulty) domain.Operation {
	switch diff {
	case domain.DifficultyEasy:
		ops := []domain.Operation{domain.OpAddition, domain.OpSubtraction}
		return ops[rand.Intn(len(ops))]
	case domain.DifficultyMedium:
		ops := []domain.Operation{domain.OpScalarProduct, domain.OpAngle}
		return ops[rand.Intn(len(ops))]
	default:
		ops := []domain.Operation{domain.OpCrossProduct, domain.OpMixedProduct, domain.OpCoplanarity}
		return ops[rand.Intn(len(ops))]
	}
}

func CheckAnswer(ex *domain.VectorExercise, sub domain.AnswerSubmission) bool {
	if isScalarOp(ex.Operation) {
		if sub.Scalar == nil || ex.AnswerScalar == nil {
			return false
		}
		return nearlyEqual(*sub.Scalar, *ex.AnswerScalar)
	}
	if sub.X == nil || sub.Y == nil || sub.Z == nil ||
		ex.AnswerX == nil || ex.AnswerY == nil || ex.AnswerZ == nil {
		return false
	}
	return nearlyEqual(*sub.X, *ex.AnswerX) &&
		nearlyEqual(*sub.Y, *ex.AnswerY) &&
		nearlyEqual(*sub.Z, *ex.AnswerZ)
}

func IsScalarOperation(op domain.Operation) bool {
	return isScalarOp(op)
}

func isScalarOp(op domain.Operation) bool {
	switch op {
	case domain.OpScalarProduct, domain.OpAngle, domain.OpMixedProduct, domain.OpCoplanarity:
		return true
	default:
		return false
	}
}

func FormatCorrectAnswer(ex *domain.VectorExercise) interface{} {
	if isScalarOp(ex.Operation) {
		if ex.AnswerScalar != nil {
			return *ex.AnswerScalar
		}
		return 0
	}
	return domain.Vec3{
		X: deref(ex.AnswerX),
		Y: deref(ex.AnswerY),
		Z: deref(ex.AnswerZ),
	}
}

func add(a, b domain.Vec3) domain.Vec3 {
	return domain.Vec3{X: a.X + b.X, Y: a.Y + b.Y, Z: a.Z + b.Z}
}

func sub(a, b domain.Vec3) domain.Vec3 {
	return domain.Vec3{X: a.X - b.X, Y: a.Y - b.Y, Z: a.Z - b.Z}
}

func dot(a, b domain.Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

func cross(a, b domain.Vec3) domain.Vec3 {
	return domain.Vec3{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}

func length(a domain.Vec3) float64 {
	return math.Sqrt(dot(a, a))
}

func angleDeg(a, b domain.Vec3) float64 {
	la, lb := length(a), length(b)
	if la < Epsilon || lb < Epsilon {
		return 0
	}
	cos := dot(a, b) / (la * lb)
	if cos > 1 {
		cos = 1
	}
	if cos < -1 {
		cos = -1
	}
	return math.Acos(cos) * 180 / math.Pi
}

func nearlyEqual(a, b float64) bool {
	return math.Abs(a-b) <= Epsilon
}

func isIntegerVec(v domain.Vec3) bool {
	return isInt(v.X) && isInt(v.Y) && isInt(v.Z)
}

func isInt(f float64) bool {
	return math.Abs(f-math.Round(f)) < Epsilon
}

func randIntVec(min, max int) domain.Vec3 {
	return domain.Vec3{
		X: float64(min + rand.Intn(max-min+1)),
		Y: float64(min + rand.Intn(max-min+1)),
		Z: float64(min + rand.Intn(max-min+1)),
	}
}

func randNonZeroIntVec(min, max int) domain.Vec3 {
	for {
		v := randIntVec(min, max)
		if length(v) >= Epsilon {
			return v
		}
	}
}

func randAngleVecs(diff domain.Difficulty) (domain.Vec3, domain.Vec3) {
	scale := 1
	switch diff {
	case domain.DifficultyMedium:
		scale = 2 + rand.Intn(4)
	case domain.DifficultyHard:
		scale = 4 + rand.Intn(6)
	}
	axis := []domain.Vec3{
		{X: float64(scale)},
		{Y: float64(scale)},
		{Z: float64(scale)},
	}[rand.Intn(3)]
	switch rand.Intn(3) {
	case 0:
		return axis, axis
	case 1:
		return axis, domain.Vec3{X: -axis.X, Y: -axis.Y, Z: -axis.Z}
	default:
		if axis.X != 0 {
			return axis, domain.Vec3{Y: float64(scale)}
		}
		return axis, domain.Vec3{X: float64(scale)}
	}
}

func scalarResult(s float64) ComputedAnswer {
	v := s
	return ComputedAnswer{Scalar: &v}
}

func vectorResult(v domain.Vec3) ComputedAnswer {
	x, y, z := v.X, v.Y, v.Z
	return ComputedAnswer{X: &x, Y: &y, Z: &z}
}

func deref(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

func ApplyComputed(ex *domain.VectorExercise, c ComputedAnswer) {
	ex.AnswerScalar = c.Scalar
	ex.AnswerX = c.X
	ex.AnswerY = c.Y
	ex.AnswerZ = c.Z
}
