package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"college-resource-app/middleware"
	"college-resource-app/models"
	"college-resource-app/services"
)

// SubjectHandler handles subject HTTP endpoints.
type SubjectHandler struct {
	Subject *services.SubjectService
}

// Create creates a subject (teacher only; role enforced by router).
func (h *SubjectHandler) Create(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	var in services.CreateSubjectInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.Subject.Create(c.Request.Context(), userID, in)
	if err != nil {
		if err.Error() == "subject already exists for this name and department" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"subjectId": id})
}

// List returns all subjects (for dropdowns; any authenticated user).
func (h *SubjectHandler) List(c *gin.Context) {
	list, err := h.Subject.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []models.Subject{}
	}
	c.JSON(http.StatusOK, gin.H{"subjects": list})
}

// Delete removes a subject. Teacher only; only the creator can delete.
func (h *SubjectHandler) Delete(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	subjectID := c.Param("subjectId")
	if subjectID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "subjectId is required"})
		return
	}
	err := h.Subject.Delete(c.Request.Context(), subjectID, userID)
	if err != nil {
		if err.Error() == "subject not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "only the creator can delete this subject" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
