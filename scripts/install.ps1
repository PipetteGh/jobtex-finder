<#
.SYNOPSIS
  Jobtex-Finder - Automated Windows Self-Hosting Installer (Native Embedded PostgreSQL or Docker)
.DESCRIPTION
  By default, installs and runs Jobtex-Finder NATIVELY on Windows using the built-in
  Embedded PostgreSQL 16 database (NO Docker Desktop or WSL 2 required!).
  Pass -Docker (or -UseGHCR) if you explicitly prefer Docker Compose containers.
.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1
  powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1 -Docker -UseGHCR
#>
param(
    [switch]$Docker,
    [switch]$UseGHCR
)

$ErrorActionPreference = "Stop"

if ($UseGHCR) {
    $Docker = $true
}

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host "  Jobtex-Finder - Automated Windows Self-Hosting Installer" -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

function Refresh-InstallPath {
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
}

function Ensure-WindowsFirewallRules {
    param([string]$RootPath)
    $isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole(
        [Security.Principal.WindowsBuiltInRole]::Administrator
    )
    if (-not $isAdmin) {
        Write-Host "  [WARN] Not running as Administrator; skipping Windows Firewall rule creation." -ForegroundColor Yellow
        Write-Host "         (Re-run in an elevated PowerShell to open TCP ports 3000, 9387, 9388 for LAN/network access.)" -ForegroundColor DarkGray
        return
    }
    if (-not (Get-Command New-NetFirewallRule -ErrorAction SilentlyContinue)) {
        Write-Host "  [WARN] NetSecurity firewall cmdlets unavailable; skipping firewall rules." -ForegroundColor Yellow
        return
    }
    $portRules = @(
        @{ Name = "Jobtex-Finder Web UI (TCP 3000 In)";         Direction = "Inbound";  Port = 3000; Profile = "Any" },
        @{ Name = "Jobtex-Finder Web UI (TCP 3000 Out)";        Direction = "Outbound"; Port = 3000; Profile = "Any" },
        @{ Name = "Jobtex-Finder Backend API (TCP 9387 In)";    Direction = "Inbound";  Port = 9387; Profile = "Any" },
        @{ Name = "Jobtex-Finder Backend API (TCP 9387 Out)";   Direction = "Outbound"; Port = 9387; Profile = "Any" },
        @{ Name = "Jobtex-Finder Browser Service (TCP 9388 In)";Direction = "Inbound";  Port = 9388; Profile = "Domain,Private" },
        @{ Name = "Jobtex-Finder Browser Service (TCP 9388 Out)";Direction = "Outbound";Port = 9388; Profile = "Domain,Private" }
    )
    foreach ($r in $portRules) {
        try {
            $existing = Get-NetFirewallRule -DisplayName $r.Name -ErrorAction SilentlyContinue
            if (-not $existing) {
                New-NetFirewallRule -DisplayName $r.Name -Direction $r.Direction -Protocol TCP -LocalPort $r.Port -Action Allow -Profile $r.Profile -Enabled True | Out-Null
            }
        } catch {
            Write-Host "  [WARN] Could not add firewall rule '$($r.Name)': $($_.Exception.Message)" -ForegroundColor Yellow
        }
    }
    $backendExe = Join-Path $RootPath "backend\jobtex.exe"
    if (Test-Path $backendExe) {
        foreach ($dir in @("Inbound", "Outbound")) {
            $progRuleName = "Jobtex-Finder Backend Program ($dir)"
            try {
                $existing = Get-NetFirewallRule -DisplayName $progRuleName -ErrorAction SilentlyContinue
                if ($existing) { Remove-NetFirewallRule -DisplayName $progRuleName -ErrorAction SilentlyContinue }
                New-NetFirewallRule -DisplayName $progRuleName -Direction $dir -Program $backendExe -Action Allow -Profile Any -Enabled True | Out-Null
            } catch {}
        }
    }
    Write-Host "  [OK] Windows Firewall rules configured (TCP 3000, 9387, 9388 + jobtex.exe Inbound/Outbound)." -ForegroundColor Green
}

function Ensure-WingetPackage {
    param(
        [string]$CommandName,
        [string]$WingetId,
        [string]$DisplayName
    )
    Refresh-InstallPath
    if (Get-Command $CommandName -ErrorAction SilentlyContinue) {
        Write-Host "  [OK] $DisplayName is already installed." -ForegroundColor Green
        return
    }
    Write-Host "  -> $DisplayName not found. Installing via winget ($WingetId)..." -ForegroundColor Yellow
    if (-not (Get-Command winget -ErrorAction SilentlyContinue)) {
        throw "winget is not available on this Windows system. Please install $DisplayName manually and re-run this script."
    }
    winget install --id $WingetId --exact --accept-source-agreements --accept-package-agreements --silent
    Refresh-InstallPath
    if (-not (Get-Command $CommandName -ErrorAction SilentlyContinue)) {
        throw "$DisplayName was installed, but '$CommandName' is not on PATH yet. Please open a new PowerShell window and re-run .\scripts\install.ps1."
    }
    Write-Host "  [OK] $DisplayName installed." -ForegroundColor Green
}

if (-not $Docker) {
    # ==================================================================
    # NATIVE WINDOWS MODE (NO DOCKER DESKTOP REQUIRED!)
    # ==================================================================
    Write-Host "`n[1/6] Checking required native Windows tools (Git, Go, Node.js, Python 3)..." -ForegroundColor White
    Ensure-WingetPackage -CommandName "git" -WingetId "Git.Git" -DisplayName "Git"
    Ensure-WingetPackage -CommandName "go" -WingetId "GoLang.Go" -DisplayName "Go"
    Ensure-WingetPackage -CommandName "node" -WingetId "OpenJS.NodeJS.LTS" -DisplayName "Node.js LTS"
    if (-not (Get-Command python -ErrorAction SilentlyContinue) -and -not (Get-Command python3 -ErrorAction SilentlyContinue)) {
        Ensure-WingetPackage -CommandName "python" -WingetId "Python.Python.3.12" -DisplayName "Python 3"
    } else {
        Write-Host "  [OK] Python is already installed." -ForegroundColor Green
    }
    Write-Host "  -> Ensuring fast Python PDF extraction libraries (pymupdf, pypdf, pdfplumber) are installed..." -ForegroundColor Yellow
    try {
        python -m pip install --quiet --disable-pip-version-check pymupdf pypdf pdfplumber 2>$null | Out-Null
        Write-Host "  [OK] pymupdf, pypdf & pdfplumber ready for fast CV/LinkedIn PDF extraction." -ForegroundColor Green
    } catch {
        Write-Host "  [WARN] Could not install pymupdf/pypdf/pdfplumber automatically; built-in Go PDF extractor will be used." -ForegroundColor Yellow
    }

    Write-Host "`n[2/6] Preparing environment configuration (.env)..." -ForegroundColor White
    if (-not (Test-Path ".env") -and (Test-Path ".env.example")) {
        Copy-Item ".env.example" ".env"
        Write-Host "  -> Created .env from .env.example" -ForegroundColor Green
    } else {
        Write-Host "  [OK] Environment configuration ready." -ForegroundColor Green
    }

    Write-Host "`n[3/6] Stopping any running Jobtex services & building Go backend (Embedded PostgreSQL 16)..." -ForegroundColor White
    # Stop previously running local backend/frontend/browser-service so upgrades overwrite binaries & restart cleanly
    Get-Process -Name "jobtex" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    foreach ($p in @(3000, 9387, 9388)) {
        try {
            $conns = Get-NetTCPConnection -LocalPort $p -State Listen -ErrorAction SilentlyContinue
            foreach ($c in $conns) {
                if ($c.OwningProcess -and $c.OwningProcess -gt 4) {
                    Stop-Process -Id $c.OwningProcess -Force -ErrorAction SilentlyContinue
                }
            }
        } catch {}
    }
    Start-Sleep -Seconds 1

    Push-Location (Join-Path $RootDir "backend")
    try {
        go build -o jobtex.exe ./cmd/jobtex
        if ($LASTEXITCODE -ne 0) { throw "Go backend build failed." }
        Write-Host "  [OK] Built backend\jobtex.exe" -ForegroundColor Green
    } finally {
        Pop-Location
    }

    Write-Host "`n[4/6] Building Playwright browser-service & Next.js frontend..." -ForegroundColor White
    Push-Location (Join-Path $RootDir "browser-service")
    try {
        npm.cmd install --no-audit --no-fund
        if ($LASTEXITCODE -ne 0) { throw "browser-service npm install failed." }
        npm.cmd run build
        if ($LASTEXITCODE -ne 0) { throw "browser-service build failed." }
        Write-Host "  -> Ensuring Playwright Chromium browser is installed..." -ForegroundColor Yellow
        npx.cmd playwright install chromium
        Write-Host "  [OK] browser-service ready." -ForegroundColor Green
    } finally {
        Pop-Location
    }

    Push-Location (Join-Path $RootDir "frontend")
    try {
        $env:NEXT_PUBLIC_API_URL = "http://127.0.0.1:9387"
        npm.cmd install --no-audit --no-fund
        if ($LASTEXITCODE -ne 0) { throw "frontend npm install failed." }
        npm.cmd run build
        if ($LASTEXITCODE -ne 0) { throw "frontend build failed." }
        Write-Host "  [OK] frontend production build ready." -ForegroundColor Green
    } finally {
        Pop-Location
    }

    Write-Host "`n[5/6] Configuring Windows Firewall rules & automatic background startup on reboot..." -ForegroundColor White
    Ensure-WindowsFirewallRules -RootPath $RootDir
    $autostartScript = Join-Path $PSScriptRoot "enable-autostart.ps1"
    if (Test-Path $autostartScript) {
        try {
            & $autostartScript -Mode Local
        } catch {
            Write-Host "  [WARN] Could not auto-register startup task: $($_.Exception.Message)" -ForegroundColor Yellow
        }
    }

    Write-Host "`n[6/6] Starting Jobtex-Finder native services in the background..." -ForegroundColor White
    $bgScript = Join-Path $PSScriptRoot "run-background.ps1"
    & $bgScript -Mode Local

    Write-Host "  -> Waiting for backend & web UI to initialize..." -ForegroundColor Yellow
    $ready = $false
    for ($i = 0; $i -lt 30; $i++) {
        Start-Sleep -Seconds 2
        try {
            $resp = Invoke-WebRequest -Uri "http://127.0.0.1:9387/api/health" -UseBasicParsing -TimeoutSec 2 -ErrorAction Stop
            if ($resp.StatusCode -eq 200) { $ready = $true; break }
        } catch {}
    }
    if ($ready) {
        Write-Host "  [OK] Backend API & Embedded PostgreSQL 16 are online!" -ForegroundColor Green
    } else {
        Write-Host "  [WARN] Backend did not respond on http://127.0.0.1:9387/api/health within 60s." -ForegroundColor Yellow
        $errLog = Join-Path $RootDir "data\logs\backend.err.log"
        $outLog = Join-Path $RootDir "data\logs\backend.out.log"
        if ((Test-Path $errLog) -and ((Get-Item $errLog).Length -gt 0)) {
            Write-Host "  --- backend.err.log ---" -ForegroundColor Red
            Get-Content $errLog -Tail 25 | ForEach-Object { Write-Host "  $_" -ForegroundColor Red }
        }
        if ((Test-Path $outLog) -and ((Get-Item $outLog).Length -gt 0)) {
            Write-Host "  --- backend.out.log ---" -ForegroundColor Yellow
            Get-Content $outLog -Tail 15 | ForEach-Object { Write-Host "  $_" -ForegroundColor Yellow }
        }
    }

    Write-Host ""
    Write-Host "==================================================================" -ForegroundColor Green
    Write-Host "  Jobtex-Finder is now running natively on Windows (No Docker)!" -ForegroundColor Green
    Write-Host "==================================================================" -ForegroundColor Green
    Write-Host "  Web Interface       : http://localhost:3000"
    Write-Host "  Super Admin Console : http://localhost:3000/superadmin"
    Write-Host "  Backend API         : http://127.0.0.1:9387"
    Write-Host "  Logs Folder         : $(Join-Path $RootDir 'data\logs')"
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
    exit 0
}

# ==================================================================
# OPTIONAL DOCKER MODE (-Docker / -UseGHCR)
# ==================================================================
Write-Host "`n[1/6] Checking required Windows tools (curl, git, python)..." -ForegroundColor White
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

Write-Host "`n[2/6] Checking Docker Desktop & Docker Compose v2..." -ForegroundColor White
Ensure-WingetPackage -CommandName "docker" -WingetId "Docker.DockerDesktop" -DisplayName "Docker Desktop"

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
    throw "Docker Engine is not running yet. Please open Docker Desktop, wait until it shows 'Engine running', and re-run .\scripts\install.ps1 -Docker (or run .\scripts\install.ps1 without -Docker to run natively without Docker!)."
}
Write-Host "  [OK] Docker Engine is running." -ForegroundColor Green

Write-Host "`n[3/6] Verifying Docker Compose v2..." -ForegroundColor White
docker compose version
if ($LASTEXITCODE -ne 0) {
    throw "Docker Compose v2 is required. Please update Docker Desktop."
}

Write-Host "`n[4/6] Preparing environment configuration (.env)..." -ForegroundColor White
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

Write-Host "`n[6/6] Configuring Windows Firewall rules & automatic background startup on reboot..." -ForegroundColor White
Ensure-WindowsFirewallRules -RootPath $RootDir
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
Write-Host "  Jobtex-Finder is now running on Windows (Docker mode)!" -ForegroundColor Green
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
