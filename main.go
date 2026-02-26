package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"college-resource-app/config"
	"college-resource-app/firebase"
	"college-resource-app/handlers"
	"college-resource-app/middleware"
	"college-resource-app/router"
	"college-resource-app/services"
	"google.golang.org/api/option"
)

func main() {
	cfg := config.Load()
	if cfg.FirebaseProject == "" || cfg.StorageBucket == "" {
		log.Fatal("FIREBASE_PROJECT and STORAGE_BUCKET environment variables are required. See .env.example")
	}

	ctx := context.Background()
	opts := []option.ClientOption{}
	if cfg.CredentialsPath != "" {
		opts = append(opts, option.WithCredentialsFile(cfg.CredentialsPath))
	}

	app, err := firebase.Init(ctx, cfg.FirebaseProject, cfg.StorageBucket, opts...)
	if err != nil {
		log.Fatalf("firebase init: %v", err)
	}
	defer app.Close()

	// Services (dependency injection).
	subjectSvc := &services.SubjectService{Store: app.Store}
	offeringSvc := &services.OfferingService{Store: app.Store, Storage: app.Storage, Bucket: app.Bucket, Subject: subjectSvc}
	regSvc := &services.RegistrationService{Store: app.Store, Offering: offeringSvc}
	resourceSvc := &services.ResourceService{
		Store:         app.Store,
		Storage:       app.Storage,
		Bucket:        app.Bucket,
		Registration:  regSvc,
	}

	// Handlers.
	subjectH := &handlers.SubjectHandler{Subject: subjectSvc}
	offeringH := &handlers.OfferingHandler{Offering: offeringSvc}
	regH := &handlers.RegistrationHandler{Registration: regSvc}
	resourceH := &handlers.ResourceHandler{Resource: resourceSvc}

	// Middleware (auth + role).
	authMw := middleware.AuthMiddleware(app.Auth)
	ensureUser := middleware.EnsureUser(app.Store, app.Auth)
	requireTeacher := middleware.RequireTeacher(app.Store)
	requireStudent := middleware.RequireStudent(app.Store)
	requireTeacherOrStudent := middleware.RequireTeacherOrStudent(app.Store)

	userH := &handlers.UserHandler{Store: app.Store}

	deps := &router.RouterDeps{
		AuthMiddleware:          authMw,
		EnsureUser:              ensureUser,
		RequireTeacher:          requireTeacher,
		RequireStudent:          requireStudent,
		RequireTeacherOrStudent: requireTeacherOrStudent,
		Subject:                 subjectH,
		Offering:                offeringH,
		Reg:                     regH,
		Resource:                resourceH,
		User:                    userH,
	}

	engine := router.Setup(deps)
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: engine}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	if err := srv.Shutdown(context.Background()); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
