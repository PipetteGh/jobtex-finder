<#
.SYNOPSIS
  Jobtex-Finder — Automated Windows Self-Hosting Installer (Docker Compose)
.DESCRIPTION
  Checks for and installs missing prerequisites (Git, Python 3, Docker Desktop)
  via winget, prepares .env, starts the Jobtex-Finder Docker stack on port 9387,
  and displays the default Super Admin credentials.
.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1
  powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1 -UseGHCR
#>
param(
    [switch]$UseGHCR
)

$ErrorActionPreference = "Stop"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host "  Jobtex-Finder — Automated Windows Self-Hosting Installer" -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

function Ensure-WingetPackage {
    param(
        [string]$CommandName,
        [string]$WingetId,
        [string]$DisplayName
    )
    if (Get-Command $CommandName -ErrorAction SilentlyContinue) {
        Write-Host "  [OK] $DisplayName is already installed." -ForegroundColor Green
        return
    }
    Write-Host "  -> $DisplayName not found. Installing via winget ($WingetId)..." -ForegroundColor Yellow
    if (-not (Get-Command winget -ErrorAction SilentlyContinue)) {
        throw "winget is not available on this Windows system. Please install $DisplayName manually and re-run this script."
    }
    winget install --id $WingetId --exact --accept-source-agreements --accept-package-agreements --silent
    # Refresh PATH in current session including common Windows install locations
    $extraPaths = @(
        "$env:ProgramFiles\Git\cmd",
        "$env:ProgramFiles\Docker\Docker\resources\bin",
        "$env:LocalAppData\Programs\Python\Python312",
        "$env:LocalAppData\Programs\Python\Python312\Scripts"
    ) | Where-Object { Test-Path $_ }
    $env:Path = (@(
        [System.Environment]::GetEnvironmentVariable("Path", "Machine"),
        [System.Environment]::GetEnvironmentVariable("Path", "User")
    ) + $extraPaths) -join ";"
}

Write-Host "`n[1/5] Checking required Windows tools (curl, git, python)..." -ForegroundColor White
if (-not (Get-Command curl.exe -ErrorAction SilentlyContinue)) {
    Ensure-WingetPackage -CommandName "curl.exe" -WingetId "cURL.cURL" -DisplayName "cURL"
} else {
    Write-Host "  [OK] curl.exe is already installed." -ForegroundColor Green
}
Ensure-WingetPackage -CommandName "git" -WingetId "Git.Git" -DisplayName "Git"
if (-not (Get-Command python -ErrorAction SilentlyContinue) -and -not (Get-Command python3 -ErrorAction SilentlyContinue)) {
    Ensure-WingetPackage -CommandName "python" -WingetId "Python.Python.3.12" -DisplayName "Python 3"
} else {
    Write-Host "  [OK] Python is already installed." -ForegroundColor Green
}

Write-Host "`n[2/5] Checking Docker Desktop & Docker Compose v2..." -ForegroundColor White
Ensure-WingetPackage -CommandName "docker" -WingetId "Docker.DockerDesktop" -DisplayName "Docker Desktop"

# Start Docker Desktop if the daemon is not yet responding
$dockerReady = $false
try {
    docker info 2>$null | Out-Null
    if ($LASTEXITCODE -eq 0) { $dockerReady = $true }
} catch {}

if (-not $dockerReady) {
    $desktopExe = "$env:ProgramFiles\Docker\Docker\Docker Desktop.exe"
    if (Test-Path $desktopExe) {
        Write-Host "  -> Starting Docker Desktop and waiting for Docker engine..." -ForegroundColor Yellow
        Start-Process $desktopExe
        for ($i = 0; $i -lt 45; $i++) {
            Start-Sleep -Seconds 2
            docker info 2>$null | Out-Null
            if ($LASTEXITCODE -eq 0) { $dockerReady = $true; break }
        }
    }
}
if (-not $dockerReady) {
    throw "Docker Engine is not running yet. Please open Docker Desktop, wait until it shows 'Engine running', and re-run .\scripts\install.ps1."
}
Write-Host "  [OK] Docker Engine is running." -ForegroundColor Green

Write-Host "`n[3/5] Verifying Docker Compose v2..." -ForegroundColor White
docker compose version
if ($LASTEXITCODE -ne 0) {
    throw "Docker Compose v2 is required. Please update Docker Desktop."
}

Write-Host "`n[4/5] Preparing environment configuration (.env)..." -ForegroundColor White
if (-not (Test-Path ".env") -and (Test-Path ".env.example")) {
    Copy-Item ".env.example" ".env"
    Write-Host "  -> Created .env from .env.example" -ForegroundColor Green
}

Write-Host "`n[5/6] Starting Jobtex-Finder Docker stack..." -ForegroundColor White
if ($UseGHCR -and (Test-Path "docker-compose.ghcr.yml")) {
    docker compose -f docker-compose.ghcr.yml pull
    docker compose -f docker-compose.ghcr.yml up -d
} else {
    docker compose up -d --build
}

Write-Host "`n[6/6] Enabling automatic background startup on Windows reboot..." -ForegroundColor White
$autostartScript = Join-Path $PSScriptRoot "enable-autostart.ps1"
if (Test-Path $autostartScript) {
    try {
        if ($UseGHCR) {
            & $autostartScript -Mode Docker -UseGHCR
        } else {
            & $autostartScript -Mode Docker
        }
    } catch {
        Write-Host "  [WARN] Could not auto-register startup task: $($_.Exception.Message)" -ForegroundColor Yellow
    }
}

Write-Host ""
Write-Host "==================================================================" -ForegroundColor Green
Write-Host "  Jobtex-Finder is now running on Windows!" -ForegroundColor Green
Write-Host "==================================================================" -ForegroundColor Green
Write-Host "  Web Interface       : http://localhost:9387"
Write-Host "  Super Admin Console : http://localhost:9387/superadmin"
Write-Host ""
Write-Host "  DEFAULT SUPER ADMIN CREDENTIALS (Save these safely!):" -ForegroundColor Yellow
Write-Host "    Username : admin"
Write-Host "    Email    : admin@jobtex.local"
Write-Host '    Password : Pa$$@w0rd'
Write-Host ""
Write-Host "  NOTE: Super Admin features (user stats, CVs, LLM API keys,"
Write-Host "        Google/Gmail status, and ipwho.is visitor logs) are"
Write-Host "        strictly restricted to the Super Admin role."
Write-Host "==================================================================" -ForegroundColor Green
