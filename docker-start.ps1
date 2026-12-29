# Runs PSG Manager in Docker on Windows. Only Docker Desktop is needed.
# Safe to run every time: it keeps the settings and data, and rebuilds what changed.
param([switch]$NoBrowser)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

function Write-Step($text) { Write-Host "==> $text" -ForegroundColor Cyan }
function Exit-WithError($text) { Write-Host "ERROR: $text" -ForegroundColor Red; exit 1 }
function Test-Docker { cmd /c 'docker info >nul 2>&1'; return $LASTEXITCODE -eq 0 }
function New-Secret($bytes) {
    $buffer = New-Object byte[] $bytes
    $random = [Security.Cryptography.RandomNumberGenerator]::Create()
    $random.GetBytes($buffer)
    $random.Dispose()
    return , $buffer
}

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) { Exit-WithError 'Docker was not found. Install Docker Desktop and try again.' }
if (-not (Test-Docker)) {
    $desktop = "$env:ProgramFiles\Docker\Docker\Docker Desktop.exe"
    if (-not (Test-Path $desktop)) { Exit-WithError 'Docker is not running. Start Docker Desktop and try again.' }
    Write-Step 'Opening Docker Desktop, this can take a minute or two'
    Start-Process $desktop
    $deadline = (Get-Date).AddMinutes(4)
    while (-not (Test-Docker)) {
        if ((Get-Date) -gt $deadline) { Exit-WithError 'Docker Desktop did not become ready.' }
        Start-Sleep -Seconds 3
    }
}

$firstRun = -not (Test-Path '.env')
if ($firstRun) {
    # A new key cannot decrypt patients that an earlier installation stored.
    cmd /c 'docker volume inspect psg-manager_database >nul 2>&1'
    if ($LASTEXITCODE -eq 0) { Exit-WithError '.env is missing, but Docker already holds a database. Restore .env from your backup; it has the key that decrypts patient data.' }
    Write-Step 'Creating .env with a new key and database password'
    $key = 'base64:' + [Convert]::ToBase64String((New-Secret 32))
    $password = -join ((New-Secret 24) | ForEach-Object { $_.ToString('x2') })
    $lines = Get-Content '.env.docker.example' | ForEach-Object {
        $_ -replace '^APP_KEY=$', "APP_KEY=$key" -replace '^POSTGRES_PASSWORD=$', "POSTGRES_PASSWORD=$password"
    }
    [IO.File]::WriteAllLines("$PSScriptRoot\.env", $lines)
}

Write-Step 'Building and starting (the first time takes several minutes)'
docker compose up -d --build --wait app queue
if ($LASTEXITCODE -ne 0) { Exit-WithError 'The app did not start. See the reason with: docker compose logs' }
if ((Get-Content '.env') -match '^\s*COMPOSE_PROFILES=.*\bai\b') { docker compose up -d ollama-link }

if ($firstRun) {
    Write-Step 'Creating the first accounts'
    docker compose exec -T app ./psg-manager db:seed --force
    if ($LASTEXITCODE -ne 0) { Exit-WithError 'The accounts could not be created.' }
    Write-Host 'Sign in as admin@example.com with the password "password", and change it right away.' -ForegroundColor Yellow
    Write-Host 'Back up the file .env now: without it, patient names can never be read again.' -ForegroundColor Yellow
}

$port = ((Get-Content '.env') -match '^PSG_PORT=\d+' | Select-Object -Last 1) -replace '\D'
if (-not $port) { $port = '8080' }
Write-Step "PSG Manager runs at http://localhost:$port (stop it with: docker compose stop)"
if (-not $NoBrowser) { Start-Process "http://localhost:$port" }
