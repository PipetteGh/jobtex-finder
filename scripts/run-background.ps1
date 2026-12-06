<#
.SYNOPSIS
  Runs Jobtex-Finder silently in the background (invoked at reboot/logon by Windows Task Scheduler or install.ps1).
#>
param(
    [ValidateSet("Docker", "Local")]
    [string]$Mode = "Local",
    [switch]$UseGHCR
)

$ErrorActionPreference = "SilentlyContinue"
$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

# Ensure Machine + User PATH (plus common Go/Node/Python dirs) are loaded even in non-interactive boot sessions
$extraPaths = @(
    "$env:ProgramFiles\Git\cmd",
    "$env:ProgramFiles\Go\bin",
    "$env:ProgramFiles\nodejs",
    "$env:ProgramFiles\Docker\Docker\resources\bin",
    "$env:LocalAppData\Programs\Python\Python312",
    "$env:LocalAppData\Programs\Python\Python312\Scripts",
    "$env:LocalAppData\Programs\Python\Python311",
    "$env:LocalAppData\Programs\Python\Python311\Scripts"
) | Where-Object { Test-Path $_ }
$env:Path = (@(
    [System.Environment]::GetEnvironmentVariable("Path", "Machine"),
    [System.Environment]::GetEnvironmentVariable("Path", "User")
) + $extraPaths) -join ";"

$LogDir = Join-Path $RootDir "data\logs"
New-Item -ItemType Directory -Force -Path $LogDir | Out-Null

function Test-PortListening {
    param([int]$Port)
    try {
        $conn = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue
        return ($null -ne $conn)
    } catch {
        return $false
    }
}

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

# Local (Native Windows - No Docker) silent background services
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

# 2. Playwright Browser Service (port 9388)
$browserEntry = Join-Path $RootDir "browser-service\dist\index.js"
if ((Test-Path $browserEntry) -and -not (Test-PortListening -Port 9388)) {
    Start-Process -FilePath "node" -ArgumentList "`"$browserEntry`"" `
        -WorkingDirectory (Join-Path $RootDir "browser-service") -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $LogDir "browser.out.log") `
        -RedirectStandardError (Join-Path $LogDir "browser.err.log")
}

# 3. Go Backend + Embedded PostgreSQL 16 (port 9387)
$backendExe = Join-Path $RootDir "backend\jobtex.exe"
if ((Test-Path $backendExe) -and -not (Test-PortListening -Port 9387)) {
    Start-Process -FilePath $backendExe `
        -WorkingDirectory (Join-Path $RootDir "backend") -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $LogDir "backend.out.log") `
        -RedirectStandardError (Join-Path $LogDir "backend.err.log")
}

# 4. Next.js Frontend (port 3000 - production build if present, else dev)
$nextCmd = Join-Path $RootDir "frontend\node_modules\.bin\next.cmd"
if ((Test-Path $nextCmd) -and -not (Test-PortListening -Port 3000)) {
    $nextMode = if (Test-Path (Join-Path $RootDir "frontend\.next\BUILD_ID")) { "start" } else { "dev" }
    Start-Process -FilePath "cmd.exe" -ArgumentList "/c", "`"$nextCmd`" $nextMode -p 3000" `
        -WorkingDirectory (Join-Path $RootDir "frontend") -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $LogDir "frontend.out.log") `
        -RedirectStandardError (Join-Path $LogDir "frontend.err.log")
}
