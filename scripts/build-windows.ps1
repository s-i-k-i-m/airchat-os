$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

$WinDist = Join-Path $Root "dist\windows"
New-Item -ItemType Directory -Force -Path $WinDist | Out-Null

Write-Host "==> Building Windows 64-bit (AirChat-Windows-x64.exe)..." -ForegroundColor Cyan
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
Remove-Item Env:GO386 -ErrorAction SilentlyContinue
go build -trimpath -ldflags="-s -w" -o (Join-Path $WinDist "AirChat-Windows-x64.exe") ./cmd/airchat-win
if ($LASTEXITCODE -ne 0) { throw "Failed building AirChat-Windows-x64.exe" }

Write-Host "==> Building Windows 32-bit (AirChat-Windows-x86.exe)..." -ForegroundColor Cyan
$env:GOARCH = "386"
$env:GO386 = "softfloat"
go build -trimpath -ldflags="-s -w" -o (Join-Path $WinDist "AirChat-Windows-x86.exe") ./cmd/airchat-win
if ($LASTEXITCODE -ne 0) { throw "Failed building AirChat-Windows-x86.exe" }

Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
Remove-Item Env:GO386 -ErrorAction SilentlyContinue
Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue

$StartBat = @'
@echo off
cd /d "%~dp0"
if "%PROCESSOR_ARCHITECTURE%"=="AMD64" (
    AirChat-Windows-x64.exe %*
) else if defined PROCESSOR_ARCHITEW6432 (
    AirChat-Windows-x64.exe %*
) else (
    AirChat-Windows-x86.exe %*
)
pause
'@
Set-Content -Path (Join-Path $WinDist "Start-AirChat.bat") -Value $StartBat -Encoding Ascii

$HotspotBat = @'
@echo off
cd /d "%~dp0"
if "%PROCESSOR_ARCHITECTURE%"=="AMD64" (
    AirChat-Windows-x64.exe -hotspot %*
) else if defined PROCESSOR_ARCHITEW6432 (
    AirChat-Windows-x64.exe -hotspot %*
) else (
    AirChat-Windows-x86.exe -hotspot %*
)
pause
'@
Set-Content -Path (Join-Path $WinDist "Start-AirChat-Hotspot.bat") -Value $HotspotBat -Encoding Ascii

Write-Host "`nWindows package built in: $WinDist" -ForegroundColor Green
Get-ChildItem $WinDist | Select-Object Name,Length
