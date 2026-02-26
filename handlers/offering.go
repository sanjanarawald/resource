package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"college-resource-app/middleware"
	"college-resource-app/models"
	"college-resource-app/services"
)

// OfferingHandler handles course offering HTTP endpoints.
type OfferingHandler struct {
	Offering *services.OfferingService
}

// Create creates a course offering (teacher only).
func (h *OfferingHandler) Create(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	var in services.CreateOfferingInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.Offering.Create(c.Request.Context(), userID, in)
	if err != nil {
		if err.Error() == "subject not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "course offering already exists for this subject and year" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"offeringId": id})
}

// List returns all offerings with subject name and year (for dropdowns; any authenticated user).
func (h *OfferingHandler) List(c *gin.Context) {
	list, err := h.Offering.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []models.CourseOffering{}
	}
	c.JSON(http.StatusOK, gin.H{"offerings": list})
}

// Delete removes an offering and its resources and registrations. Teacher only; only the creator can delete.
func (h *OfferingHandler) Delete(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	offeringID := c.Param("offeringId")
	if offeringID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offeringId is required"})
		return
	}
	err := h.Offering.Delete(c.Request.Context(), offeringID, userID)
	if err != nil {
		if err.Error() == "offering not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "only the teacher who created this offering can delete it" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
