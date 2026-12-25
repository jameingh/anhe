param(
    [string]$ExePath = "c:\Users\Administrator\Documents\anhe\anhe.exe",
    [string]$IconPath = "c:\Users\Administrator\Documents\anhe\assets\icon.ico",
    [switch]$Unregister
)

$ErrorActionPreference = "Stop"
$exts = @(".mp4", ".mkv", ".mov", ".webm", ".avi", ".flv", ".wmv", ".m4v", ".ts", ".mp3", ".flac", ".wav", ".m4a", ".ogg", ".opus")
$progId = "AnhePlayer.MediaFile"
$classesRoot = "HKCU:\Software\Classes"

if ($Unregister) {
    foreach ($ext in $exts) {
        $extKey = Join-Path $classesRoot $ext
        if ((Test-Path $extKey) -and ((Get-ItemProperty -Path $extKey -ErrorAction SilentlyContinue).'(default)' -eq $progId)) {
            Remove-Item -Path $extKey -Recurse -Force
        }
    }
    $progKey = Join-Path $classesRoot $progId
    if (Test-Path $progKey) {
        Remove-Item -Path $progKey -Recurse -Force
    }
    Write-Host "==> Unregistered Anhe Player file associations." -ForegroundColor Yellow
    return
}

if (-not (Test-Path $ExePath)) {
    throw "Executable not found: $ExePath"
}

$progKey = Join-Path $classesRoot $progId
New-Item -Path $progKey -Force | Out-Null
Set-ItemProperty -Path $progKey -Name "(default)" -Value "Anhe Player Media File"

if (Test-Path $IconPath) {
    $iconKey = Join-Path $progKey "DefaultIcon"
    New-Item -Path $iconKey -Force | Out-Null
    Set-ItemProperty -Path $iconKey -Name "(default)" -Value "`"$IconPath`",0"
}

$cmdKey = Join-Path $progKey "shell\open\command"
New-Item -Path $cmdKey -Force | Out-Null
Set-ItemProperty -Path $cmdKey -Name "(default)" -Value "`"$ExePath`" `"%1`""

foreach ($ext in $exts) {
    $extKey = Join-Path $classesRoot $ext
    New-Item -Path $extKey -Force | Out-Null
    Set-ItemProperty -Path $extKey -Name "(default)" -Value $progId
}

Write-Host "==> Registered Anhe Player for $($exts.Count) media formats (per-user, no admin required)." -ForegroundColor Green
