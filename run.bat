@echo off
REM Run the college resource app. Requires Go installed and service-account.json in this folder.
where go >nul 2>&1
if %ERRORLEVEL% neq 0 (
  echo Go is not installed or not in PATH.
  echo.
  echo Install Go on Windows:
  echo   1. Download: https://go.dev/dl/  ^(choose "Microsoft Windows" .msi^)
  echo   2. Run the installer ^(default: C:\Program Files\Go^)
  echo   3. Close and reopen the terminal, then run: go run .
  echo.
  pause
  exit /b 1
)
if not exist "service-account.json" (
  echo service-account.json not found in this folder. Add your Firebase service account key here.
  pause
  exit /b 1
)
go run .
pause
