<#
.SYNOPSIS
  Jobtex-Finder - Zero-Prerequisite Windows One-Line Bootstrap Installer (Native, No Docker Required)
.DESCRIPTION
  Run on ANY fresh Windows 10/11 PC:
    Native Windows install (default - uses built-in Embedded PostgreSQL 16, NO Docker Desktop required):
      irm https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.ps1 | iex

    Optional Docker mode (if you explicitly prefer Docker Desktop + GHCR containers):
      $env:JOBTEX_USE_DOCKER="1"; irm https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.ps1 | iex

    Private repo (set a GitHub Personal Access Token):
      $env:GITHUB_TOKEN="ghp_xxx"; irm -Headers @{Authorization="token $env:GITHUB_TOKEN"} https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.ps1 | iex
#>
$ErrorActionPreference = "Stop"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host "  Jobtex-Finder - Zero-Prerequisite Windows Installer" -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

$UseDocker = ($env:JOBTEX_USE_DOCKER -eq "1")

function Refresh-SessionPath {
    $machine = [System.Environment]::GetEnvironmentVariable("Path", "Machine")
    $user = [System.Environment]::GetEnvironmentVariable("Path", "User")
    $extra = @(
        "$env:ProgramFiles\Git\cmd",
        "$env:ProgramFiles\Go\bin",
        "$env:ProgramFiles\nodejs",
        "$env:ProgramFiles\Docker\Docker\resources\bin",
        "$env:LocalAppData\Programs\Python\Python312",
        "$env:LocalAppData\Programs\Python\Python312\Scripts",
        "$env:LocalAppData\Programs\Python\Python311",
        "$env:LocalAppData\Programs\Python\Python311\Scripts"
    ) | Where-Object { Test-Path $_ }
    $env:Path = (@($machine, $user) + $extra) -join ";"
}

function Install-MissingTool {
    param(
        [string]$Cmd,
        [string]$WingetId,
        [string]$Label
    )
    Refresh-SessionPath
    if (Get-Command $Cmd -ErrorAction SilentlyContinue) {
        Write-Host "  [OK] $Label already installed." -ForegroundColor Green
        return $true
    }
    Write-Host "  -> $Label not found. Installing automatically..." -ForegroundColor Yellow
    if (Get-Command winget -ErrorAction SilentlyContinue) {
        winget install --id $WingetId --exact --accept-source-agreements --accept-package-agreements --silent
        Refresh-SessionPath
        if (Get-Command $Cmd -ErrorAction SilentlyContinue) {
            Write-Host "  [OK] $Label installed." -ForegroundColor Green
            return $true
        }
    } elseif (Get-Command choco -ErrorAction SilentlyContinue) {
        $chocoMap = @{
            "Git.Git"            = "git"
            "GoLang.Go"          = "golang"
            "OpenJS.NodeJS.LTS"  = "nodejs-lts"
            "Python.Python.3.12" = "python"
            "Docker.DockerDesktop" = "docker-desktop"
        }
        if ($chocoMap.ContainsKey($WingetId)) {
            choco install $chocoMap[$WingetId] -y
            Refresh-SessionPath
            if (Get-Command $Cmd -ErrorAction SilentlyContinue) {
                Write-Host "  [OK] $Label installed." -ForegroundColor Green
                return $true
            }
        }
    }
    Write-Host "  [WARN] $Label installed or pending PATH reload." -ForegroundColor Yellow
    return $false
}

if ($UseDocker) {
    Write-Host "`n[1/3] Checking & installing Windows dependencies (Docker mode: Git, Python 3, Docker Desktop)..." -ForegroundColor White
    $hasGit = Install-MissingTool -Cmd "git" -WingetId "Git.Git" -Label "Git"
    Install-MissingTool -Cmd "python" -WingetId "Python.Python.3.12" -Label "Python 3" | Out-Null
    Install-MissingTool -Cmd "docker" -WingetId "Docker.DockerDesktop" -Label "Docker Desktop" | Out-Null
} else {
    Write-Host "`n[1/3] Checking & installing native Windows dependencies (No Docker required: Git, Go, Node.js, Python 3)..." -ForegroundColor White
    $hasGit = Install-MissingTool -Cmd "git" -WingetId "Git.Git" -Label "Git"
    Install-MissingTool -Cmd "go" -WingetId "GoLang.Go" -Label "Go" | Out-Null
    Install-MissingTool -Cmd "node" -WingetId "OpenJS.NodeJS.LTS" -Label "Node.js LTS" | Out-Null
    Install-MissingTool -Cmd "python" -WingetId "Python.Python.3.12" -Label "Python 3" | Out-Null
}

$InstallDir = Join-Path $HOME "jobtex-finder"
$Token = $env:GITHUB_TOKEN
$CloneUrl = if ($Token) {
    "https://x-access-token:$Token@github.com/PipetteGh/jobtex-finder.git"
} else {
    "https://github.com/PipetteGh/jobtex-finder.git"
}

Write-Host "`n[2/3] Fetching Jobtex-Finder into $InstallDir ..." -ForegroundColor White

if (Test-Path (Join-Path $InstallDir ".git")) {
    if ($hasGit) {
        Set-Location $InstallDir
        git pull origin main
    }
} elseif ($hasGit) {
    git clone $CloneUrl $InstallDir
} else {
    Write-Host "  -> Downloading Jobtex-Finder archive directly from GitHub (no git required)..." -ForegroundColor Yellow
    $zipPath = Join-Path $env:TEMP "jobtex-finder-main.zip"
    $extractTmp = Join-Path $env:TEMP "jobtex-finder-extract"
    $dlHeaders = @{}
    if ($Token) { $dlHeaders["Authorization"] = "token $Token" }
    Invoke-WebRequest -Uri "https://github.com/PipetteGh/jobtex-finder/archive/refs/heads/main.zip" -Headers $dlHeaders -OutFile $zipPath -UseBasicParsing
    if (Test-Path $extractTmp) { Remove-Item -Recurse -Force $extractTmp }
    Expand-Archive -Path $zipPath -DestinationPath $extractTmp -Force
    if (-not (Test-Path $InstallDir)) { New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null }
    Copy-Item -Path (Join-Path $extractTmp "jobtex-finder-main\*") -Destination $InstallDir -Recurse -Force
    Remove-Item -Force $zipPath -ErrorAction SilentlyContinue
    Remove-Item -Recurse -Force $extractTmp -ErrorAction SilentlyContinue
    Write-Host "  [OK] Extracted Jobtex-Finder to $InstallDir" -ForegroundColor Green
}

if ($UseDocker -and $Token -and (Get-Command docker -ErrorAction SilentlyContinue)) {
    $Token | docker login ghcr.io -u PipetteGh --password-stdin 2>$null | Out-Null
}

Set-Location $InstallDir
$installScript = Join-Path $InstallDir "scripts\install.ps1"
if ($UseDocker) {
    Write-Host "`n[3/3] Launching Jobtex-Finder Docker installer (GHCR images + auto-start on reboot)..." -ForegroundColor White
    if ($env:JOBTEX_BUILD_LOCAL -eq "1") {
        & $installScript -Docker
    } else {
        & $installScript -Docker -UseGHCR
    }
} else {
    Write-Host "`n[3/3] Launching Jobtex-Finder Native Windows installer (Embedded PostgreSQL 16 + auto-start on reboot)..." -ForegroundColor White
    & $installScript
}
