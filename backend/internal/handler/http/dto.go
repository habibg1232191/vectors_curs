package http

import (
	"time"
	"vectors_curs/internal/domain"

	"github.com/google/uuid"
)

type exerciseDTO struct {
	ID         uuid.UUID `json:"id"`
	AX         float64   `json:"a_x"`
	AY         float64   `json:"a_y"`
	AZ         float64   `json:"a_z"`
	BX         float64   `json:"b_x"`
	BY         float64   `json:"b_y"`
	BZ         float64   `json:"b_z"`
	Operation  string    `json:"operation"`
	Difficulty string    `json:"difficulty,omitempty"`
}

func exercisePublic(ex domain.VectorExercise) exerciseDTO {
	return exerciseDTO{
		ID: ex.ID, AX: ex.AX, AY: ex.AY, AZ: ex.AZ,
		BX: ex.BX, BY: ex.BY, BZ: ex.BZ,
		Operation: string(ex.Operation), Difficulty: string(ex.Difficulty),
	}
}

func exerciseFull(ex domain.VectorExercise) ginH {
	d := exercisePublic(ex)
	return ginH{
		"id": d.ID, "a_x": d.AX, "a_y": d.AY, "a_z": d.AZ,
		"b_x": d.BX, "b_y": d.BY, "b_z": d.BZ,
		"operation": d.Operation, "difficulty": d.Difficulty,
		"correct_answer": domainVecAnswer(ex),
		"created_at":     ex.CreatedAt,
	}
}

func domainVecAnswer(ex domain.VectorExercise) interface{} {
	if ex.AnswerScalar != nil {
		return *ex.AnswerScalar
	}
	return domain.Vec3{X: ptr(ex.AnswerX), Y: ptr(ex.AnswerY), Z: ptr(ex.AnswerZ)}
}

func ptr(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

type ginH map[string]interface{}

func userDTO(u domain.User) ginH {
	return ginH{
		"id": u.ID, "email": u.Email, "name": u.Name, "full_name": u.Name,
		"role": primaryRole(u.Roles), "roles": u.Roles,
		"group": u.GroupName, "group_id": u.GroupID,
		"created_at": u.CreatedAt, "last_login": u.LastLogin,
		"is_active": u.IsActive,
	}
}

func primaryRole(roles []string) string {
	if len(roles) == 0 {
		return "student"
	}
	return roles[0]
}

func testDTO(t domain.Test) ginH {
	out := ginH{
		"id": t.ID, "name": t.Name, "title": t.Name, "description": t.Description,
		"count": t.Count, "group_id": t.GroupID, "course_id": t.DisciplineID,
		"discipline_id": t.DisciplineID, "start_date": t.StartDate, "end_date": t.EndDate,
		"created_at": t.CreatedAt, "available": t.IsAvailable(time.Now()),
	}
	if t.Classification != nil {
		out["difficulty"] = string(t.Classification.Difficulty)
		out["classification"] = classificationDTO(*t.Classification)
	}
	return out
}

func classificationDTO(c domain.TestClassification) ginH {
	neighbors := make([]ginH, 0, len(c.Neighbors))
	for _, item := range c.Neighbors {
		neighbors = append(neighbors, ginH{
			"difficulty": string(item.Difficulty),
			"distance":   item.Distance,
		})
	}
	return ginH{
		"difficulty": c.Difficulty, "confidence": c.Confidence,
		"estimated_time_sec": c.EstimatedTimeSec,
		"average_difficulty": c.AverageDifficulty,
		"exercise_count":     c.ExerciseCount,
		"neighbors":          neighbors,
	}
}

func groupDTO(g domain.Group) ginH {
	return ginH{
		"id": g.ID, "name": g.Name,
		"curator_id": g.Curator, "discipline_id": g.Discipline,
		"created_at": g.CreatedAt,
	}
}

func disciplineDTO(d domain.Discipline) ginH {
	return ginH{
		"id": d.ID, "name": d.Name, "description": d.Description, "created_at": d.CreatedAt,
	}
}

func theoryDTO(m domain.TheoryMaterial) ginH {
	return ginH{
		"id": m.ID, "title": m.Title, "content": m.Content, "keywords": m.Keywords,
		"discipline_id": m.DisciplineID, "created_by": m.CreatedBy,
		"created_at": m.CreatedAt, "updated_at": m.UpdatedAt,
	}
}

func resultDTO(r domain.TestResult) ginH {
	return ginH{
		"attempt_id": r.AttemptID, "test_id": r.TestID, "test_name": r.TestName,
		"score": r.Score, "max_score": r.MaxScore, "score_percent": r.ScorePercent,
		"completed_at": r.CompletedAt, "time_spent_sec": r.TimeSpentSec,
	}
}

func statsDTO(s domain.StudentStats) ginH {
	trend := make([]ginH, 0, len(s.Trend))
	for _, point := range s.Trend {
		trend = append(trend, ginH{
			"index": point.Index, "test_name": point.TestName,
			"score_percent": point.ScorePercent, "trend_percent": point.TrendPercent,
			"completed_at": point.CompletedAt,
		})
	}
	return ginH{
		"solved_exercises": s.SolvedExercises, "average_score": s.AverageScore,
		"attempts_count": s.AttemptsCount, "error_rate_percent": s.ErrorRate,
		"correct_answers": s.CorrectAnswers, "total_answers": s.TotalAnswers,
		"trend": trend,
	}
}
