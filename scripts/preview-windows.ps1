param(
    [int]$Port = 8080,
    [string]$AdminPin = "123456"
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

$PreviewData = Join-Path $Root "dist\preview-data"
New-Item -ItemType Directory -Force -Path $PreviewData | Out-Null

$env:AIRCHAT_ADMIN_PIN = $AdminPin
$env:AIRCHAT_GATEWAY_IP = "127.0.0.1:$Port"

Write-Host "Starting AirChatOS Web Preview on http://127.0.0.1:$Port" -ForegroundColor Green
Write-Host "Admin PIN: $AdminPin" -ForegroundColor Yellow
go run ./cmd/airchatd -listen ":$Port" -data $PreviewData
