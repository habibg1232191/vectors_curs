package http

import (
	"net/http"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type StudentHandler struct {
	student usecase.StudentService
}

func NewStudentHandler(student usecase.StudentService) *StudentHandler {
	return &StudentHandler{student: student}
}

func (h *StudentHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/tests", h.ListTests)
	r.POST("/tests/:id/start", h.StartTest)
	r.GET("/attempts/:id", h.GetAttempt)
	r.POST("/attempts/:id/answer", h.SubmitAnswer)
	r.POST("/attempts/:id/finish", h.FinishTest)

	r.GET("/results", h.ListResults)
	r.GET("/stats", h.GetStats)

	r.GET("/theory", h.ListTheory)
	r.GET("/theory/:id", h.GetTheory)
	r.POST("/theory/:id/bookmark", h.ToggleBookmark)
	r.GET("/bookmarks", h.ListBookmarks)
}

func (h *StudentHandler) ListTests(c *gin.Context) {
	tests, err := h.student.GetAvailableTests(c.Request.Context(), currentUserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]ginH, 0, len(tests))
	for _, t := range tests {
		out = append(out, testDTO(t))
	}
	c.JSON(http.StatusOK, out)
}

func (h *StudentHandler) StartTest(c *gin.Context) {
	testID, _ := uuid.Parse(c.Param("id"))
	attempt, ex, err := h.student.StartTest(c.Request.Context(), currentUserID(c), testID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, ginH{
		"attempt":  attemptDTO(*attempt),
		"exercise": exercisePublic(*ex),
		"progress": progressDTO(*attempt),
	})
}

func (h *StudentHandler) GetAttempt(c *gin.Context) {
	attemptID, _ := uuid.Parse(c.Param("id"))
	attempt, ex, err := h.student.GetCurrentQuestion(c.Request.Context(), currentUserID(c), attemptID)
	if err != nil {
		writeError(c, err)
		return
	}
	resp := ginH{"attempt": attemptDTO(*attempt), "progress": progressDTO(*attempt)}
	if ex != nil {
		resp["exercise"] = exercisePublic(*ex)
	}
	c.JSON(http.StatusOK, resp)
}

func (h *StudentHandler) SubmitAnswer(c *gin.Context) {
	attemptID, _ := uuid.Parse(c.Param("id"))
	sub := bindAnswer(c)
	res, err := h.student.SubmitAnswer(c.Request.Context(), currentUserID(c), attemptID, sub)
	if err != nil {
		writeError(c, err)
		return
	}
	attempt, _, _ := h.student.GetCurrentQuestion(c.Request.Context(), currentUserID(c), attemptID)
	finished := attempt != nil && attempt.Status == domain.AttemptCompleted
	c.JSON(http.StatusOK, ginH{
		"correct": res.Correct, "correct_answer": res.CorrectAnswer, "user_answer": res.UserAnswer,
		"operation_type": res.OperationType, "difficulty": res.Difficulty, "time_ms": res.TimeMs,
		"finished": finished,
	})
}

func (h *StudentHandler) FinishTest(c *gin.Context) {
	attemptID, _ := uuid.Parse(c.Param("id"))
	attempt, err := h.student.FinishTest(c.Request.Context(), currentUserID(c), attemptID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, ginH{"attempt": attemptDTO(*attempt)})
}

func (h *StudentHandler) ListResults(c *gin.Context) {
	results, err := h.student.ListResults(c.Request.Context(), currentUserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]ginH, 0, len(results))
	for _, r := range results {
		out = append(out, resultDTO(r))
	}
	c.JSON(http.StatusOK, out)
}

func (h *StudentHandler) GetStats(c *gin.Context) {
	stats, err := h.student.GetStats(c.Request.Context(), currentUserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, statsDTO(*stats))
}

func (h *StudentHandler) ListTheory(c *gin.Context) {
	list, err := h.student.ListTheory(c.Request.Context(), c.Query("q"))
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]ginH, 0, len(list))
	for _, m := range list {
		out = append(out, theoryDTO(m))
	}
	c.JSON(http.StatusOK, out)
}

func (h *StudentHandler) GetTheory(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	m, err := h.student.GetTheory(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, theoryDTO(*m))
}

func (h *StudentHandler) ToggleBookmark(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	added, err := h.student.ToggleBookmark(c.Request.Context(), currentUserID(c), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"bookmarked": added})
}

func (h *StudentHandler) ListBookmarks(c *gin.Context) {
	list, err := h.student.ListBookmarks(c.Request.Context(), currentUserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func attemptDTO(a domain.TestAttempt) ginH {
	return ginH{
		"id": a.ID, "test_id": a.TestID, "score": a.Score, "max_score": a.MaxScore,
		"current_index": a.CurrentIndex, "status": a.Status,
		"started_at": a.StartedAt, "completed_at": a.CompletedAt, "time_spent_sec": a.TimeSpentSec,
	}
}

func progressDTO(a domain.TestAttempt) ginH {
	return ginH{
		"current": a.CurrentIndex + 1,
		"total":   a.MaxScore,
		"percent": percent(a.CurrentIndex, a.MaxScore),
	}
}

func percent(cur, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(cur) / float64(total) * 100
}
