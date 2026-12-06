<#
.SYNOPSIS
  Registers (or removes) Jobtex-Finder as an automatic background service on Windows reboot/logon.
.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\scripts\enable-autostart.ps1 -Mode Docker
  powershell -ExecutionPolicy Bypass -File .\scripts\enable-autostart.ps1 -Mode Local
  powershell -ExecutionPolicy Bypass -File .\scripts\enable-autostart.ps1 -Disable
#>
param(
    [ValidateSet("Docker", "Local")]
    [string]$Mode = "Docker",
    [switch]$UseGHCR,
    [switch]$Disable
)

$ErrorActionPreference = "Stop"
$TaskName = "Jobtex-Finder-Autostart"

if ($Disable) {
    if (Get-ScheduledTask -TaskName $TaskName -ErrorAction SilentlyContinue) {
        Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false
        Write-Host "[OK] Removed Windows background auto-start task '$TaskName'." -ForegroundColor Green
    } else {
        Write-Host "[INFO] Task '$TaskName' is not currently registered." -ForegroundColor Yellow
    }
    exit 0
}

$ScriptPath = Join-Path $PSScriptRoot "run-background.ps1"
if (-not (Test-Path $ScriptPath)) {
    throw "Missing launcher script: $ScriptPath"
}

$argList = "-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File `"$ScriptPath`" -Mode $Mode"
if ($UseGHCR) {
    $argList += " -UseGHCR"
}

$action = New-ScheduledTaskAction -Execute "powershell.exe" -Argument $argList
$settings = New-ScheduledTaskSettingsSet `
    -AllowStartIfOnBatteries `
    -DontStopIfGoingOnBatteries `
    -StartWhenAvailable `
    -RestartCount 3 `
    -RestartInterval (New-TimeSpan -Minutes 1) `
    -ExecutionTimeLimit ([TimeSpan]::Zero)

# Use AtStartup (runs even before login) if elevated as Administrator; otherwise AtLogOn for current user
$isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole(
    [Security.Principal.WindowsBuiltInRole]::Administrator
)

if ($isAdmin) {
    $trigger = New-ScheduledTaskTrigger -AtStartup
    $principal = New-ScheduledTaskPrincipal -UserId $env:USERNAME -LogonType S4U -RunLevel Highest
    Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger $trigger -Settings $settings -Principal $principal -Force | Out-Null
    Write-Host "[OK] Registered Windows boot service '$TaskName' (AtStartup, background, Mode=$Mode)." -ForegroundColor Green
} else {
    $trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
    Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
    Write-Host "[OK] Registered Windows background auto-start task '$TaskName' (AtLogOn for $env:USERNAME, Mode=$Mode)." -ForegroundColor Green
    Write-Host "     (Tip: Re-run from an Administrator PowerShell to trigger at system boot before login.)" -ForegroundColor DarkGray
}
