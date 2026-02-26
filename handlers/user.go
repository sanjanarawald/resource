package handlers

import (
	"net/http"

	"cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"
	"college-resource-app/middleware"
	"college-resource-app/models"
)

// UserHandler handles current user profile (backend-only user docs).
type UserHandler struct {
	Store *firestore.Client
}

// UpdateMeRequest is the body for PATCH /users/me.
type UpdateMeRequest struct {
	Name       *string `json:"name"`
	Department *string `json:"department"`
	Role       *string `json:"role"`
}

// UpdateMe updates the current user document (name, department, role).
func (h *UserHandler) UpdateMe(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user id not in context"})
		return
	}
	var body UpdateMeRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ref := h.Store.Collection("users").Doc(userID)
	updates := []firestore.Update{}
	if body.Name != nil {
		updates = append(updates, firestore.Update{Path: "name", Value: *body.Name})
	}
	if body.Department != nil {
		updates = append(updates, firestore.Update{Path: "department", Value: *body.Department})
	}
	if body.Role != nil {
		r := *body.Role
		if r != models.RoleTeacher && r != models.RoleStudent {
			c.JSON(http.StatusBadRequest, gin.H{"error": "role must be teacher or student"})
			return
		}
		updates = append(updates, firestore.Update{Path: "role", Value: r})
	}
	if len(updates) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "no updates"})
		return
	}
	_, err := ref.Update(c.Request.Context(), updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}
