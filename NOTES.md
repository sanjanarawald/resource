# Backend Notes: Firestore, Storage, and Common Mistakes

## When to Use Firestore vs Storage

| Data | Where | Why |
|------|--------|-----|
| User profile (name, email, role, department) | Firestore `users` | Lookup by userId, small docs, need for role checks. |
| Subjects, offerings, registrations | Firestore | Structured data, queries (e.g. subjectName+department, subjectId+year). |
| Resource metadata (title, fileURL, filePath, uploadedBy, createdAt) | Firestore subcollection | List resources, filter, order; no need to list Storage objects. |
| File bytes (PDFs, etc.) | Storage at `course-resources/{offeringId}/{resourceId}.pdf` | Blob storage; Firestore only stores the path and URL. |

- **Listing resources**: Always from Firestore subcollection; never list Storage objects for this.
- **Downloading a file**: Client uses `fileURL` from Firestore (or a new signed URL from an endpoint) and hits Storage.

---

## Why Each Firestore Query Is Used

1. **POST /subjects**  
   Query: `subjects` where `subjectName==X` and `department==Y` limit 1.  
   **Why**: No unique constraint in Firestore; we enforce "at most one subject per (name, department)" by checking existence before create.

2. **POST /offerings**  
   - Get subject by ID: validate subject exists.  
   - Query: `courseOfferings` where `subjectId==X` and `year==Y` limit 1.  
   **Why**: Enforce "one offering per subject per year".

3. **POST /offerings/:id/register**  
   - Get offering by ID: validate offering exists.  
   - Get `registrations/{studentId}`: if exists, already registered (prevent duplicate).

4. **POST/GET resources**  
   - Get offering: validate and get `teacherId`.  
   - Check `teacherId == userID` or `registrations/{userID}` exists: permission for this offering.  
   - List: query `courseOfferings/{id}/resources` ordered by `createdAt` desc.

---

## Firestore with Go: Common Mistakes

1. **Iterator usage**  
   After `iter.Next()`, check `err == iterator.Done` for "no more documents", not `err == nil` only. Use `defer iter.Stop()` to release resources.

2. **Missing document**  
   `ref.Get(ctx)` returns `(doc, nil)` even when the document does not exist. Check `doc.Exists()` before using `doc.Data()` or `DataTo()`.

3. **Composite queries and indexes**  
   Queries with `Where` + `OrderBy` often require a composite index. Create them in Firebase Console or via `firestore.indexes.json`. For example, ordering by `createdAt` in a subcollection may need an index.

4. **No server-side uniqueness**  
   Firestore has no unique constraint. Always enforce uniqueness with a query before create (or use document ID as the unique key, e.g. `registrations/{studentId}`).

5. **Context**  
   Pass `c.Request.Context()` (or request-scoped context) to all Firestore/Storage calls so timeouts and cancellation work.

6. **Subcollection paths**  
   `Collection("courseOfferings").Doc(offeringID).Collection("resources")` is correct. Do not put offeringId in the document body as a substitute for the path.

7. **Signed URLs for private buckets**  
   If the Storage bucket is private, the public URL we return will not work. Use `storage.SignedURL` with a service account key (SignBytes) or IAM-based signing to generate time-limited download URLs.

---

## Project Layout

```
college-resource-app/
├── config/           # Config (env)
├── firebase/         # Firebase App, Auth, Firestore, Storage init
├── handlers/         # HTTP handlers (Gin)
├── middleware/       # Auth (verify ID token), Role (teacher/student)
├── models/           # Shared structs (User, Subject, CourseOffering, Resource, etc.)
├── router/           # Route setup and grouping
├── services/         # Business logic (subject, offering, registration, resource)
├── main.go           # Wire dependencies, start server
├── go.mod
├── NOTES.md          # This file
└── README.md
```

---

## Environment

- `PORT`: Server port (default 8080).
- `FIREBASE_PROJECT_ID`: Firebase/Google Cloud project ID.
- `STORAGE_BUCKET`: GCS bucket name (e.g. `your-project.appspot.com`).
- `GOOGLE_APPLICATION_CREDENTIALS`: Path to service account JSON (optional if on GCE/Cloud Run).
