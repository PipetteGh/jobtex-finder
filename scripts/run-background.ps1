<#
.SYNOPSIS
  Runs Jobtex-Finder silently in the background (invoked at reboot/logon by Windows Task Scheduler).
#>
param(
    [ValidateSet("Docker", "Local")]
    [string]$Mode = "Docker",
    [switch]$UseGHCR
)

$ErrorActionPreference = "SilentlyContinue"
$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

$LogDir = Join-Path $RootDir "data\logs"
New-Item -ItemType Directory -Force -Path $LogDir | Out-Null

if ($Mode -eq "Docker") {
    $desktopExe = "$env:ProgramFiles\Docker\Docker\Docker Desktop.exe"
    $ready = $false
    for ($i = 0; $i -lt 45; $i++) {
        docker info 2>$null | Out-Null
        if ($LASTEXITCODE -eq 0) { $ready = $true; break }
        if ($i -eq 0 -and (Test-Path $desktopExe)) {
            Start-Process $desktopExe -WindowStyle Minimized
        }
        Start-Sleep -Seconds 2
    }
    if ($ready) {
        if ($UseGHCR -and (Test-Path "docker-compose.ghcr.yml")) {
            docker compose -f docker-compose.ghcr.yml up -d *>> (Join-Path $LogDir "docker-autostart.log")
        } else {
            docker compose up -d *>> (Join-Path $LogDir "docker-autostart.log")
        }
    }
    exit 0
}

# Local (non-Docker) silent background services
$env:JOBTEX_DATA_DIR = Join-Path $RootDir "data"
$env:JOBTEX_KEY_DIR = Join-Path $RootDir "keys"
$env:JOBTEX_SKILL_DIR = Join-Path $RootDir "skills"
$env:JOBTEX_EMBEDDED_PG = "true"
$env:JOBTEX_LISTEN_ADDR = "127.0.0.1:9387"
$env:JOBTEX_BROWSER_SERVICE_URL = "http://127.0.0.1:9388"
$env:BROWSER_PORT = "9388"
$env:NEXT_PUBLIC_API_URL = "http://127.0.0.1:9387"

# 1. Camoufox stealth bridge (if present)
$bridgeScript = Join-Path $RootDir "browser-service\camoufox_bridge.py"
if ((Test-Path $bridgeScript) -and (Get-Command python -ErrorAction SilentlyContinue)) {
    Start-Process -FilePath "python" -ArgumentList "-u", "`"$bridgeScript`"", "--mode", "server" `
        -WorkingDirectory (Join-Path $RootDir "browser-service") -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $LogDir "camoufox.out.log") `
        -RedirectStandardError (Join-Path $LogDir "camoufox.err.log")
}

# 2. Playwright Browser Service
$browserEntry = Join-Path $RootDir "browser-service\dist\index.js"
if (Test-Path $browserEntry) {
    Start-Process -FilePath "node" -ArgumentList "`"$browserEntry`"" `
        -WorkingDirectory (Join-Path $RootDir "browser-service") -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $LogDir "browser.out.log") `
        -RedirectStandardError (Join-Path $LogDir "browser.err.log")
}

# 3. Go Backend + Embedded PostgreSQL
$backendExe = Join-Path $RootDir "backend\jobtex.exe"
if (Test-Path $backendExe) {
    Start-Process -FilePath $backendExe `
        -WorkingDirectory (Join-Path $RootDir "backend") -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $LogDir "backend.out.log") `
        -RedirectStandardError (Join-Path $LogDir "backend.err.log")
}

# 4. Next.js Frontend
$nextCmd = Join-Path $RootDir "frontend\node_modules\.bin\next.cmd"
if (Test-Path $nextCmd) {
    Start-Process -FilePath "cmd.exe" -ArgumentList "/c", "`"$nextCmd`" dev -p 3000" `
        -WorkingDirectory (Join-Path $RootDir "frontend") -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $LogDir "frontend.out.log") `
        -RedirectStandardError (Join-Path $LogDir "frontend.err.log")
}
