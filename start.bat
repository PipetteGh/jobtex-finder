@echo off
setlocal
title Jobtex-Finder Local Stack

echo ============================================================
echo   Jobtex-Finder - Autonomous Multi-Agent Job Discovery
echo ============================================================

set "ROOT=%~dp0"
set "JOBTEX_EMBEDDED_PG=true"
set "JOBTEX_LISTEN_ADDR=127.0.0.1:9387"
set "JOBTEX_BROWSER_SERVICE_URL=http://127.0.0.1:9388"
set "JOBTEX_SKILL_DIR=%ROOT%skills"
set "JOBTEX_DATA_DIR=%ROOT%data"
set "JOBTEX_KEY_DIR=%ROOT%keys"
set "BROWSER_PORT=9388"
set "NEXT_PUBLIC_API_URL=http://127.0.0.1:9387"

echo [1/3] Starting Playwright Browser Service on http://127.0.0.1:9388 ...
start "Jobtex Browser Service" /D "%ROOT%browser-service" cmd /k "npm.cmd run build && node dist/index.js"

echo [2/3] Starting Go Autonomous Engine (Embedded PostgreSQL 16) on http://127.0.0.1:9387 ...
start "Jobtex Core Engine" /D "%ROOT%backend" cmd /k "go run ./cmd/jobtex"

echo [3/3] Starting Next.js Control Center on http://localhost:3000 ...
start "Jobtex Frontend UI" /D "%ROOT%frontend" cmd /k "npm.cmd run dev"

echo.
echo All 3 Jobtex-Finder services launched in separate console windows.
echo Open http://localhost:3000 once startup logs report Ready.
echo.
echo ============================================================
echo   SUPER ADMIN CREDENTIALS (Restricted to /superadmin)
echo     Username : admin  (or admin@jobtex.local)
echo     Password : Pa$$@w0rd
echo ============================================================
endlocal
