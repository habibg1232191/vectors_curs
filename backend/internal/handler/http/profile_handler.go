package http

import (
	"net/http"
	"vectors_curs/internal/usecase"

	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
	profile usecase.ProfileService
}

func NewProfileHandler(profile usecase.ProfileService) *ProfileHandler {
	return &ProfileHandler{profile: profile}
}

func (h *ProfileHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/profile", h.Get)
	r.PATCH("/profile", h.Update)
	r.PATCH("/profile/password", h.ChangePassword)
}

func (h *ProfileHandler) Get(c *gin.Context) {
	u, err := h.profile.GetProfile(c.Request.Context(), currentUserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, userDTO(*u))
}

func (h *ProfileHandler) Update(c *gin.Context) {
	var body struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, err := h.profile.UpdateProfile(c.Request.Context(), currentUserID(c), body.Name, body.Email)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, userDTO(*u))
}

func (h *ProfileHandler) ChangePassword(c *gin.Context) {
	var body struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.profile.ChangePassword(c.Request.Context(), currentUserID(c), body.OldPassword, body.NewPassword); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
