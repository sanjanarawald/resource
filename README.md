# College Resource App – Backend

Go backend (Gin) for a college resource app using **Firebase** (Firestore, Storage, Auth).  
REST API for subjects, course offerings, student registration, and resource upload/list.

## Tech Stack

- **Backend**: Go, Gin
- **Database**: Firestore (`cloud.google.com/go/firestore`)
- **Storage**: Google Cloud Storage (`cloud.google.com/go/storage`)
- **Auth**: Firebase Auth – verify ID tokens (`firebase.google.com/go/v4`)

## Recommended Folder Structure

```
college-resource-app/
├── config/         # Load PORT, FIREBASE_PROJECT_ID, STORAGE_BUCKET
├── firebase/       # Init Firebase App, Auth, Firestore, Storage
├── handlers/       # Gin handlers (subject, offering, registration, resource)
├── middleware/     # Auth (Bearer token → userId), Role (teacher / student)
├── models/         # Structs for users, subjects, offerings, resources
├── router/         # Route groups and middleware wiring
├── services/       # Business logic and Firestore/Storage access
├── main.go         # Dependency injection, server start
├── go.mod
├── NOTES.md        # Firestore vs Storage, query rationale, common mistakes
└── README.md
```

## Setup

1. Set environment variables:
   - `FIREBASE_PROJECT_ID`
   - `STORAGE_BUCKET`
   - `GOOGLE_APPLICATION_CREDENTIALS` (path to service account JSON) if not on GCE/Cloud Run.

2. Install and run:

```bash
go mod tidy
go run .
```

Server listens on `PORT` (default `8080`).

## API Endpoints

| Method | Path | Auth | Role | Description |
|--------|------|------|------|-------------|
| GET | /health | - | - | Health check |
| POST | /subjects | Bearer | teacher | Create subject (unique by name + department) |
| POST | /offerings | Bearer | teacher | Create offering (unique by subjectId + year) |
| POST | /offerings/:offeringId/register | Bearer | student | Register to offering |
| POST | /offerings/:offeringId/resources | Bearer | teacher or student | Upload resource (must be registered or teacher) |
| GET | /offerings/:offeringId/resources | Bearer | teacher or student | List resources (if registered or teacher) |

## Auth

- Send Firebase ID token in header: `Authorization: Bearer <idToken>`.
- Middleware verifies the token and sets `userId` in context; role middleware loads `users/{userId}` from Firestore to enforce teacher/student.

## Resource Upload

- **POST** body: multipart form with `file`, `title`, and optional `description`.
- File is stored in Storage at `course-resources/{offeringId}/{resourceId}.<ext>`.
- Metadata is stored in Firestore at `courseOfferings/{offeringId}/resources/{resourceId}`.
- Response includes `fileURL` (public URL; for private buckets use signed URLs – see NOTES.md).

## More Detail

- **NOTES.md**: When to use Firestore vs Storage, why each query is used, and common Firestore/Go pitfalls.
