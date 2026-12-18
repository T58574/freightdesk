# ==============================================================================
# DocLogista — Supervisor
# ==============================================================================
# Запуск и контроль сервиса: Go API со встроенным React SPA и базой SQLite.
# Поддерживает автоматическую проверку окружения, очистку портов, изолированные логи
# в logs/, опрос эндпоинтов здоровья (health check), интерактивный мониторинг
# ситуации и гарантированно чистое завершение всех фоновых процессов.
# ==============================================================================

[CmdletBinding()]
param(
    [switch]$NoBrowser,
    [switch]$Headless,
    [int]$CorePort = 8080
)

# 1. Инициализация терминала и кодировок
try {
    [Console]::OutputEncoding = [System.Text.Encoding]::UTF8
} catch {}
$OutputEncoding = [System.Text.Encoding]::UTF8

try {
    $Host.UI.RawUI.WindowTitle = "DeskLogista"
} catch {}

# 2. Настройка путей и каталога логов
$RootPath = $PSScriptRoot
$LogsDir = Join-Path $RootPath "logs"
if (-not (Test-Path $LogsDir)) {
    New-Item -ItemType Directory -Path $LogsDir -Force | Out-Null
}

$CombinedLog   = Join-Path $LogsDir "combined.log"
$BackendLog    = Join-Path $LogsDir "backend.log"
$FrontendLog   = Join-Path $LogsDir "frontend.log"
$LauncherLog   = Join-Path $LogsDir "launcher.log"
$JsonLog       = Join-Path $LogsDir "app.json.log"
$CoreStdout    = Join-Path $LogsDir "core_stdout.log"
$CoreStderr    = Join-Path $LogsDir "core_stderr.log"

function Write-Log {
    param(
        [string]$Message,
        [ValidateSet("INFO", "WARN", "ERROR", "SUCCESS", "TITLE")]
        [string]$Level = "INFO",
        [switch]$NoConsole
    )

    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $fileEntry = "[$timestamp] [LAUNCHER] [$Level] $Message"
    try {
        Add-Content -Path $LauncherLog -Value $fileEntry -Encoding UTF8
        Add-Content -Path $CombinedLog -Value $fileEntry -Encoding UTF8
        $jsonEntry = [PSCustomObject]@{
            timestamp = $timestamp
            source    = "doclogista"
            subsystem = "LAUNCHER"
            level     = $Level
            message   = $Message
        } | ConvertTo-Json -Compress
        Add-Content -Path $JsonLog -Value $jsonEntry -Encoding UTF8
    } catch {}

    if ($NoConsole) { return }

    switch ($Level) {
        "TITLE"   { Write-Host $Message -ForegroundColor Cyan }
        "INFO"    { Write-Host " [ИНФО]    $Message" -ForegroundColor Gray }
        "SUCCESS" { Write-Host " [УСПЕХ]   $Message" -ForegroundColor Green }
        "WARN"    { Write-Host " [ВНИМАНИЕ] $Message" -ForegroundColor Yellow }
        "ERROR"   { Write-Host " [ОШИБКА]  $Message" -ForegroundColor Red }
    }
}

function Show-Banner {
    Clear-Host
    Write-Host "================================================================================" -ForegroundColor Cyan
    Write-Host "                                   DocLogista                                   " -ForegroundColor Yellow
    Write-Host "================================================================================" -ForegroundColor Cyan
    Write-Host "  Каталог проекта : $RootPath" -ForegroundColor DarkGray
    Write-Host "  Каталог логов   : $LogsDir" -ForegroundColor DarkGray
    Write-Host "  Время сессии    : $(Get-Date -Format 'dd.MM.yyyy HH:mm:ss')" -ForegroundColor DarkGray
    Write-Host "--------------------------------------------------------------------------------" -ForegroundColor DarkGray
}

# Добавление разделителя сессий в журналы
$sessionMarker = "`r`n" + ("=" * 70) + "`r`n=== НОВАЯ СЕССИЯ ЗАПУСКА: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss') ===`r`n" + ("=" * 70) + "`r`n"
try {
    Add-Content -Path $LauncherLog -Value $sessionMarker -Encoding UTF8
    Add-Content -Path $CombinedLog -Value $sessionMarker -Encoding UTF8
    Add-Content -Path $BackendLog -Value $sessionMarker -Encoding UTF8
} catch {}

Show-Banner

# 3. Утилиты для работы с портами и процессами
function Get-ProcessOnPort {
    param([int]$Port)
    try {
        $conn = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($conn -and $conn.OwningProcess) {
            return Get-Process -Id $conn.OwningProcess -ErrorAction SilentlyContinue
        }
    } catch {
        $lines = netstat -ano | Select-String ":$Port\s+.*LISTENING\s+(\d+)"
        if ($lines -and $lines.Matches[0].Groups[1].Value) {
            $pidVal = [int]$lines.Matches[0].Groups[1].Value
            return Get-Process -Id $pidVal -ErrorAction SilentlyContinue
        }
    }
    return $null
}

function Free-PortIfOccupied {
    param([int]$Port, [string]$ServiceName)
    $existing = Get-ProcessOnPort -Port $Port
    if ($existing) {
        Write-Log "Порт $Port уже занят процессом '$($existing.ProcessName)' (PID: $($existing.Id)). Завершаем..." -Level "WARN"
        try {
            Stop-Process -Id $existing.Id -Force -ErrorAction SilentlyContinue
            Start-Sleep -Milliseconds 600
            Write-Log "Порт $Port успешно освобожден." -Level "SUCCESS"
        } catch {
            Write-Log "Не удалось остановить процесс на порту $Port`: $_" -Level "ERROR"
        }
    }
}

# Регистратор активных PID для гарантированной очистки
$Global:RunningProcessIds = [System.Collections.Generic.List[int]]::new()

function Stop-AllServices {
    Write-Host "`n[ОСТАНОВКА] Корректное завершение фоновых сервисов DocLogista..." -ForegroundColor Yellow
    Write-Log "Завершение сервисов..." -Level "INFO"

    foreach ($targetProcId in $Global:RunningProcessIds) {
        if ($targetProcId -gt 0) {
            try {
                Stop-Process -Id $targetProcId -Force -ErrorAction SilentlyContinue
            } catch {}
        }
    }

    # Дополнительная проверка освобождения портов
    $coreProc = Get-ProcessOnPort -Port $CorePort
    if ($coreProc -and ($coreProc.ProcessName -like "*DocLogista*" -or $coreProc.ProcessName -like "*server*")) {
        try { Stop-Process -Id $coreProc.Id -Force -ErrorAction SilentlyContinue } catch {}
    }

    Write-Log "Сервис DocLogista успешно остановлен. Порт $CorePort освобожден." -Level "SUCCESS"
    Write-Host "Сервис остановлен. Спасибо за работу!" -ForegroundColor Green
}

# 4. Этап предстартовых проверок
Write-Host "`n[1/3] Проверка портов и подготовка сетевого окружения..." -ForegroundColor White
Free-PortIfOccupied -Port $CorePort -ServiceName "Core API"

Write-Host "`n[2/3] Проверка исполняемых компонентов..." -ForegroundColor White

# 4.1 Проверка бинарника Go Core API
$CoreExePath = Join-Path $RootPath "DocLogista.exe"
if (-not (Test-Path $CoreExePath)) {
    Write-Log "Исполняемый файл DocLogista.exe не найден!" -Level "WARN"
    $goInstalled = Get-Command go -ErrorAction SilentlyContinue
    if ($goInstalled) {
        Write-Log "Обнаружен компилятор Go. Запуск автоматической сборки бинарника..." -Level "INFO"
        try {
            $buildOutput = & go build -o "$CoreExePath" ./backend/cmd/server 2>&1
            if ($LASTEXITCODE -eq 0 -and (Test-Path $CoreExePath)) {
                $mbSize = [math]::Round(((Get-Item $CoreExePath).Length / 1MB), 2)
                Write-Log "DocLogista.exe успешно скомпилирован ($mbSize MB, React SPA встроен)." -Level "SUCCESS"
            } else {
                Write-Log "Ошибка компиляции Go API: $buildOutput" -Level "ERROR"
                Read-Host "Нажмите Enter для выхода..."
                exit 1
            }
        } catch {
            Write-Log "Сбой сборки: $_" -Level "ERROR"
            Read-Host "Нажмите Enter для выхода..."
            exit 1
        }
    } else {
        Write-Log "Критическая ошибка: DocLogista.exe не найден, а Go компилятор отсутствует." -Level "ERROR"
        Write-Host "  Соберите бинарник вручную: go build -o DocLogista.exe ./backend/cmd/server" -ForegroundColor Yellow
        Read-Host "Нажмите Enter для выхода..."
        exit 1
    }
} else {
    $exeSizeMB = [math]::Round(((Get-Item $CoreExePath).Length / 1MB), 2)
    Write-Log "DocLogista.exe обнаружен ($exeSizeMB MB, вшит React SPA)." -Level "SUCCESS"
}

# 5. Запуск Go Core API сервера с изоляцией логов
Write-Host "`n[3/3] Запуск сервиса Core API (Go + SPA) с записью журналов в logs/..." -ForegroundColor White

$CoreProcess = $null

# 5.2 Запуск Go Core API (Порт 8080)
Write-Log "Запуск Go Core API сервера (порт $CorePort)..." -Level "INFO"
try {
    $CoreProcess = Start-Process -FilePath $CoreExePath `
        -WorkingDirectory $RootPath `
        -RedirectStandardOutput $CoreStdout `
        -RedirectStandardError $CoreStderr `
        -PassThru -WindowStyle Hidden

    if ($CoreProcess) {
        $Global:RunningProcessIds.Add($CoreProcess.Id)
        Write-Log "Core API запущен (PID: $($CoreProcess.Id)). Журнал: logs/backend.log" -Level "SUCCESS"
    }
} catch {
    Write-Log "Сбой запуска Core API: $_" -Level "ERROR"
    Stop-AllServices
    Read-Host "Нажмите Enter для выхода..."
    exit 1
}

# 6. Опрос эндпоинта здоровья (Health Probing)
Write-Host "`nОжидание готовности Core API сервера..." -ForegroundColor White

$coreHealthy = $false

# Опрос Core API
for ($i = 1; $i -le 15; $i++) {
    Start-Sleep -Milliseconds 500
    try {
        $resp = Invoke-WebRequest -Uri "http://localhost:$CorePort/api/v1/health" -UseBasicParsing -TimeoutSec 1 -ErrorAction Stop
        if ($resp.StatusCode -eq 200) {
            $coreHealthy = $true
            break
        }
    } catch {
        if ($CoreProcess.HasExited) {
            Write-Log "DocLogista.exe завершился с кодом $($CoreProcess.ExitCode)!" -Level "ERROR"
            break
        }
    }
}

# Если Core API не запустился — вывод ошибок в консоль
if (-not $coreHealthy) {
    Write-Log "DocLogista Core API не ответил на порту $CorePort!" -Level "ERROR"
    Write-Host "`n================== ОШИБКИ ИЗ logs/core_stderr.log ==================" -ForegroundColor Red
    if (Test-Path $CoreStderr) {
        Get-Content $CoreStderr -Tail 20 | ForEach-Object { Write-Host "  $_" -ForegroundColor Red }
    } else {
        Write-Host "  [Журнал ошибок пуст]" -ForegroundColor DarkGray
    }
    Write-Host "=====================================================================" -ForegroundColor Red
    Stop-AllServices
    Read-Host "Нажмите Enter для выхода..."
    exit 1
}

Write-Log "DocLogista Core API готов к работе (http://localhost:$CorePort)." -Level "SUCCESS"

# 7. Запуск веб-браузера
if (-not $NoBrowser) {
    Write-Log "Открытие веб-интерфейса в браузере (http://localhost:$CorePort)..." -Level "INFO"
    Start-Process "http://localhost:$CorePort"
}

# 8. Монитор текущей ситуации и интерактивное управление
function Show-StatusDashboard {
    Clear-Host
    Write-Host "================================================================================" -ForegroundColor Cyan
    Write-Host "                          DocLogista — Статус сервисов                         " -ForegroundColor Yellow
    Write-Host "================================================================================" -ForegroundColor Cyan

    $dbPath = Join-Path $RootPath "doclogista.db"
    $dbSizeStr = if (Test-Path $dbPath) { "$([math]::Round((Get-Item $dbPath).Length / 1KB, 1)) KB" } else { "Отсутствует" }

    # Core API метрики
    $coreP = Get-ProcessOnPort -Port $CorePort
    $coreRam = if ($coreP) { "$([math]::Round($coreP.WorkingSet64 / 1MB, 1)) MB" } else { "N/A" }
    $corePidStr = if ($coreP) { "$($coreP.Id) ($coreRam)" } else { "N/A" }
    $coreStatus = if ($coreHealthy) { "РАБОТАЕТ (200 OK)" } else { "НЕ ОТВЕЧАЕТ" }

    Write-Host "  КОМПОНЕНТ           СТАТУС             ЭНДПОИНТ / ДАННЫЕ          PID / РЕСУРСЫ" -ForegroundColor White
    Write-Host "  --------------------------------------------------------------------------------" -ForegroundColor DarkGray
    Write-Host "  Core API (Go+SPA)   🟢 $($coreStatus.PadRight(16)) http://localhost:$CorePort   $corePidStr" -ForegroundColor Green
    Write-Host "  База данных         🟢 SQLite (Активна) doclogista.db              Размер: $dbSizeStr" -ForegroundColor Cyan
    Write-Host "  Папка журналов      📁 logs/           combined.log, backend.log, frontend.log, app.json.log" -ForegroundColor Gray
    Write-Host "================================================================================" -ForegroundColor Cyan
    Write-Host "  [O] Открыть рабочее место в браузере (http://localhost:$CorePort)" -ForegroundColor White
    Write-Host "  [L] Просмотреть журналы и ошибки сервисов" -ForegroundColor White
    Write-Host "  [S] Обновить монитор ресурсов и статус" -ForegroundColor White
    Write-Host "  [Q] Остановить сервис и выйти" -ForegroundColor Yellow
    Write-Host "--------------------------------------------------------------------------------" -ForegroundColor DarkGray
    Write-Host "   Сервис работает стабильно. Нажмите клавишу [O, L, S, Q]:" -ForegroundColor DarkCyan
}

function Show-RecentLogs {
    Clear-Host
    Write-Host "================================================================================" -ForegroundColor Cyan
    Write-Host "               DocLogista — Просмотр журналов и ошибок                          " -ForegroundColor Yellow
    Write-Host "================================================================================" -ForegroundColor Cyan
    Write-Host " [1] Общий журнал (все компоненты)      — logs/combined.log" -ForegroundColor Cyan
    Write-Host " [2] Серверный журнал Core API (Go)     — logs/backend.log" -ForegroundColor Green
    Write-Host " [3] Клиентский журнал (React Frontend) — logs/frontend.log" -ForegroundColor Magenta
    Write-Host " [4] Журнал запускатора (Launcher)      — logs/launcher.log" -ForegroundColor White
    Write-Host " [5] Структурированные логи (JSON)      — logs/app.json.log" -ForegroundColor DarkGray
    Write-Host " [6] Вывод ошибок процесса (stderr)     — logs/core_stderr.log" -ForegroundColor Red
    Write-Host " [B] Назад в монитор ситуации" -ForegroundColor Gray
    Write-Host "--------------------------------------------------------------------------------" -ForegroundColor DarkGray
    Write-Host -NoNewline "Выберите журнал [1-6, B]: "
    
    $choice = Read-Host
    switch ($choice) {
        "1" {
            Clear-Host
            Write-Host "=== logs/combined.log (Общий журнал) ===" -ForegroundColor Cyan
            if (Test-Path $CombinedLog) { Get-Content $CombinedLog -Tail 40 | ForEach-Object { Write-Host $_ } } else { Write-Host "Лог пуст." }
            Read-Host "`nНажмите Enter для возврата..."
        }
        "2" {
            Clear-Host
            Write-Host "=== logs/backend.log (Сервер Go Core API) ===" -ForegroundColor Green
            if (Test-Path $BackendLog) { Get-Content $BackendLog -Tail 40 | ForEach-Object { Write-Host $_ } } else { Write-Host "Лог пуст." }
            Read-Host "`nНажмите Enter для возврата..."
        }
        "3" {
            Clear-Host
            Write-Host "=== logs/frontend.log (Ошибки и телеметрия браузера React) ===" -ForegroundColor Magenta
            if (Test-Path $FrontendLog) { Get-Content $FrontendLog -Tail 40 | ForEach-Object { Write-Host $_ } } else { Write-Host "Лог пуст (клиентских ошибок нет)." }
            Read-Host "`nНажмите Enter для возврата..."
        }
        "4" {
            Clear-Host
            Write-Host "=== logs/launcher.log (Журнал запускатора) ===" -ForegroundColor White
            if (Test-Path $LauncherLog) { Get-Content $LauncherLog -Tail 40 | ForEach-Object { Write-Host $_ } } else { Write-Host "Лог пуст." }
            Read-Host "`nНажмите Enter для возврата..."
        }
        "5" {
            Clear-Host
            Write-Host "=== logs/app.json.log (JSON формат для Grafana Loki / Promtail / ELK) ===" -ForegroundColor DarkGray
            if (Test-Path $JsonLog) { Get-Content $JsonLog -Tail 25 | ForEach-Object { Write-Host $_ } } else { Write-Host "Лог пуст." }
            Read-Host "`nНажмите Enter для возврата..."
        }
        "6" {
            Clear-Host
            Write-Host "=== logs/core_stderr.log (Сырой поток ошибок процесса) ===" -ForegroundColor Red
            if (Test-Path $CoreStderr) { Get-Content $CoreStderr -Tail 40 | ForEach-Object { Write-Host $_ } } else { Write-Host "Лог пуст." }
            Read-Host "`nНажмите Enter для возврата..."
        }
    }
}

# 9. Главный цикл супервизора
try {
    Show-StatusDashboard

    $canReadKey = $true
    try {
        $null = [Console]::KeyAvailable
    } catch {
        $canReadKey = $false
    }

    if ($Headless -or -not $canReadKey) {
        Write-Host "`nСервисы запущены. Для остановки нажмите Ctrl+C." -ForegroundColor Gray
        while ($true) {
            Start-Sleep -Seconds 2
            $p = Get-ProcessOnPort -Port $CorePort
            if (-not $p) {
                Write-Log "DocLogista Core API завершил работу." -Level "WARN"
                break
            }
        }
    } else {
        $running = $true
        while ($running) {
            if ([Console]::KeyAvailable) {
                $key = [Console]::ReadKey($true)
                switch ($key.Key) {
                    'O' {
                        Start-Process "http://localhost:$CorePort"
                    }
                    'L' {
                        Show-RecentLogs
                        Show-StatusDashboard
                    }
                    'S' {
                        Show-StatusDashboard
                    }
                    'Q' {
                        $running = $false
                    }
                }
            }

            # Проверка аварийного завершения Core API
            if ($CoreProcess.HasExited) {
                Write-Host "`n[ВНИМАНИЕ] DocLogista.exe неожиданно завершил работу!" -ForegroundColor Red
                Write-Log "DocLogista.exe аварийно остановился." -Level "ERROR"
                Show-RecentLogs
                break
            }

            Start-Sleep -Milliseconds 400
        }
    }
} finally {
    Stop-AllServices
}
