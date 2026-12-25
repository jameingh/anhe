param(
    [string]$OutDir = "dist\anhe-windows-x64",
    [switch]$IncludeFFmpeg
)

$ErrorActionPreference = "Stop"

Write-Host "==> Building Anhe Player (Windows GUI, stripped)..." -ForegroundColor Cyan
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

go build -ldflags="-H=windowsgui -s -w" -o (Join-Path $OutDir "anhe.exe") .
if ($LASTEXITCODE -ne 0) {
    throw "go build failed"
}

if (Test-Path "assets\icon.ico") {
    New-Item -ItemType Directory -Force -Path (Join-Path $OutDir "assets") | Out-Null
    Copy-Item "assets\icon.ico" (Join-Path $OutDir "assets\icon.ico") -Force
}

if ($IncludeFFmpeg) {
    Write-Host "==> Copying local FFmpeg 9 DLLs..." -ForegroundColor Cyan
    Get-ChildItem -Path . -Filter "*.dll" | ForEach-Object {
        Copy-Item $_.FullName (Join-Path $OutDir $_.Name) -Force
    }
}

$exeSize = [math]::Round((Get-Item (Join-Path $OutDir "anhe.exe")).Length / 1MB, 2)
Write-Host "==> Release ready in $OutDir (anhe.exe: ${exeSize} MB)" -ForegroundColor Green
