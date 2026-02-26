package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"college-resource-app/middleware"
	"college-resource-app/services"
)

// RegistrationHandler handles student registration endpoints.
type RegistrationHandler struct {
	Registration *services.RegistrationService
}

// Register registers the current user (student) to the offering.
func (h *RegistrationHandler) Register(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	offeringID := c.Param("offeringId")
	if offeringID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offeringId is required"})
		return
	}
	err := h.Registration.Register(c.Request.Context(), userID, offeringID)
	if err != nil {
		if err.Error() == "offering not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "already registered to this offering" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "registered"})
}
