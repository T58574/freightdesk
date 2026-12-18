# ==============================================================================
# DocLogista / DeskLogista — Unified Build Script
# ==============================================================================
# Single-command build: TypeScript SPA + Go Embed Binary
# Usage:
#   powershell -ExecutionPolicy Bypass -File scripts/build.ps1
#   .\build.bat
#   .\scripts\build.ps1 -Release       (build + zip package)
#   .\scripts\build.ps1 -SkipFrontend  (compile Go only)
#   .\scripts\build.ps1 -Clean         (clean dist caches first)
# ==============================================================================

[CmdletBinding()]
param(
    [switch]$Release,
    [switch]$SkipFrontend,
    [switch]$SkipGo,
    [switch]$Clean,
    [string]$Version = "1.0.0"
)

$ErrorActionPreference = "Stop"
$StartTime = Get-Date

# Initialize console encoding
try {
    [Console]::OutputEncoding = [System.Text.Encoding]::UTF8
} catch {}
$OutputEncoding = [System.Text.Encoding]::UTF8

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootPath = (Get-Item $ScriptDir).Parent.FullName

function Write-Step {
    param([string]$Msg, [string]$Step)
    Write-Host "`n[$Step] $Msg" -ForegroundColor Cyan
}

function Write-Success {
    param([string]$Msg)
    Write-Host " [OK] $Msg" -ForegroundColor Green
}

function Write-Info {
    param([string]$Msg)
    Write-Host " [INFO] $Msg" -ForegroundColor Gray
}

function Write-Warn {
    param([string]$Msg)
    Write-Host " [WARN] $Msg" -ForegroundColor Yellow
}

function Write-Fail {
    param([string]$Msg)
    Write-Host " [ERR] $Msg" -ForegroundColor Red
}

Write-Host "=================================================================" -ForegroundColor Cyan
Write-Host "            DocLogista / DeskLogista - Project Builder          " -ForegroundColor Yellow
Write-Host "=================================================================" -ForegroundColor Cyan
Write-Host " Project root : $RootPath" -ForegroundColor DarkGray
Write-Host " Mode         : $(if ($Release) { 'Production + Portable Release ZIP' } else { 'Standalone Binary (Go + SPA)' })" -ForegroundColor DarkGray
Write-Host " Start time   : $(Get-Date -Format 'dd.MM.yyyy HH:mm:ss')" -ForegroundColor DarkGray
Write-Host "-----------------------------------------------------------------" -ForegroundColor DarkGray

# 0. Clean if requested
if ($Clean) {
    Write-Step "Cleaning caches and artifacts..." "0/4"
    $cleanPaths = @(
        (Join-Path $RootPath "web\dist"),
        (Join-Path $RootPath "backend\internal\static\dist"),
        (Join-Path $RootPath "release\DocLogista_Portable")
    )
    foreach ($p in $cleanPaths) {
        if (Test-Path $p) {
            Remove-Item -Path $p -Recurse -Force
            Write-Info "Cleaned: $p"
        }
    }
}

# 1. Environment check
$goCmd = Get-Command go -ErrorAction SilentlyContinue
$npmCmd = Get-Command npm -ErrorAction SilentlyContinue

if (-not $SkipGo -and -not $goCmd) {
    Write-Fail "Go compiler not found in PATH! Please install Go 1.22+."
    exit 1
}
if (-not $SkipFrontend -and -not $npmCmd) {
    Write-Fail "Node.js / npm not found in PATH! Please install Node.js 18+."
    exit 1
}

$frontendBuilt = $false
$frontendSizeMB = 0
$binaryBuilt = $false
$binarySizeMB = 0

# 2. Build Frontend (React + Vite + TypeScript)
if (-not $SkipFrontend) {
    Write-Step "Building frontend (React + Vite + TypeScript)..." "1/4"
    $webDir = Join-Path $RootPath "web"
    Push-Location $webDir
    try {
        $prevEAP = $ErrorActionPreference
        $ErrorActionPreference = "Continue"
        $buildOut = cmd.exe /c "npm run build 2>&1"
        $npmExit = $LASTEXITCODE
        $ErrorActionPreference = $prevEAP

        if ($npmExit -ne 0) {
            Write-Fail "Frontend build failed:`n$($buildOut -join "`n")"
            exit 1
        }
        $frontendBuilt = $true
        $distDir = Join-Path $webDir "dist"
        $distFiles = Get-ChildItem -Path $distDir -Recurse -File
        $totalBytes = ($distFiles | Measure-Object -Property Length -Sum).Sum
        $frontendSizeMB = [math]::Round($totalBytes / 1MB, 2)
        Write-Success "Frontend built: $frontendSizeMB MB ($($distFiles.Count) files)"
    } finally {
        Pop-Location
    }

    # 3. Sync static to Go embed directory
    Write-Step "Syncing static files into backend/internal/static/dist..." "2/4"
    $targetStatic = Join-Path $RootPath "backend\internal\static\dist"
    if (-not (Test-Path $targetStatic)) {
        New-Item -ItemType Directory -Path $targetStatic -Force | Out-Null
    }
    Copy-Item -Path (Join-Path $RootPath "web\dist\*") -Destination $targetStatic -Recurse -Force
    $indexHtmlPath = Join-Path $targetStatic "index.html"
    if (-not (Test-Path $indexHtmlPath)) {
        Write-Fail "Critical: index.html not found in $targetStatic"
        exit 1
    }
    Write-Success "Static synced for //go:embed directive"
} else {
    Write-Step "Frontend build skipped (-SkipFrontend)" "1/4"
    Write-Step "Static sync skipped" "2/4"
}

# 4. Compile Go standalone binary
if (-not $SkipGo) {
    Write-Step "Compiling Go binary (CGO_ENABLED=0)..." "3/4"
    $backendDir = Join-Path $RootPath "backend"
    $outputExe = Join-Path $RootPath "DocLogista.exe"

    $runningExe = Get-Process -Name "DocLogista" -ErrorAction SilentlyContinue
    if ($runningExe) {
        Write-Warn "DocLogista.exe is currently running (PID: $($runningExe.Id)). Terminating for binary overwrite..."
        Stop-Process -Id $runningExe.Id -Force -ErrorAction SilentlyContinue
        Start-Sleep -Milliseconds 600
    }

    Push-Location $backendDir
    try {
        $prevEAP = $ErrorActionPreference
        $ErrorActionPreference = "Continue"
        $goBuildOut = cmd.exe /c "go build -ldflags=""-s -w"" -o ""$outputExe"" ./cmd/server 2>&1"
        $goExit = $LASTEXITCODE
        $ErrorActionPreference = $prevEAP

        if ($goExit -ne 0) {
            Write-Fail "Go compilation failed:`n$($goBuildOut -join "`n")"
            exit 1
        }
        $binaryBuilt = $true
        $binarySizeMB = [math]::Round(((Get-Item $outputExe).Length / 1MB), 2)
        Write-Success "Binary compiled successfully: DocLogista.exe ($binarySizeMB MB)"
    } finally {
        Pop-Location
    }
} else {
    Write-Step "Go compilation skipped (-SkipGo)" "3/4"
}

# 5. Check runtime dependencies
Write-Step "Checking runtime dependencies..." "4/4"
$citiesCache = Join-Path $RootPath "assets\cities_cache.json"
if (Test-Path $citiesCache) {
    $citiesSizeMB = [math]::Round(((Get-Item $citiesCache).Length / 1MB), 1)
    Write-Success "Cities cache found: assets/cities_cache.json ($citiesSizeMB MB)"
} else {
    Write-Warn "Cities cache missing: assets/cities_cache.json"
}

$dbPath = Join-Path $RootPath "doclogista.db"
if (Test-Path $dbPath) {
    $dbSizeMB = [math]::Round(((Get-Item $dbPath).Length / 1MB), 1)
    Write-Success "SQLite database found: doclogista.db ($dbSizeMB MB)"
} else {
    Write-Info "SQLite database doclogista.db will be initialized on first run"
}

# 6. Release packaging (if -Release)
$zipCreated = $false
$zipPath = ""
$zipSizeMB = 0

if ($Release) {
    Write-Host "`n-----------------------------------------------------------------" -ForegroundColor DarkGray
    Write-Host " Packaging release to release/DocLogista_Portable..." -ForegroundColor Cyan
    
    $releaseDir = Join-Path $RootPath "release\DocLogista_Portable"
    if (Test-Path $releaseDir) {
        Remove-Item -Path $releaseDir -Recurse -Force
    }
    New-Item -ItemType Directory -Path $releaseDir -Force | Out-Null

    Copy-Item -Path (Join-Path $RootPath "DocLogista.exe") -Destination $releaseDir -Force
    Copy-Item -Path (Join-Path $RootPath "Start.bat") -Destination $releaseDir -Force
    Copy-Item -Path (Join-Path $RootPath "start.ps1") -Destination $releaseDir -Force

    $relAssets = Join-Path $releaseDir "assets"
    New-Item -ItemType Directory -Path $relAssets -Force | Out-Null
    if (Test-Path $citiesCache) {
        Copy-Item -Path $citiesCache -Destination $relAssets -Force
    }

    New-Item -ItemType Directory -Path (Join-Path $releaseDir "storage") -Force | Out-Null
    New-Item -ItemType Directory -Path (Join-Path $releaseDir "logs") -Force | Out-Null
    Set-Content -Path (Join-Path $releaseDir "logs\.gitkeep") -Value "" -NoNewline
    Set-Content -Path (Join-Path $releaseDir "storage\.gitkeep") -Value "" -NoNewline

    $readmeLines = @(
        "================================================================================",
        "DocLogista / DeskLogista - Portable CRM Terminal (ATI.SU)",
        "Version: $Version",
        "================================================================================",
        "",
        "QUICK START IN 1 CLICK:",
        "1. Double-click 'Start.bat'",
        "2. Browser opens automatically: http://localhost:8080",
        "3. Default login:",
        "   Login: admin",
        "   Password: admin",
        "",
        "REQUIREMENTS:",
        "- OS: Windows 10 / 11 (64-bit)",
        "- NO Docker, NO PostgreSQL, NO Node.js, NO Python installation required.",
        "- Single portable Go executable with embedded React SPA and SQLite database.",
        "",
        "STOPPING:",
        "- Press 'Q' or Ctrl+C in terminal window.",
        "================================================================================"
    )
    $readmeLines | Out-File -FilePath (Join-Path $releaseDir "README.txt") -Encoding UTF8

    $releaseParent = Join-Path $RootPath "release"
    $zipPath = Join-Path $releaseParent "DocLogista_Portable_Windows_x64.zip"
    if (Test-Path $zipPath) {
        Remove-Item -Path $zipPath -Force
    }
    Compress-Archive -Path "$releaseDir\*" -DestinationPath $zipPath -CompressionLevel Optimal
    $zipCreated = $true
    $zipSizeMB = [math]::Round(((Get-Item $zipPath).Length / 1MB), 2)
    Write-Success "Release ZIP archive created: $zipPath ($zipSizeMB MB)"
}

# 7. Summary
$elapsed = [math]::Round(((Get-Date) - $StartTime).TotalSeconds, 1)

Write-Host "`n=================================================================" -ForegroundColor Green
Write-Host "                     BUILD COMPLETED SUCCESSFULLY                " -ForegroundColor Green
Write-Host "=================================================================" -ForegroundColor Green
Write-Host " [Frontend]   : $(if ($frontendBuilt) { "Built ($frontendSizeMB MB)" } else { "Skipped" })" -ForegroundColor White
Write-Host " [Go Binary]  : $(if ($binaryBuilt) { "DocLogista.exe ($binarySizeMB MB, React SPA embedded)" } else { "Skipped" })" -ForegroundColor White
Write-Host " [Database]   : $(if (Test-Path $dbPath) { "SQLite doclogista.db ($dbSizeMB MB)" } else { "Will auto-create on first run" })" -ForegroundColor White
Write-Host " [Assets]     : cities_cache.json ($citiesSizeMB MB)" -ForegroundColor White
if ($zipCreated) {
    Write-Host " [Archive]    : $zipPath ($zipSizeMB MB)" -ForegroundColor Cyan
}
Write-Host " [Build Time] : $elapsed sec" -ForegroundColor DarkGray
Write-Host "-----------------------------------------------------------------" -ForegroundColor DarkGray
Write-Host " Quick Launch : .\Start.bat or .\DocLogista.exe" -ForegroundColor Yellow
Write-Host " Web Access   : http://localhost:8080 (admin / admin)" -ForegroundColor Cyan
Write-Host "=================================================================" -ForegroundColor Green
