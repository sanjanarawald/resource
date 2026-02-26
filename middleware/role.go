package middleware

import (
	"net/http"

	"cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"
)

const usersColl = "users"

// RequireTeacher fetches the user's role from Firestore and aborts if not "teacher".
// WHY Firestore: role is stored in users/{userId}; we need one read per request for role check.
func RequireTeacher(store *firestore.Client) gin.HandlerFunc {
	return requireRole(store, "teacher")
}

// RequireStudent fetches the user's role from Firestore and aborts if not "student".
func RequireStudent(store *firestore.Client) gin.HandlerFunc {
	return requireRole(store, "student")
}

func requireRole(store *firestore.Client, role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := GetUserID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user id not in context"})
			return
		}
		doc, err := store.Collection(usersColl).Doc(userID).Get(c.Request.Context())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to get user role"})
			return
		}
		if !doc.Exists() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "user profile not found"})
			return
		}
		userRole, _ := doc.Data()["role"].(string)
		if userRole != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		}
		c.Next()
	}
}

// RequireTeacherOrStudent allows only users with role "teacher" or "student".
// Used for resource upload/list where permission is then checked per-offering (registered or teacher).
func RequireTeacherOrStudent(store *firestore.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := GetUserID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user id not in context"})
			return
		}
		doc, err := store.Collection(usersColl).Doc(userID).Get(c.Request.Context())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to get user role"})
			return
		}
		if !doc.Exists() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "user profile not found"})
			return
		}
		userRole, _ := doc.Data()["role"].(string)
		if userRole != "teacher" && userRole != "student" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		}
		c.Next()
	}
}
