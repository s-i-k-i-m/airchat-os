param(
    [ValidateSet("all", "x86_64", "x86")]
    [string]$Arch = "all"
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

if (Get-Command docker -ErrorAction SilentlyContinue) {
    Write-Host "==> Building ISO via Docker (Alpine builder)..." -ForegroundColor Cyan
    New-Item -ItemType Directory -Force -Path (Join-Path $Root "dist") | Out-Null
    docker build -f os/alpine/Dockerfile.builder -t airchat-builder .
    docker run --rm --privileged -v "${Root}:/src" -e DIST_DIR=/src/dist airchat-builder $Arch
    exit $LASTEXITCODE
}

if (Get-Command wsl -ErrorAction SilentlyContinue) {
    $distros = wsl -l -q 2>$null | ForEach-Object { ($_ -replace "`0", "").Trim() } | Where-Object { $_ -ne "" }
    if ($distros -contains "alpine-build") {
        $drive = $Root.Substring(0, 1).ToLower()
        $rest = ($Root.Substring(2) -replace '\\', '/')
        $wslRoot = "/mnt/$drive$rest"
        Write-Host "==> Building ISO via WSL (alpine-build) at $wslRoot..." -ForegroundColor Cyan
        wsl -d alpine-build -- sh -c "sed -i 's/\r$//' '$wslRoot/os/alpine/build-iso.sh' '$wslRoot/os/alpine/mkimg.airchat.sh' '$wslRoot/os/alpine/genapkovl-airchat.sh' && sh '$wslRoot/os/alpine/build-iso.sh' $Arch"
        exit $LASTEXITCODE
    }
}

Write-Error @"
Neither Docker nor an 'alpine-build' WSL distro was found.
To build the final bootable .iso file:
  Option 1: Install Docker Desktop and re-run: .\scripts\build-iso.ps1
  Option 2: Run on any Linux/Alpine WSL machine: sh os/alpine/build-iso.sh $Arch
  Option 3: Push to GitHub to trigger .github/workflows/build-iso.yml
"@
