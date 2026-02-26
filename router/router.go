package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"college-resource-app/handlers"
)

// RouterDeps holds middleware and handlers for dependency injection.
type RouterDeps struct {
	AuthMiddleware         gin.HandlerFunc
	EnsureUser             gin.HandlerFunc
	RequireTeacher         gin.HandlerFunc
	RequireStudent         gin.HandlerFunc
	RequireTeacherOrStudent gin.HandlerFunc
	Subject                *handlers.SubjectHandler
	Offering               *handlers.OfferingHandler
	Reg                    *handlers.RegistrationHandler
	Resource               *handlers.ResourceHandler
	User                   *handlers.UserHandler
}

// corsMiddleware allows browser requests from any origin (for local test UI).
func corsMiddleware(c *gin.Context) {
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
	if c.Request.Method == "OPTIONS" {
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Next()
}

// Setup builds the Gin engine and registers all routes with dependency-injected handlers and middleware.
func Setup(d *RouterDeps) *gin.Engine {
	r := gin.Default()
	r.Use(corsMiddleware)

	// Health check (no auth).
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	// Test UI (no auth): single-page app, no Static to avoid Gin route tree conflict.
	r.GET("/", func(c *gin.Context) { c.Redirect(http.StatusFound, "/ui/") })
	r.GET("/ui", func(c *gin.Context) { c.Redirect(http.StatusFound, "/ui/") })
	r.GET("/ui/", func(c *gin.Context) { c.File("./ui/index.html") })

	api := r.Group("/")
	api.Use(d.AuthMiddleware)
	api.Use(d.EnsureUser) // Create users/{uid} from Firebase Auth if missing (backend-only user docs).
	{
		// Profile: any authenticated user can update their own doc (e.g. set role to teacher).
		api.PATCH("/users/me", d.User.UpdateMe)

		// List subjects and offerings (any auth; for dropdowns by name).
		api.GET("/subjects", d.Subject.List)
		api.GET("/offerings", d.Offering.List)

		// Teacher only: subjects and offerings (create + delete own).
		teacher := api.Group("/")
		teacher.Use(d.RequireTeacher)
		{
			teacher.POST("/subjects", d.Subject.Create)
			teacher.DELETE("/subjects/:subjectId", d.Subject.Delete)
			teacher.POST("/offerings", d.Offering.Create)
			teacher.DELETE("/offerings/:offeringId", d.Offering.Delete)
		}

		// Student only: register to offering.
		student := api.Group("/")
		student.Use(d.RequireStudent)
		{
			student.POST("/offerings/:offeringId/register", d.Reg.Register)
		}

		// Teacher or Student: upload, list, delete own resources (service checks ownership).
		res := api.Group("/")
		res.Use(d.RequireTeacherOrStudent)
		{
			res.POST("/offerings/:offeringId/resources", d.Resource.Create)
			res.GET("/offerings/:offeringId/resources", d.Resource.List)
			res.DELETE("/offerings/:offeringId/resources/:resourceId", d.Resource.Delete)
		}
	}

	return r
}
