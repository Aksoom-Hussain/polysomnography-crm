# Starts PSG Manager on Windows: database, web server, queue worker and Vite.
# Safe to run every time; it only installs what is missing. Press Ctrl+C to stop.
param(
    [int]$Port = 8000,
    [switch]$NoBrowser
)

$ErrorActionPreference = 'Stop'
$app = Join-Path $PSScriptRoot 'app'
$container = 'polysomnography-postgres'
$url = "http://localhost:$Port"

function Write-Step($text) { Write-Host "==> $text" -ForegroundColor Cyan }
function Exit-WithError($text) { Write-Host "ERROR: $text" -ForegroundColor Red; exit 1 }
function Test-Docker { cmd /c 'docker info >nul 2>&1'; return $LASTEXITCODE -eq 0 }

if (Get-NetTCPConnection -State Listen -LocalPort $Port -ErrorAction SilentlyContinue) {
    Write-Host "Port $Port is already in use, so the app is probably running: $url" -ForegroundColor Yellow
    if (-not $NoBrowser) { Start-Process $url }
    exit 0
}

Write-Step 'Checking tools'
$env:Path = "$env:LOCALAPPDATA\Programs\Go\bin;$env:ProgramFiles\Go\bin;$env:Path"
foreach ($tool in 'go', 'node', 'npm.cmd', 'python', 'docker') {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) { Exit-WithError "'$tool' was not found. Install it and try again." }
}
# A new APP_KEY cannot decrypt existing patient data, so never generate .env here.
if (-not (Test-Path "$app\.env")) { Exit-WithError 'app\.env is missing. Restore it from your backup; it holds the key that decrypts patient data.' }

Write-Step 'Starting database'
if (-not (Test-Docker)) {
    $desktop = "$env:ProgramFiles\Docker\Docker\Docker Desktop.exe"
    if (-not (Test-Path $desktop)) { Exit-WithError 'Docker is not running. Start Docker Desktop and try again.' }
    Write-Host 'Opening Docker Desktop, this can take a minute or two...'
    Start-Process $desktop
    $deadline = (Get-Date).AddMinutes(4)
    while (-not (Test-Docker)) {
        if ((Get-Date) -gt $deadline) { Exit-WithError 'Docker Desktop did not become ready.' }
        Start-Sleep -Seconds 3
    }
}
cmd /c "docker start $container >nul 2>&1"
if ($LASTEXITCODE -ne 0) { Exit-WithError "The database container '$container' could not be started. Check it in Docker Desktop." }
$deadline = (Get-Date).AddMinutes(1)
while ($true) {
    cmd /c "docker exec $container pg_isready -h 127.0.0.1 -U postgres >nul 2>&1"
    if ($LASTEXITCODE -eq 0) { break }
    if ((Get-Date) -gt $deadline) { Exit-WithError 'The database did not become ready.' }
    Start-Sleep -Seconds 1
}

Set-Location $app

if (-not (Test-Path 'node_modules\.bin\concurrently.cmd')) {
    Write-Step 'Installing frontend packages (first run only)'
    npm.cmd ci
    if ($LASTEXITCODE -ne 0) { Exit-WithError 'npm ci failed.' }
}

$python = "$app\analysis\.venv\Scripts\python.exe"
$installed = "$app\analysis\.venv\.installed"
if (-not (Test-Path $installed)) {
    Write-Step 'Installing sleep-scoring packages (first run only)'
    if (-not (Test-Path $python)) { python -m venv analysis\.venv }
    & $python -m pip install --disable-pip-version-check -r analysis\requirements.txt
    if ($LASTEXITCODE -ne 0) { Exit-WithError 'Installing the Python packages failed.' }
    New-Item -ItemType File -Path $installed | Out-Null
}
# The app defaults to the Linux/macOS path .venv/bin/python.
$env:ANALYSIS_PYTHON = $python
$env:SERVER_PORT = "$Port"

Write-Step 'Updating database tables'
go run . migrate
if ($LASTEXITCODE -ne 0) { Exit-WithError 'The database migration failed.' }

if (-not $NoBrowser) {
    Start-Job -ArgumentList $url -ScriptBlock {
        param($url)
        for ($i = 0; $i -lt 150; $i++) {
            try { Invoke-WebRequest $url -UseBasicParsing -TimeoutSec 5 | Out-Null; Start-Process $url; return } catch { Start-Sleep -Seconds 2 }
        }
    } | Out-Null
}

Write-Step "Starting the app at $url (Ctrl+C to stop)"
npm.cmd run dev
exit $LASTEXITCODE
