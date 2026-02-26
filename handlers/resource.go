package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"college-resource-app/models"
	"college-resource-app/middleware"
	"college-resource-app/services"
)

// ResourceHandler handles resource upload and list.
type ResourceHandler struct {
	Resource *services.ResourceService
}

// Create uploads a file and creates a resource (teacher or registered student).
// Expects multipart form: "file" (file), "title" (string), "description" (string).
func (h *ResourceHandler) Create(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	offeringID := c.Param("offeringId")
	if offeringID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offeringId is required"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to open file"})
		return
	}
	defer f.Close()

	in := services.CreateResourceInput{
		Title:       c.PostForm("title"),
		Description: c.PostForm("description"),
	}
	if in.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}

	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	originalFilename := file.Filename
	if originalFilename == "" {
		originalFilename = "file"
	}

	res, err := h.Resource.Create(c.Request.Context(), offeringID, userID, in, f, contentType, originalFilename)
	if err != nil {
		if err.Error() == "must be registered or teacher to upload resources" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, res)
}

// List returns resources for the offering (teacher or registered student only).
func (h *ResourceHandler) List(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	offeringID := c.Param("offeringId")
	if offeringID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offeringId is required"})
		return
	}
	list, err := h.Resource.List(c.Request.Context(), offeringID, userID)
	if err != nil {
		if err.Error() == "must be registered or teacher to view resources" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []models.Resource{}
	}
	c.JSON(http.StatusOK, gin.H{"resources": list})
}

// Delete removes a resource. Only the uploader can delete.
func (h *ResourceHandler) Delete(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	offeringID := c.Param("offeringId")
	resourceID := c.Param("resourceId")
	if offeringID == "" || resourceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offeringId and resourceId are required"})
		return
	}
	err := h.Resource.Delete(c.Request.Context(), offeringID, resourceID, userID)
	if err != nil {
		if err.Error() == "resource not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "only the uploader can delete this resource" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "must be registered or teacher to manage resources" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
