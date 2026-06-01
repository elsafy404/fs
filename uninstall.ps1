param(
    [string]$InstallDir = "$env:LOCALAPPDATA\fs-tool"
)

$ErrorActionPreference = "Stop"

Write-Host "Uninstalling fs-tool..." -ForegroundColor Yellow

if (Test-Path $InstallDir) {
    Remove-Item -Recurse -Force $InstallDir
    Write-Host "✓ Removed $InstallDir" -ForegroundColor Green
}

$currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($currentPath -like "*$InstallDir*") {
    $newPath = ($currentPath -split ';' | Where-Object { $_ -ne $InstallDir }) -join ';'
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "✓ Removed from PATH" -ForegroundColor Green
}

Write-Host ""
Write-Host "✓ fs-tool uninstalled." -ForegroundColor Green
