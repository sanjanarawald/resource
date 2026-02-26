package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"firebase.google.com/go/v4/auth"
)

// ContextKey type for context keys to avoid collisions.
type ContextKey string

const UserIDKey ContextKey = "userId"

// AuthMiddleware verifies the Firebase ID token from the Authorization header and attaches userId to context.
//
// Flow:
// 1. Read "Authorization: Bearer <token>"
// 2. Verify token with Firebase Auth (checks signature, expiry, audience).
// 3. Extract UID and set in context so handlers and role middleware can use it.
func AuthMiddleware(authClient *auth.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing Authorization header"})
			return
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid Authorization format; use Bearer <token>"})
			return
		}
		token := parts[1]
		decoded, err := authClient.VerifyIDToken(c.Request.Context(), token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		c.Set(string(UserIDKey), decoded.UID)
		c.Next()
	}
}

// GetUserID returns the userId set by AuthMiddleware. Call only after AuthMiddleware has run.
func GetUserID(c *gin.Context) (string, bool) {
	v, ok := c.Get(string(UserIDKey))
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}
