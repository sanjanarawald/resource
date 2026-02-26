package firebase

import (
	"context"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/storage"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

// App wraps Firebase App and clients. All dependencies are injected; no globals.
type App struct {
	Firebase *firebase.App
	Auth     *auth.Client
	Store    *firestore.Client
	Storage  *storage.Client
	Bucket   string
}

// Init initializes Firebase App, Auth, Firestore, and Storage.
//
// WHY each client:
// - Firebase App: base for Auth (ID token verification).
// - Auth: VerifyToken() to validate Bearer token and get UID.
// - Firestore: all app data (users, subjects, offerings, registrations, resources).
// - Storage: file blobs only; metadata lives in Firestore.
//
// WHEN to use Firestore vs Storage:
// - Firestore: user profile, subject, offering, registration, resource metadata (title, fileURL, filePath, etc.).
// - Storage: actual file bytes at path course-resources/{offeringId}/{resourceId}.pdf
func Init(ctx context.Context, projectID, bucket string, opts ...option.ClientOption) (*App, error) {
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: projectID}, opts...)
	if err != nil {
		return nil, err
	}

	authClient, err := app.Auth(ctx)
	if err != nil {
		return nil, err
	}

	store, err := app.Firestore(ctx)
	if err != nil {
		return nil, err
	}

	// Storage client uses same project; often same credentials as Firestore.
	storageClient, err := storage.NewClient(ctx, opts...)
	if err != nil {
		return nil, err
	}

	return &App{
		Firebase: app,
		Auth:     authClient,
		Store:    store,
		Storage:  storageClient,
		Bucket:   bucket,
	}, nil
}

// Close releases Firestore and Storage clients. Call from main on shutdown.
func (a *App) Close() error {
	if a.Store != nil {
		if err := a.Store.Close(); err != nil {
			return err
		}
	}
	if a.Storage != nil {
		return a.Storage.Close()
	}
	return nil
}
