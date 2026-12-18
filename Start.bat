@echo off
setlocal EnableExtensions
cd /d "%~dp0"
title DocLogista

powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%~dp0start.ps1" %*
set EXITCODE=%ERRORLEVEL%

if %EXITCODE% NEQ 0 (
    echo.
    echo [DocLogista] Process exited with code %EXITCODE%.
    pause
)
