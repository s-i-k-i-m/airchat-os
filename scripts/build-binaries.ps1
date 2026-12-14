$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

$Dist = Join-Path $Root "dist"
New-Item -ItemType Directory -Force -Path $Dist | Out-Null

$Targets = @(
    @{ GOOS = "linux"; GOARCH = "amd64"; Alpine = "x86_64" },
    @{ GOOS = "linux"; GOARCH = "386";   Alpine = "x86" }
)

foreach ($t in $Targets) {
    Write-Host "==> Building $($t.GOOS)/$($t.GOARCH)..." -ForegroundColor Cyan
    $env:CGO_ENABLED = "0"
    $env:GOOS = $t.GOOS
    $env:GOARCH = $t.GOARCH
    if ($t.GOARCH -eq "386") { $env:GO386 = "softfloat" } else { Remove-Item Env:GO386 -ErrorAction SilentlyContinue }

    $daemonOut = Join-Path $Dist "airchatd-$($t.Alpine)"
    $tuiOut    = Join-Path $Dist "airchat-tui-$($t.Alpine)"

    go build -trimpath -ldflags="-s -w" -o $daemonOut ./cmd/airchatd
    if ($LASTEXITCODE -ne 0) { throw "Failed building airchatd for $($t.GOARCH)" }

    go build -trimpath -ldflags="-s -w" -o $tuiOut ./cmd/airchat-tui
    if ($LASTEXITCODE -ne 0) { throw "Failed building airchat-tui for $($t.GOARCH)" }

    # Reset host env for go run mkapkovl
    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

    $ovlOut = Join-Path $Dist "airchat-$($t.Alpine).apkovl.tar.gz"
    Write-Host "==> Packaging $ovlOut..." -ForegroundColor Cyan
    go run ./cmd/mkapkovl -overlay os/alpine/overlay -airchatd $daemonOut -tui $tuiOut -out $ovlOut
    if ($LASTEXITCODE -ne 0) { throw "Failed creating apkovl for $($t.Alpine)" }
}

Write-Host "==> Building Windows preview binaries..." -ForegroundColor Cyan
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -trimpath -ldflags="-s -w" -o (Join-Path $Dist "airchatd-windows-amd64.exe") ./cmd/airchatd
go build -trimpath -ldflags="-s -w" -o (Join-Path $Dist "airchat-tui-windows-amd64.exe") ./cmd/airchat-tui

Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue

Write-Host "`nAll binaries and Alpine overlays built in: $Dist" -ForegroundColor Green
