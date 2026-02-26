# Firebase & Google Cloud Setup Guide

You need to configure a few things in Firebase and Google Cloud so the Go backend can run.

---

## 1. Create a Firebase project

1. Go to [Firebase Console](https://console.firebase.google.com/).
2. Click **Add project** (or use an existing one).
3. Follow the wizard (Google Analytics is optional).
4. Note your **Project ID** (e.g. `my-college-app`) — you’ll use it as `FIREBASE_PROJECT_ID`.

---

## 2. Enable Firebase Authentication

The backend verifies **Firebase ID tokens** from the frontend. You only need to enable Auth; the frontend will sign in and send the token.

1. In Firebase Console: **Build → Authentication**.
2. Click **Get started**.
3. Under **Sign-in method**, enable at least one provider (e.g. **Email/Password** or **Google**).
4. No extra config is required in the backend for this step.

---

## 3. Create Firestore database

1. In Firebase Console: **Build → Firestore Database**.
2. Click **Create database**.
3. Choose **Start in production mode** (we use backend security; you can lock rules to “deny all” for client access if only the backend writes).
4. Pick a location (e.g. `us-central1`) and confirm.

**Optional – security rules (if the frontend also talks to Firestore):**  
If only your Go backend uses Firestore, you can keep rules strict. Example (adjust as needed):

```
rules_version = '2';
service cloud.firestore {
  match /databases/{database}/documents {
    // Backend uses Admin SDK and bypasses rules. These apply to client SDK.
    match /users/{userId} {
      allow read, write: if request.auth != null && request.auth.uid == userId;
    }
    match /subjects/{id} { allow read: if request.auth != null; allow write: if false; }
    match /courseOfferings/{id} {
      allow read: if request.auth != null;
      allow write: if false;
      match /registrations/{sid} { allow read, write: if request.auth != null; }
      match /resources/{rid} { allow read: if request.auth != null; allow write: if false; }
    }
  }
}
```

**Indexes:**  
When you first use “list resources” (order by `createdAt`), Firestore may show an error with a link to create the required index. Use that link to auto-create it. You can also add indexes in **Firestore → Indexes** if needed.

---

## 4. Firebase Storage (or Google Cloud Storage bucket)

Your code uses **Google Cloud Storage** with path `course-resources/{offeringId}/{resourceId}.pdf`. Firebase projects have a default bucket: `{projectId}.appspot.com`.

1. In Firebase Console: **Build → Storage**.
2. Click **Get started**.
3. Use default bucket (`your-project-id.appspot.com`) or create another — that bucket name is your **STORAGE_BUCKET**.
4. Choose a location (same as Firestore is simpler).
5. Set security rules as needed (e.g. only allow read/write for authenticated users, or rely on backend-only access via service account).

If the bucket is **private** (default): the backend can read/write with a service account; the `fileURL` in the code is a public URL and won’t work for downloads. For private buckets you’d add signed URL generation (see NOTES.md). For testing you can make the bucket public or use a separate “public” bucket.

---

## 5. Service account key (for the Go backend)

The backend uses a **service account** to access Firestore, Storage, and Firebase Auth (verify tokens).

1. In Firebase Console: **Project settings** (gear) → **Service accounts**.
2. Click **Generate new private key** (creates a JSON key for the “Firebase Admin SDK” service account).
3. Save the JSON file in your project folder as **service-account.json** (the app is configured to load this path). Do not commit it to git (it’s in `.gitignore`).

That service account has access to Firestore and Storage in your project. Firebase Auth verification works with the same project; no extra key is needed for token verification.

---

## 6. User documents in Firestore (backend-only)

The backend **creates user documents automatically**. You do not need to create them in the Firebase Console.

- On the first authenticated request, **EnsureUser** middleware runs: if `users/{userId}` does not exist, it fetches the user from Firebase Auth (email, display name) and creates a Firestore document with default **role** `"student"`.
- To set a user as **teacher**, the frontend (or you) calls **PATCH /users/me** with body `{"role": "teacher"}` (and optionally `name`, `department`). Requires a valid Bearer token.

---

## 7. Configuration (hardcoded for local dev)

The app uses **hardcoded config** (no environment variables required for now):

| Setting | Value (in code) |
|--------|------------------|
| Project ID | Set via `FIREBASE_PROJECT` env (see `.env.example`) |
| Storage bucket | Set via `STORAGE_BUCKET` env |
| Credentials file | `service-account.json` (or `CREDENTIALS_PATH`) in the project root |
| Port | `8080` |

Place your Firebase service account JSON in the project folder and name it **service-account.json**. Then run:

```bash
go run .
```

To change project or bucket later, edit `config/config.go`.

---

## 8. Quick checklist

- [ ] Firebase project created; set `FIREBASE_PROJECT` in `.env` (see `.env.example`).
- [ ] Authentication enabled (at least one sign-in method).
- [ ] Firestore database created (production mode is fine).
- [ ] Storage default bucket created; set `STORAGE_BUCKET` in `.env`.
- [ ] Service account key JSON downloaded and saved as **service-account.json** in the project folder.
- [ ] Run `go run .` from the project folder.

User documents are created by the backend on first login. Use **PATCH /users/me** with `{"role": "teacher"}` to make a user a teacher.
