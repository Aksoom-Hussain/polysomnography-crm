# Starts PSG Manager on Windows: database, web server, queue worker and Vite.
# Safe to run every time: it replaces a copy that is already running and only installs
# what is missing. Press Ctrl+C to stop.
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
function Test-Contains($text, $part) { return "$text".IndexOf($part, [StringComparison]::OrdinalIgnoreCase) -ge 0 }
function Test-Docker { cmd /c 'docker info >nul 2>&1'; return $LASTEXITCODE -eq 0 }

# The topmost "npm run dev" process of each copy running from this folder. Stopping that one stops its server,
# queue worker and Vite together.
function Get-RunningCopy {
    $all = @{}
    Get-CimInstance Win32_Process | ForEach-Object { $all[[int]$_.ProcessId] = $_ }
    $roots = foreach ($process in $all.Values) {
        $isServer = Test-Contains $process.ExecutablePath "$app\storage\framework\air"
        $isRunner = (Test-Contains $process.CommandLine "$app\node_modules\") -and (Test-Contains $process.CommandLine 'concurrently')
        if (-not ($isServer -or $isRunner)) { continue }
        $root = $process
        $current = $process
        while ($true) {
            $parent = $all[[int]$current.ParentProcessId]
            # Windows reuses process ids, so a "parent" younger than its child is an unrelated program.
            if (-not $parent -or $parent.CreationDate -gt $current.CreationDate) { break }
            # Only npm itself, not a shell or terminal that happens to have launched it.
            if ($parent.Name -in 'node.exe', 'cmd.exe' -and "$($parent.CommandLine)" -match 'npm(-cli\.js|\.cmd)"*\s+run dev"*\s*$') { $root = $parent }
            $current = $parent
        }
        [int]$root.ProcessId
    }
    return @($roots | Sort-Object -Unique)
}

$running = Get-RunningCopy
if ($running.Count -gt 0) {
    $analysis = Get-CimInstance Win32_Process | Where-Object { Test-Contains $_.CommandLine "$app\analysis\analyze.py" }
    if ($analysis) {
        Write-Host 'A sleep analysis is running. Restarting now stops it, and you would have to run it again.' -ForegroundColor Yellow
        if ((Read-Host 'Restart anyway? (y/N)') -notmatch '^y') {
            Write-Host "Left the running app alone: $url"
            exit 0
        }
    }
    Write-Step 'Stopping the copy that is already running'
    foreach ($id in $running) { cmd /c "taskkill /T /F /PID $id >nul 2>&1" }
    $deadline = (Get-Date).AddSeconds(15)
    while ((Get-RunningCopy).Count -gt 0) {
        if ((Get-Date) -gt $deadline) { Exit-WithError 'The running copy could not be stopped. Close its window and try again.' }
        Start-Sleep -Milliseconds 500
    }
}

$listener = Get-NetTCPConnection -State Listen -LocalPort $Port -ErrorAction SilentlyContinue | Select-Object -First 1
if ($listener) {
    $name = (Get-Process -Id $listener.OwningProcess -ErrorAction SilentlyContinue).ProcessName
    Exit-WithError "Port $Port is used by another program ($name). Close it, or run: start.cmd -Port 8010"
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

# Optional: writes the AI summaries. Cloud models are switched off, so patient data stays on this computer.
$ollama = "$env:LOCALAPPDATA\Programs\Ollama\ollama.exe"
if (Get-NetTCPConnection -State Listen -LocalPort 11434 -ErrorAction SilentlyContinue) {
    Write-Step 'Ollama is already running'
} elseif (Test-Path $ollama) {
    Write-Step 'Starting Ollama for AI summaries'
    $env:OLLAMA_HOST = '127.0.0.1:11434'
    $env:OLLAMA_NO_CLOUD = '1'
    Start-Process $ollama -ArgumentList 'serve' -WindowStyle Hidden
} else {
    Write-Host 'Ollama is not installed, so AI summaries are off. Everything else works.' -ForegroundColor Yellow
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
