# Install Go on Windows (to run this app)

The error **'go' is not recognized** means Go is not installed or not in your PATH.

## Steps

1. **Download Go**
   - Open: **https://go.dev/dl/**
   - Download the **Windows installer** (e.g. `go1.21.x.windows-amd64.msi`).

2. **Install**
   - Run the `.msi` file.
   - Use the default location (`C:\Program Files\Go`).
   - The installer adds Go to your **user PATH** automatically.

3. **Restart the terminal**
   - Close all Cursor/terminal windows and open a new one (so the new PATH is loaded).

4. **Configure environment**
   - Copy `.env.example` to `.env` and set `FIREBASE_PROJECT`, `STORAGE_BUCKET`, and optionally `CREDENTIALS_PATH`.
   - Or set env vars in the terminal before running (e.g. `$env:FIREBASE_PROJECT="your-project"; $env:STORAGE_BUCKET="your-bucket"` in PowerShell).

5. **Run the app**
   - In a terminal, go to the project folder and run the app.
   - **CMD (Command Prompt):**
     ```cmd
     cd c:\Users\sanja\Downloads\resource
     go run .
     ```
   - **PowerShell** (use semicolon, not `&&`):
     ```powershell
     cd c:\Users\sanja\Downloads\resource; go run .
     ```
   - Or double‑click **run.bat** in the project folder (it will prompt you if Go is missing).
   - **Note:** The first time you run `go run .`, Go will download dependencies; this can take a minute or two.

6. **Check**
   - You should see the server start (e.g. listening on `:8080`).
   - Open `http://localhost:8080/health` in a browser; you should get `{"status":"ok"}`.

7. **Test UI** (optional)
   - Open **http://localhost:8080/** in a browser to use the simple test UI.
   - In the UI: paste your Firebase web app config (from Firebase Console → Project settings → Your apps), sign in with email/password, set your role (teacher or student), then try creating subjects, offerings, registering, and uploading resources.

If you already installed Go and the terminal still says "not recognized", use a **new** terminal window so it picks up the updated PATH.

**PowerShell users:** If you see *"The token '&&' is not a valid statement separator"*, you are using CMD-style syntax in PowerShell. Use a semicolon instead: `cd c:\Users\sanja\Downloads\resource; go run .`

---

### "The specified bucket does not exist" when uploading a file

The app stores uploaded files (PDFs, etc.) in **Google Cloud Storage**. The bucket must exist in your Firebase/Google Cloud project.

1. **Create the default bucket**
   - Open [Firebase Console](https://console.firebase.google.com/) → your project.
   - Go to **Build → Storage**.
   - Click **Get started** and complete the setup (choose location, rules). This creates the default bucket `{project-id}.appspot.com`.

2. **If your bucket has a different name**
   - Set the `STORAGE_BUCKET` environment variable to the exact bucket name before running the app.
   - Example (PowerShell): `$env:STORAGE_BUCKET="your-project-id.appspot.com"; go run .`
   - You can find the bucket name in Firebase Console → **Build → Storage** (shown at the top).

3. **Private bucket (Access denied when opening PDFs)**  
   - The app now generates **signed URLs** for downloads, so Open/Download in the test UI works even when the bucket is private. Restart the backend after pulling the latest code.
