package http

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TeacherHandler struct {
	teacher usecase.TeacherService
}

func NewTeacherHandler(teacher usecase.TeacherService) *TeacherHandler {
	return &TeacherHandler{teacher: teacher}
}

func (h *TeacherHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/exercises", h.ListExercises)
	r.POST("/exercises", h.CreateExercise)
	r.PUT("/exercises/:id", h.UpdateExercise)
	r.DELETE("/exercises/:id", h.DeleteExercise)
	r.GET("/exercises/random", h.RandomExercise)
	r.POST("/exercises/check", h.CheckExercise)

	r.GET("/tests", h.ListTests)
	r.POST("/tests", h.CreateTest)
	r.GET("/tests/:id", h.GetTest)
	r.PUT("/tests/:id", h.UpdateTest)
	r.DELETE("/tests/:id", h.DeleteTest)

	r.GET("/theory", h.ListTheory)
	r.POST("/theory", h.CreateTheory)
	r.PUT("/theory/:id", h.UpdateTheory)
	r.DELETE("/theory/:id", h.DeleteTheory)

	r.GET("/results", h.ListResults)
	r.GET("/results/export", h.ExportResults)

	r.GET("/groups", h.ListGroups)
	r.GET("/disciplines", h.ListDisciplines)
	r.GET("/students", h.ListStudents)
}

func (h *TeacherHandler) ListExercises(c *gin.Context) {
	list, err := h.teacher.ListExercises(c.Request.Context(), currentUserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]ginH, 0, len(list))
	for _, ex := range list {
		out = append(out, exerciseFull(ex))
	}
	c.JSON(http.StatusOK, out)
}

func (h *TeacherHandler) CreateExercise(c *gin.Context) {
	ex, err := bindExercise(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.teacher.CreateExercise(c.Request.Context(), currentUserID(c), ex)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, exerciseFull(*created))
}

func (h *TeacherHandler) UpdateExercise(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	ex, err := bindExercise(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ex.ID = id
	if err := h.teacher.UpdateExercise(c.Request.Context(), currentUserID(c), ex); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *TeacherHandler) DeleteExercise(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.teacher.DeleteExercise(c.Request.Context(), currentUserID(c), id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *TeacherHandler) RandomExercise(c *gin.Context) {
	diff := domain.Difficulty(c.Query("difficulty"))
	op := domain.Operation(c.Query("operation"))
	ex, err := h.teacher.RandomExercise(c.Request.Context(), currentUserID(c), diff, op)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, exerciseFull(*ex))
}

func (h *TeacherHandler) CheckExercise(c *gin.Context) {
	ex, err := bindExercise(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sub := bindAnswer(c)
	res := h.teacher.CheckExercisePreview(c.Request.Context(), ex, sub)
	c.JSON(http.StatusOK, res)
}

func (h *TeacherHandler) ListTests(c *gin.Context) {
	tests, err := h.teacher.ListTests(c.Request.Context(), currentUserID(c))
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

func (h *TeacherHandler) CreateTest(c *gin.Context) {
	t, ids, err := bindTest(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.teacher.CreateTest(c.Request.Context(), currentUserID(c), t, ids)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, testDTO(*created))
}

func (h *TeacherHandler) GetTest(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	t, exercises, err := h.teacher.GetTest(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	exOut := make([]ginH, 0, len(exercises))
	for _, ex := range exercises {
		exOut = append(exOut, exerciseFull(ex))
	}
	c.JSON(http.StatusOK, ginH{"test": testDTO(*t), "exercises": exOut})
}

func (h *TeacherHandler) UpdateTest(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	t, ids, err := bindTest(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t.ID = id
	if err := h.teacher.UpdateTest(c.Request.Context(), t, ids); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *TeacherHandler) DeleteTest(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.teacher.DeleteTest(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *TeacherHandler) ListTheory(c *gin.Context) {
	list, err := h.teacher.ListTheory(c.Request.Context(), c.Query("q"))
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

func (h *TeacherHandler) CreateTheory(c *gin.Context) {
	var body struct {
		Title        string     `json:"title" binding:"required"`
		Content      string     `json:"content" binding:"required"`
		Keywords     string     `json:"keywords"`
		DisciplineID *uuid.UUID `json:"discipline_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	m, err := h.teacher.CreateTheory(c.Request.Context(), currentUserID(c), &domain.TheoryMaterial{
		Title: body.Title, Content: body.Content, Keywords: body.Keywords, DisciplineID: body.DisciplineID,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, theoryDTO(*m))
}

func (h *TeacherHandler) UpdateTheory(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var body struct {
		Title        string     `json:"title" binding:"required"`
		Content      string     `json:"content" binding:"required"`
		Keywords     string     `json:"keywords"`
		DisciplineID *uuid.UUID `json:"discipline_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.teacher.UpdateTheory(c.Request.Context(), &domain.TheoryMaterial{
		ID: id, Title: body.Title, Content: body.Content, Keywords: body.Keywords, DisciplineID: body.DisciplineID,
	}); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *TeacherHandler) DeleteTheory(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.teacher.DeleteTheory(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *TeacherHandler) ListResults(c *gin.Context) {
	results, err := h.teacher.ListResults(c.Request.Context(), parseUUIDPtr(c.Query("test_id")), parseUUIDPtr(c.Query("group_id")), parseUUIDPtr(c.Query("student_id")))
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

func (h *TeacherHandler) ExportResults(c *gin.Context) {
	results, err := h.teacher.ListResults(c.Request.Context(), parseUUIDPtr(c.Query("test_id")), parseUUIDPtr(c.Query("group_id")), parseUUIDPtr(c.Query("student_id")))
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Content-Type", "text/csv")
	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"attempt_id", "test_id", "test_name", "score", "max_score", "completed_at"})
	for _, r := range results {
		_ = w.Write([]string{r.AttemptID.String(), r.TestID.String(), r.TestName, strconv.Itoa(r.Score), strconv.Itoa(r.MaxScore), r.CompletedAt.Format(time.RFC3339)})
	}
	w.Flush()
}

func bindExercise(c *gin.Context) (*domain.VectorExercise, error) {
	var body struct {
		AX         float64 `json:"a_x"`
		AY         float64 `json:"a_y"`
		AZ         float64 `json:"a_z"`
		BX         float64 `json:"b_x"`
		BY         float64 `json:"b_y"`
		BZ         float64 `json:"b_z"`
		Operation  string  `json:"operation" binding:"required"`
		Difficulty string  `json:"difficulty"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		return nil, err
	}
	return &domain.VectorExercise{
		AX: body.AX, AY: body.AY, AZ: body.AZ,
		BX: body.BX, BY: body.BY, BZ: body.BZ,
		Operation: domain.Operation(body.Operation), Difficulty: domain.Difficulty(body.Difficulty),
	}, nil
}

func bindAnswer(c *gin.Context) domain.AnswerSubmission {
	var body struct {
		Answer   *float64 `json:"answer"`
		Scalar   *float64 `json:"scalar"`
		AnswerX  *float64 `json:"answer_x"`
		AnswerY  *float64 `json:"answer_y"`
		AnswerZ  *float64 `json:"answer_z"`
	}
	_ = c.ShouldBindJSON(&body)
	sub := domain.AnswerSubmission{X: body.AnswerX, Y: body.AnswerY, Z: body.AnswerZ}
	if body.Scalar != nil {
		sub.Scalar = body.Scalar
	} else {
		sub.Scalar = body.Answer
	}
	return sub
}

func bindTest(c *gin.Context) (*domain.Test, []uuid.UUID, error) {
	var body struct {
		Name         string      `json:"name" binding:"required"`
		Description  string      `json:"description"`
		GroupID      uuid.UUID   `json:"group_id" binding:"required"`
		DisciplineID *uuid.UUID  `json:"discipline_id"`
		CourseID     *uuid.UUID  `json:"course_id"`
		StartDate    *time.Time  `json:"start_date"`
		EndDate      *time.Time  `json:"end_date"`
		ExerciseIDs  []uuid.UUID `json:"exercise_ids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		return nil, nil, err
	}
	disc := body.DisciplineID
	if disc == nil {
		disc = body.CourseID
	}
	return &domain.Test{
		Name: body.Name, Description: body.Description, GroupID: body.GroupID,
		DisciplineID: disc, StartDate: body.StartDate, EndDate: body.EndDate,
	}, body.ExerciseIDs, nil
}

func parseUUIDPtr(s string) *uuid.UUID {
	if s == "" {
		return nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil
	}
	return &id
}

func (h *TeacherHandler) ListGroups(c *gin.Context) {
	groups, err := h.teacher.ListGroups(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]ginH, 0, len(groups))
	for _, g := range groups {
		out = append(out, groupDTO(g))
	}
	c.JSON(http.StatusOK, out)
}

func (h *TeacherHandler) ListDisciplines(c *gin.Context) {
	list, err := h.teacher.ListDisciplines(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]ginH, 0, len(list))
	for _, d := range list {
		out = append(out, disciplineDTO(d))
	}
	c.JSON(http.StatusOK, out)
}

func (h *TeacherHandler) ListStudents(c *gin.Context) {
	var groupID *uuid.UUID
	if s := c.Query("group_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group_id"})
			return
		}
		groupID = &id
	}
	users, err := h.teacher.ListStudents(c.Request.Context(), groupID)
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]ginH, 0, len(users))
	for _, u := range users {
		out = append(out, userDTO(u))
	}
	c.JSON(http.StatusOK, out)
}
