package http

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminHandler struct {
	admin usecase.AdminService
}

func NewAdminHandler(admin usecase.AdminService) *AdminHandler {
	return &AdminHandler{admin: admin}
}

func (h *AdminHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/users", h.ListUsers)
	r.POST("/users", h.CreateUser)
	r.PUT("/users/:id", h.UpdateUser)
	r.DELETE("/users/:id", h.DeleteUser)
	r.POST("/users/:id/reset-password", h.ResetPassword)

	r.GET("/groups", h.ListGroups)
	r.POST("/groups", h.CreateGroup)
	r.PUT("/groups/:id", h.UpdateGroup)
	r.DELETE("/groups/:id", h.DeleteGroup)
	r.POST("/groups/:id/students", h.AddStudent)
	r.POST("/groups/:id/teacher", h.AssignTeacher)

	r.GET("/disciplines", h.ListDisciplines)
	r.POST("/disciplines", h.CreateDiscipline)

	r.GET("/logs", h.ListLogs)
	r.GET("/export/results", h.ExportResults)
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	users, err := h.admin.ListUsers(c.Request.Context(), c.Query("role"))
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

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var body struct {
		Name     string     `json:"name" binding:"required"`
		Email    string     `json:"email" binding:"required"`
		Password string     `json:"password" binding:"required"`
		Role     string     `json:"role" binding:"required"`
		GroupID  *uuid.UUID `json:"group_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, err := h.admin.CreateUser(c.Request.Context(), &domain.User{
		Name: body.Name, Email: body.Email, Password: body.Password, GroupID: body.GroupID,
	}, body.Role)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, userDTO(*u))
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body struct {
		Name     string     `json:"name"`
		Email    string     `json:"email"`
		GroupID  *uuid.UUID `json:"group_id"`
		IsActive *bool      `json:"is_active"`
		Roles    []string   `json:"roles"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u := &domain.User{ID: id, Name: body.Name, Email: body.Email, GroupID: body.GroupID}
	if body.IsActive != nil {
		u.IsActive = *body.IsActive
	} else {
		u.IsActive = true
	}
	if err := h.admin.UpdateUser(c.Request.Context(), u, body.Roles); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.admin.DeleteUser(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) ResetPassword(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var body struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.admin.ResetPassword(c.Request.Context(), id, body.Password); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) ListGroups(c *gin.Context) {
	groups, err := h.admin.ListGroups(c.Request.Context())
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

func (h *AdminHandler) CreateGroup(c *gin.Context) {
	var body struct {
		Name         string    `json:"name" binding:"required"`
		CuratorID    uuid.UUID `json:"curator_id" binding:"required"`
		DisciplineID uuid.UUID `json:"discipline_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	g, err := h.admin.CreateGroup(c.Request.Context(), body.Name, body.CuratorID, body.DisciplineID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, groupDTO(*g))
}

func (h *AdminHandler) UpdateGroup(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var body struct {
		Name         string    `json:"name" binding:"required"`
		CuratorID    uuid.UUID `json:"curator_id" binding:"required"`
		DisciplineID uuid.UUID `json:"discipline_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.admin.UpdateGroup(c.Request.Context(), id, body.Name, body.CuratorID, body.DisciplineID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) DeleteGroup(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.admin.DeleteGroup(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) AddStudent(c *gin.Context) {
	gid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group id"})
		return
	}
	var body struct {
		UserID uuid.UUID `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.admin.AddStudentToGroup(c.Request.Context(), gid, body.UserID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) AssignTeacher(c *gin.Context) {
	gid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group id"})
		return
	}
	var body struct {
		TeacherID uuid.UUID `json:"teacher_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.admin.AssignTeacherToGroup(c.Request.Context(), gid, body.TeacherID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) ListDisciplines(c *gin.Context) {
	list, err := h.admin.ListDisciplines(c.Request.Context())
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

func (h *AdminHandler) CreateDiscipline(c *gin.Context) {
	var body struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	d, err := h.admin.CreateDiscipline(c.Request.Context(), body.Name, body.Description)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, disciplineDTO(*d))
}

func (h *AdminHandler) ListLogs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	logs, err := h.admin.ListLogs(c.Request.Context(), limit)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, logs)
}

func (h *AdminHandler) ExportResults(c *gin.Context) {
	results, err := h.admin.ExportResults(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=results.csv")
	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"attempt_id", "test_id", "test_name", "score", "max_score", "completed_at"})
	for _, r := range results {
		_ = w.Write([]string{
			r.AttemptID.String(), r.TestID.String(), r.TestName,
			strconv.Itoa(r.Score), strconv.Itoa(r.MaxScore), r.CompletedAt.Format("2006-01-02 15:04:05"),
		})
	}
	w.Flush()
}
