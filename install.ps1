param(
    [string]$InstallDir = "$env:LOCALAPPDATA\fs-tool"
)

$ErrorActionPreference = "Stop"

$scriptPath = Split-Path -Parent $PSCommandPath
$exePath = Join-Path $scriptPath "fs.exe"

if (-not (Test-Path $exePath)) {
    Write-Host "✘ fs.exe not found next to install.ps1" -ForegroundColor Red
    exit 1
}

Write-Host "Installing fs-tool..." -ForegroundColor Cyan

if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}

Copy-Item $exePath -Destination (Join-Path $InstallDir "fs.exe") -Force

$currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($currentPath -notlike "*$InstallDir*") {
    $newPath = "$InstallDir;$currentPath"
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "✓ Added to PATH (User)" -ForegroundColor Green
} else {
    Write-Host "✓ Already in PATH" -ForegroundColor Green
}

Write-Host ""
Write-Host "✓ fs-tool installed!" -ForegroundColor Green
Write-Host "  Location: $InstallDir" -ForegroundColor Gray
Write-Host ""
Write-Host "  Run 'fs' from any terminal to use it." -ForegroundColor Cyan
Write-Host "  Restart your terminal or run:" -ForegroundColor Gray
Write-Host "    \$env:Path = [Environment]::GetEnvironmentVariable('Path','User') + ';' + [Environment]::GetEnvironmentVariable('Path','Machine')" -ForegroundColor Gray
Write-Host ""
Write-Host "  Then: fs .   (for existing project)" -ForegroundColor Cyan
Write-Host "  Or:   fs my_project" -ForegroundColor Cyan
