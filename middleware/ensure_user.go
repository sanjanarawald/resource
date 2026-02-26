package middleware

import (
	"log"
	"net/http"
	"time"

	"cloud.google.com/go/firestore"
	"college-resource-app/models"
	"github.com/gin-gonic/gin"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// EnsureUser creates a Firestore user document if missing, using Firebase Auth user record.
// Run after AuthMiddleware so we have userId. Uses Auth.GetUser to get email/name for new docs.
func EnsureUser(store *firestore.Client, authClient *auth.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := GetUserID(c)
		if !ok {
			c.Next()
			return
		}
		ref := store.Collection("users").Doc(userID)
		doc, err := ref.Get(c.Request.Context())
		if err != nil {
			// Firestore returns NotFound when the document does not exist (e.g. new sign-up).
			if status.Code(err) == codes.NotFound {
				// Fall through to create user doc below.
			} else {
				log.Printf("ensure_user: ref.Get: %v", err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to get user"})
				return
			}
		} else if doc.Exists() {
			c.Next()
			return
		}
		// Create user doc from Firebase Auth record (new user or doc was missing).
		authUser, err := authClient.GetUser(c.Request.Context(), userID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to get auth user"})
			return
		}
		name := authUser.DisplayName
		if name == "" {
			name = authUser.Email
		}
		email := authUser.Email
		if email == "" {
			email = authUser.UID
		}
		_, err = ref.Set(c.Request.Context(), models.User{
			Name:       name,
			Email:      email,
			Role:       models.RoleStudent,
			Department: "",
			CreatedAt:  time.Now(),
		})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		c.Next()
	}
}
